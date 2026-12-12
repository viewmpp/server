package visit

import (
	"net/http"
	"net/http/httptest"
	"server/internal/clientip"
	"server/internal/events"
	"server/internal/user"
	"sync"
	"testing"
	"time"
)

const browser = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"

type fakeCounts struct {
	mu     sync.Mutex
	totals map[events.Name]int
}

func (f *fakeCounts) Count(name events.Name) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.totals == nil {
		f.totals = make(map[events.Name]int)
	}
	f.totals[name]++
}

func (f *fakeCounts) get(name events.Name) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.totals[name]
}

type clock struct{ at time.Time }

func (c *clock) now() time.Time { return c.at }

func newTracker(internal ...int64) (*Tracker, *fakeCounts, *clock) {
	counts := &fakeCounts{}
	c := &clock{at: time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)}
	t := New(counts, internal, "https://viewmpp.com", true)
	t.now = c.now
	return t, counts, c
}

func page(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte("<p>hi</p>"))
}

type request struct {
	method  string
	target  string
	ip      string
	agent   string
	referer string
	cookie  *http.Cookie
	user    *user.User
}

func serve(t *Tracker, handler http.HandlerFunc, req request) *httptest.ResponseRecorder {
	if req.method == "" {
		req.method = http.MethodGet
	}
	if req.target == "" {
		req.target = "/"
	}
	if req.ip == "" {
		req.ip = "203.0.113.7"
	}
	if req.user == nil {
		req.user = user.AnonymousUser
	}

	r := httptest.NewRequest(req.method, req.target, nil)
	r.Header.Set("User-Agent", req.agent)
	if req.referer != "" {
		r.Header.Set("Referer", req.referer)
	}
	if req.cookie != nil {
		r.AddCookie(req.cookie)
	}
	r = clientip.SetContext(r, req.ip)
	r = user.SetUserContext(r, req.user)

	w := httptest.NewRecorder()
	t.Middleware(handler).ServeHTTP(w, r)
	return w
}

func TestSampleHistoryExpiresAndNeverCrossesExcludedRequests(t *testing.T) {
	tr, counts, c := newTracker(42)
	mark := func(w http.ResponseWriter, r *http.Request) { Mark(r, ReportSample) }
	check := func(req request, want bool) {
		t.Helper()
		serve(tr, func(w http.ResponseWriter, r *http.Request) {
			if Seen(r, ReportSample) != want {
				t.Errorf("unexpected sample state for %s, want %v", req.agent, want)
			}
		}, req)
	}
	req := request{agent: browser}
	check(req, false)
	serve(tr, mark, req)
	serve(tr, mark, req)
	check(req, true)
	check(request{agent: browser, user: &user.User{ID: 42}}, false)
	check(request{agent: browser, cookie: &http.Cookie{Name: CookieName, Value: "1"}}, false)
	check(request{agent: browser, ip: "203.0.113.12"}, false)
	for _, agent := range []string{"Playwright/1.57", "HeadlessChrome", "curl/8.0"} {
		serve(tr, mark, request{agent: agent})
		check(request{agent: agent}, false)
	}
	if counts.get(events.VisitorsReportSample) != 1 {
		t.Fatal("sample visitor counts include repeats or automation")
	}
	c.at = c.at.Add(24 * time.Hour)
	check(req, false)
}

func TestAVisitorIsCountedOncePerDay(t *testing.T) {
	tr, counts, _ := newTracker()

	serve(tr, page, request{agent: browser})
	serve(tr, page, request{agent: browser, target: "/mpp-to-excel"})
	serve(tr, page, request{agent: browser, ip: "198.51.100.4"})

	if got := counts.get(events.Name(Page)); got != 2 {
		t.Fatalf("visitors = %d, want 2", got)
	}
}

func TestANewDayCountsTheSameVisitorAgain(t *testing.T) {
	tr, counts, c := newTracker()

	serve(tr, page, request{agent: browser})
	c.at = c.at.Add(24 * time.Hour)
	serve(tr, page, request{agent: browser})

	if got := counts.get(events.Name(Page)); got != 2 {
		t.Fatalf("visitors = %d, want 2", got)
	}
}

func TestTheSaltChangesWithTheDay(t *testing.T) {
	tr, _, c := newTracker()

	before := tr.fingerprint("203.0.113.7", browser)
	c.at = c.at.Add(24 * time.Hour)
	after := tr.fingerprint("203.0.113.7", browser)

	if before == after {
		t.Fatal("the same visitor got the same key on two days")
	}
}

func TestBotsAreNotCounted(t *testing.T) {
	tr, counts, _ := newTracker()

	for _, agent := range []string{
		"",
		"Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)",
		"curl/8.5.0",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/131.0 Safari/537.36",
		"facebookexternalhit/1.1",
	} {
		serve(tr, page, request{agent: agent})
	}

	if got := counts.get(events.Name(Page)); got != 0 {
		t.Fatalf("visitors = %d, want 0", got)
	}
}

