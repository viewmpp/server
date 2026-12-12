package xlsx

import (
	"bytes"
	"server/internal/contract"
	"server/internal/examples"
	"server/internal/lookahead"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func lookaheadPlan() *contract.Contract {
	s := func(v string) *string { return &v }
	root, phase := int64(0), int64(1)
	return &contract.Contract{
		Resources: []contract.Resource{{ID: 1, Name: "Electrical Co"}, {ID: 2, Name: "Drylining Ltd"}},
		Tasks: []contract.Task{
			{ID: 0, Name: s("Refurbishment"), IsSummary: true, Start: s("2026-03-02T08:00:00"), Finish: s("2026-06-12T17:00:00")},
			{ID: 1, ParentID: &root, Name: s("First fix"), OutlineLevel: 1, IsSummary: true, Start: s("2026-03-02T08:00:00"), Finish: s("2026-05-01T17:00:00")},
			{ID: 2, ParentID: &phase, Name: s("Survey"), OutlineLevel: 2, Start: s("2026-03-02T08:00:00"), Finish: s("2026-03-06T17:00:00")},
			{ID: 3, ParentID: &phase, Name: s("Electrical first fix"), OutlineLevel: 2, Start: s("2026-04-07T08:00:00"), Finish: s("2026-04-16T17:00:00"),
				Assignments: []contract.Assignment{{ResourceID: 1}}},
			{ID: 4, ParentID: &phase, Name: s("Partitions"), OutlineLevel: 2, Start: s("2026-04-14T08:00:00"), Finish: s("2026-04-22T17:00:00"),
				Assignments: []contract.Assignment{{ResourceID: 2}, {ResourceID: 1}}},
			{ID: 5, ParentID: &phase, Name: s("Site meeting"), OutlineLevel: 2, Start: s("2026-04-08T08:00:00"), Finish: s("2026-04-08T17:00:00")},
		},
	}
}

func openLookahead(t *testing.T, plan *contract.Contract) *excelize.File {
	t.Helper()

	w, err := lookahead.Parse("2026-04-06", "3")
	if err != nil {
		t.Fatal(err)
	}

	return openWindowAt(t, plan, w, someday)
}

func openWindowAt(t *testing.T, plan *contract.Contract, w lookahead.Window, now time.Time) *excelize.File {
	t.Helper()
	var buf bytes.Buffer
	if err := writeLookahead(&buf, plan, w, now); err != nil {
		t.Fatal(err)
	}

	f, err := excelize.OpenReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

func lookaheadRows(t *testing.T, f *excelize.File, sheet string) [][]string {
	t.Helper()
	out, err := f.GetRows(sheet)
	if err != nil {
		t.Fatalf("sheet %s: %v", sheet, err)
	}
	return out
}

func TestTheLookaheadKeepsTheRowNumbersOfTheWholePlan(t *testing.T) {
	got := lookaheadRows(t, openLookahead(t, lookaheadPlan()), lookaheadSheet)

	var ids []string
	for _, r := range got[1:] {
		ids = append(ids, r[0])
	}

	want := []string{"0", "1", "3", "4", "5"}
	if len(ids) != len(want) {
		t.Fatalf("ids %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Errorf("row %d has ID %s, want %s: the ID must match the plan in MS Project, not the position in the lookahead", i, ids[i], want[i])
		}
	}
}

func TestTheLookaheadListsEachResourcesWork(t *testing.T) {
	got := lookaheadRows(t, openLookahead(t, lookaheadPlan()), resourceSheet)

	var lines []string
	for _, r := range got[1:] {
		lines = append(lines, r[0]+" | "+r[2]+" | "+r[3])
	}

	want := []string{
		"Electrical Co | Electrical first fix | First fix",
		"Electrical Co | Partitions | First fix",
		"Drylining Ltd | Partitions | First fix",
		"No resource | Site meeting | First fix",
	}
	if len(lines) != len(want) {
		t.Fatalf("got %v, want %v", lines, want)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, lines[i], want[i])
		}
	}
}

func TestAPlanWithoutResourcesGetsNoResourceSheet(t *testing.T) {
	plan := lookaheadPlan()
	plan.Resources = nil
	for i := range plan.Tasks {
		plan.Tasks[i].Assignments = nil
	}

	if idx, _ := openLookahead(t, plan).GetSheetIndex(resourceSheet); idx != -1 {
		t.Error("a By resource sheet with nothing but No resource in it")
	}
}

func TestASummaryRowKeepsItsDatesAsDates(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, lookaheadPlan()); err != nil {
		t.Fatal(err)
	}
	full, err := excelize.OpenReader(&buf)
	if err != nil {
		t.Fatal(err)
	}

	for name, f := range map[string]*excelize.File{"full export": full, "lookahead": openLookahead(t, lookaheadPlan())} {
		sheet := full.GetSheetName(0)
		if name == "lookahead" {
			sheet = lookaheadSheet
		}
		for _, axis := range []string{"D2", "E2"} {
			value, err := f.GetCellValue(sheet, axis)
			if err != nil {
				t.Fatal(err)
			}
			if _, isNumber := strconv.ParseFloat(value, 64); isNumber == nil {
				t.Errorf("%s %s shows %q: the bold of a summary row wiped the date format", name, axis, value)
			}
		}
	}
}

