package viewer

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"server/internal/events"
	"strings"
	"testing"
)

func signal(h *Handler, name string) int {
	r := httptest.NewRequest(http.MethodPost, "/api/v1/signals?name="+url.QueryEscape(name), nil)
	w := httptest.NewRecorder()

	h.Signal(w, r)

	return w.Code
}

func TestTheViewerCanSendTheSignalsItKnows(t *testing.T) {
	known := []string{
		"wish_pdf:owner",
		"wish_pdf:shared",
		"wish_pdf:file",
		"wish_pdf:example",
		"wish_xlsx_report:owner",
		"wish_xlsx_report:shared",
		"wish_xlsx_report:file",
		"wish_xlsx_report:example",
		"export_asked",
		"export_purpose:share",
		"export_purpose:import",
		"export_purpose:analyze",
		"export_purpose:print",
		"export_purpose:other",
		"compare_open:owner",
		"compare_open:shared",
		"compare_open:file",
		"compare_open:example",
		"compare_from:file",
		"compare_from:project",
		"compare_from:page",
		"lookahead_on:3",
		"compare_export_locked:owner",
		"compare_export_locked:shared",
		"compare_export_locked:file",
		"compare_export_locked:example",
		"version_changes_open:owner",
		"version_changes_open:shared",
		"shared_open_own",
	}

	for _, name := range known {
		t.Run(name, func(t *testing.T) {
			counts := tally{}

			if code := signal(newCountingHandler(t, counts), name); code != http.StatusNoContent {
				t.Fatalf("got %d, want 204", code)
			}
			if counts[events.Name(name)] != 1 {
				t.Errorf("%s counted %d times, want 1 (counts %v)", name, counts[events.Name(name)], counts)
			}
		})
	}
}

func TestASignalOutsideTheListIsNotCounted(t *testing.T) {
	unknown := []string{
		"",
		"wish_pdf",
		"wish_pdf:",
		"wish_pdf:someone",
		"export_purpose:anything",
		"upload_ok",
		"share_open",
		"export_asked:owner",
		"WISH_PDF:OWNER",
		"compare_open",
		"compare_from:elsewhere",
		"compare_run",
		"upload_for_compare",
	}

	for _, name := range unknown {
		t.Run(name, func(t *testing.T) {
			counts := tally{}

			if code := signal(newCountingHandler(t, counts), name); code != http.StatusNotFound {
				t.Fatalf("got %d, want 404", code)
			}
			if len(counts) != 0 {
				t.Errorf("%q was counted: %v", name, counts)
			}
		})
	}
}

type fakeFeedbackStore struct {
	saved [][2]string
}

func (f *fakeFeedbackStore) SaveFeedback(_ context.Context, source, message string) error {
	f.saved = append(f.saved, [2]string{source, message})
	return nil
}

func TestFeedbackEndpointValidatesAndStoresNotes(t *testing.T) {
	t.Run("valid compare note", func(t *testing.T) {
		counts := tally{}
		store := &fakeFeedbackStore{}
		h := newCountingHandler(t, counts)
		h.SetFeedbackStore(store)

		r := httptest.NewRequest(http.MethodPost, "/api/v1/feedback", strings.NewReader(`{"source":"compare","message":"  Need float delta column  "}`))
		w := httptest.NewRecorder()
		h.Feedback(w, r)

		if w.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want 204", w.Code)
		}
		if len(store.saved) != 1 || store.saved[0] != [2]string{"compare", "Need float delta column"} {
			t.Errorf("saved = %v", store.saved)
		}
		if counts[events.FeedbackSent] != 1 {
			t.Errorf("feedback_sent = %d, want 1", counts[events.FeedbackSent])
		}
	})

	for name, body := range map[string]string{
		"unknown source": `{"source":"other","message":"hello"}`,
		"empty message":  `{"source":"compare","message":"   "}`,
		"too long":       `{"source":"compare","message":"` + strings.Repeat("a", 501) + `"}`,
		"bad json":       `{not json`,
	} {
		t.Run(name, func(t *testing.T) {
			counts := tally{}
			store := &fakeFeedbackStore{}
			h := newCountingHandler(t, counts)
			h.SetFeedbackStore(store)

			r := httptest.NewRequest(http.MethodPost, "/api/v1/feedback", strings.NewReader(body))
			w := httptest.NewRecorder()
			h.Feedback(w, r)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", w.Code)
			}
			if len(store.saved) != 0 || counts[events.FeedbackSent] != 0 {
				t.Errorf("invalid note was saved or counted")
			}
		})
	}
}
