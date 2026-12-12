package xlsx

import (
	"bytes"
	"server/internal/contract"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func reportPlan() *contract.Contract {
	s := func(v string) *string { return &v }
	root, phase := int64(0), int64(1)
	return &contract.Contract{
		Project: contract.Project{Name: s("Refurbishment"), StatusDate: s("2026-04-10T17:00:00")},
		Tasks: []contract.Task{
			{ID: 0, Name: s("Refurbishment"), IsSummary: true, Start: s("2026-03-02T08:00:00"), Finish: s("2026-06-12T17:00:00")},
			{ID: 1, ParentID: &root, Name: s("First fix"), OutlineLevel: 1, IsSummary: true, Start: s("2026-03-02T08:00:00"), Finish: s("2026-05-01T17:00:00")},
			{ID: 2, ParentID: &phase, Name: s("Survey"), OutlineLevel: 2, PercentComplete: 100, Start: s("2026-03-02T08:00:00"), Finish: s("2026-03-06T17:00:00")},
			{ID: 3, ParentID: &phase, Name: s("Electrical first fix"), OutlineLevel: 2, PercentComplete: 40, IsCritical: true, Start: s("2026-04-07T08:00:00"), Finish: s("2026-04-16T17:00:00")},
			{ID: 4, ParentID: &phase, Name: s("Strip out"), OutlineLevel: 2, PercentComplete: 60, IsCritical: true, Start: s("2026-03-09T08:00:00"), Finish: s("2026-03-27T17:00:00")},
			{ID: 5, ParentID: &phase, Name: s("Partitions"), OutlineLevel: 2, Start: s("2026-03-30T08:00:00"), Finish: s("2026-04-03T17:00:00")},
			{ID: 6, ParentID: &phase, Name: s("Site meeting"), OutlineLevel: 2, IsMilestone: true, Start: s("2026-04-08T08:00:00"), Finish: s("2026-04-08T08:00:00")},
			{ID: 7, ParentID: &root, Name: s("Handover"), OutlineLevel: 1, IsMilestone: true, IsCritical: true, Start: s("2026-06-12T17:00:00"), Finish: s("2026-06-12T17:00:00"),
				Baseline: &contract.Baseline{Finish: s("2026-06-05T17:00:00")}},
		},
	}
}

func openReport(t *testing.T, plan *contract.Contract, now time.Time) *excelize.File {
	t.Helper()

	var buf bytes.Buffer
	if err := WriteReport(&buf, plan, ReportOptions{FileName: "refurb.mpp", Now: now}); err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

func reportRows(t *testing.T, f *excelize.File, sheet string) [][]string {
	t.Helper()
	rows, err := f.GetRows(sheet)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func detailRows(t *testing.T, f *excelize.File, sheet string) [][]string {
	t.Helper()
	rows := reportRows(t, f, sheet)
	if len(rows) < 2 || len(rows[0]) < 4 || rows[0][0] == "" || !strings.HasPrefix(rows[0][3], "As of ") || rows[1][0] != "ID" {
		t.Fatalf("%s is missing the project, calculation date or column headings", sheet)
	}
	return rows[1:]
}

func scheduleRow(rows [][]string, label string) []string {
	for _, row := range rows {
		if len(row) > 3 && row[3] == label {
			return row
		}
	}
	return nil
}

func labelled(rows [][]string, label string) []string {
	for _, row := range rows {
		if len(row) > 0 && row[0] == label {
			return row
		}
	}
	return nil
}

func fillOf(t *testing.T, f *excelize.File, sheet, axis string) string {
	t.Helper()
	id, err := f.GetCellStyle(sheet, axis)
	if err != nil {
		t.Fatal(err)
	}
	style, err := f.GetStyle(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(style.Fill.Color) == 0 {
		return ""
	}
	return strings.ToUpper(style.Fill.Color[0])
}

func marked(t *testing.T, f *excelize.File, sheet, axis string) bool {
	t.Helper()
	id, err := f.GetCellStyle(sheet, axis)
	if err != nil {
		t.Fatal(err)
	}
	style, err := f.GetStyle(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range style.Border {
		if b.Type == "left" && strings.EqualFold(b.Color, markColor) {
			return true
		}
	}
	return false
}

var someday = time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)

func TestTheReportOpensOnTheSummaryFollowedByTimelineLateAndMilestones(t *testing.T) {
	f := openReport(t, reportPlan(), someday)

	if got := f.GetSheetList(); !slices.Equal(got, []string{"Summary", "Timeline", "Late", "Milestones"}) {
		t.Fatalf("sheets = %v", got)
	}
	if f.GetActiveSheetIndex() != 0 {
		t.Error("the workbook does not open on the summary")
	}
}

func TestTheSummaryCountsAgainstTheStatusDate(t *testing.T) {
	rows := reportRows(t, openReport(t, reportPlan(), someday), "Summary")

	if rows[0][0] != "Refurbishment" {
		t.Errorf("title = %q", rows[0][0])
	}
	if rows[1][0] != "As of 10 Apr 2026, the status date in the file" {
		t.Errorf("as-of line = %q", rows[1][0])
	}

	want := map[string]string{
		"All tasks":              "4",
		"In progress":            "2",
		"Not started":            "1",
		"Past their finish date": "2",
		"Critical and not done":  "2",
		"All milestones":         "2",
		"Past their date":        "1",
	}
	for label, value := range want {
		row := labelled(rows, label)
		if len(row) < 2 || row[1] != value {
			t.Errorf("%s = %v, want %s", label, row, value)
		}
	}

	if row := scheduleRow(rows, "Finish vs baseline, days"); len(row) < 6 || row[5] != "7" {
		t.Errorf("finish vs baseline = %v, want 7 days", row)
	}
	if row := labelled(rows, "Past their finish date"); len(row) < 3 || row[2] != "50%" {
		t.Errorf("late share = %v, want 50%%", row)
	}
}

func TestLateTasksComeLatestFirst(t *testing.T) {
	rows := detailRows(t, openReport(t, reportPlan(), someday), "Late")

	if len(rows) != 3 {
		t.Fatalf("late rows = %v", rows)
	}
	if rows[1][1] != "Strip out" || rows[1][5] != "14" || rows[1][7] != "yes" {
		t.Errorf("first late row = %v, want Strip out 14 days late and critical", rows[1])
	}
	if rows[2][1] != "Partitions" || rows[2][5] != "7" {
		t.Errorf("second late row = %v, want Partitions 7 days late", rows[2])
	}
	for _, row := range rows[1:] {
		if row[1] == "Site meeting" {
			t.Error("a milestone is listed among the late tasks; it belongs on the Milestones sheet")
		}
	}
}

func TestMilestonesCarryStatusAndTheShiftFromBaseline(t *testing.T) {
	rows := detailRows(t, openReport(t, reportPlan(), someday), "Milestones")

	if len(rows) != 3 {
		t.Fatalf("milestone rows = %v", rows)
	}
	if rows[1][1] != "Site meeting" || rows[1][4] != "Late" {
		t.Errorf("first milestone = %v, want the late site meeting", rows[1])
	}
	if rows[2][1] != "Handover" || rows[2][4] != "Due" || rows[2][6] != "7" {
		t.Errorf("second milestone = %v, want handover due, 7 days after baseline", rows[2])
	}
}

func TestTheTimelineDrawsWeeksWithProgressAndTheStatusLine(t *testing.T) {
	f := openReport(t, reportPlan(), someday)
	rows := reportRows(t, f, "Timeline")

	if rows[1][1] != "Task" || rows[1][5] != "2" || rows[1][10] != "6" {
		t.Errorf("header = %v, want weeks starting Monday 2 March and the status week of 6 April", rows[1])
	}
	if rows[0][5] != "Mar 2026" {
		t.Errorf("month label = %q", rows[0][5])
	}

	strip := 7
	if got := rows[strip-1][1]; !strings.HasSuffix(got, "Strip out") {
		t.Fatalf("row %d is %q", strip, got)
	}
	for axis, want := range map[string]string{
		"F7": "",
		"G7": critDone,
		"H7": critDone,
		"I7": critColor,
		"J7": "",
	} {
		if got := fillOf(t, f, "Timeline", axis); got != want {
			t.Errorf("%s fill = %q, want %q", axis, got, want)
		}
	}

	if got := fillOf(t, f, "Timeline", "F3"); got != summaryColor {
		t.Errorf("summary row fill = %q, want %q", got, summaryColor)
	}

	if rows[8][10] != milestoneOn {
		t.Errorf("the site meeting is not drawn in its week: %v", rows[8])
	}
	for _, axis := range []string{"K2", "K3", "K9"} {
		if !marked(t, f, "Timeline", axis) {
			t.Errorf("%s does not carry the status line", axis)
		}
	}
	if marked(t, f, "Timeline", "J3") {
		t.Error("the status line is drawn in the wrong week")
	}

	layout, err := f.GetPageLayout("Timeline")
	if err != nil {
		t.Fatal(err)
	}
	if layout.Orientation == nil || *layout.Orientation != "landscape" {
		t.Error("the timeline does not print in landscape")
	}
	titles := false
	for _, name := range f.GetDefinedName() {
		titles = titles || (name.Name == "_xlnm.Print_Titles" && name.Scope == "Timeline")
	}
	if !titles {
		t.Error("printed pages of the timeline lose the task names and the week header")
	}
}

func TestWithoutAStatusDateTheReportCountsFromToday(t *testing.T) {
	plan := reportPlan()
	plan.Project.StatusDate = nil

	f := openReport(t, plan, time.Date(2026, 4, 20, 9, 0, 0, 0, time.UTC))
	rows := reportRows(t, f, "Summary")

	if !strings.Contains(rows[1][0], "no status date") || !strings.Contains(rows[1][0], "20 Apr 2026") {
		t.Errorf("as-of line = %q", rows[1][0])
	}
	if row := labelled(rows, "Past their finish date"); len(row) < 2 || row[1] != "3" {
		t.Errorf("late = %v, want 3 once the electrical first fix has passed its finish", row)
	}
}

func TestTheScaleFollowsTheLengthOfThePlan(t *testing.T) {
	day := func(v string) time.Time { d, _ := time.Parse(dayLayout, v); return d }

	tests := []struct {
		from, to string
		unit     unit
		periods  int
	}{
		{"2026-03-04", "2026-03-31", byDay, 28},
		{"2026-03-04", "2026-12-31", byWeek, 44},
		{"2026-03-04", "2031-02-10", byMonth, 60},
	}
	for _, tt := range tests {
		s := newScale(day(tt.from), day(tt.to))
		if s.unit != tt.unit || s.periods() != tt.periods {
			t.Errorf("%s to %s: unit %d with %d periods, want %d with %d", tt.from, tt.to, s.unit, s.periods(), tt.unit, tt.periods)
		}
		if s.starts[0].After(day(tt.from)) || !s.starts[len(s.starts)-1].After(day(tt.to)) {
			t.Errorf("%s to %s: the scale does not cover the plan", tt.from, tt.to)
		}
	}
}

func TestAPlanWithoutDatesStillGetsAReport(t *testing.T) {
	s := func(v string) *string { return &v }
	plan := &contract.Contract{Tasks: []contract.Task{{ID: 1, Name: s("Undated")}}}

	f := openReport(t, plan, someday)
	if rows := reportRows(t, f, "Timeline"); len(rows) != 3 || rows[2][1] != "Undated" {
		t.Errorf("timeline = %v", rows)
	}
	if rows := reportRows(t, f, "Summary"); scheduleRow(rows, "The plan has no dates") == nil {
		t.Error("the summary does not say the plan has no dates")
	}
}

func TestTheReportFileNameKeepsThePlanName(t *testing.T) {
	if got := ReportFileName("Hospital wing.mpp"); got != "Hospital wing - report.mpp" {
		t.Errorf("name = %q", got)
	}
	if got := ReportFileName(""); got != "project - report" {
		t.Errorf("empty name = %q", got)
	}
}

func styleOf(t *testing.T, f *excelize.File, sheet, axis string) *excelize.Style {
	t.Helper()
	id, err := f.GetCellStyle(sheet, axis)
	if err != nil {
		t.Fatal(err)
	}
	style, err := f.GetStyle(id)
	if err != nil {
		t.Fatal(err)
	}
	return style
}

func TestTheTimelineHeaderFitsBeforeTheFirstMonth(t *testing.T) {
	rows := reportRows(t, openReport(t, reportPlan(), someday), "Timeline")

	if got := rows[0][1]; got != "As of 10 Apr 2026, status date" {
		t.Errorf("B1 = %q: a long line here runs into the month label", got)
	}
}

func TestTaskNamesAreIndentedByTheCellNotBySpaces(t *testing.T) {
	plan := reportPlan()
	plan.Tasks[5].Name = func(v string) *string { return &v }("  Partitions")

	f := openReport(t, plan, someday)
	rows := reportRows(t, f, "Timeline")

	if got := rows[7][1]; got != "Partitions" {
		t.Errorf("name = %q, want it without the spaces from the file", got)
	}
	if style := styleOf(t, f, "Timeline", "B8"); style.Alignment == nil || style.Alignment.Indent != 1 {
		t.Errorf("a second-level task is not indented by one step: %+v", style.Alignment)
	}
	if style := styleOf(t, f, "Timeline", "B4"); style.Alignment != nil && style.Alignment.Indent != 0 {
		t.Errorf("a first-level phase is indented: %+v", style.Alignment)
	}
}

func TestBarsInNeighbouringRowsStayApart(t *testing.T) {
	f := openReport(t, reportPlan(), someday)

	sides := map[string]bool{}
	for _, b := range styleOf(t, f, "Timeline", "G7").Border {
		if strings.EqualFold(b.Color, gapColor) {
			sides[b.Type] = true
		}
	}
	if !sides["top"] || !sides["bottom"] {
		t.Errorf("a bar cell has no light edge above and below: %v", sides)
	}
}

func TestADayScaleShadesTheNonWorkingDays(t *testing.T) {
	s := func(v string) *string { return &v }
	plan := &contract.Contract{
		Project:  contract.Project{StatusDate: s("2026-03-04T17:00:00")},
		Calendar: contract.Calendar{NonWorkingWeekdays: []string{"SATURDAY", "SUNDAY"}, Exceptions: []contract.CalendarException{{From: s("2026-03-11T00:00:00"), To: s("2026-03-11T23:59:00")}}},
		Tasks: []contract.Task{
			{ID: 1, Name: s("Pour"), Start: s("2026-03-02T08:00:00"), Finish: s("2026-03-13T17:00:00")},
			{ID: 2, Name: s("Cure"), Start: s("2026-03-02T08:00:00"), Finish: s("2026-03-03T17:00:00")},
		},
	}
	f := openReport(t, plan, someday)

	saturday, wednesday, holiday := "K", "H", "O"
	if got := fillOf(t, f, "Timeline", saturday+"4"); got != offColor {
		t.Errorf("an empty Saturday cell is %q, want %q", got, offColor)
	}
	if got := fillOf(t, f, "Timeline", holiday+"4"); got != offColor {
		t.Errorf("the day off from the calendar is %q, want %q", got, offColor)
	}
	if got := fillOf(t, f, "Timeline", wednesday+"4"); got != "" {
		t.Errorf("a working day is shaded %q", got)
	}
	if got := fillOf(t, f, "Timeline", saturday+"3"); got != workColor {
		t.Errorf("a bar across the weekend is %q, want it drawn through", got)
	}
	if got := fillOf(t, f, "Timeline", saturday+"2"); got != offHead {
		t.Errorf("the Saturday header is %q, want %q", got, offHead)
	}
	if rows := reportRows(t, f, "Summary"); labelled(rows, "Shaded columns are non-working days in the plan's calendar.") == nil {
		t.Error("the summary does not explain the shaded columns")
	}
}

func TestTheLateSheetMarksCriticalTasks(t *testing.T) {
	f := openReport(t, reportPlan(), someday)

	style := styleOf(t, f, "Late", "H3")
	if style.Font == nil || !strings.EqualFold(style.Font.Color, critDone) {
		t.Errorf("critical late task is not marked: %+v", style.Font)
	}
}

func TestEverySheetPrintsToThePageWidth(t *testing.T) {
	f := openReport(t, reportPlan(), someday)

	for _, sheet := range []string{"Summary", "Late", "Milestones"} {
		layout, err := f.GetPageLayout(sheet)
		if err != nil {
			t.Fatal(err)
		}
		if layout.FitToWidth == nil || *layout.FitToWidth != 1 {
			t.Errorf("%s does not fit the page width", sheet)
		}
		props, err := f.GetSheetProps(sheet)
		if err != nil {
			t.Fatal(err)
		}
		if props.FitToPage == nil || !*props.FitToPage {
			t.Errorf("%s ignores its fit-to-page setting", sheet)
		}
	}
	for _, sheet := range []string{"Late", "Milestones"} {
		layout, _ := f.GetPageLayout(sheet)
		if layout.Orientation == nil || *layout.Orientation != "landscape" {
			t.Errorf("%s does not print in landscape", sheet)
		}
	}

	view, err := f.GetSheetView("Summary", 0)
	if err != nil {
		t.Fatal(err)
	}
	if view.ShowGridLines == nil || *view.ShowGridLines {
		t.Error("the summary still shows the grid")
	}
	if row := scheduleRow(reportRows(t, f, "Summary"), "Length, calendar days"); len(row) < 6 || row[5] != "103" {
		t.Errorf("length = %v, want 103 days from 2 March to 12 June", row)
	}
}

func TestTheTitleDropsAFileExtensionKeptInTheProjectName(t *testing.T) {
	plan := reportPlan()
	plan.Project.Name = func(v string) *string { return &v }("Fenchurch St - level 4 fit-out.mpp")

	if got := reportRows(t, openReport(t, plan, someday), "Summary")[0][0]; got != "Fenchurch St - level 4 fit-out" {
		t.Errorf("title = %q", got)
	}
}

func TestEverySheetListsTaskNamesWithoutStraySpaces(t *testing.T) {
	plan := reportPlan()
	s := func(v string) *string { return &v }
	plan.Tasks[1].Name = s(" First fix ")
	plan.Tasks[4].Name = s(" Strip out ")
	plan.Tasks[6].Name = s("Site meeting  ")

	f := openReport(t, plan, someday)
	late := detailRows(t, f, "Late")
	if late[1][1] != "Strip out" || late[1][2] != "First fix" {
		t.Errorf("late row = %q", late[1])
	}
	if got := detailRows(t, f, "Milestones")[1][1]; got != "Site meeting" {
		t.Errorf("milestone = %q", got)
	}
}

func TestTheFirstMonthLabelGivesWayWhenTheNextMonthStartsAtOnce(t *testing.T) {
	day := func(v string) time.Time { d, _ := time.Parse(dayLayout, v); return d }

	weeks := newScale(day("2021-09-01"), day("2022-06-30"))
	if got := weeks.upper(0); got != "" {
		t.Errorf("week of 30 Aug is labelled %q, which the September label one column later cuts off", got)
	}
	if got := weeks.upper(1); got != "Sep 2021" {
		t.Errorf("second column = %q, want Sep 2021", got)
	}

	roomy := newScale(day("2026-03-02"), day("2026-12-31"))
	if got := roomy.upper(0); got != "Mar 2026" {
		t.Errorf("a first month with room for its label lost it: %q", got)
	}

	months := newScale(day("2021-12-10"), day("2026-03-01"))
	if months.upper(0) != "" || months.upper(1) != "2022" {
		t.Errorf("month scale labels = %q, %q", months.upper(0), months.upper(1))
	}
}

func TestShareOfAResourceIsRoundedForReading(t *testing.T) {
	units := 71.42857142857139
	task := contract.Task{Assignments: []contract.Assignment{{ResourceID: 1, Units: &units}}}

	if got := assigned(task, map[int64]string{1: "Ironworker"}); got != "Ironworker (71.4%)" {
		t.Errorf("assigned = %q", got)
	}
}

func TestSummaryPrioritiesMatchTheFullLateSheet(t *testing.T) {
	plan := reportPlan()
	s := func(v string) *string { return &v }
	plan.Resources = []contract.Resource{{ID: 1, Name: "North Crew"}, {ID: 2, Name: "East Crew"}}
	plan.Tasks[4].Assignments = []contract.Assignment{{ResourceID: 1}, {ResourceID: 2}}
	plan.Tasks = append(plan.Tasks,
		contract.Task{ID: 8, Name: s("Due today"), IsMilestone: true, Start: s("2026-04-10")},
		contract.Task{ID: 9, Name: s("Completed"), IsMilestone: true, Finish: s("2026-04-10"), PercentComplete: 100},
		contract.Task{ID: 10, Name: s("Undated milestone"), IsMilestone: true})
	for i := range 4 {
		plan.Tasks = append(plan.Tasks, contract.Task{ID: int64(11 + i), Name: s("Finish wall"), Finish: s("2026-04-05"), IsCritical: i == 3})
	}
	f := openReport(t, plan, someday)
	for ref, want := range map[string]string{
		"A4": "6", "B4": "2", "D4": "14", "B5": "Due today", "E5": "10 Apr 2026",
		"A9": "Strip out", "B9": "North Crew, East Crew", "E9": "14", "F9": "Yes",
		"B10": "Unassigned", "F10": "No",
	} {
		if got, err := f.GetCellValue(summarySheet, ref); err != nil || got != want {
			t.Errorf("Summary %s = %q (%v), want %q", ref, got, err, want)
		}
	}
	hint, _ := f.GetCellValue(summarySheet, "D7")
	if !strings.Contains(hint, "5 of 6") {
		t.Errorf("summary hides list size: %s", hint)
	}
	full := detailRows(t, f, lateSheet)
	if len(full) != 7 || full[6][7] != "yes" {
		t.Fatalf("missing task in full list: %v", full)
	}
	if fillOf(t, f, milestoneSheet, "E4") != headFill || fillOf(t, f, milestoneSheet, "E3") != rose {
		t.Error("expected distinct emphasis on next and overdue milestones")
	}
}

func TestSummaryWithNoLateTasksOrUpcomingMilestones(t *testing.T) {
	f := openReport(t, &contract.Contract{}, someday)
	for _, ref := range []string{"A4", "B4", "D4"} {
		if got, _ := f.GetCellValue(summarySheet, ref); got != "0" {
			t.Errorf("%s = %s", ref, got)
		}
	}
	if got, _ := f.GetCellValue(summarySheet, "E5"); got != "" {
		t.Fatalf("invented milestone date %q", got)
	}
	if got, _ := f.GetCellValue(lateSheet, "A3"); !strings.Contains(got, "No task") {
		t.Fatalf("empty list %q", got)
	}
	if got, _ := f.GetCellValue(milestoneSheet, "A3"); !strings.Contains(got, "no milestones") {
		t.Fatalf("empty milestones %q", got)
	}
}

func TestReportLayoutSurvivesWrappingAndPrinting(t *testing.T) {
	plan := reportPlan()
	task := strings.Repeat("Inspect the electrical installation ", 6)
	plan.Tasks[4].Name = &task
	f := openReport(t, plan, someday)
	for _, loc := range []struct {
		sheet, axis string
		row         int
	}{
		{timelineSheet, "B7", 7}, {lateSheet, "B3", 3}, {summarySheet, "A9", 9},
	} {
		s := styleOf(t, f, loc.sheet, loc.axis)
		h, err := f.GetRowHeight(loc.sheet, loc.row)
		if err != nil || s.Alignment == nil || !s.Alignment.WrapText || h <= 25 {
			t.Errorf("%s %s did not wrap (height %v)", loc.sheet, loc.axis, h)
		}
	}
	if got, _ := f.GetCellValue(lateSheet, "B3"); got != strings.TrimSpace(task) {
		t.Errorf("detailed task truncated to %q", got)
	}
	if preview, _ := f.GetCellValue(summarySheet, "A9"); !strings.HasSuffix(preview, "…") {
		t.Errorf("long summary task is missing its ellipsis: %q", preview)
	}
	for _, sheet := range []string{lateSheet, milestoneSheet} {
		p, err := f.GetPanes(sheet)
		if err != nil || !p.Freeze || p.YSplit != 2 || p.TopLeftCell != "A3" {
			t.Errorf("unexpected %s pane: %+v", sheet, p)
		}
	}
	for _, sheet := range f.GetSheetList() {
		l, err := f.GetPageLayout(sheet)
		if err != nil || l.FitToWidth == nil || *l.FitToWidth != 1 {
			t.Errorf("width of %s: %+v", sheet, l)
		}
		if sheet == summarySheet && (l.FitToHeight == nil || *l.FitToHeight != 1) {
			t.Error("summary must fit on one page")
		}
	}
	if got, _ := f.GetCellValue(lateSheet, "G3", excelize.Options{RawCellValue: true}); got != "0.6" {
		t.Errorf("expected a numeric percentage, got %q", got)
	}
	if s := styleOf(t, f, milestoneSheet, "G4"); s.Font == nil || !strings.EqualFold(s.Font.Color, amber) {
		t.Error("later baseline shift is not highlighted")
	}
}

func TestLongTimelineKeepsYearLabelsInSingleColumns(t *testing.T) {
	plan := reportPlan()
	finish := "2034-12-31"
	plan.Project.Finish = &finish
	f := openReport(t, plan, someday)
	layout, err := f.GetPageLayout(timelineSheet)
	if err != nil || layout.FitToWidth == nil || *layout.FitToWidth < 2 {
		t.Errorf("long timeline is compressed: %+v", layout)
	}
	merges, err := f.GetMergeCells(timelineSheet)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range merges {
		if m.GetStartAxis() != "C1" || m.GetEndAxis() != "E1" {
			t.Errorf("date group crosses printed columns: %v", m)
		}
	}
	if got, _ := f.GetCellValue(timelineSheet, "F1"); got != "2026" {
		t.Errorf("missing first year %q", got)
	}
	if got, _ := f.GetCellValue(timelineSheet, "F2"); got != "Mar" {
		t.Errorf("ambiguous month %q", got)
	}
}
