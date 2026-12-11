package user

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"server/internal/htmlutil"
	"server/internal/ratelimit"
	"server/internal/session"
	"strings"
	"testing"
	"time"
)

func verificationRequest(t *testing.T, method, target, code string) (*Handler, *http.Request, *User, *session.Session) {
	t.Helper()

	templates, err := htmlutil.NewTemplates()
	if err != nil {
		t.Fatal(err)
	}
	limiter := ratelimit.New(1, time.Minute)
	t.Cleanup(limiter.Close)
	h := &Handler{
		templates: templates,
		limiter:   limiter,
		logger:    slog.New(slog.NewTextHandler(io.Discard, nil)),
	}

	r := httptest.NewRequest(method, target, nil)
	store := session.NewStore(nil, time.Hour, false, "verification-test-secret", h.logger)
	sess, err := store.New(httptest.NewRecorder(), r)
	if err != nil {
		t.Fatal(err)
	}
	u := &User{ID: 42, Email: "unverified@example.com", Subscription: SubscriptionFree}
	sess.UserID = &u.ID
	sess.Data["pending_email"] = u.Email

	form := url.Values{"csrf_token": {sess.CSRF()}, "code": {code}}
	r.Body = io.NopCloser(strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r = SetUserContext(session.SetContext(r, sess), u)
	return h, r, u, sess
}

func TestVerificationPageReloadDoesNotConfirmAccount(t *testing.T) {
	h, r, u, sess := verificationRequest(t, http.MethodGet, "/verify?code=ABCDEFGH", "ABCDEFGH")

	for range 3 {
		w := httptest.NewRecorder()
		h.VerifyPage(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("GET status = %d, want 200", w.Code)
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("verification page can be cached")
		}
		if u.Verified || sess.Get("pending_email") != u.Email || sess.Get("flash") == MsgEmailConfirmed {
			t.Fatal("GET changed verification state")
		}
		if strings.Contains(w.Body.String(), MsgEmailConfirmed) || w.Header().Get("Location") != "" {
			t.Fatal("GET reported successful verification")
		}
	}
}

func TestVerificationRejectsMissingCodeWithValidCSRF(t *testing.T) {
	for _, test := range []struct{ name, code string }{{"empty", ""}, {"whitespace", " \t\r\n"}} {
		t.Run(test.name, func(t *testing.T) {
			h, r, u, sess := verificationRequest(t, http.MethodPost, "/verify?code=ABCDEFGH", test.code)
			w := httptest.NewRecorder()
			h.Verify(w, r)
			if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), MsgCodeRequired) {
				t.Fatalf("empty POST status = %d, want 422 with missing-code error", w.Code)
			}
			if u.Verified || sess.Get("pending_email") != u.Email || w.Header().Get("Location") != "" {
				t.Fatal("empty POST confirmed the account or redirected")
			}
		})
	}
}

func TestVerificationThrottleDoesNotConfirmAccount(t *testing.T) {
	h, r, u, sess := verificationRequest(t, http.MethodPost, "/verify", "ABCDEFGH")
	h.limiter.Take(VisitorKey(r, "verify:"))
	w := httptest.NewRecorder()
	h.Verify(w, r)
	if w.Code != http.StatusTooManyRequests || !strings.Contains(w.Body.String(), MsgTooManyTries) {
		t.Fatalf("throttled POST status = %d, want 429 with throttle error", w.Code)
	}
	if u.Verified || sess.Get("pending_email") != u.Email || w.Header().Get("Location") != "" {
		t.Fatal("throttled POST confirmed the account or redirected")
	}
}

func TestAuthPagesPreserveSafeNextAndRejectExternalRedirects(t *testing.T) {
	templates, err := htmlutil.NewTemplates()
	if err != nil {
		t.Fatal(err)
	}
	h := &Handler{
		templates: templates,
		logger:    slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	store := session.NewStore(nil, time.Hour, false, "next-test-secret", h.logger)

	t.Run("signup forwards safe next to form and signin link", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/signup?next=%2Fbilling%2Fpay%3Fplan%3Dpass", nil)
		sess, err := store.New(httptest.NewRecorder(), r)
		if err != nil {
			t.Fatal(err)
		}
		r = SetUserContext(session.SetContext(r, sess), AnonymousUser)
		w := httptest.NewRecorder()
		h.SignupPage(w, r)

		body := w.Body.String()
		if !strings.Contains(body, `name="next" value="/billing/pay?plan=pass"`) {
			t.Error("signup form missing hidden next field")
		}
		if !strings.Contains(body, `href="/signin?next=%2Fbilling%2Fpay%3Fplan%3Dpass"`) {
			t.Error("signup footer signin link dropped next")
		}
	})

	t.Run("signin forwards safe next and rejects external next", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/signin?next=%2Fbilling%2Fpay%3Fplan%3Dmonthly", nil)
		sess, err := store.New(httptest.NewRecorder(), r)
		if err != nil {
			t.Fatal(err)
		}
		r = SetUserContext(session.SetContext(r, sess), AnonymousUser)
		w := httptest.NewRecorder()
		h.SigninPage(w, r)
		if !strings.Contains(w.Body.String(), `href="/signup?next=%2Fbilling%2Fpay%3Fplan%3Dmonthly"`) {
			t.Error("signin footer signup link dropped next")
		}

		bad := httptest.NewRequest(http.MethodGet, "/signin?next=https://evil.com", nil)
		badSess, _ := store.New(httptest.NewRecorder(), bad)
		bad = SetUserContext(session.SetContext(bad, badSess), AnonymousUser)
		bw := httptest.NewRecorder()
		h.SigninPage(bw, bad)
		if strings.Contains(bw.Body.String(), "evil.com") {
			t.Error("external next URL leaked into signin page")
		}
	})

	t.Run("verify skip link follows auth_next", func(t *testing.T) {
		h, r, _, sess := verificationRequest(t, http.MethodGet, "/verify", "")
		sess.Data["auth_next"] = "/projects"
		w := httptest.NewRecorder()
		h.VerifyPage(w, r)
		if !strings.Contains(w.Body.String(), `href="/projects">Skip for now</a>`) {
			t.Errorf("verify skip link did not follow auth_next")
		}
	})
}
