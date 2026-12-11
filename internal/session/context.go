package session

import (
	"context"
	"net/http"
)

type contextKey string

const sessionContextKey = contextKey("session")

func SetContext(r *http.Request, sess *Session) *http.Request {
	ctx := context.WithValue(r.Context(), sessionContextKey, sess)
	return r.WithContext(ctx)
}

func FromContext(r *http.Request) *Session {
	sess, ok := TryFromContext(r)
	if !ok {
		panic("missing session value in request context")
	}
	return sess
}

func TryFromContext(r *http.Request) (*Session, bool) {
	sess, ok := r.Context().Value(sessionContextKey).(*Session)
	return sess, ok && sess != nil
}