func TestLookaheadSeparatesPriorWorkFromTheWindow(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	example, ok := examples.ByName("office-fit-out")
	if !ok {
		t.Fatal("missing office-fit-out")
	}
	raw, err := example.Contract(now)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := contract.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	w := lookahead.Window{From: examples.NextWeek(now), Weeks: 3}
	book := openWindowAt(t, plan, w, now)
	if got := book.GetSheetList(); !slices.Equal(got, []string{"Lookahead", "By resource", "Past due"}) {
		t.Fatalf("unexpected sheets %v", got)
	}
	if book.GetActiveSheetIndex() != 0 {
		t.Error("expected the lookahead to stay active")
	}
	window, previous := lookaheadRows(t, book, lookaheadSheet), lookaheadRows(t, book, pastDueSheet)
	full := detailRows(t, openReport(t, plan, now), lateSheet)
	if len(previous) != 6 || len(full) != 6 {
		t.Fatalf("want five late tasks, got %d in lookahead, %d in report", len(previous)-1, len(full)-1)
	}
	critical := 0
	for i, row := range previous[1:] {
		if len(row) != 10 || !slices.Equal(row[:9], full[i+1]) || row[9] != "12 Dec 2026" {
			t.Fatalf("row %d = %v, expected %v followed by the as-of date", i, row, full[i+1])
		}
		if row[7] == "yes" {
			critical++
		}
		if labelled(window, row[0]) != nil {
			t.Errorf("ID %s appears twice", row[0])
		}
	}
	byPerson := lookaheadRows(t, book, resourceSheet)[1:]
	ids := map[string]bool{}
	for _, row := range byPerson {
		ids[row[1]] = true
	}
	if critical != 3 || len(ids) != 6 || len(byPerson) != 7 {
		t.Fatalf("got %d critical, %d open IDs, %d assignments", critical, len(ids), len(byPerson))
	}
}

func TestLookaheadUsesTheStatusDateAndRequiresAFinish(t *testing.T) {
	s := func(v string) *string { return &v }
	plan := reportPlan()
	plan.Tasks = append(plan.Tasks,
		contract.Task{ID: 8, Name: s("No finish"), Start: s("2026-03-01T08:00:00")},
		contract.Task{ID: 9, Name: s("Due on status date"), Finish: s("2026-04-10T09:00:00")},
		contract.Task{ID: 10, Name: s("Not due yet"), Finish: s("2026-04-11T09:00:00")},
		contract.Task{ID: 11, Name: s("Invalid finish"), Start: s("2026-03-01"), Finish: s("2026-02-30")},
	)
	w, err := lookahead.Parse("2026-09-01", "3")
	if err != nil {
		t.Fatal(err)
	}
	book := openWindowAt(t, plan, w, someday)
	if rows := lookaheadRows(t, book, lookaheadSheet); len(rows) != 1 {
		t.Fatalf("expected empty window, got %v", rows)
	}
	for _, rows := range [][][]string{
		lookaheadRows(t, book, pastDueSheet),
		detailRows(t, openReport(t, plan, someday), lateSheet),
	} {
		if len(rows) != 3 || rows[1][0] != "4" || rows[2][0] != "5" {
			t.Errorf("expected exactly Strip out and Partitions, got %v", rows)
		}
	}
	if got := lookaheadRows(t, book, pastDueSheet)[1][9]; got != "10 Apr 2026" {
		t.Errorf("unexpected as-of day %q", got)
	}
}

func TestLateWorkInsideAWindowIsMarkedOnce(t *testing.T) {
	plan := lookaheadPlan()
	status := "2026-04-17T08:00:00"
	plan.Project.StatusDate = &status
	plan.Tasks[2].PercentComplete = 100
	book := openLookahead(t, plan)
	if idx, _ := book.GetSheetIndex(pastDueSheet); idx != -1 {
		t.Fatal("unexpected past due sheet")
	}
	for _, loc := range []struct{ sheet, axis string }{{lookaheadSheet, "E4"}, {resourceSheet, "F2"}} {
		style := styleOf(t, book, loc.sheet, loc.axis)
		if style.CustomNumFmt == nil || !strings.Contains(*style.CustomNumFmt, "late") {
			t.Errorf("missing late mark in %s %s", loc.sheet, loc.axis)
		}
	}
	if styleOf(t, book, lookaheadSheet, "E5").NumFmt != 22 {
		t.Error("a future finish was marked late")
	}
}

func TestLookaheadUsesUTCDayForFutureWindows(t *testing.T) {
	s := func(v string) *string { return &v }
	plan := &contract.Contract{Tasks: []contract.Task{
		{ID: 3, Name: s("Already late"), Finish: s("2026-12-11"), Assignments: []contract.Assignment{{ResourceID: 1}, {ResourceID: 2}}},
		{ID: 4, Name: s("Due today"), Finish: s("2026-12-12")},
		{ID: 5, Name: s("Due tomorrow"), Finish: s("2026-12-13")},
	}}
	w := lookahead.Window{From: time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC), Weeks: 3}
	now := time.Date(2026, 12, 13, 1, 0, 0, 0, time.FixedZone("UTC+5", 5*60*60))
	book := openWindowAt(t, plan, w, now)
	rows := lookaheadRows(t, book, pastDueSheet)
	if len(rows) != 2 || rows[1][1] != "Already late" || rows[1][5] != "1" || rows[1][9] != "12 Dec 2026" {
		t.Fatalf("wrong tasks before future window: %v", rows)
	}
}
