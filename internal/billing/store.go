package billing

import (
	"context"
	"database/sql"
	"errors"
	"server/internal/user"
	"time"
)

type Outcome string

const (
	Applied    Outcome = "applied"
	Stale      Outcome = "stale"
	Superseded Outcome = "superseded"
	NoUser     Outcome = "no_user"
)

var ErrUnknownSubscription = errors.New("subscription is not linked to a user yet")

type Subscription struct {
	UserID         int64
	SubscriptionID string
	CustomerID     string
	VariantID      string
	Status         string
	AccessUntil    time.Time
	PeriodEnd      *time.Time
	TestMode       bool
}

func (s *Subscription) Live(now time.Time) bool {
	return s.AccessUntil.After(now) && s.Status != "expired"
}

func (s *Subscription) Open() bool {
	switch s.Status {
	case "cancelled", "expired":
		return false
	}
	return true
}

type Store struct {
	db      *sql.DB
	sandbox bool
}

func NewStore(db *sql.DB, sandbox bool) *Store {
	return &Store{db: db, sandbox: sandbox}
}

const storeTimeout = 3 * time.Second

func (s *Store) Find(ctx context.Context, userID int64) (*Subscription, error) {
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()

	sub := &Subscription{UserID: userID}
	err := s.db.QueryRowContext(ctx, `
		SELECT subscription_id, customer_id, variant_id, status, access_until, period_end, test_mode
		FROM billing_subscriptions WHERE user_id = $1`, userID).
		Scan(&sub.SubscriptionID, &sub.CustomerID, &sub.VariantID, &sub.Status, &sub.AccessUntil, &sub.PeriodEnd, &sub.TestMode)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return sub, nil
}

type current struct {
	subscriptionID string
	accessUntil    time.Time
	priorUntil     *time.Time
	eventAt        time.Time
	testMode       bool
}

func (s *Store) Apply(ctx context.Context, e Event, access time.Time) (Outcome, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = tx.Rollback() }()

	userID := e.UserID
	var linked int64
	err = tx.QueryRowContext(ctx, `
		SELECT user_id FROM billing_subscriptions WHERE subscription_id = $1`, e.SubscriptionID).Scan(&linked)
	switch {
	case err == nil:
		userID = linked
	case !errors.Is(err, sql.ErrNoRows):
		return "", 0, err
	}
	if userID == 0 {
		return "", 0, ErrUnknownSubscription
	}

	var plan user.Subscription
	var until *time.Time
	err = tx.QueryRowContext(ctx, `
		SELECT subscription, subscription_until FROM users WHERE id = $1 FOR UPDATE`, userID).
		Scan(&plan, &until)
	if errors.Is(err, sql.ErrNoRows) {
		return NoUser, userID, nil
	}
	if err != nil {
		return "", 0, err
	}

	existing := &current{}
	err = tx.QueryRowContext(ctx, `
		SELECT subscription_id, access_until, prior_until, event_at, test_mode
		FROM billing_subscriptions WHERE user_id = $1 FOR UPDATE`, userID).
		Scan(&existing.subscriptionID, &existing.accessUntil, &existing.priorUntil, &existing.eventAt, &existing.testMode)
	if errors.Is(err, sql.ErrNoRows) {
		existing = nil
	} else if err != nil {
		return "", 0, err
	}

	var prior *time.Time

	switch {
	case existing == nil:
		if plan == user.SubscriptionPro && until != nil && until.After(time.Now()) {
			prior = until
		}
	case existing.subscriptionID == e.SubscriptionID:
		if !e.OccurredAt.After(existing.eventAt) {
			return Stale, userID, nil
		}
		prior = existing.priorUntil
	case existing.testMode != s.sandbox:
		prior = existing.priorUntil
	default:
		if !access.After(existing.accessUntil) {
			return Superseded, userID, nil
		}
		prior = existing.priorUntil
	}

	if _, err = tx.ExecContext(ctx, `
		INSERT INTO billing_subscriptions
		    (user_id, subscription_id, customer_id, variant_id, status, access_until, period_end, prior_until, event_at, test_mode)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (user_id) DO UPDATE
		SET subscription_id = EXCLUDED.subscription_id,
		    customer_id     = EXCLUDED.customer_id,
		    variant_id      = EXCLUDED.variant_id,
		    status          = EXCLUDED.status,
		    access_until    = EXCLUDED.access_until,
		    period_end      = EXCLUDED.period_end,
		    prior_until     = EXCLUDED.prior_until,
		    event_at        = EXCLUDED.event_at,
		    test_mode       = EXCLUDED.test_mode`,
		userID, e.SubscriptionID, e.CustomerID, e.PriceID, Status(e), access, PeriodEnd(e), prior, e.OccurredAt, s.sandbox); err != nil {
		return "", 0, err
	}

	var passUntil *time.Time
	if err = tx.QueryRowContext(ctx, `
		SELECT max(until) FROM billing_passes WHERE user_id = $1 AND test_mode = $2`, userID, s.sandbox).Scan(&passUntil); err != nil {
		return "", 0, err
	}

	lifetime := plan == user.SubscriptionPro && until == nil
	if !lifetime {
		effective := access
		if prior != nil && prior.After(effective) {
			effective = *prior
		}
		if passUntil != nil && passUntil.After(effective) {
			effective = *passUntil
		}

		if _, err = tx.ExecContext(ctx, `
			UPDATE users
			SET subscription = $1, subscription_until = $2, version = version + 1
			WHERE id = $3`, user.SubscriptionPro, effective, userID); err != nil {
			return "", 0, err
		}
	}

	if err = tx.Commit(); err != nil {
		return "", 0, err
	}

	return Applied, userID, nil
}

