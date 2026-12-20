package project

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"server/internal/contract"
	"server/internal/events"
	"server/internal/examples"
	"server/internal/export"
	"server/internal/htmlutil"
	"server/internal/jsonutil"
	"server/internal/landing"
	"server/internal/lookahead"
	"server/internal/ratelimit"
	"server/internal/user"
	"server/internal/visit"
	"server/internal/xlsx"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

type counter interface {
	Count(name events.Name)
}

type Handler struct {
	store     *Store
	baseURL   string
	limiter   *ratelimit.Limiter
	listLimit int
	templates *htmlutil.Templates
	counts    counter
	logger    *slog.Logger
}

func NewHandler(
	store *Store,
	baseURL string,
	limiter *ratelimit.Limiter,
	listLimit int,
	templates *htmlutil.Templates,
	counts counter,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		store:     store,
		baseURL:   strings.TrimSuffix(baseURL, "/"),
		limiter:   limiter,
		listLimit: listLimit,
		templates: templates,
		counts:    counts,
		logger:    logger,
	}
}

func (h *Handler) Page(w http.ResponseWriter, r *http.Request) {
	p, ok := h.find(w, r, false)
	if !ok {
		return
	}

	u := user.GetUserContext(r)

	shared := 0
	if !u.IsAnonymous() {
		var err error
		if shared, err = h.store.CountShared(r.Context(), u.ID); err != nil {
			htmlutil.ServerErrorResponse(w, r, err, h.logger)
			return
		}
	}

	page := user.NewPage(r, nil)
	page.NoIndex = true
	page.Description = fmt.Sprintf("%s - an MS Project plan you can open in the browser, no install needed.", p.FileName)
	page.ProjectID = p.PublicID
	page.FileName = p.FileName
	if p.PreviousFileName != nil && p.UpdatedAt != nil {
		page.PreviousFileName = *p.PreviousFileName
		page.UpdatedOn = p.UpdatedAt.UTC().Format("2 Jan 2006")
		page.UpdatedAt = p.UpdatedAt.UTC().Format(time.RFC3339)
	}
	page.Access = p.Access
	page.IsOwner = !u.IsAnonymous() && u.ID == p.UserID
	page.CanShare = u.CanShare(shared)
	page.CanProtect = u.CanProtect()
	page.MaxPublicFree = user.MaxPublicFree
	page.MinPasswordLength = MinPasswordLength
	page.MaxPasswordLength = MaxPasswordLength

	htmlutil.WriteHTML(w, r, http.StatusOK, h.templates.App, page, h.logger)
}

func (h *Handler) Export(w http.ResponseWriter, r *http.Request) {
	p, ok := h.findWithContract(w, r, false)
	if !ok {
		return
	}

	h.exportWorkbook(w, r, p)
}

