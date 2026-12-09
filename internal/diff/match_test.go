package diff

import (
	"testing"

	"server/internal/contract"
)

func editByCode(r Report, code string) *Edit {
	for i := range r.Edited {
		if r.Edited[i].Task.Code == code {
			return &r.Edited[i]
		}
	}
	return nil
}

func TestRenumberedTaskIDsStillMatchByActivityID(t *testing.T) {
	before, after := load(t, "links-before.json"), load(t, "links-renumbered.json")

	r := Compare(before, after)

	if len(r.Added) != 0 || len(r.Removed) != 0 {
		t.Fatalf("added %d, removed %d; a P6 export with new task_id values must not read as new activities", len(r.Added), len(r.Removed))
	}
	if len(r.Edited) != 1 {
		t.Fatalf("edits = %+v, want only the duration of A1010", r.Edited)
	}
	e := editByCode(r, "A1010")
	if e == nil || e.Duration == nil || e.Duration.Old.Value != 40 || e.Duration.New.Value != 56 {
		t.Fatalf("edit = %+v, want A1010 going from 40 to 56 hours", e)
	}
	if len(r.Links) != 0 {
		t.Errorf("links = %+v, want the same two links reported as unchanged", r.Links)
	}
	if len(r.Uncertain) != 0 {
		t.Errorf("uncertain = %+v, every activity kept its Activity ID", r.Uncertain)
	}
	if got := Overlap(before, after); got != 1 {
		t.Errorf("overlap = %.2f, want 1: it is the same plan", got)
	}
}

func TestARenamedActivityIDIsFlaggedForReview(t *testing.T) {
	before, after := load(t, "links-before.json"), load(t, "links-renamed.json")

	r := Compare(before, after)

	if len(r.Added) != 0 || len(r.Removed) != 0 {
		t.Fatalf("added %+v, removed %+v; a renamed Activity ID must not read as a delete plus an add", r.Added, r.Removed)
	}
	if len(r.Uncertain) != 1 || r.Uncertain[0].Previous.Code != "A1010" || r.Uncertain[0].Current.Code != "A1015" {
		t.Fatalf("uncertain = %+v, want A1010 -> A1015 flagged for review", r.Uncertain)
	}
	e := editByCode(r, "A1015")
	if e == nil || e.Code == nil || e.Code.Old != "A1010" || e.Code.New != "A1015" {
		t.Errorf("edit = %+v, want the Activity ID change itself listed", e)
	}
	if len(r.Links) != 0 {
		t.Errorf("links = %+v, the links did not change", r.Links)
	}
	if got := Overlap(before, after); got < 1.0/3 || got >= 1 {
		t.Errorf("overlap = %.2f, want an update that does not trigger the unrelated-plan warning", got)
	}
}

func TestTheSameTaskIDUnderANewActivityIDIsARenameNotAGuess(t *testing.T) {
	before := plan([]contract.Task{{ID: 1, Code: str("A1000"), Name: str("Mobilise")}, {ID: 2, Code: str("A1010"), Name: str("Piles")}})
	after := plan([]contract.Task{{ID: 1, Code: str("A1000"), Name: str("Mobilise")}, {ID: 2, Code: str("A1015"), Name: str("Piles")}})

	r := Compare(before, after)

	if len(r.Uncertain) != 0 {
		t.Errorf("uncertain = %+v; the same task_id and name is the same activity", r.Uncertain)
	}
	if e := editOf(r, 2); e == nil || e.Code == nil || e.Code.New != "A1015" {
		t.Errorf("edit = %+v, want the Activity ID change", e)
	}
}

func TestAReusedTaskIDIsNotTakenForTheSameActivity(t *testing.T) {
	before := plan([]contract.Task{{ID: 1, Code: str("A1000"), Name: str("Mobilise")}, {ID: 2, Code: str("A1010"), Name: str("Piles")}})
	after := plan([]contract.Task{{ID: 9, Code: str("A1000"), Name: str("Mobilise")}, {ID: 2, Code: str("A2000"), Name: str("Cladding")}})

	r := Compare(before, after)

	if len(r.Removed) != 1 || r.Removed[0].Code != "A1010" {
		t.Errorf("removed = %+v, want A1010", r.Removed)
	}
	if len(r.Added) != 1 || r.Added[0].Code != "A2000" {
		t.Errorf("added = %+v, want A2000; task_id 2 now belongs to another activity", r.Added)
	}
	if len(r.Edited) != 0 {
		t.Errorf("edits = %+v, Mobilise did not change", r.Edited)
	}
}

func TestPlansWithoutActivityIDsAreNeverGuessed(t *testing.T) {
	before := plan([]contract.Task{{ID: 1, Name: str("Testing")}})
	after := plan([]contract.Task{{ID: 7, Name: str("Testing")}})

	r := Compare(before, after)

	if len(r.Uncertain) != 0 || len(r.Added) != 1 || len(r.Removed) != 1 {
		t.Errorf("added %d, removed %d, uncertain %d; in Microsoft Project a new unique ID is a new task", len(r.Added), len(r.Removed), len(r.Uncertain))
	}
}

func TestLinksAndParentsFollowTheMatchNotTheTaskID(t *testing.T) {
	before := plan(
		[]contract.Task{
			{ID: 10, Code: str("W1"), Name: str("Substructure"), IsSummary: true},
			{ID: 1, Code: str("A1000"), Name: str("Excavate"), ParentID: id(10)},
			{ID: 2, Code: str("A1010"), Name: str("Pour"), ParentID: id(10)},
		},
		contract.Relation{ID: 1, PredecessorID: 1, SuccessorID: 2, Type: "FINISH_START"},
	)
	after := plan(
		[]contract.Task{
			{ID: 20, Code: str("W1"), Name: str("Substructure"), IsSummary: true},
			{ID: 11, Code: str("A1000"), Name: str("Excavate"), ParentID: id(20)},
			{ID: 12, Code: str("A1010"), Name: str("Pour"), ParentID: id(20)},
		},
		contract.Relation{ID: 1, PredecessorID: 11, SuccessorID: 12, Type: "START_START"},
	)

	r := Compare(before, after)

	if len(r.Edited) != 0 {
		t.Errorf("edits = %+v; the phase is the same one under a new task_id", r.Edited)
	}
	if len(r.Links) != 1 || r.Links[0].Predecessor.Code != "A1000" || r.Links[0].Old.Type != "FINISH_START" || r.Links[0].New.Type != "START_START" {
		t.Errorf("links = %+v, want one link A1000 -> A1010 changed from FS to SS", r.Links)
	}
}

func TestARepeatedActivityIDFallsBackToTheTaskID(t *testing.T) {
	before := plan([]contract.Task{{ID: 1, Code: str("X"), Name: str("one")}, {ID: 2, Code: str("X"), Name: str("two")}})
	after := plan([]contract.Task{{ID: 1, Code: str("X"), Name: str("one")}, {ID: 2, Code: str("X"), Name: str("two")}})

	r := Compare(before, after)

	if len(r.Added)+len(r.Removed)+len(r.Edited)+len(r.Uncertain) != 0 {
		t.Errorf("report = %+v; a code that is not unique cannot be the key", r)
	}
}
