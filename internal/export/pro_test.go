package export

import (
	"bytes"
	"compress/zlib"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"server/internal/clientip"
	"server/internal/events"
	"server/internal/examples"
	"server/internal/fixtures"
	"server/internal/jsonutil"
	"server/internal/user"
	"server/internal/visit"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func proUser() *user.User {
	return &user.User{ID: 7, Email: "pro@example.com", Verified: true, Subscription: user.SubscriptionPro}
}

func freeUser() *user.User {
	return &user.User{ID: 8, Email: "free@example.com", Verified: true}
}

func TestLargePaperIsPro(t *testing.T) {
	raw := fixtures.All()["mpp8.json"]

	for _, paper := range []string{"a3", "tabloid"} {
		for name, u := range map[string]*user.User{"anonymous": user.AnonymousUser, "free": freeUser()} {
			t.Run(paper+"/"+name, func(t *testing.T) {
				counts := tally{}
				rec := postPDFAs(t, newCountingHandler(t, 100, counts), raw, "name=plan.mpp&paper="+paper, u)

				if rec.Code != http.StatusForbidden || rec.Header().Get(jsonutil.ProHeader) != FeatureLargePaper {
					t.Errorf("got %d, header %q: want 403 naming %s", rec.Code, rec.Header().Get(jsonutil.ProHeader), FeatureLargePaper)
				}
				if len(counts) != 0 {
					t.Errorf("a refused PDF was counted: %v", counts)
				}
			})
		}

		t.Run(paper+"/pro", func(t *testing.T) {
			rec := postPDFAs(t, newHandler(t, 100), raw, "name=plan.mpp&paper="+paper, proUser())
			if rec.Code != http.StatusOK {
				t.Errorf("got %d: %s", rec.Code, rec.Body.String())
			}
		})
	}

	for _, paper := range []string{"a4", "letter"} {
		if rec := postPDF(t, newHandler(t, 100), raw, "name=plan.mpp&paper="+paper); rec.Code != http.StatusOK {
			t.Errorf("%s: got %d, want the free papers to stay free", paper, rec.Code)
		}
	}
}

func pdfText(t *testing.T, body []byte) string {
	t.Helper()

	var text strings.Builder
	stream := regexp.MustCompile(`(?s)stream\r?\n(.*?)\r?\nendstream`)
	for _, m := range stream.FindAllSubmatch(body, -1) {
		r, err := zlib.NewReader(bytes.NewReader(m[1]))
		if err != nil {
			text.Write(m[1])
			continue
		}
		plain, _ := io.ReadAll(r)
		text.Write(plain)
	}
	return text.String() + string(body)
}

func TestOnlyFreePDFsCarryTheSiteMark(t *testing.T) {
	raw := fixtures.All()["mpp8.json"]

	free := postPDF(t, newHandler(t, 100), raw, "name=plan.mpp&paper=a4")
	pro := postPDFAs(t, newHandler(t, 100), raw, "name=plan.mpp&paper=a4", proUser())

	if free.Code != http.StatusOK || pro.Code != http.StatusOK {
		t.Fatalf("got %d and %d", free.Code, pro.Code)
	}
	if !strings.Contains(pdfText(t, free.Body.Bytes()), "https://viewmpp.com") {
		t.Error("a free PDF lost the link to the site")
	}
	if strings.Contains(pdfText(t, pro.Body.Bytes()), "https://viewmpp.com") {
		t.Error("a Pro PDF still links to the site")
	}
}

func TestTheLookaheadWorkbookIsPro(t *testing.T) {
	raw := fixtures.All()["mpp8.json"]
	query := "plan.mpp&lookahead_from=2014-10-27&lookahead_weeks=3"

	for name, u := range map[string]*user.User{"anonymous": user.AnonymousUser, "free": freeUser()} {
		t.Run(name, func(t *testing.T) {
			counts := tally{}
			rec := postAs(t, newCountingHandler(t, 100, counts), raw, query, u)

			if rec.Code != http.StatusForbidden || rec.Header().Get(jsonutil.ProHeader) != FeatureLookahead {
				t.Errorf("got %d, header %q", rec.Code, rec.Header().Get(jsonutil.ProHeader))
			}
			if len(counts) != 0 {
				t.Errorf("counted %v", counts)
			}
		})
	}

	if rec := post(t, newHandler(t, 100), raw, "plan.mpp"); rec.Code != http.StatusOK {
		t.Errorf("the full workbook is %d for a visitor, want it free", rec.Code)
	}
}

func TestTheChangeReportRefusalNamesTheFeature(t *testing.T) {
	rec := exportChanges(t, newHandler(t, 100), freeUser())

	if rec.Header().Get(jsonutil.ProHeader) != FeatureCompare {
		t.Errorf("header = %q", rec.Header().Get(jsonutil.ProHeader))
	}
}

func TestEveryPaidFeatureCanBeCountedFromTheViewer(t *testing.T) {
	for _, feature := range []string{FeatureLargePaper, FeatureLookahead, FeatureCompare, FeatureReport} {
		for _, event := range []events.Name{events.PaywallShown, events.PaywallClick} {
			if _, ok := events.FromViewer(string(event) + ":" + feature); !ok {
				t.Errorf("%s:%s is not accepted from the viewer", event, feature)
			}
		}
	}
}

func postReportAs(t *testing.T, h *Handler, body []byte, u *user.User) *httptest.ResponseRecorder {
	t.Helper()

	r := httptest.NewRequest(http.MethodPost, "/api/v1/report?name=plan.mpp", bytes.NewReader(body))
	r.RemoteAddr = "203.0.113.5:1234"
	r = clientip.SetContext(r, "203.0.113.5")
	r = user.SetUserContext(r, u)

	rec := httptest.NewRecorder()
	h.Report(rec, r)

	return rec
}

type failedExportResponse struct {
	http.ResponseWriter
}

func (failedExportResponse) Write(p []byte) (int, error) {
	return len(p) / 2, io.ErrClosedPipe
}

func TestInterruptedExportsAreNotCounted(t *testing.T) {
	counts := tally{}
	h := newCountingHandler(t, 100, counts)
	tracker := visit.New(counts, nil, "https://viewmpp.com", true)
	for path, export := range map[string]http.HandlerFunc{
		"/api/v1/report?resume=1":       h.Report,
		"/api/v1/xlsx?source=converter": h.XLSX,
		"/api/v1/pdf?paper=a3":          h.PDF,
	} {
		t.Run(path, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(fixtures.All()["mpp8.json"]))
			r.Header.Set("User-Agent", "Mozilla/5.0")
			r = clientip.SetContext(r, "203.0.113.5")
			rec := httptest.NewRecorder()
			tracker.Middleware(export).ServeHTTP(failedExportResponse{rec}, user.SetUserContext(r, proUser()))
			if rec.Header().Get("Content-Disposition") == "" || len(counts) != 0 {
				t.Fatalf("expected an interrupted attachment with no counts, got %v and %v", rec.Header(), counts)
			}
		})
	}
}

