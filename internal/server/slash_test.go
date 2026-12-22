package server

import (
	"net/http"
	"server/internal/user"
	"testing"
)

func TestPublicPagesForgiveATrailingSlash(t *testing.T) {
	for _, page := range sitemapPaths() {
		if page == "/" {
			continue
		}

		for _, method := range []string{http.MethodGet, http.MethodHead} {
			t.Run(method+" "+page, func(t *testing.T) {
				w := dispatch(t, method, page+"/", user.AnonymousUser, nil)

				if w.Code != http.StatusMovedPermanently {
					t.Fatalf("%s/ = %d, want 301: a link with an extra slash ends on the error page", page, w.Code)
				}
				if got := w.Header().Get("Location"); got != page {
					t.Errorf("Location = %q, want %q", got, page)
				}
			})
		}
	}
}

func TestTheSlashRedirectKeepsTheQuery(t *testing.T) {
	w := dispatch(t, http.MethodGet, "/mpp-to-excel/?utm_source=chatgpt.com&next=a%2Fb", user.AnonymousUser, nil)

	want := "/mpp-to-excel?utm_source=chatgpt.com&next=a%2Fb"
	if got := w.Header().Get("Location"); got != want {
		t.Errorf("Location = %q, want %q: the visit loses its source on the way", got, want)
	}
}

func TestOtherAddressesWithASlashAreNotFound(t *testing.T) {
	routes := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/no-such-page/"},
		{http.MethodGet, "/mpp-to-excel/extra/"},
		{http.MethodGet, "/example/"},
		{http.MethodGet, "/example/no-such-plan/"},
		{http.MethodGet, "/signin/"},
		{http.MethodGet, "/api/v1/nothing/"},
		{http.MethodPost, "/mpp-to-excel/"},
		{http.MethodGet, "/%2Fevil.example/"},
		{http.MethodGet, "/%5Cevil.example/"},
		{http.MethodGet, "/%2Fevil.example%2F..%2Fpricing/"},
	}

	for _, route := range routes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			w := dispatch(t, route.method, route.path, user.AnonymousUser, nil)

			if w.Code != http.StatusNotFound {
				t.Errorf("status = %d, want 404", w.Code)
			}
			if got := w.Header().Get("Location"); got != "" {
				t.Errorf("Location = %q: only our own public pages may be a redirect target", got)
			}
		})
	}
}
