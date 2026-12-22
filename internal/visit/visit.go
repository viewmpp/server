package visit

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"net/http"
	"net/url"
	"server/internal/clientip"
	"server/internal/events"
	"server/internal/user"
	"strings"
	"sync"
	"time"
)

type Kind events.Name

const (
	Page         = Kind(events.Visitors)
	Upload       = Kind(events.VisitorsUpload)
	Export       = Kind(events.VisitorsExport)
	ReportLine   = Kind(events.VisitorsReportLine)
	ReportOffer  = Kind(events.VisitorsReportOffer)
	ReportClick  = Kind(events.VisitorsReportClick)
	ReportSample = Kind(events.VisitorsReportSample)
	ReportLive   = Kind(events.VisitorsReportLive)
)

const (
	CookieName = "mpp_internal"
	cookieAge  = 365 * 24 * time.Hour
)

const unknownSource = "unknown"

type counter interface {
	Count(name events.Name)
}

type Tracker struct {
	mu       sync.Mutex
	day      string
	salt     [32]byte
	seen     map[Kind]map[[32]byte]struct{}
	cameFrom map[[32]byte]string
	passes   map[[32]byte]passDay
	counts   counter
	internal map[int64]bool
	ownHost  string
	secure   bool
	now      func() time.Time
}

func New(counts counter, internalIDs []int64, baseURL string, secure bool) *Tracker {
	t := &Tracker{
		counts:   counts,
		internal: make(map[int64]bool, len(internalIDs)),
		secure:   secure,
		now:      time.Now,
	}
	for _, id := range internalIDs {
		t.internal[id] = true
	}
	if parsed, err := url.Parse(baseURL); err == nil {
		t.ownHost = strings.ToLower(parsed.Hostname())
	}
	return t
}

type visitor struct {
	tracker *Tracker
	key     [32]byte
	skip    bool
}

type contextKey struct{}

func (t *Tracker) Middleware(next http.Handler) http.Handler {
	if t == nil {
		return next
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		v := &visitor{tracker: t, skip: t.isInternal(w, r) || isBot(r.UserAgent())}
		if !v.skip {
			v.key = t.fingerprint(clientip.From(r), r.UserAgent())
		}

		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r.WithContext(context.WithValue(r.Context(), contextKey{}, v)))

		if v.skip || r.Method != http.MethodGet || strings.HasPrefix(r.URL.Path, "/api/") {
			return
		}
		if sw.status != http.StatusOK || !strings.HasPrefix(sw.Header().Get("Content-Type"), "text/html") {
			return
		}

		if t.mark(Page, v.key) {
			if source := t.source(r); source != "" {
				t.counts.Count(events.Ref(source))
				t.remember(v.key, source)
			}
		}
	})
}

func CountExternal(r *http.Request, name events.Name) bool {
	v, ok := r.Context().Value(contextKey{}).(*visitor)
	if !ok || v.skip {
		return false
	}
	v.tracker.counts.Count(events.External(name))
	return true
}

func Seen(r *http.Request, kind Kind) bool {
	v, ok := r.Context().Value(contextKey{}).(*visitor)
	if !ok || v.skip {
		return false
	}
	t := v.tracker
	t.mu.Lock()
	defer t.mu.Unlock()
	t.rollOver()
	_, seen := t.seen[kind][v.key]
	return seen
}

func Mark(r *http.Request, kind Kind) {
	v, ok := r.Context().Value(contextKey{}).(*visitor)
	if !ok || v.skip {
		return
	}
	v.tracker.mark(kind, v.key)
}

func (t *Tracker) mark(kind Kind, key [32]byte) bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.rollOver()

	set := t.seen[kind]
	if set == nil {
		set = make(map[[32]byte]struct{})
		t.seen[kind] = set
	}
	if _, seen := set[key]; seen {
		return false
	}
	set[key] = struct{}{}

	t.counts.Count(events.Name(kind))
	if kind == Upload {
		t.counts.Count(events.VisitorsUploadFrom(cmp.Or(t.cameFrom[key], unknownSource)))
	}
	return true
}