func TestOnlySuccessfulConverterWorkbooksCount(t *testing.T) {
	counts := tally{}
	h := newCountingHandler(t, 100, counts)
	tracker := visit.New(counts, nil, "https://viewmpp.com", true)
	handle := tracker.Middleware(http.HandlerFunc(h.XLSX))
	for _, source := range []string{"converter", "bad", "converter", "converter"} {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/xlsx?source="+source, bytes.NewReader(fixtures.All()["mpp8.json"]))
		r.Header.Set("User-Agent", "Mozilla/5.0")
		r = clientip.SetContext(r, "203.0.113.5")
		handle.ServeHTTP(httptest.NewRecorder(), user.SetUserContext(r, user.AnonymousUser))
	}
	if counts["external:export_xlsx:converter"] != 3 || counts[events.ExportXLSX] != 4 || counts["external:export_xlsx:bad"] != 0 {
		t.Fatalf("converter exports = %v", counts)
	}
}

func TestSampleHeadReturnsHeadersWithoutCountingADownload(t *testing.T) {
	counts := tally{}
	h := newCountingHandler(t, 100, counts)
	tracker := visit.New(counts, nil, "https://viewmpp.com", true)
	handler := tracker.Middleware(http.HandlerFunc(h.ExampleReport))
	r := httptest.NewRequest(http.MethodHead, "/api/v1/examples/office-fit-out/report?source=after_excel", nil)
	r.SetPathValue("name", "office-fit-out")
	r.Header.Set("User-Agent", "Mozilla/5.0")
	r = clientip.SetContext(r, "203.0.113.5")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, user.SetUserContext(r, user.AnonymousUser))
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Disposition") == "" || rec.Result().ContentLength <= 0 || rec.Body.Len() != 0 || len(counts) != 0 {
		t.Fatalf("HEAD status = %d, headers = %v, bytes = %d, counts = %v", rec.Code, rec.Header(), rec.Body.Len(), counts)
	}
}