func TestAnInternalAccountIsSkippedAndMarksTheBrowser(t *testing.T) {
	tr, counts, _ := newTracker(42)

	w := serve(tr, page, request{agent: browser, user: &user.User{ID: 42}})

	var mark *http.Cookie
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == CookieName {
			mark = cookie
		}
	}
	if mark == nil {
		t.Fatal("no internal cookie was set")
	}
	if !mark.HttpOnly || !mark.Secure || mark.SameSite != http.SameSiteLaxMode || mark.MaxAge <= 0 {
		t.Fatalf("cookie = %+v", mark)
	}

	serve(tr, page, request{agent: browser, cookie: &http.Cookie{Name: CookieName, Value: "1"}})

	if got := counts.get(events.Name(Page)); got != 0 {
		t.Fatalf("visitors = %d, want 0", got)
	}
}

func TestOtherAccountsAreCounted(t *testing.T) {
	tr, counts, _ := newTracker(42)

	w := serve(tr, page, request{agent: browser, user: &user.User{ID: 7}})

	if len(w.Result().Cookies()) != 0 {
		t.Fatalf("cookies = %v, want none", w.Result().Cookies())
	}
	if got := counts.get(events.Name(Page)); got != 1 {
		t.Fatalf("visitors = %d, want 1", got)
	}
}

func TestOnlySuccessfulPagesCount(t *testing.T) {
	tr, counts, _ := newTracker()

	missing := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
	}
	data := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{}"))
	}

	serve(tr, missing, request{agent: browser})
	serve(tr, data, request{agent: browser, ip: "198.51.100.1"})
	serve(tr, page, request{agent: browser, ip: "198.51.100.2", method: http.MethodPost})
	serve(tr, page, request{agent: browser, ip: "198.51.100.3", target: "/api/upload"})

	if got := counts.get(events.Name(Page)); got != 0 {
		t.Fatalf("visitors = %d, want 0", got)
	}
}

func TestTheSourceIsCountedOnTheFirstPageOnly(t *testing.T) {
	cases := []struct {
		target  string
		referer string
		want    string
	}{
		{target: "/?utm_source=chatgpt.com", want: "chatgpt"},
		{referer: "https://www.google.com/", want: "google"},
		{referer: "https://www.google.co.uk/", want: "google"},
		{referer: "https://www.bing.com/search?q=mpp", want: "bing"},
		{referer: "https://chatgpt.com/", want: "chatgpt"},
		{referer: "https://www.perplexity.ai/", want: "perplexity"},
		{referer: "https://old.reddit.com/r/primavera/", want: "reddit"},
		{referer: "https://t.co/abc", want: "x"},
		{referer: "https://www.microsoft.com/", want: "other"},
		{want: "direct"},
	}

	for _, tc := range cases {
		tr, counts, _ := newTracker()

		serve(tr, page, request{agent: browser, target: tc.target, referer: tc.referer})
		serve(tr, page, request{agent: browser, target: tc.target, referer: tc.referer})

		if got := counts.get(events.Ref(tc.want)); got != 1 {
			t.Errorf("%q %q: ref:%s = %d, want 1 (all: %v)", tc.target, tc.referer, tc.want, got, counts.totals)
		}
	}
}

func TestOwnPagesAreNotASource(t *testing.T) {
	tr, counts, _ := newTracker()

	serve(tr, page, request{agent: browser, referer: "https://viewmpp.com/mpp-to-pdf"})

	if got := counts.get(events.Name(Page)); got != 1 {
		t.Fatalf("visitors = %d, want 1", got)
	}
	for name := range counts.totals {
		if name != events.Name(Page) {
			t.Fatalf("unexpected count %q", name)
		}
	}
}

func TestMarkCountsAnActionOncePerVisitor(t *testing.T) {
	tr, counts, _ := newTracker()

	upload := func(w http.ResponseWriter, r *http.Request) {
		Mark(r, Upload)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{}"))
	}

	serve(tr, upload, request{agent: browser, method: http.MethodPost, target: "/api/upload"})
	serve(tr, upload, request{agent: browser, method: http.MethodPost, target: "/api/upload"})
	serve(tr, upload, request{agent: "curl/8.5.0", method: http.MethodPost, target: "/api/upload"})

	if got := counts.get(events.Name(Upload)); got != 1 {
		t.Fatalf("visitors_upload = %d, want 1", got)
	}
	if got := counts.get(events.Name(Page)); got != 0 {
		t.Fatalf("visitors = %d, want 0", got)
	}
}

func TestMarkWithoutTheMiddlewareDoesNothing(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	Mark(r, Export)
}

func TestANilTrackerPassesRequestsThrough(t *testing.T) {
	var tr *Tracker
	called := false
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })

	tr.Middleware(next).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	if !called {
		t.Fatal("the next handler was not called")
	}
}
