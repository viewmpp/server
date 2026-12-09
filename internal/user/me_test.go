package user

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func askMe(t *testing.T, u *User) Me {
	t.Helper()

	r := SetUserContext(httptest.NewRequest(http.MethodGet, "/api/v1/me", nil), u)
	w := httptest.NewRecorder()
	(&Handler{}).Me(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	var me Me
	if err := json.Unmarshal(w.Body.Bytes(), &me); err != nil {
		t.Fatalf("body %q: %v", w.Body.String(), err)
	}
	return me
}

func TestMeSaysWhetherProIsOn(t *testing.T) {
	later := time.Now().Add(time.Hour)
	earlier := time.Now().Add(-time.Hour)

	cases := []struct {
		name string
		user *User
		want Me
	}{
		{"visitor", AnonymousUser, Me{}},
		{"free", &User{ID: 1, Email: "a@b.c"}, Me{SignedIn: true}},
		{"pass running", &User{ID: 2, Email: "b@b.c", Subscription: SubscriptionPro, SubscriptionUntil: &later}, Me{SignedIn: true, Pro: true}},
		{"pass over", &User{ID: 3, Email: "c@b.c", Subscription: SubscriptionPro, SubscriptionUntil: &earlier}, Me{SignedIn: true}},
	}
	for _, tc := range cases {
		if got := askMe(t, tc.user); got != tc.want {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