func TestExternalReportsExcludeSamplesRefusalsAndInternalUsers(t *testing.T) {
	counts := tally{}
	h := newCountingHandler(t, 100, counts)
	observed := 0
	h.SetReportObserver(func(r *http.Request) { observed++ })
	tracker := visit.New(counts, []int64{proUser().ID}, "https://viewmpp.com", true)
	external := proUser()
	external.ID++
	for _, u := range []*user.User{external, proUser(), user.AnonymousUser} {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/report?resume=1", bytes.NewReader(fixtures.All()["mpp8.json"]))
		r.Header.Set("User-Agent", "Mozilla/5.0")
		r = clientip.SetContext(r, "203.0.113.5")
		tracker.Middleware(http.HandlerFunc(h.Report)).ServeHTTP(httptest.NewRecorder(), user.SetUserContext(r, u))
	}

	r := httptest.NewRequest(http.MethodGet, "/api/v1/examples/office-fit-out/report?source=after_excel", nil)
	r.SetPathValue("name", "office-fit-out")
	r.Header.Set("User-Agent", "Mozilla/5.0")
	r = clientip.SetContext(r, "203.0.113.5")
	tracker.Middleware(http.HandlerFunc(h.ExampleReport)).ServeHTTP(httptest.NewRecorder(), user.SetUserContext(r, user.AnonymousUser))

	if observed != 1 || counts["external:export_report:resume"] != 1 || counts["external:report_sample"] != 1 || counts["external:report_sample:after_excel"] != 1 || counts[events.VisitorsReportSample] != 1 {
		t.Fatalf("observed %d working reports, counts %v", observed, counts)
	}
	if counts[events.ExportReport] != 2 || counts["external:export_report"] != 1 || counts[events.ExportReportExample] != 1 || counts["external:export_report_example"] != 0 {
		t.Fatalf("report counts = %v", counts)
	}
}

func TestTheExcelReportIsPro(t *testing.T) {
	raw := fixtures.All()["mpp8.json"]

	for name, u := range map[string]*user.User{"anonymous": user.AnonymousUser, "free": freeUser()} {
		t.Run(name, func(t *testing.T) {
			counts := tally{}
			rec := postReportAs(t, newCountingHandler(t, 100, counts), raw, u)

			if rec.Code != http.StatusForbidden || rec.Header().Get(jsonutil.ProHeader) != FeatureReport {
				t.Errorf("got %d, header %q: want 403 naming %s", rec.Code, rec.Header().Get(jsonutil.ProHeader), FeatureReport)
			}
			if len(counts) != 0 {
				t.Errorf("a refused report was counted: %v", counts)
			}
		})
	}

	counts := tally{}
	rec := postReportAs(t, newCountingHandler(t, 100, counts), raw, proUser())
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if counts[events.ExportReport] != 1 {
		t.Errorf("counts = %v, want one %s", counts, events.ExportReport)
	}
	if got := rec.Header().Get("Content-Disposition"); !strings.Contains(got, "plan - report.xlsx") {
		t.Errorf("disposition = %q", got)
	}

	f, err := excelize.OpenReader(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if got := f.GetSheetList(); len(got) != 4 || got[0] != "Summary" || got[1] != "Timeline" {
		t.Errorf("sheets = %v", got)
	}
}

func TestEveryFixtureMakesAReport(t *testing.T) {
	for name, raw := range fixtures.All() {
		t.Run(name, func(t *testing.T) {
			if rec := postReportAs(t, newHandler(t, 100), raw, proUser()); rec.Code != http.StatusOK {
				t.Errorf("got %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func getSampleReport(t *testing.T, h *Handler, name string) *httptest.ResponseRecorder {
	t.Helper()

	r := httptest.NewRequest(http.MethodGet, "/api/v1/examples/"+name+"/report", nil)
	r.SetPathValue("name", name)
	r.RemoteAddr = "203.0.113.5:1234"
	r = clientip.SetContext(r, "203.0.113.5")
	r = user.SetUserContext(r, user.AnonymousUser)

	rec := httptest.NewRecorder()
	h.ExampleReport(rec, r)

	return rec
}

func TestTheReportOnASamplePlanIsFreeForAnyone(t *testing.T) {
	for _, e := range examples.All() {
		t.Run(e.Name, func(t *testing.T) {
			counts := tally{}
			rec := getSampleReport(t, newCountingHandler(t, 100, counts), e.Name)

			if rec.Code != http.StatusOK {
				t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
			}
			if counts[events.ExportReportExample] != 1 || counts[events.ExportReport] != 0 {
				t.Errorf("counts = %v: a sample report must not pass for a paid one", counts)
			}
			if _, err := excelize.OpenReader(bytes.NewReader(rec.Body.Bytes())); err != nil {
				t.Errorf("not a workbook: %v", err)
			}
		})
	}
}

func TestOnlyKnownSamplesGetAFreeReport(t *testing.T) {
	if rec := getSampleReport(t, newHandler(t, 100), "my-own-plan"); rec.Code != http.StatusNotFound {
		t.Errorf("got %d, want 404", rec.Code)
	}
}