const PassDays = 7

func (s *Store) AddPass(ctx context.Context, p Purchase, now time.Time) (Outcome, time.Time, error) {
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", time.Time{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var plan user.Subscription
	var until *time.Time
	err = tx.QueryRowContext(ctx, `
		SELECT subscription, subscription_until FROM users WHERE id = $1 FOR UPDATE`, p.UserID).
		Scan(&plan, &until)
	if errors.Is(err, sql.ErrNoRows) {
		return NoUser, time.Time{}, nil
	}
	if err != nil {
		return "", time.Time{}, err
	}

	var known time.Time
	err = tx.QueryRowContext(ctx, `
		SELECT until FROM billing_passes WHERE transaction_id = $1`, p.TransactionID).Scan(&known)
	if err == nil {
		return Stale, known, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", time.Time{}, err
	}

	days := PassDays * max(p.Quantity, 1)
	lifetime := plan == user.SubscriptionPro && until == nil

	start := now
	if plan == user.SubscriptionPro && until != nil && until.After(start) {
		start = *until
	}
	ends := start.Add(time.Duration(days) * 24 * time.Hour).UTC().Truncate(time.Second)

	if _, err = tx.ExecContext(ctx, `
		INSERT INTO billing_passes (transaction_id, user_id, customer_id, price_id, days, until, test_mode)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		p.TransactionID, p.UserID, p.CustomerID, p.PriceID, days, ends, s.sandbox); err != nil {
		return "", time.Time{}, err
	}

	if !lifetime {
		if _, err = tx.ExecContext(ctx, `
			UPDATE users
			SET subscription = $1, subscription_until = $2, version = version + 1
			WHERE id = $3`, user.SubscriptionPro, ends, p.UserID); err != nil {
			return "", time.Time{}, err
		}
	}

	if err = tx.Commit(); err != nil {
		return "", time.Time{}, err
	}

	return Applied, ends, nil
}

func (s *Store) PassUntil(ctx context.Context, userID int64) (*time.Time, error) {
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()

	var until *time.Time
	err := s.db.QueryRowContext(ctx, `
		SELECT max(until) FROM billing_passes WHERE user_id = $1 AND test_mode = $2`, userID, s.sandbox).Scan(&until)
	return until, err
}