func (h *Handler) exportWorkbook(w http.ResponseWriter, r *http.Request, p *Project) {
	c, err := contract.Decode(p.Contract)
	if err != nil {
		htmlutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	query := r.URL.Query()
	view := events.ExportSaved
	name := p.FileName

	var buf bytes.Buffer
	if export.WantsLookahead(query) {
		if !user.GetUserContext(r).HasSubscription() {
			http.Redirect(w, r, "/pricing", http.StatusSeeOther)
			return
		}
		window, err := lookahead.Parse(query.Get("lookahead_from"), query.Get("lookahead_weeks"))
		if err != nil {
			htmlutil.BadRequestPage(w, r, h.logger)
			return
		}
		view = events.ExportLookahead
		name = window.FileName(name)
		if err = xlsx.WriteLookahead(&buf, c, window); err != nil {
			htmlutil.ServerErrorResponse(w, r, err, h.logger)
			return
		}
	} else if err = xlsx.Write(&buf, c); err != nil {
		htmlutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", xlsx.Disposition(name))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))

	if r.Method == http.MethodHead {
		return
	}
	if _, err := buf.WriteTo(w); err != nil {
		return
	}
	h.counts.Count(view)
	visit.Mark(r, visit.Export)
}

func (h *Handler) Contract(w http.ResponseWriter, r *http.Request) {
	p, ok := h.findWithContract(w, r, true)
	if !ok {
		return
	}

	if seenBySomeoneElse(user.GetUserContext(r), p) {
		h.counts.Count(events.ShareOpen)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(p.Contract)
}

func (h *Handler) SetAccess(w http.ResponseWriter, r *http.Request) {
	sess, ok := htmlutil.AcceptPost(w, r, h.logger)
	if !ok {
		return
	}

	u := user.GetUserContext(r)

	publicID := r.PathValue("id")

	access := r.PostFormValue("access")
	if access != AccessPublic && access != AccessPrivate && access != AccessProtected {
		htmlutil.BadRequestPage(w, r, h.logger)
		return
	}

	back := fmt.Sprintf("/p/%s", publicID)

	current, err := h.store.GetAccess(r.Context(), publicID, u.ID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			htmlutil.NotFoundPage(w, r, h.logger)
			return
		}
		htmlutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	var password []byte

	if access == AccessProtected && !u.CanProtect() {
		sess.Put("flash", protectRefusal(u))
		http.Redirect(w, r, back, http.StatusSeeOther)
		return
	}

	keepPassword := false

	if access == AccessProtected {
		plaintext := r.PostFormValue("password")

		if plaintext == "" && current == AccessProtected {
			keepPassword = true
		} else {
			if n := utf8.RuneCountInString(plaintext); n < MinPasswordLength || n > MaxPasswordLength {
				sess.Put("flash", MsgPasswordLength(MinPasswordLength))
				http.Redirect(w, r, back, http.StatusSeeOther)
				return
			}

			hash, err := bcrypt.GenerateFromPassword([]byte(plaintext), 12)
			if err != nil {
				htmlutil.ServerErrorResponse(w, r, err, h.logger)
				return
			}
			password = hash
		}
	}

	save := func() error {
		if keepPassword {
			return h.store.SetAccessKeepingPassword(r.Context(), publicID, u.ID, access)
		}
		return h.store.SetAccess(r.Context(), publicID, u.ID, access, password)
	}

	if err := save(); err != nil {
		if errors.Is(err, user.ErrShareLimit) {
			var quota *user.QuotaError
			if errors.As(err, &quota) {
				h.counts.Count(events.ShareLimit)
				sess.Put("flash", MsgShareLimit(quota.Limit))
				http.Redirect(w, r, back, http.StatusSeeOther)
				return
			}
		}
		if errors.Is(err, user.ErrShareUnverified) {
			sess.Put("flash", MsgConfirmEmail)
			http.Redirect(w, r, back, http.StatusSeeOther)
			return
		}
		if errors.Is(err, ErrNotFound) {
			htmlutil.NotFoundPage(w, r, h.logger)
			return
		}
		htmlutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	if opensNewShare(current, access) {
		h.counts.Count(events.ShareCreated)
	}

	switch access {
	case AccessPublic:
		sess.Put("flash", MsgNowPublic)
	case AccessProtected:
		sess.Put("flash", MsgNowProtected)
	default:
		sess.Put("flash", MsgNowPrivate)
	}

	http.Redirect(w, r, back, http.StatusSeeOther)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	sess, ok := htmlutil.AcceptPost(w, r, h.logger)
	if !ok {
		return
	}

	u := user.GetUserContext(r)

	if err := h.store.Delete(r.Context(), r.PathValue("id"), u.ID); err != nil {
		if errors.Is(err, ErrNotFound) {
			htmlutil.NotFoundPage(w, r, h.logger)
			return
		}
		htmlutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	sess.Put("flash", MsgProjectDeleted)

	http.Redirect(w, r, "/projects", http.StatusSeeOther)
}

func (h *Handler) find(w http.ResponseWriter, r *http.Request, asJSON bool) (*Project, bool) {
	return h.locate(w, r, asJSON, false)
}

func (h *Handler) findWithContract(w http.ResponseWriter, r *http.Request, asJSON bool) (*Project, bool) {
	return h.locate(w, r, asJSON, true)
}

func (h *Handler) locate(w http.ResponseWriter, r *http.Request, asJSON, withContract bool) (*Project, bool) {
	p, err := h.store.GetByPublicID(r.Context(), r.PathValue("id"), withContract)
	if err != nil && !errors.Is(err, ErrNotFound) {
		if asJSON {
			jsonutil.ServerErrorResponse(w, r, err, h.logger)
		} else {
			htmlutil.ServerErrorResponse(w, r, err, h.logger)
		}
		return nil, false
	}

	if p != nil && mayRead(r, p) {
		return p, true
	}

	if p != nil && p.IsProtected() && !asJSON {
		h.unlockPage(w, r, p, "")
		return nil, false
	}

	if asJSON {
		jsonutil.NotFoundResponse(w)
	} else {
		htmlutil.NotFoundPage(w, r, h.logger)
	}

	return nil, false
}

func (h *Handler) ConvertPage(w http.ResponseWriter, r *http.Request) {
	u := user.GetUserContext(r)

	var saved []*Project

	if !u.IsAnonymous() {
		var err error
		if saved, err = h.store.ListByUserID(r.Context(), u.ID, h.listLimit); err != nil {
			htmlutil.ServerErrorResponse(w, r, err, h.logger)
			return
		}
	}

	page := user.NewPage(r, saved)
	page.Examples = examples.All()
	page.Description = landing.BySlug("/mpp-to-excel").Description
	page.Canonical = h.baseURL + "/mpp-to-excel"
	page.Slug = "/mpp-to-excel"
	page.Public = true

	htmlutil.WriteHTML(w, r, http.StatusOK, h.templates.Convert, page, h.logger)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	u := user.GetUserContext(r)

	projects, err := h.store.ListWithPreviewByUserID(r.Context(), u.ID, h.listLimit)
	if err != nil {
		htmlutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	if err = h.store.BackfillPreviews(r.Context(), projects, previewBackfillCap); err != nil {
		h.logger.Warn("project preview backfill failed", "err", err)
	}

	saved, err := h.store.CountByUserID(r.Context(), u.ID)
	if err != nil {
		htmlutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	page := user.NewPage(r, projects)
	page.SavedNote = savedNote(u, saved, len(projects))

	htmlutil.WriteHTML(w, r, http.StatusOK, h.templates.Projects, page, h.logger)
}
