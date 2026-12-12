package xlsx

import (
	"fmt"
	"strings"
	"time"
)

func (r *report) summary(late []lateTask) error {
	if err := r.page(summarySheet, 1); err != nil {
		return err
	}
	if err := r.widths(summarySheet, []float64{39, 16, 14, 16, 14, 17}); err != nil {
		return err
	}
	title := r.title()
	if err := r.band(summarySheet, 1, max(40, textHeight(title, 53)*1.7),
		reportField{6, title, look{fill: pine, font: gapColor, bold: true, indent: 1, wrap: true, size: 19}}); err != nil {
		return err
	}
	if err := r.band(summarySheet, 2, 24,
		reportField{6, r.asOfLine(), look{fill: pine, font: mint, indent: 1}}); err != nil {
		return err
	}

	critical, longest := 0, 0
	for _, item := range late {
		if item.task.IsCritical {
			critical++
		}
		longest = max(longest, item.days)
	}
	label := look{font: mutedInk, fill: pale, indent: 1, bold: true, size: 10}
	if err := r.band(summarySheet, 3, 24,
		reportField{1, "Tasks past due", label},
		reportField{2, "Critical tasks past due", label},
		reportField{3, "Longest delay (days)", label}); err != nil {
		return err
	}
	metric := func(n int, color string) look {
		if n == 0 {
			color = workDone
		}
		return look{font: color, bold: true, fill: pale, size: 22, indent: 1}
	}
	if err := r.band(summarySheet, 4, 36,
		reportField{1, len(late), metric(len(late), inkColor)},
		reportField{2, critical, metric(critical, critDone)},
		reportField{3, longest, metric(longest, amber)}); err != nil {
		return err
	}

	milestone, when := r.nextMilestone()
	milestone = shortCaption(milestone, 108)
	var date any
	if !when.IsZero() {
		date = when
	}
	if err := r.band(summarySheet, 5, max(30, textHeight(milestone, 39)),
		reportField{1, "Next milestone", look{fill: headFill, font: pine, bold: true, indent: 1}},
		reportField{3, milestone, look{fill: headFill, font: pine, wrap: true, indent: 1}},
		reportField{2, date, look{fill: headFill, font: pine, bold: true, centered: true, date: true}}); err != nil {
		return err
	}

	row, err := r.summaryLate(late, 7)
	if err != nil {
		return err
	}
	return r.summaryDetails(row+1, len(late))
}

func (r *report) nextMilestone() (string, time.Time) {
	var due time.Time
	var name string
	for _, task := range r.c.Tasks {
		if !task.IsMilestone || task.IsSummary || task.PercentComplete >= 100 {
			continue
		}
		day, ok := dueDay(task)
		if !ok || day.Before(r.asOf) || (!due.IsZero() && !day.Before(due)) {
			continue
		}
		due = day
		name = strings.TrimSpace(deref(task.Name))
		if name == "" {
			name = fmt.Sprintf("Milestone %d", r.rowIDs[task.ID])
		}
	}
	if due.IsZero() {
		return "No upcoming milestone with a date", time.Time{}
	}
	return name, due
}

func (r *report) summaryLate(late []lateTask, row int) (int, error) {
	n := min(5, len(late))
	title := "Past due tasks"
	note := "Earliest deadlines first"
	if len(late) > n {
		note = fmt.Sprintf("First %d of %d    /    See Late for the full list", n, len(late))
	}
	if n == 0 {
		note = ""
	}
	if err := r.band(summarySheet, row, 26,
		reportField{3, title, look{fill: pine, font: gapColor, bold: true, indent: 1, size: 11}},
		reportField{3, note, look{fill: pine, font: mint, indent: 1, size: 9}}); err != nil {
		return 0, err
	}
	row++
	if n == 0 {
		return row + 1, r.band(summarySheet, row, 30, reportField{6, "No unfinished tasks are past their finish date.", look{fill: pale, font: workDone, indent: 1}})
	}
	head := look{fill: headFill, font: mutedInk, indent: 1, bold: true, size: 9}
	col := look{fill: headFill, font: mutedInk, centered: true, bold: true, size: 9}
	if err := r.band(summarySheet, row, 21,
		reportField{1, "Task", head}, reportField{2, "Assigned to", head}, reportField{1, "Finish", col},
		reportField{1, "Days late", col}, reportField{1, "Critical", col}); err != nil {
		return 0, err
	}
	row++
	for _, item := range late[:n] {
		t := *item.task
		task := shortCaption(deref(t.Name), 90)
		if task == "" {
			task = fmt.Sprintf("Task %d", r.rowIDs[t.ID])
		}
		who := shortCaption(assigned(t, r.names), 66)
		if who == "" {
			who = "Unassigned"
		}
		height := max(25, textHeight(task, 32), textHeight(who, 24))
		body := look{rule: true, wrap: true, indent: 1}
		flag := reportField{1, "No", look{centered: true, rule: true, font: mutedInk}}
		if t.IsCritical {
			flag = reportField{1, "Yes", look{centered: true, rule: true, bold: true, font: critDone, fill: rose}}
		}
		if err := r.band(summarySheet, row, height,
			reportField{1, task, body}, reportField{2, who, body},
			reportField{1, item.finish, look{rule: true, centered: true, date: true}},
			reportField{1, item.days, look{rule: true, centered: true, bold: true, font: amber}}, flag); err != nil {
			return 0, err
		}
		row++
	}
	return row, nil
}

