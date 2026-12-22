package viewer

import (
	"encoding/json"
	"net/http"
	"server/internal/events"
	"server/internal/jsonutil"
	visits "server/internal/visit"
	"strings"
	"unicode/utf8"
)

func (h *Handler) Signal(w http.ResponseWriter, r *http.Request) {
	name, ok := events.FromViewer(r.URL.Query().Get("name"))
	if !ok {
		jsonutil.NotFoundResponse(w)
		return
	}

	h.counts.Count(name)
	source := r.URL.Query().Get("source")
	switch name {
	case events.ReportCard, events.ReportSampleOpen, events.ReportSampleClick:
		visits.CountExternal(r, name)
	case events.ReportLine:
		visits.CountExternal(r, name)
		visits.Mark(r, visits.ReportLine)
		if source == "after_export" {
			visits.CountExternal(r, name+":after_export")
		}
	case events.PaywallShown + ":report", events.PaywallClick + ":report":
		visits.CountExternal(r, name)
		if name == events.PaywallShown+":report" {
			visits.Mark(r, visits.ReportOffer)
		} else {
			visits.Mark(r, visits.ReportClick)
		}
		switch source {
		case "viewer", "after_excel", "line", "after_export":
			visits.CountExternal(r, name+":"+events.Name(source))
		}
		if visits.Seen(r, visits.ReportSample) {
			visits.CountExternal(r, name+":after_sample")
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

const (
	maxFeedbackBytes = 2048
	maxFeedbackRunes = 500
)

func (h *Handler) Feedback(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxFeedbackBytes)

	var body struct {
		Source  string `json:"source"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonutil.BadRequestResponse(w, "invalid feedback")
		return
	}

	if body.Source != "compare" {
		jsonutil.BadRequestResponse(w, "unknown feedback source")
		return
	}

	msg := strings.TrimSpace(body.Message)
	if msg == "" || utf8.RuneCountInString(msg) > maxFeedbackRunes {
		jsonutil.BadRequestResponse(w, "message must be between 1 and 500 characters")
		return
	}

	if h.feedback != nil {
		if err := h.feedback.SaveFeedback(r.Context(), body.Source, msg); err != nil {
			jsonutil.ServerErrorResponse(w, r, err, h.logger)
			return
		}
	}

	h.counts.Count(events.FeedbackSent)
	h.logger.Info("feedback received", "source", body.Source)

	w.WriteHeader(http.StatusNoContent)
}
