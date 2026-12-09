package user

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

func trialUser(t *testing.T, db *sql.DB, verified bool) int64 {
	t.Helper()

	var id int64
	if err := db.QueryRow(`
		INSERT INTO users (email, password_hash, verified)
		VALUES ($1, $2, $3) RETURNING id`, "trial-"+randomTestSuffix(t)+"@example.com", []byte("hash"), verified).Scan(&id); err != nil {
		t.Fatalf("create user: %v", err)
	}
	t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM users WHERE id = $1`, id) })
	return id
}

func TestEachEndingTrialGetsOneReminder(t *testing.T) {
	db := openSeatQuotaTestDB(t)
	store := NewStore(db)
	ctx := context.Background()

	set := func(id int64, endsIn, proIn time.Duration) {
		t.Helper()
		ends := time.Now().Add(endsIn)
		pro := time.Now().Add(proIn)
		if _, err := db.Exec(`INSERT INTO trials (user_id, ends_at) VALUES ($1, $2)`, id, ends); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE users SET subscription = 'pro', subscription_until = $2 WHERE id = $1`, id, pro); err != nil {
			t.Fatal(err)
		}
	}

	due := trialUser(t, db, true)
	set(due, 20*time.Hour, 20*time.Hour)
	paid := trialUser(t, db, true)
	set(paid, 20*time.Hour, 30*24*time.Hour)
	later := trialUser(t, db, true)
	set(later, 3*24*time.Hour, 3*24*time.Hour)
	over := trialUser(t, db, true)
	set(over, -time.Hour, -time.Hour)

	only := []int64{due, paid, later, over}

	got, err := store.ClaimReminders(ctx, 24*time.Hour, only, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].UserID != due || got[0].Email == "" {
		t.Fatalf("claimed %+v, want only the trial ending within a day and not paid for", got)
	}

	again, err := store.ClaimReminders(ctx, 24*time.Hour, only, 50)
	if err != nil || len(again) != 0 {
		t.Errorf("claimed again %+v, %v: the reminder would go out twice", again, err)
	}

	outsider := trialUser(t, db, true)
	set(outsider, 20*time.Hour, 20*time.Hour)
	if got, err = store.ClaimReminders(ctx, 24*time.Hour, []int64{due}, 50); err != nil || len(got) != 0 {
		t.Errorf("in test mode a non-tester was claimed: %+v, %v", got, err)
	}

	got, err = store.ClaimReminders(ctx, 24*time.Hour, nil, 1_000)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range got {
		found = found || r.UserID == outsider
	}
	if !found {
		t.Error("live reminders skipped an account that is due")
	}
}
