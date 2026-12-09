package user

import (
	"context"
	"fmt"
	"time"
)

const PlanPass = "pass"

type PaidPlan struct {
	Status    string
	Yearly    bool
	PeriodEnd *time.Time
}

type Billing interface {
	Offered(userID int64) bool
	Plan(ctx context.Context, userID int64) (*PaidPlan, error)
	Cancel(ctx context.Context, userID int64) error
}

var offer struct {
	billing func(userID int64) bool
	pass    bool
}

func OfferBilling(offered func(userID int64) bool, pass bool) {
	offer.billing = offered
	offer.pass = pass
}

type Reminder struct {
	UserID int64
	Email  string
	EndsAt time.Time
}

func (s *Store) ClaimReminders(ctx context.Context, lead time.Duration, only []int64, limit int) ([]Reminder, error) {
	rows, err := s.db.QueryContext(ctx, `
		UPDATE trials
		SET reminded_at = now()
		WHERE user_id IN (
		    SELECT t.user_id
		    FROM trials t
		    JOIN users u ON u.id = t.user_id
		    WHERE t.reminded_at IS NULL
		      AND t.ends_at > now()
		      AND t.ends_at <= now() + make_interval(secs => $1)
		      AND u.verified
		      AND u.subscription = $2
		      AND u.subscription_until IS NOT NULL
		      AND u.subscription_until <= t.ends_at
		      AND ($3::bigint[] IS NULL OR t.user_id = ANY ($3::bigint[]))
		    ORDER BY t.ends_at
		    LIMIT $4
		    FOR UPDATE OF t SKIP LOCKED)
		RETURNING user_id, ends_at, (SELECT email FROM users WHERE users.id = trials.user_id)`,
		lead.Seconds(), SubscriptionPro, only, limit)
	if err != nil {
		return nil, fmt.Errorf("claim trial reminders: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var due []Reminder
	for rows.Next() {
		var r Reminder
		if err = rows.Scan(&r.UserID, &r.EndsAt, &r.Email); err != nil {
			return nil, err
		}
		due = append(due, r)
	}

	return due, rows.Err()
}