func (r *report) summaryDetails(row, overdue int) error {
	t := r.count()
	label := look{fill: pale, rule: true, indent: 1}
	number := look{fill: pale, rule: true, centered: true}
	share := look{fill: pale, centered: true, rule: true, font: mutedInk, percent: true}
	header := look{fill: headFill, font: pine, indent: 1, bold: true}
	caption := look{fill: headFill, font: pine, bold: true, centered: true, size: 9}
	if err := r.band(summarySheet, row, 25,
		reportField{1, "Tasks", header}, reportField{1, "Count", caption}, reportField{1, "Share", caption},
		reportField{3, "Project dates", header}); err != nil {
		return err
	}
	row++
	type stat struct {
		name string
		n    int
	}
	tasks := []stat{
		{"All tasks", t.tasks},
		{"Done", t.done},
		{"In progress", t.started},
		{"Not started", t.waiting},
		{"Past their finish date", overdue},
		{"Critical and not done", t.critical},
	}
	type detail struct {
		name  string
		value any
		style look
	}
	first, last, dated := r.bounds()
	dates := []detail{{"The plan has no dates", nil, number}}
	if dated {
		dateStyle := number
		dateStyle.date = true
		dates = []detail{
			{"Start", first, dateStyle},
			{"Finish", last, dateStyle},
			{"Length, calendar days", calendarDays(first, last) + 1, number},
		}
		if t.hasBaseline {
			change := calendarDays(t.baseline, last)
			shift := shiftStyle(change)
			shift.centered, shift.rule = true, true
			dates = append(dates, detail{"Baseline finish", t.baseline, dateStyle},
				detail{"Finish vs baseline, days", change, shift})
		}
	}
	for i, v := range tasks {
		var fraction any
		if i > 0 && t.tasks > 0 {
			fraction = float64(v.n) / float64(t.tasks)
		}
		d := detail{style: number}
		if i < len(dates) {
			d = dates[i]
		}
		if err := r.band(summarySheet, row, 22,
			reportField{1, v.name, label}, reportField{1, v.n, number}, reportField{1, fraction, share},
			reportField{2, d.name, label}, reportField{1, d.value, d.style}); err != nil {
			return err
		}
		row++
	}
	row++
	if err := r.band(summarySheet, row, 25, reportField{1, "Milestones", header}, reportField{1, "Count", caption},
		reportField{1, nil, caption}, reportField{3, "Timeline key", header}); err != nil {
		return err
	}
	row++
	milestones := []stat{{"All milestones", t.milestones}, {"Done", t.milestonesDone}, {"Past their date", t.milestonesLate}}
	key := []struct{ color, text string }{
		{workDone, "Scheduled work"},
		{critDone, "Critical work"},
		{summaryColor, "Summary task"},
	}
	for i, v := range milestones {
		if err := r.band(summarySheet, row, 22, reportField{1, v.name, label}, reportField{1, v.n, number}, reportField{1, nil, number},
			reportField{1, nil, look{fill: key[i].color, gap: true}}, reportField{2, key[i].text, label}); err != nil {
			return err
		}
		row++
	}
	row++
	notes := []string{
		"Task totals exclude milestones and summaries. A task is past due if it is unfinished and its finish date is before the report date.",
		"Delays use calendar days. Darker bars show completed work. " + milestoneOn + " marks a milestone. The orange line marks the report date.",
	}
	if dated && newScale(first, last).unit == byDay {
		notes = append(notes, "Shaded columns are non-working days in the plan's calendar.")
	}
	for _, text := range notes {
		if err := r.band(summarySheet, row, textHeight(text, 110), reportField{6, text, look{font: mutedInk, size: 9, wrap: true, indent: 1}}); err != nil {
			return err
		}
		row++
	}
	return nil
}