func (t *Tracker) remember(key [32]byte, source string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.rollOver()
	t.cameFrom[key] = source
}

func (t *Tracker) fingerprint(ip, agent string) [32]byte {
	t.mu.Lock()
	t.rollOver()
	salt := t.salt
	t.mu.Unlock()

	h := sha256.New()
	h.Write(salt[:])
	h.Write([]byte(ip))
	h.Write([]byte{'\n'})
	h.Write([]byte(agent))

	var key [32]byte
	copy(key[:], h.Sum(nil))
	return key
}

func (t *Tracker) rollOver() {
	day := t.now().UTC().Format(time.DateOnly)
	if day == t.day {
		return
	}
	t.day = day
	_, _ = rand.Read(t.salt[:])
	t.seen = make(map[Kind]map[[32]byte]struct{})
	t.cameFrom = make(map[[32]byte]string)
	t.passes = make(map[[32]byte]passDay)
}

func (t *Tracker) isInternal(w http.ResponseWriter, r *http.Request) bool {
	if cookie, err := r.Cookie(CookieName); err == nil && cookie.Value == "1" {
		return true
	}

	u := user.GetUserContext(r)
	if u.IsAnonymous() || !t.internal[u.ID] {
		return false
	}

	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "1",
		Path:     "/",
		MaxAge:   int(cookieAge.Seconds()),
		HttpOnly: true,
		Secure:   t.secure,
		SameSite: http.SameSiteLaxMode,
	})
	return true
}

var botMarks = []string{
	"bot", "crawl", "spider", "slurp", "curl", "wget", "python", "go-http-client", "java/", "okhttp",
	"headless", "playwright", "httpclient", "axios", "node-fetch", "scrapy", "facebookexternalhit", "preview",
	"lighthouse", "monitor", "uptime", "fetch", "feed",
}

func isBot(agent string) bool {
	agent = strings.ToLower(agent)
	if agent == "" {
		return true
	}
	for _, mark := range botMarks {
		if strings.Contains(agent, mark) {
			return true
		}
	}
	return false
}

var sources = []struct {
	match  string
	source string
	word   bool
}{
	{"chatgpt", "chatgpt", true},
	{"openai.com", "chatgpt", false},
	{"perplexity", "perplexity", true},
	{"copilot", "copilot", true},
	{"gemini.google.com", "gemini", false},
	{"claude.ai", "claude", false},
	{"mail.google.com", "gmail", false},
	{"com.google.android.gm", "gmail", false},
	{"com.google.android.googlequicksearchbox", "google", false},
	{"bing.com", "bing", false},
	{"duckduckgo", "duckduckgo", true},
	{"yandex", "yandex", true},
	{"reddit", "reddit", true},
	{"linkedin", "linkedin", true},
	{"lnkd.in", "linkedin", false},
	{"t.co", "x", false},
	{"x.com", "x", false},
	{"twitter", "x", true},
	{"facebook", "facebook", true},
	{"github", "github", true},
}

func (t *Tracker) source(r *http.Request) string {
	if utm := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("utm_source"))); utm != "" {
		return classify(utm)
	}

	referer := r.Referer()
	if referer == "" {
		return "direct"
	}
	parsed, err := url.Parse(referer)
	if err != nil || parsed.Hostname() == "" {
		return "direct"
	}

	host := strings.ToLower(parsed.Hostname())
	if host == t.ownHost {
		return ""
	}
	return classify(host)
}

func classify(host string) string {
	host = strings.TrimPrefix(host, "www.")
	if strings.HasPrefix(host, "google") {
		return "google"
	}
	for _, s := range sources {
		switch {
		case host == s.match || strings.HasSuffix(host, "."+s.match):
			return s.source
		case s.word && strings.Contains(host, s.match):
			return s.source
		}
	}
	return "other"
}

type statusWriter struct {
	http.ResponseWriter
	status  int
	written bool
}

func (w *statusWriter) WriteHeader(code int) {
	if !w.written {
		w.status = code
		w.written = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.written {
		w.written = true
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
