package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

const (
	cookieName     = "session"
	hostCookieName = "__Host-session"
	csrfCookieName = "csrf"
	csrfHostCookie = "__Host-csrf"
)

var ErrNotFound = errors.New("session not found")

type Session struct {
	Token     string
	UserID    *int64
	Data      map[string]string
	ExpiresAt time.Time
	Dropped   bool
	store     *Store
	w         http.ResponseWriter
	sent      bool
	csrf      string
	csrfUsed  bool
	stored    bool
}

func (s *Session) Unsaved() bool {
	return s.sent && !s.stored
}

func (s *Session) Established() bool {
	return s.stored
}

func (s *Session) touch() {
	if s.sent || s.store == nil || s.w == nil {
		return
	}

	s.store.setCookie(s.w, s)
	s.sent = true
}

func (s *Session) rotate(token string) {
	s.Token = token
	s.ExpiresAt = time.Now().Add(s.store.lifetime)
}

func (s *Session) Get(key string) string {
	return s.Data[key]
}

func (s *Session) Put(key, value string) {
	s.Data[key] = value
	s.touch()
}

func (s *Session) Pop(key string) string {
	value := s.Data[key]
	delete(s.Data, key)
	return value
}

func (s *Session) Save(ctx context.Context) error {
	if s.store == nil || s.store.db == nil {
		return nil
	}
	return s.store.Save(ctx, s)
}

type Store struct {
	db       *sql.DB
	lifetime time.Duration
	secure   bool
	secret   []byte
	logger   *slog.Logger
}

func NewStore(db *sql.DB, lifetime time.Duration, secure bool, secret string, logger *slog.Logger) *Store {
	return &Store{
		db:       db,
		lifetime: lifetime,
		secure:   secure,
		secret:   []byte(secret),
		logger:   logger,
	}
}

func (s *Store) name() string {
	if s.secure {
		return hostCookieName
	}

	return cookieName
}

func (s *Store) New(w http.ResponseWriter, r *http.Request) (*Session, error) {
	raw := make([]byte, 32)
	_, err := rand.Read(raw)
	if err != nil {
		return nil, err
	}

	return &Session{
		Token:     base64.RawURLEncoding.EncodeToString(raw),
		Data:      map[string]string{},
		ExpiresAt: time.Now().Add(s.lifetime),
		store:     s,
		w:         w,
		csrf:      s.readCSRF(r),
	}, nil
}

func (s *Store) Find(ctx context.Context, w http.ResponseWriter, r *http.Request) (*Session, error) {
	cookie, err := r.Cookie(s.name())
	if err != nil {
		return nil, ErrNotFound
	}

	hash := hashToken(cookie.Value)

	var (
		sess = &Session{Token: cookie.Value, store: s, w: w, sent: true, stored: true, csrf: s.readCSRF(r)}
		data []byte
	)

	query := `SELECT user_id, data, expires_at FROM sessions WHERE token_hash = $1 AND expires_at > now()`

	err = s.db.QueryRowContext(ctx, query, hash[:]).Scan(&sess.UserID, &data, &sess.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if err = json.Unmarshal(data, &sess.Data); err != nil {
		return nil, err
	}
	if sess.Data == nil {
		sess.Data = map[string]string{}
	}

	return sess, nil
}

func (s *Store) Save(ctx context.Context, sess *Session) error {
	return s.save(ctx, sess)
}

func (s *Store) Renew(ctx context.Context, w http.ResponseWriter, sess *Session, userID *int64) error {
	return s.RenewWith(ctx, w, sess, userID, nil)
}

func (s *Store) RenewWith(ctx context.Context, w http.ResponseWriter, sess *Session, userID *int64, change func(context.Context, *sql.Tx) error) error {
	raw := make([]byte, 64)
	if _, err := rand.Read(raw); err != nil {
		return err
	}

	nextUser := sess.UserID
	if userID != nil {
		id := *userID
		nextUser = &id
	}

	nextToken := base64.RawURLEncoding.EncodeToString(raw[:32])
	nextCSRF := base64.RawURLEncoding.EncodeToString(raw[32:])
	nextExpiry := time.Now().Add(s.lifetime)
	data, err := json.Marshal(sess.Data)
	if err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if change != nil {
		if err = change(ctx, tx); err != nil {
			return err
		}
	}

	previousHash := hashToken(sess.Token)
	if _, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = $1`, previousHash[:]); err != nil {
		return err
	}

	nextHash := hashToken(nextToken)
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO sessions (token_hash, user_id, data, expires_at)
		VALUES ($1, $2, $3, $4)`, nextHash[:], nextUser, data, nextExpiry); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}

	sess.Token = nextToken
	sess.UserID = nextUser
	sess.ExpiresAt = nextExpiry
	sess.csrf = nextCSRF
	sess.stored = true
	sess.sent = true

	s.setCookie(w, sess)
	s.setCSRFCookie(w, sess.csrf, sess.ExpiresAt)

	return nil
}

func (s *Store) rotateCSRF(w http.ResponseWriter, sess *Session) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return
	}

	sess.csrf = base64.RawURLEncoding.EncodeToString(raw)

	s.setCSRFCookie(w, sess.csrf, sess.ExpiresAt)
}

func (s *Store) Delete(ctx context.Context, token string) error {
	hash := hashToken(token)
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = $1`, hash[:])
	return err
}

func (s *Store) Clear(ctx context.Context, w http.ResponseWriter, sess *Session) error {
	if err := s.Delete(ctx, sess.Token); err != nil {
		return err
	}

	sess.Dropped = true

	http.SetCookie(w, &http.Cookie{
		Name:     s.name(),
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteLaxMode,
	})

	return nil
}

func (s *Store) DeleteExpired(ctx context.Context) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= now()`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (s *Store) save(ctx context.Context, sess *Session) error {
	data, err := json.Marshal(sess.Data)
	if err != nil {
		return err
	}

	hash := hashToken(sess.Token)

	query := `
		INSERT INTO sessions (token_hash, user_id, data, expires_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (token_hash) DO UPDATE SET user_id = $2, data = $3, expires_at = $4`

	if _, err = s.db.ExecContext(ctx, query, hash[:], sess.UserID, data, sess.ExpiresAt); err != nil {
		return err
	}

	sess.stored = true

	return nil
}

func (s *Store) csrfName() string {
	if s.secure {
		return csrfHostCookie
	}

	return csrfCookieName
}

func (s *Store) readCSRF(r *http.Request) string {
	cookie, err := r.Cookie(s.csrfName())
	if err != nil {
		return ""
	}

	return cookie.Value
}

func (s *Store) setCSRFCookie(w http.ResponseWriter, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     s.csrfName(),
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Store) setCookie(w http.ResponseWriter, sess *Session) {
	http.SetCookie(w, &http.Cookie{
		Name:     s.name(),
		Value:    sess.Token,
		Path:     "/",
		Expires:  sess.ExpiresAt,
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func hashToken(token string) [32]byte {
	return sha256.Sum256([]byte(token))
}

func (s *Store) DeleteByUserID(ctx context.Context, userID int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID)
	return err
}

func DeleteByUserIDTx(ctx context.Context, tx *sql.Tx, userID int64) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID)
	return err
}
