package visit

import (
	"crypto/sha256"
	"server/internal/events"
	"strconv"
	"time"
)

type passDay struct {
	sampleCheckout time.Time
	bought         bool
	sent           bool
}

func (t *Tracker) passKey(userID int64) [32]byte {
	t.rollOver()
	return sha256.Sum256(append(t.salt[:], "pass:"+strconv.FormatInt(userID, 10)...))
}

func (t *Tracker) PassCheckoutAfterSample(userID int64) {
	if t == nil || t.internal[userID] {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	key := t.passKey(userID)
	if _, exists := t.passes[key]; !exists {
		t.passes[key] = passDay{sampleCheckout: t.now()}
	}
}

func (t *Tracker) PassPurchased(userID int64, occurred time.Time) {
	if t == nil || t.internal[userID] {
		return
	}
	t.counts.Count(events.LivePassPurchased)
	t.mu.Lock()
	defer t.mu.Unlock()
	key := t.passKey(userID)
	state := t.passes[key]
	if state.bought || occurred.UTC().Format(time.DateOnly) != t.day {
		return
	}
	if occurred.Before(state.sampleCheckout) {
		state.sampleCheckout = time.Time{}
	}
	state.bought = true
	t.passes[key] = state
	t.counts.Count(events.PassBuyers)
	if !state.sampleCheckout.IsZero() {
		t.counts.Count(events.PassBuyers + ":after_sample")
	}
}

func (t *Tracker) PassReportSent(userID int64) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	key := t.passKey(userID)
	state := t.passes[key]
	if !state.bought || state.sent {
		return
	}
	state.sent = true
	t.passes[key] = state
	t.counts.Count(events.PassRecipients)
	if !state.sampleCheckout.IsZero() {
		t.counts.Count(events.PassRecipients + ":after_sample")
	}
}
