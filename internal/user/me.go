package user

import (
	"net/http"
	"server/internal/jsonutil"
)

type Me struct {
	SignedIn bool `json:"signed_in"`
	Pro      bool `json:"pro"`
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	u := GetUserContext(r)
	_ = jsonutil.WriteJSON(w, http.StatusOK, Me{SignedIn: !u.IsAnonymous(), Pro: u.HasSubscription()}, nil)
}
