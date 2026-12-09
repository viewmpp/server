package export

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"server/internal/attach"
	"server/internal/clientip"
	"server/internal/contract"
	"server/internal/events"
	"server/internal/examples"
	"server/internal/jsonutil"
	"server/internal/lookahead"
	"server/internal/pdf"
	"server/internal/ratelimit"
	"server/internal/safelog"
	"server/internal/user"
	"server/internal/visit"
	"server/internal/xlsx"
	"strconv"
	"time"
)

const MaxContractBytes = contract.MaxBytes

const (
	MsgNotAPlan          = "that is not a valid plan"
	MsgTooLargeToConvert = "this plan is larger than the converter supports"
	MsgUnknownPaper      = "choose A4, A3, Letter or Tabloid"
)

type counter interface {
	Count(name events.Name)
}

type Handler struct {
	limiter *ratelimit.Limiter
	counts  counter
	logger  *slog.Logger
}

func NewHandler(limiter *ratelimit.Limiter, counts counter, logger *slog.Logger) *Handler {
	return &Handler{
		limiter: limiter,
		counts:  counts,
		logger:  logger,
	}
}

func (h *Handler) allow(w http.ResponseWriter, r *http.Request) bool {
	key := "export-ip:" + clientip.From(r)

	if !h.limiter.Take(key) {
		h.logger.Warn("export throttled", "limit", safelog.Key(key))
		jsonutil.TooManyRequestsResponse(w, "too many exports, try again shortly")
		return false
	}
	return true
}

func (h *Handler) readContract(w http.ResponseWriter, r *http.Request) (*contract.Contract, bool) {
	if !h.allow(w, r) {
		return nil, false
	}

	if r.ContentLength > MaxContractBytes {
		jsonutil.ContentTooLargeError(w)
		return nil, false
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxContractBytes))
	if err != nil {
		jsonutil.BadRequestResponse(w, "contract is too large or could not be read")
		return nil, false
	}

	c, err := contract.Decode(body)
	if err != nil {
		h.logger.Warn("export rejected", "err", err)
		if errors.Is(err, contract.ErrLimit) {
			h.counts.Count(events.ExportTooLarge)
			jsonutil.BadRequestResponse(w, MsgTooLargeToConvert)
			return nil, false
		}
		jsonutil.BadRequestResponse(w, MsgNotAPlan)
		return nil, false
	}

	return c, true
}

func (h *Handler) PDF(w http.ResponseWriter, r *http.Request) {
	paper, err := pdf.PaperFor(r.URL.Query().Get("paper"))
	if err != nil {
		jsonutil.BadRequestResponse(w, MsgUnknownPaper)
		return
	}

	pro := user.GetUserContext(r).HasSubscription()
	if paper.Pro && !pro {
		jsonutil.ProRequiredResponse(w, FeatureLargePaper, MsgLargePaperIsPro)
		return
	}

	c, ok := h.readContract(w, r)
	if !ok {
		return
	}

	name := r.URL.Query().Get("name")

	var buf bytes.Buffer
	if err = pdf.Write(&buf, c, pdf.Options{Paper: paper, FileName: name, Now: time.Now(), Branded: !pro}); err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", attach.Disposition(name, ".pdf"))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))

	h.counts.Count(events.ExportPDF(paper.Key))
	visit.Mark(r, visit.Export)

	_, _ = buf.WriteTo(w)
}

func (h *Handler) Report(w http.ResponseWriter, r *http.Request) {
	if !user.GetUserContext(r).HasSubscription() {
		jsonutil.ProRequiredResponse(w, FeatureReport, MsgReportIsPro)
		return
	}

	c, ok := h.readContract(w, r)
	if !ok {
		return
	}

	h.sendReport(w, r, c, r.URL.Query().Get("name"), time.Now(), events.ExportReport)
}

func (h *Handler) ExampleReport(w http.ResponseWriter, r *http.Request) {
	e, ok := examples.ByName(r.PathValue("name"))
	if !ok {
		jsonutil.NotFoundResponse(w)
		return
	}
	if !h.allow(w, r) {
		return
	}

	now := time.Now()
	raw, err := e.Contract(now)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}
	c, err := contract.Decode(raw)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	h.sendReport(w, r, c, e.FileName, now, events.ExportReportExample)
}

func (h *Handler) sendReport(w http.ResponseWriter, r *http.Request, c *contract.Contract, name string, now time.Time, count events.Name) {
	var buf bytes.Buffer
	if err := xlsx.WriteReport(&buf, c, xlsx.ReportOptions{FileName: name, Now: now}); err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", xlsx.Disposition(xlsx.ReportFileName(name)))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))

	h.counts.Count(count)
	visit.Mark(r, visit.Export)

	_, _ = buf.WriteTo(w)
}

func (h *Handler) XLSX(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	if WantsLookahead(query) && !user.GetUserContext(r).HasSubscription() {
		jsonutil.ProRequiredResponse(w, FeatureLookahead, MsgLookaheadIsPro)
		return
	}

	c, ok := h.readContract(w, r)
	if !ok {
		return
	}

	var err error
	view := events.ExportXLSX
	name := query.Get("name")

	var buf bytes.Buffer
	if WantsLookahead(query) {
		window, err := lookahead.Parse(query.Get("lookahead_from"), query.Get("lookahead_weeks"))
		if err != nil {
			jsonutil.BadRequestResponse(w, err.Error())
			return
		}
		view = events.ExportLookahead
		name = window.FileName(name)
		err = xlsx.WriteLookahead(&buf, c, window)
		if err != nil {
			jsonutil.ServerErrorResponse(w, r, err, h.logger)
			return
		}
	} else if err = xlsx.Write(&buf, c); err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", xlsx.Disposition(name))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))

	h.counts.Count(view)
	visit.Mark(r, visit.Export)

	_, _ = buf.WriteTo(w)
}
