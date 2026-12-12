package upload

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"server/internal/clientip"
	"server/internal/contract"
	"server/internal/events"
	"server/internal/jsonutil"
	"server/internal/landing"
	"server/internal/parser"
	"server/internal/ratelimit"
	"server/internal/safelog"
	"server/internal/user"
	"server/internal/visit"
	"strconv"
	"strings"
)

const MsgInterrupted = "the upload was interrupted, try again"

type Handler struct {
	store   uploadStore
	client  *parser.Client
	limiter *ratelimit.Limiter
	counts  counter
	logger  *slog.Logger
}

type counter interface {
	Count(name events.Name)
}

type uploadStore interface {
	Save(ctx context.Context, userID int64, fileName string, contract []byte) (string, error)
}

func NewHandler(
	client *parser.Client,
	store uploadStore,
	limiter *ratelimit.Limiter,
	counts counter,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		store:   store,
		client:  client,
		limiter: limiter,
		counts:  counts,
		logger:  logger,
	}
}

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	u := user.GetUserContext(r)

	if !h.allow(r, u) {
		jsonutil.TooManyRequestsResponse(w, "too many uploads, try again shortly")
		return
	}

	limit := u.MaxUploadBytes()

	if r.ContentLength < 0 {
		jsonutil.LengthRequiredResponse(w)
		return
	}

	if r.ContentLength > limit {
		h.counts.Count(events.UploadTooLarge)
		jsonutil.ContentTooLargeError(w)
		return
	}

	file := make([]byte, r.ContentLength)

	if _, err := io.ReadFull(http.MaxBytesReader(w, r.Body, limit), file); err != nil {
		h.counts.Count(events.UploadInterrupted)
		h.logger.Warn("upload interrupted", "err", err)
		jsonutil.BadRequestResponse(w, MsgInterrupted)
		return
	}

	plan, err := h.client.Parse(r.Context(), bytes.NewReader(file), int64(len(file)))
	if err != nil {
		pe, exists := errors.AsType[*parser.ParseError](err)
		if exists && pe.Status < 500 {
			h.counts.Count(events.UploadRejected)
			jsonutil.BadRequestResponse(w, pe.Message)
			return
		}
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	forCompare := r.URL.Query().Get("store") == "no"

	if !u.IsAnonymous() && !forCompare {
		if _, err := contract.Decode(plan); err != nil {
			h.logger.Error("parser produced a contract we cannot store", "err", err)
			if errors.Is(err, contract.ErrLimit) {
				h.counts.Count(events.SaveTooLarge)
			}
			w.Header().Set("X-Save-Refused", "unreadable")
		} else {
			publicID, err := h.store.Save(r.Context(), u.ID, r.URL.Query().Get("name"), plan)
			switch {
			case errors.Is(err, user.ErrSaveLimit):
				h.counts.Count(events.SaveLimit)
				w.Header().Set("X-Save-Refused", "limit")
			case err != nil:
				jsonutil.ServerErrorResponse(w, r, err, h.logger)
				return
			default:
				w.Header().Set("X-Project-Id", publicID)
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if n, err := w.Write(plan); err != nil || n != len(plan) {
		return
	}

	visit.Mark(r, visit.Upload)

	switch {
	case !forCompare:
		h.counts.Count(events.UploadOK)
		visit.CountExternal(r, events.UploadOK)
		h.counts.Count(events.UploadFrom(sourcePage(r)))
		h.counts.Count(events.UploadFormat(uploadFormat(r.URL.Query().Get("name"))))
	case r.URL.Query().Get("for") == "version":
		h.counts.Count(events.UploadForVersion)
	default:
		h.counts.Count(events.UploadForCompare)
	}
}

func sourcePage(r *http.Request) string {
	ref, err := url.Parse(r.Header.Get("Referer"))
	if err != nil {
		return events.OtherPage
	}

	if ref.Path == "/projects" || (ref.Path != "" && landing.BySlug(ref.Path).Slug == ref.Path) {
		return ref.Path
	}

	return events.OtherPage
}

func uploadFormat(fileName string) string {
	ext := strings.ToLower(strings.TrimPrefix(path.Ext(strings.TrimSpace(fileName)), "."))
	switch ext {
	case "mpp", "xer", "xml", "mpx", "mpd", "gan", "pp":
		return ext
	default:
		return events.OtherPage
	}
}

func (h *Handler) allow(r *http.Request, u *user.User) bool {
	keys := []string{"upload-ip:" + clientip.From(r)}

	if !u.IsAnonymous() {
		keys = append(keys, "upload-user:"+strconv.FormatInt(u.ID, 10))
	}

	key, allowed := h.limiter.TakeAll(keys)
	if !allowed {
		h.logger.Warn("upload throttled", "limit", safelog.Key(key))
		return false
	}

	return true
}
