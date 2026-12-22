package viewer

import (
	"context"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"server/internal/clientip"
	"server/internal/events"
	"server/internal/user"
	visits "server/internal/visit"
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
		"report_line",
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

func TestOnlyExternalReportOffersAddFilteredSignals(t *testing.T) {
	counts := tally{}
	tracker := visits.New(counts, nil, "https://viewmpp.com", true)
	handler := tracker.Middleware(http.HandlerFunc(newCountingHandler(t, counts).Signal))
	for _, name := range []string{"paywall_shown:report", "paywall_click:report", "paywall_click:lookahead"} {
		for _, internal := range []bool{true, false} {
			r := httptest.NewRequest(http.MethodPost, "/api/v1/signals?name="+url.QueryEscape(name), nil)
			r.Header.Set("User-Agent", "Mozilla/5.0")
			if internal {
				r.AddCookie(&http.Cookie{Name: visits.CookieName, Value: "1"})
			}
			r = clientip.SetContext(r, "203.0.113.5")
			handler.ServeHTTP(httptest.NewRecorder(), user.SetUserContext(r, user.AnonymousUser))
		}
		if counts[events.Name(name)] != 2 {
			t.Errorf("raw signal %s lost: %v", name, counts)
		}
	}
	if counts["external:paywall_shown:report"] != 1 || counts["external:paywall_click:report"] != 1 || counts[events.VisitorsReportOffer] != 1 || counts[events.VisitorsReportClick] != 1 || len(counts) != 7 {
		t.Errorf("unexpected signal counts: %v", counts)
	}
}

func TestSampleClicksAreSeparateFromFileDeliveryAndOfferLinks(t *testing.T) {
	counts := tally{}
	tracker := visits.New(counts, nil, "https://viewmpp.com", true)
	handler := tracker.Middleware(http.HandlerFunc(newCountingHandler(t, counts).Signal))
	for _, agent := range []string{"Mozilla/5.0", "Googlebot", "internal"} {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/signals?name=report_sample_click", nil)
		r.Header.Set("User-Agent", agent)
		if agent == "internal" {
			r.AddCookie(&http.Cookie{Name: visits.CookieName, Value: "1"})
		}
		r = clientip.SetContext(r, "203.0.113.5")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, user.SetUserContext(r, user.AnonymousUser))
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want 204", rec.Code)
		}
	}
	if counts["report_sample_click"] != 3 || counts["external:report_sample_click"] != 1 || len(counts) != 2 {
		t.Fatalf("unexpected sample click counts: %v", counts)
	}
}

func TestReportSourcesAreBoundedAndSampleIsAnOverlappingSubset(t *testing.T) {
	counts := tally{}
	tracker := visits.New(counts, nil, "https://viewmpp.com", true)
	h := newCountingHandler(t, counts)
	send := func(name, source string, sampled bool) {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/signals?name="+url.QueryEscape(name)+"&source="+url.QueryEscape(source), nil)
		r.Header.Set("User-Agent", "Mozilla/5.0")
		r = clientip.SetContext(r, "203.0.113.5")
		tracker.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if sampled {
				visits.Mark(r, visits.ReportSample)
			}
			h.Signal(w, r)
		})).ServeHTTP(httptest.NewRecorder(), user.SetUserContext(r, user.AnonymousUser))
	}
	send("report_card", "", false)
	send("paywall_shown:report", "viewer", false)
	send("report_sample_open", "", false)
	send("paywall_shown:report", "after_excel", true)
	send("paywall_click:report", "after_excel", false)
	send("paywall_click:report", "untrusted", false)
	send("paywall_shown:report", "line", false)
	send("paywall_shown:report", "after_export", false)
	send("paywall_click:report", "line", false)
	send("paywall_click:report", "after_export", false)
	send("paywall_click:compare", "viewer", false)
	for name, want := range map[events.Name]int{
		"external:report_card": 1, "external:report_sample_open": 1,
		"external:paywall_shown:report": 4, "external:paywall_shown:report:viewer": 1,
		"external:paywall_shown:report:after_excel": 1, "external:paywall_shown:report:after_sample": 3,
		"external:paywall_shown:report:line": 1, "external:paywall_shown:report:after_export": 1,
		"external:paywall_click:report": 4, "external:paywall_click:report:after_excel": 1,
		"external:paywall_click:report:line": 1, "external:paywall_click:report:after_export": 1,
		"external:paywall_click:report:after_sample": 4, "external:paywall_click:report:untrusted": 0,
		"external:paywall_click:compare:viewer": 0, events.VisitorsReportOffer: 1, events.VisitorsReportClick: 1,
	} {
		if counts[name] != want {
			t.Errorf("%s = %d, want %d", name, counts[name], want)
		}
	}
}

func TestTheReportLineCountsEachPersonOnceADay(t *testing.T) {
	counts := tally{}
	tracker := visits.New(counts, nil, "https://viewmpp.com", true)
	handler := tracker.Middleware(http.HandlerFunc(newCountingHandler(t, counts).Signal))
	for _, seen := range []struct{ source, ip, agent string }{
		{"", "203.0.113.5", "Mozilla/5.0"},
		{"after_export", "203.0.113.5", "Mozilla/5.0"},
		{"untrusted", "203.0.113.6", "Mozilla/5.0"},
		{"after_export", "203.0.113.7", "Googlebot"},
	} {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/signals?name=report_line&source="+seen.source, nil)
		r.Header.Set("User-Agent", seen.agent)
		r = clientip.SetContext(r, seen.ip)
		handler.ServeHTTP(httptest.NewRecorder(), user.SetUserContext(r, user.AnonymousUser))
	}
	want := tally{"report_line": 4, "external:report_line": 3, "external:report_line:after_export": 1, events.VisitorsReportLine: 2}
	if !maps.Equal(counts, want) {
		t.Errorf("line counts = %v, want %v", counts, want)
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
		"external:paywall_click:report",
		"external:export_report",
		"live:pass_purchased",
		"visitors_report_offer",
		"visitors_report_line",
		"visitors_report_click",
		"external:report_line",
		"report_line:after_export",
		"report_sample",
		"report_sample:after_excel",
		"external:report_sample_click",
		"paywall_shown:report:viewer",
		"export_xlsx:converter",
		"checkout_start:pass",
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
