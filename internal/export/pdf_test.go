package export

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"server/internal/clientip"
	"server/internal/events"
	"server/internal/fixtures"
	"server/internal/user"
	"testing"
)

func postPDF(t *testing.T, h *Handler, body []byte, query string) *httptest.ResponseRecorder {
	t.Helper()
	return postPDFAs(t, h, body, query, user.AnonymousUser)
}

func postPDFAs(t *testing.T, h *Handler, body []byte, query string, u *user.User) *httptest.ResponseRecorder {
	t.Helper()

	r := httptest.NewRequest(http.MethodPost, "/api/v1/pdf?"+query, bytes.NewReader(body))
	r.RemoteAddr = "203.0.113.5:1234"
	r = clientip.SetContext(r, "203.0.113.5")
	r = user.SetUserContext(r, u)

	rec := httptest.NewRecorder()
	h.PDF(rec, r)

	return rec
}

func TestEveryFixtureBecomesAPDF(t *testing.T) {
	for name, raw := range fixtures.All() {
		t.Run(name, func(t *testing.T) {
			counts := tally{}
			rec := postPDF(t, newCountingHandler(t, 100, counts), raw, "name=plan.mpp")

			if rec.Code != http.StatusOK {
				t.Fatalf("got %d, want 200: %s", rec.Code, rec.Body.String())
			}
			if got := rec.Header().Get("Content-Type"); got != "application/pdf" {
				t.Errorf("content type %q", got)
			}
			if !bytes.HasPrefix(rec.Body.Bytes(), []byte("%PDF-")) {
				t.Error("the body does not start like a PDF")
			}
			if got := rec.Header().Get("Content-Disposition"); got != `attachment; filename="plan.pdf"; filename*=UTF-8''plan.pdf` {
				t.Errorf("unexpected disposition %q", got)
			}
			if counts[events.ExportPDF("a4")] != 1 {
				t.Errorf("counted %v, want one export_pdf:a4", counts)
			}
		})
	}
}

func TestThePaperComesFromTheQuery(t *testing.T) {
	raw := fixtures.All()["office-fit-out"]
	if raw == nil {
		for _, r := range fixtures.All() {
			raw = r
			break
		}
	}

	counts := tally{}
	rec := postPDF(t, newCountingHandler(t, 100, counts), raw, "name=plan.mpp&paper=letter")

	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("792.00 612.00")) {
		t.Error("the page is not US Letter in landscape")
	}
	if counts[events.ExportPDF("letter")] != 1 {
		t.Errorf("counted %v, want one export_pdf:letter", counts)
	}
}

func TestAnUnknownPaperIsRefusedBeforeTheBodyIsRead(t *testing.T) {
	h := newHandler(t, 1)

	if rec := postPDF(t, h, []byte(`{}`), "paper=a5"); rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", rec.Code)
	}

	for _, raw := range fixtures.All() {
		if rec := postPDF(t, h, raw, "paper=a4"); rec.Code != http.StatusOK {
			t.Errorf("a refused paper used up the export allowance: got %d", rec.Code)
		}
		break
	}
}

func TestPDFExportsShareTheExportLimit(t *testing.T) {
	h := newHandler(t, 1)

	var raw []byte
	for _, r := range fixtures.All() {
		raw = r
		break
	}

	if rec := postPDF(t, h, raw, ""); rec.Code != http.StatusOK {
		t.Fatalf("first export: got %d", rec.Code)
	}
	if rec := post(t, h, raw, "plan.mpp"); rec.Code != http.StatusTooManyRequests {
		t.Errorf("an Excel export after a PDF: got %d, want 429", rec.Code)
	}
}

func TestPDFRejectsGarbage(t *testing.T) {
	for name, body := range map[string]string{
		"not json":      `hello`,
		"other version": `{"contract_version":2}`,
		"empty body":    ``,
	} {
		t.Run(name, func(t *testing.T) {
			if rec := postPDF(t, newHandler(t, 100), []byte(body), ""); rec.Code != http.StatusBadRequest {
				t.Errorf("got %d, want 400", rec.Code)
			}
		})
	}
}
