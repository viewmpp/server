package visit

import (
	"server/internal/events"
	"sync"
	"testing"
	"time"
)

func TestPassMatchesRequireTheSameAccountAndUTCDay(t *testing.T) {
	tr, counts, c := newTracker(99)
	tr.PassCheckoutAfterSample(1)
	tr.PassReportSent(1)
	tr.PassPurchased(2, c.at)
	tr.PassReportSent(1)
	tr.PassReportSent(2)
	tr.PassPurchased(99, c.at)
	tr.PassReportSent(99)
	tr.PassPurchased(3, c.at)
	tr.PassCheckoutAfterSample(4)
	tr.PassPurchased(4, c.at.Add(-time.Minute))
	tr.PassReportSent(4)
	c.at = c.at.Add(24 * time.Hour)
	tr.PassReportSent(3)
	tr.PassPurchased(1, c.at)
	tr.PassReportSent(1)
	tr.PassPurchased(5, c.at.Add(-24*time.Hour))
	tr.PassReportSent(5)
	if counts.get(events.LivePassPurchased) != 5 || counts.get(events.PassBuyers) != 4 || counts.get(events.PassRecipients) != 3 {
		t.Fatalf("unexpected pass counts: %v", counts.totals)
	}
	if counts.get(events.PassBuyers+":after_sample") != 0 || counts.get(events.PassRecipients+":after_sample") != 0 {
		t.Fatalf("unrelated sample matched: %v", counts.totals)
	}
}

func TestRepeatedReportsAndPassesCountOneAccountPerDay(t *testing.T) {
	tr, counts, c := newTracker()
	tr.PassCheckoutAfterSample(42)
	tr.PassCheckoutAfterSample(42)
	tr.PassPurchased(42, c.at)
	tr.PassPurchased(42, c.at)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { tr.PassReportSent(42) })
	}
	wg.Wait()
	if counts.get(events.LivePassPurchased) != 2 {
		t.Fatal("two applied purchases should count separately")
	}
	for _, name := range []events.Name{events.PassBuyers, events.PassBuyers + ":after_sample", events.PassRecipients, events.PassRecipients + ":after_sample"} {
		if counts.get(name) != 1 {
			t.Errorf("%s = %d, want one", name, counts.get(name))
		}
	}
}
