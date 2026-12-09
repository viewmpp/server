package billing

import (
	"context"
	"testing"
	"time"
)

func (s *scenario) purchase(quantity int) Purchase {
	return Purchase{
		ID:            "evt_" + randomID(s.t),
		TransactionID: "txn_" + randomID(s.t),
		UserID:        s.user,
		CustomerID:    "ctm_01",
		PriceID:       "pri_pass",
		Quantity:      quantity,
		OccurredAt:    s.clock,
	}
}

func (s *scenario) addPass(p Purchase) (Outcome, time.Time) {
	s.t.Helper()
	outcome, until, err := s.store.AddPass(context.Background(), p, s.clock)
	if err != nil {
		s.t.Fatalf("add pass: %v", err)
	}
	return outcome, until
}

const week = PassDays * 24 * time.Hour

func TestAPassGivesAFreeAccountSevenDays(t *testing.T) {
	s := newScenario(t, "free", nil)

	outcome, until := s.addPass(s.purchase(1))

	if outcome != Applied || !until.Equal(s.clock.Add(week)) {
		t.Fatalf("outcome = %s, until = %v", outcome, until)
	}
	s.wantUntil(s.clock.Add(week), "a pass starts when it is paid for")

	got, err := s.store.PassUntil(context.Background(), s.user)
	if err != nil || got == nil || !got.Equal(until) {
		t.Errorf("pass until = %v, err = %v", got, err)
	}
}

func TestAPassIsAddedAfterTheProAlreadyThere(t *testing.T) {
	trialEnd := time.Now().UTC().Truncate(time.Second).Add(3 * 24 * time.Hour)
	s := newScenario(t, "pro", &trialEnd)

	_, until := s.addPass(s.purchase(1))

	if !until.Equal(trialEnd.Add(week)) {
		t.Fatalf("until = %v, want %v", until, trialEnd.Add(week))
	}
	s.wantUntil(trialEnd.Add(week), "days of Pro already given are not lost by paying")
}

func TestAnEndedProDoesNotDelayAPass(t *testing.T) {
	ended := time.Now().UTC().Truncate(time.Second).Add(-48 * time.Hour)
	s := newScenario(t, "pro", &ended)

	_, until := s.addPass(s.purchase(1))

	if !until.Equal(s.clock.Add(week)) {
		t.Errorf("until = %v, want %v", until, s.clock.Add(week))
	}
}

func TestARepeatedDeliveryAddsThePassOnce(t *testing.T) {
	s := newScenario(t, "free", nil)
	p := s.purchase(1)

	_, first := s.addPass(p)
	outcome, again := s.addPass(p)

	if outcome != Stale || !again.Equal(first) {
		t.Errorf("outcome = %s, until = %v, want stale and %v", outcome, again, first)
	}
	s.wantUntil(first, "a webhook delivered twice is one purchase")
}

func TestTwoPassesInOneOrderGiveTwoWeeks(t *testing.T) {
	s := newScenario(t, "free", nil)

	_, until := s.addPass(s.purchase(2))

	if !until.Equal(s.clock.Add(2 * week)) {
		t.Errorf("until = %v, want %v", until, s.clock.Add(2*week))
	}
}

func TestAPassLeavesALifetimeGrantAlone(t *testing.T) {
	s := newScenario(t, "pro", nil)

	if outcome, _ := s.addPass(s.purchase(1)); outcome != Applied {
		t.Fatalf("outcome = %s", outcome)
	}

	plan, until := planOf(t, s.db, s.user)
	if plan != "pro" || until != nil {
		t.Errorf("plan = %s until %v, want pro with no end", plan, until)
	}
}

func TestAPassForADeletedAccountChangesNothing(t *testing.T) {
	s := newScenario(t, "free", nil)
	p := s.purchase(1)
	p.UserID = -1

	if outcome, _ := s.addPass(p); outcome != NoUser {
		t.Errorf("outcome = %s, want %s", outcome, NoUser)
	}
}

func TestASubscriptionEndingDoesNotTakeALivePass(t *testing.T) {
	s := newScenario(t, "free", nil)

	s.apply(s.event("active", time.Hour, true), s.clock.Add(24*time.Hour))
	_, passUntil := s.addPass(s.purchase(1))

	s.apply(s.event("canceled", 0, true), s.clock)

	s.wantUntil(passUntil, "the pass was paid for separately and outlives the subscription")
}

func TestASandboxPassIsNotShownInLive(t *testing.T) {
	s := newScenario(t, "free", nil)
	s.addPass(s.purchase(1))

	live := NewStore(s.db, false)
	got, err := live.PassUntil(context.Background(), s.user)
	if err != nil || got != nil {
		t.Errorf("pass until = %v, err = %v: a test pass leaked into live", got, err)
	}
}
