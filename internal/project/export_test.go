package project

import (
	"io"
	"net/http"
	"net/http/httptest"
	"server/internal/clientip"
	"server/internal/events"
	"server/internal/fixtures"
	"server/internal/user"
	"server/internal/visit"
	"testing"
)

type workbookCounts map[events.Name]int

func (c workbookCounts) Count(name events.Name) {
	c[name]++
}

type failedWorkbookResponse struct {
	http.ResponseWriter
}

func (failedWorkbookResponse) Write(p []byte) (int, error) {
	return len(p) / 2, io.ErrClosedPipe
}

func TestSavedWorkbookCountsOnlyCompleteResponses(t *testing.T) {
	p := &Project{FileName: "plan.mpp", Contract: fixtures.All()["mpp8.json"]}
	for query, event := range map[string]events.Name{
		"": events.ExportSaved,
		"?lookahead_from=2014-10-27&lookahead_weeks=3": events.ExportLookahead,
	} {
		t.Run(string(event), func(t *testing.T) {
			counts := workbookCounts{}
			h := &Handler{counts: counts}
			tracker := visit.New(counts, nil, "https://viewmpp.com", true)
			handler := tracker.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				h.exportWorkbook(w, r, p)
			}))
			r := httptest.NewRequest(http.MethodGet, "/p/abc/xlsx"+query, nil)
			r.Header.Set("User-Agent", "Mozilla/5.0")
			r = clientip.SetContext(r, "203.0.113.5")
			r = user.SetUserContext(r, &user.User{ID: 7, Subscription: user.SubscriptionPro})

			rec := httptest.NewRecorder()
			head := r.Clone(r.Context())
			head.Method = http.MethodHead
			handler.ServeHTTP(rec, head)
			if rec.Code != http.StatusOK || rec.Header().Get("Content-Disposition") == "" || rec.Result().ContentLength <= 0 || rec.Body.Len() != 0 || len(counts) != 0 {
				t.Fatalf("HEAD status = %d, headers = %v, bytes = %d, counts = %v", rec.Code, rec.Header(), rec.Body.Len(), counts)
			}

			rec = httptest.NewRecorder()
			handler.ServeHTTP(failedWorkbookResponse{rec}, r)
			if rec.Header().Get("Content-Disposition") == "" || len(counts) != 0 {
				t.Fatalf("expected an interrupted attachment with no counts, got %v and %v", rec.Header(), counts)
			}

			rec = httptest.NewRecorder()
			handler.ServeHTTP(rec, r)
			if rec.Code != http.StatusOK || rec.Body.Len() == 0 || counts[event] != 1 || counts[events.VisitorsExport] != 1 {
				t.Fatalf("status = %d, bytes = %d, counts = %v", rec.Code, rec.Body.Len(), counts)
			}
		})
	}
}
