package xlsx

import (
	"fmt"
	"io"
	"path/filepath"
	"server/internal/contract"
	"sort"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

const (
	timelineSheet  = "Timeline"
	lateSheet      = "Late"
	milestoneSheet = "Milestones"

	dayLayout   = "2006-01-02"
	shownDate   = "2 Jan 2006"
	cellDate    = "d mmm yyyy"
	milestoneOn = "◆"

	headFill     = "F7F8FA"
	workColor    = "A9D7B6"
	workDone     = "4E9C68"
	critColor    = "F0B2B2"
	critDone     = "CD545A"
	summaryColor = "6B766E"
	markColor    = "E8590C"
	inkColor     = "2B332E"
	offColor     = "EFF1ED"
	offHead      = "E6E9E4"
	gapColor     = "FFFFFF"

	dayScaleLimit  = 92
	weekScaleLimit = 3 * 366
)

var taskColumns = []string{"ID", "Task", "Start", "Finish", "Complete"}

var taskWidths = []float64{6, 42, 12, 12, 10}

type ReportOptions struct {
	FileName string
	Now      time.Time
}

func ReportFileName(original string) string {
	ext := filepath.Ext(original)
	base := strings.TrimSuffix(original, ext)
	if base == "" {
		base = "project"
	}
	return base + " - report" + ext
}

type unit int

const (
	byDay unit = iota
	byWeek
	byMonth
)

type look struct {
	fill     string
	font     string
	bold     bool
	centered bool
	marker   bool
	gap      bool
	percent  bool
	date     bool
	size     float64
	indent   int
}

type report struct {
	f      *excelize.File
	c      *contract.Contract
	opt    ReportOptions
	asOf   time.Time
	given  bool
	rowIDs map[int64]int
	phases map[int64]string
	names  map[int64]string
	looks  map[look]int
}

func newReport(f *excelize.File, c *contract.Contract, opt ReportOptions) *report {
	r := &report{
		f:      f,
		c:      c,
		opt:    opt,
		rowIDs: c.RowIDs(),
		phases: trimmed(phaseNames(c)),
		names:  c.ResourceNames(),
		looks:  map[look]int{},
	}
	r.asOf, r.given = asOfDay(c, opt.Now)
	return r
}

func WriteReport(w io.Writer, c *contract.Contract, opt ReportOptions) error {
	f := excelize.NewFile()
	defer f.Close()

	r := newReport(f, c, opt)

	if err := f.SetSheetName("Sheet1", summarySheet); err != nil {
		return err
	}

	for _, step := range []func() error{r.summary, r.timeline, r.late, r.milestones} {
		if err := step(); err != nil {
			return err
		}
	}
	for _, name := range []string{lateSheet, milestoneSheet} {
		if err := r.fitWidth(name, true); err != nil {
			return err
		}
	}

	f.SetActiveSheet(0)
	return f.Write(w)
}

func asOfDay(c *contract.Contract, now time.Time) (time.Time, bool) {
	if d, ok := parseDay(c.Project.StatusDate); ok {
		return d, true
	}
	y, m, d := now.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC), false
}

func parseDay(v *string) (time.Time, bool) {
	if v == nil || len(*v) < len(dayLayout) {
		return time.Time{}, false
	}
	t, err := time.Parse(dayLayout, (*v)[:len(dayLayout)])
	return t, err == nil
}

func (r *report) style(l look) (int, error) {
	if id, ok := r.looks[l]; ok {
		return id, nil
	}

	s := &excelize.Style{}
	if l.fill != "" {
		s.Fill = excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{l.fill}}
	}
	if l.font != "" || l.bold || l.size > 0 {
		s.Font = &excelize.Font{Bold: l.bold, Color: l.font, Size: l.size}
	}
	if l.centered {
		s.Alignment = &excelize.Alignment{Horizontal: "center"}
	}
	if l.indent > 0 {
		s.Alignment = &excelize.Alignment{Indent: l.indent}
	}
	if l.marker {
		s.Border = append(s.Border, excelize.Border{Type: "left", Color: markColor, Style: 2})
	}
	if l.gap {
		s.Border = append(s.Border,
			excelize.Border{Type: "top", Color: gapColor, Style: 1},
			excelize.Border{Type: "bottom", Color: gapColor, Style: 1})
	}
	if l.percent {
		s.NumFmt = 9
	}
	if l.date {
		format := cellDate
		s.CustomNumFmt = &format
	}

	id, err := r.f.NewStyle(s)
	if err != nil {
		return 0, err
	}
	r.looks[l] = id
	return id, nil
}

var planExtensions = []string{".mpp", ".mpt", ".mpx", ".mpd", ".xml", ".xer", ".gan"}

func withoutPlanExtension(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	for _, known := range planExtensions {
		if ext == known {
			return strings.TrimSpace(strings.TrimSuffix(name, filepath.Ext(name)))
		}
	}
	return name
}

func (r *report) title() string {
	if name := withoutPlanExtension(strings.TrimSpace(deref(r.c.Project.Name))); name != "" {
		return name
	}
	if base := strings.TrimSuffix(r.opt.FileName, filepath.Ext(r.opt.FileName)); base != "" {
		return base
	}
	return "Project"
}

func (r *report) asOfShort() string {
	if r.given {
		return "As of " + r.asOf.Format(shownDate) + ", status date"
	}
	return "As of " + r.asOf.Format(shownDate) + ", day of export"
}

func (r *report) asOfLine() string {
	if r.given {
		return "As of " + r.asOf.Format(shownDate) + ", the status date in the file"
	}
	return "As of " + r.asOf.Format(shownDate) + ". The file has no status date, so this is the day the report was made"
}

type tally struct {
	tasks, done, started, waiting, late, critical int
	milestones, milestonesDone, milestonesLate    int
	baseline                                      time.Time
	hasBaseline                                   bool
}

func (r *report) count() tally {
	var t tally
	for _, task := range r.c.Tasks {
		if task.IsSummary {
			continue
		}
		if b := task.Baseline; b != nil {
			if d, ok := parseDay(b.Finish); ok && (!t.hasBaseline || d.After(t.baseline)) {
				t.baseline, t.hasBaseline = d, true
			}
		}

		finished := task.PercentComplete >= 100
		if task.IsMilestone {
			t.milestones++
			switch {
			case finished:
				t.milestonesDone++
			case r.overdue(task):
				t.milestonesLate++
			}
			continue
		}

		t.tasks++
		switch {
		case finished:
			t.done++
		case task.PercentComplete > 0:
			t.started++
		default:
			t.waiting++
		}
		if r.overdue(task) {
			t.late++
		}
		if task.IsCritical && !finished {
			t.critical++
		}
	}
	return t
}

func (r *report) overdue(t contract.Task) bool {
	_, late := r.overdueFinish(t)
	return late
}

func (r *report) overdueFinish(t contract.Task) (time.Time, bool) {
	if t.IsSummary || t.PercentComplete >= 100 {
		return time.Time{}, false
	}
	finish, ok := parseDay(t.Finish)
	if !ok && t.IsMilestone {
		finish, ok = parseDay(t.Start)
	}
	return finish, ok && finish.Before(r.asOf)
}

func dueDay(t contract.Task) (time.Time, bool) {
	if d, ok := parseDay(t.Finish); ok {
		return d, true
	}
	return parseDay(t.Start)
}

func calendarDays(from, to time.Time) int {
	return int(to.Sub(from).Hours() / 24)
}

func (r *report) bounds() (time.Time, time.Time, bool) {
	first, okFirst := parseDay(r.c.Project.Start)
	last, okLast := parseDay(r.c.Project.Finish)

	for _, t := range r.c.Tasks {
		if s, ok := parseDay(t.Start); ok && (!okFirst || s.Before(first)) {
			first, okFirst = s, true
		}
		if f, ok := dueDay(t); ok && (!okLast || f.After(last)) {
			last, okLast = f, true
		}
	}

	if !okFirst || !okLast || last.Before(first) {
		return time.Time{}, time.Time{}, false
	}
	return first, last, true
}

func (r *report) summary() error {
	name := summarySheet
	f := r.f

	for i, width := range []float64{34, 16, 14} {
		col, _ := excelize.ColumnNumberToName(i + 1)
		if err := f.SetColWidth(name, col, col, width); err != nil {
			return err
		}
	}
	noGrid := false
	if err := f.SetSheetView(name, 0, &excelize.ViewOptions{ShowGridLines: &noGrid}); err != nil {
		return err
	}
	if err := r.fitWidth(name, false); err != nil {
		return err
	}

	titleLook, err := r.style(look{bold: true, size: 15})
	if err != nil {
		return err
	}
	head, err := r.style(look{bold: true, fill: headFill})
	if err != nil {
		return err
	}
	date, err := r.style(look{date: true})
	if err != nil {
		return err
	}
	share, err := r.style(look{percent: true})
	if err != nil {
		return err
	}

	set := func(axis string, value any, style int) error {
		if err := f.SetCellValue(name, axis, value); err != nil {
			return err
		}
		if style == 0 {
			return nil
		}
		return f.SetCellStyle(name, axis, axis, style)
	}

	if err = set("A1", r.title(), titleLook); err != nil {
		return err
	}
	if err = set("A2", r.asOfLine(), 0); err != nil {
		return err
	}

	t := r.count()
	row := 4

	heading := func(label string, columns ...string) error {
		values := append([]string{label}, columns...)
		if err := f.SetSheetRow(name, cell(1, row), &values); err != nil {
			return err
		}
		if err := f.SetCellStyle(name, cell(1, row), cell(3, row), head); err != nil {
			return err
		}
		row++
		return nil
	}

	line := func(label string, value any, style int, extra ...any) error {
		if err := set(cell(1, row), label, 0); err != nil {
			return err
		}
		if value != nil {
			if err := set(cell(2, row), value, style); err != nil {
				return err
			}
		}
		if len(extra) > 0 && extra[0] != nil {
			if err := set(cell(3, row), extra[0], share); err != nil {
				return err
			}
		}
		row++
		return nil
	}

	ofTasks := func(n int) any {
		if t.tasks == 0 {
			return nil
		}
		return float64(n) / float64(t.tasks)
	}

	if err = heading("Dates"); err != nil {
		return err
	}
	first, last, dated := r.bounds()
	if dated {
		if err = line("Start", first, date); err != nil {
			return err
		}
		if err = line("Finish", last, date); err != nil {
			return err
		}
		if err = line("Length, calendar days", calendarDays(first, last)+1, 0); err != nil {
			return err
		}
		if t.hasBaseline {
			if err = line("Baseline finish", t.baseline, date); err != nil {
				return err
			}
			if err = line("Finish against baseline, calendar days", calendarDays(t.baseline, last), 0); err != nil {
				return err
			}
		}
	} else if err = line("The plan has no dates", nil, 0); err != nil {
		return err
	}

	row++
	if err = heading("Tasks", "Count", "Share"); err != nil {
		return err
	}
	for _, l := range []struct {
		label string
		n     int
		share bool
	}{
		{"All tasks", t.tasks, false},
		{"Done", t.done, true},
		{"In progress", t.started, true},
		{"Not started", t.waiting, true},
		{"Past their finish date", t.late, true},
		{"Critical and not done", t.critical, true},
	} {
		var part any
		if l.share {
			part = ofTasks(l.n)
		}
		if err = line(l.label, l.n, 0, part); err != nil {
			return err
		}
	}

	row++
	if err = heading("Milestones", "Count"); err != nil {
		return err
	}
	for _, l := range []struct {
		label string
		n     int
	}{
		{"All milestones", t.milestones},
		{"Done", t.milestonesDone},
		{"Past their date", t.milestonesLate},
	} {
		if err = line(l.label, l.n, 0); err != nil {
			return err
		}
	}

	row++
	notes := []string{
		"Summary tasks are left out of the counts. A task is late when its finish is before the as-of date and it is not 100% complete.",
		"Days are calendar days. The Late and Milestones sheets list the tasks behind these numbers.",
		"On the Timeline sheet green bars are work and red bars are critical work; the darker part of a bar is done.",
		"Grey bars are summaries, " + milestoneOn + " marks a milestone and the orange line is the as-of date.",
	}
	if dated && newScale(first, last).unit == byDay {
		notes = append(notes, "Shaded columns are non-working days in the plan's calendar.")
	}
	for _, note := range notes {
		if err = set(cell(1, row), note, 0); err != nil {
			return err
		}
		row++
	}

	return nil
}

type scale struct {
	unit   unit
	starts []time.Time
}

func newScale(first, last time.Time) scale {
	span := calendarDays(first, last) + 1

	s := scale{unit: byDay}
	from := first
	next := func(t time.Time) time.Time { return t.AddDate(0, 0, 1) }

	switch {
	case span <= dayScaleLimit:
	case span <= weekScaleLimit:
		s.unit = byWeek
		from = first.AddDate(0, 0, -((int(first.Weekday()) + 6) % 7))
		next = func(t time.Time) time.Time { return t.AddDate(0, 0, 7) }
	default:
		s.unit = byMonth
		from = time.Date(first.Year(), first.Month(), 1, 0, 0, 0, 0, time.UTC)
		next = func(t time.Time) time.Time { return t.AddDate(0, 1, 0) }
	}

	for t := from; !t.After(last); t = next(t) {
		s.starts = append(s.starts, t)
	}
	s.starts = append(s.starts, next(s.starts[len(s.starts)-1]))
	return s
}

func (s scale) periods() int {
	return max(len(s.starts)-1, 0)
}

func (s scale) index(day time.Time) int {
	return sort.Search(len(s.starts), func(i int) bool { return s.starts[i].After(day) }) - 1
}

func (s scale) width() float64 {
	if s.unit == byMonth {
		return 3.6
	}
	return 3.3
}

func (s scale) begins(i int) bool {
	if s.unit == byMonth {
		return s.starts[i].Month() == time.January
	}
	return s.starts[i].Month() != s.starts[i-1].Month()
}

func (s scale) upper(i int) string {
	if i > 0 && !s.begins(i) {
		return ""
	}

	format, room := "Jan 2006", 3
	if s.unit == byMonth {
		format, room = "2006", 2
	}
	if i == 0 {
		for j := 1; j < room && j < s.periods(); j++ {
			if s.begins(j) {
				return ""
			}
		}
	}
	return s.starts[i].Format(format)
}

func (s scale) lower(i int) any {
	t := s.starts[i]
	if s.unit == byMonth {
		return t.Month().String()[:1]
	}
	return t.Day()
}

func (r *report) timeline() error {
	if _, err := r.f.NewSheet(timelineSheet); err != nil {
		return err
	}
	landscape := "landscape"
	if err := r.f.SetPageLayout(timelineSheet, &excelize.PageLayoutOptions{Orientation: &landscape}); err != nil {
		return err
	}
	sw, err := r.f.NewStreamWriter(timelineSheet)
	if err != nil {
		return err
	}

	first, last, dated := r.bounds()
	var sc scale
	mark := -1
	if dated {
		sc = newScale(first, last)
		if !r.asOf.Before(sc.starts[0]) && r.asOf.Before(sc.starts[len(sc.starts)-1]) {
			mark = sc.index(r.asOf)
		}
	}
	periods := sc.periods()
	lead := len(taskColumns)

	for i, width := range taskWidths {
		if err = sw.SetColWidth(i+1, i+1, width); err != nil {
			return err
		}
	}
	if periods > 0 {
		if err = sw.SetColWidth(lead+1, lead+periods, sc.width()); err != nil {
			return err
		}
	}
	if err = sw.SetPanes(&excelize.Panes{Freeze: true, XSplit: 2, YSplit: 2, TopLeftCell: cell(3, 3), ActivePane: "bottomRight"}); err != nil {
		return err
	}

	head, err := r.style(look{fill: headFill, bold: true})
	if err != nil {
		return err
	}

	upper := make([]any, lead+periods)
	lower := make([]any, lead+periods)
	for i := range lead {
		upper[i] = excelize.Cell{StyleID: head}
	}
	upper[1] = excelize.Cell{StyleID: head, Value: r.asOfShort()}
	for i, label := range taskColumns {
		lower[i] = excelize.Cell{StyleID: head, Value: label}
	}
	off := r.offPeriods(sc)
	for i := 0; i < periods; i++ {
		upper[lead+i] = excelize.Cell{StyleID: head}
		if label := sc.upper(i); label != "" {
			upper[lead+i] = excelize.Cell{StyleID: head, Value: label}
		}
		fill := headFill
		if off[i] {
			fill = offHead
		}
		style, err := r.style(look{fill: fill, centered: true, bold: i == mark, font: markIf(i == mark), marker: i == mark})
		if err != nil {
			return err
		}
		lower[lead+i] = excelize.Cell{StyleID: style, Value: sc.lower(i)}
	}
	if err = sw.SetRow("A1", upper); err != nil {
		return err
	}
	if err = sw.SetRow("A2", lower); err != nil {
		return err
	}

	row := 2
	for _, task := range r.c.Tasks {
		row++
		values, err := r.taskRow(task, sc, mark, off)
		if err != nil {
			return err
		}
		if err = sw.SetRow(cell(1, row), values); err != nil {
			return err
		}
	}

	if err = sw.Flush(); err != nil {
		return err
	}

	return r.f.SetDefinedName(&excelize.DefinedName{
		Name:     "_xlnm.Print_Titles",
		RefersTo: fmt.Sprintf("'%s'!$A:$B,'%s'!$1:$2", timelineSheet, timelineSheet),
		Scope:    timelineSheet,
	})
}

func (r *report) taskRow(task contract.Task, sc scale, mark int, off []bool) ([]any, error) {
	lead := len(taskColumns)
	periods := sc.periods()
	values := make([]any, lead+periods)

	bold := task.IsSummary
	text, err := r.style(look{bold: bold})
	if err != nil {
		return nil, err
	}
	named, err := r.style(look{bold: bold, indent: min(max(task.OutlineLevel-1, 0), maxVisibleOutlineLevel)})
	if err != nil {
		return nil, err
	}
	date, err := r.style(look{bold: bold, date: true})
	if err != nil {
		return nil, err
	}
	share, err := r.style(look{bold: bold, percent: true})
	if err != nil {
		return nil, err
	}

	values[0] = excelize.Cell{StyleID: text, Value: r.rowIDs[task.ID]}
	values[1] = excelize.Cell{StyleID: named, Value: strings.TrimSpace(deref(task.Name))}
	start, hasStart := parseDay(task.Start)
	finish, hasFinish := dueDay(task)
	if hasStart {
		values[2] = excelize.Cell{StyleID: date, Value: start}
	}
	if hasFinish {
		values[3] = excelize.Cell{StyleID: date, Value: finish}
	}
	values[4] = excelize.Cell{StyleID: share, Value: task.PercentComplete / 100}

	if periods > 0 && hasFinish {
		if !hasStart || start.After(finish) {
			start = finish
		}
		if err = r.bar(values[lead:], task, start, finish, sc, mark); err != nil {
			return nil, err
		}
	}

	for i := range periods {
		if values[lead+i] != nil || (!off[i] && i != mark) {
			continue
		}
		fill := ""
		if off[i] {
			fill = offColor
		}
		id, err := r.style(look{fill: fill, marker: i == mark})
		if err != nil {
			return nil, err
		}
		values[lead+i] = excelize.Cell{StyleID: id}
	}

	return values, nil
}

func markIf(on bool) string {
	if on {
		return markColor
	}
	return ""
}

func (r *report) offPeriods(sc scale) []bool {
	off := make([]bool, sc.periods())
	if sc.unit != byDay || len(off) == 0 {
		return off
	}

	weekdays := map[string]time.Weekday{
		"SUNDAY": time.Sunday, "MONDAY": time.Monday, "TUESDAY": time.Tuesday, "WEDNESDAY": time.Wednesday,
		"THURSDAY": time.Thursday, "FRIDAY": time.Friday, "SATURDAY": time.Saturday,
	}
	rest := map[time.Weekday]bool{}
	for _, name := range r.c.Calendar.NonWorkingWeekdays {
		if wd, ok := weekdays[strings.ToUpper(name)]; ok {
			rest[wd] = true
		}
	}
	for i := range off {
		off[i] = rest[sc.starts[i].Weekday()]
	}

	for _, ex := range r.c.Calendar.Exceptions {
		from, ok := parseDay(ex.From)
		if !ok {
			continue
		}
		to, ok := parseDay(ex.To)
		if !ok || to.Before(from) {
			to = from
		}
		for i := max(sc.index(from), 0); i < len(off) && !sc.starts[i].After(to); i++ {
			if !sc.starts[i].Before(from) {
				off[i] = !ex.Working
			}
		}
	}
	return off
}

func (r *report) bar(cells []any, task contract.Task, start, finish time.Time, sc scale, mark int) error {
	if task.IsMilestone {
		i := sc.index(finish)
		if i < 0 || i >= len(cells) {
			return nil
		}
		color := inkColor
		if task.IsCritical {
			color = critDone
		}
		id, err := r.style(look{font: color, centered: true, marker: i == mark})
		if err != nil {
			return err
		}
		cells[i] = excelize.Cell{StyleID: id, Value: milestoneOn}
		return nil
	}

	end := finish.AddDate(0, 0, 1)
	done := start.Add(time.Duration(float64(end.Sub(start)) * min(max(task.PercentComplete, 0), 100) / 100))

	for i := max(sc.index(start), 0); i < len(cells) && sc.starts[i].Before(end); i++ {
		from, to := sc.starts[i], sc.starts[i+1]
		if from.Before(start) {
			from = start
		}
		if to.After(end) {
			to = end
		}
		middle := from.Add(to.Sub(from) / 2)

		fill := workColor
		switch {
		case task.IsSummary:
			fill = summaryColor
		case task.IsCritical && middle.Before(done):
			fill = critDone
		case task.IsCritical:
			fill = critColor
		case middle.Before(done):
			fill = workDone
		}

		id, err := r.style(look{fill: fill, marker: i == mark, gap: true})
		if err != nil {
			return err
		}
		cells[i] = excelize.Cell{StyleID: id}
	}
	return nil
}

func (r *report) table(name string, columns []string, widths []float64) error {
	if _, err := r.f.NewSheet(name); err != nil {
		return err
	}
	head, err := r.style(look{bold: true, fill: headFill})
	if err != nil {
		return err
	}
	if err = r.f.SetSheetRow(name, "A1", &columns); err != nil {
		return err
	}
	if err = r.f.SetCellStyle(name, "A1", cell(len(columns), 1), head); err != nil {
		return err
	}
	for i, width := range widths {
		col, _ := excelize.ColumnNumberToName(i + 1)
		if err = r.f.SetColWidth(name, col, col, width); err != nil {
			return err
		}
	}
	if err = r.f.SetDefinedName(&excelize.DefinedName{
		Name:     "_xlnm.Print_Titles",
		RefersTo: fmt.Sprintf("'%s'!$1:$1", name),
		Scope:    name,
	}); err != nil {
		return err
	}
	return r.f.SetPanes(name, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
}

func (r *report) fitWidth(name string, landscape bool) error {
	wide, tall := 1, 0
	layout := &excelize.PageLayoutOptions{FitToWidth: &wide, FitToHeight: &tall}
	if landscape {
		orientation := "landscape"
		layout.Orientation = &orientation
	}
	if err := r.f.SetPageLayout(name, layout); err != nil {
		return err
	}
	fit := true
	return r.f.SetSheetProps(name, &excelize.SheetPropsOptions{FitToPage: &fit})
}

func (r *report) put(name string, row int, values []any, dates ...int) error {
	if err := r.f.SetSheetRow(name, cell(1, row), &values); err != nil {
		return err
	}
	date, err := r.style(look{date: true})
	if err != nil {
		return err
	}
	for _, col := range dates {
		if values[col-1] == nil {
			continue
		}
		if err = r.f.SetCellStyle(name, cell(col, row), cell(col, row), date); err != nil {
			return err
		}
	}
	return nil
}

func (r *report) percentColumn(name string, col, rows int) error {
	if rows == 0 {
		return nil
	}
	id, err := r.style(look{percent: true})
	if err != nil {
		return err
	}
	return r.f.SetCellStyle(name, cell(col, 2), cell(col, rows+1), id)
}

func (r *report) filter(name string, columns, rows int) error {
	if rows == 0 {
		return nil
	}
	return r.f.AutoFilter(name, fmt.Sprintf("A1:%s", cell(columns, rows+1)), nil)
}

func optionalDay(v *string) any {
	if d, ok := parseDay(v); ok {
		return d
	}
	return nil
}

type lateTask struct {
	task   *contract.Task
	finish time.Time
	days   int
}

func (r *report) lateTasks() []lateTask {
	var list []lateTask
	seen := make(map[int64]bool)
	for i := range r.c.Tasks {
		t := &r.c.Tasks[i]
		finish, late := r.overdueFinish(*t)
		if !late || t.IsMilestone || seen[t.ID] {
			continue
		}
		seen[t.ID] = true
		list = append(list, lateTask{task: t, finish: finish, days: calendarDays(finish, r.asOf)})
	}
	sort.SliceStable(list, func(i, j int) bool {
		return list[i].days > list[j].days
	})
	return list
}

func (r *report) late() error {
	return r.writeLate(lateSheet, r.lateTasks())
}

func (r *report) writeLate(sheetName string, list []lateTask) error {
	columns := []string{"ID", "Task", "Phase", "Start", "Finish", "Days late", "Complete", "Critical", "Resources"}
	sizes := []float64{6, 46, 30, 13, 13, 10, 10, 9, 28}
	dateCols := []int{4, 5}
	if sheetName == pastDueSheet {
		columns = append(columns, "As of")
		sizes = append(sizes, 14)
		dateCols = append(dateCols, len(columns))
	}
	if err := r.table(sheetName, columns, sizes); err != nil {
		return err
	}

	if len(list) == 0 {
		return r.f.SetCellValue(sheetName, "B2", "No task is past its finish date on "+r.asOf.Format(shownDate)+".")
	}

	for i, l := range list {
		t := *l.task
		values := []any{
			r.rowIDs[t.ID],
			strings.TrimSpace(deref(t.Name)),
			r.phases[t.ID],
			optionalDay(t.Start),
			l.finish,
			l.days,
			t.PercentComplete / 100,
			flag(t.IsCritical),
			assigned(t, r.names),
		}
		if sheetName == pastDueSheet {
			values = append(values, r.asOf)
		}
		if err := r.put(sheetName, i+2, values, dateCols...); err != nil {
			return err
		}
		if t.IsCritical {
			id, err := r.style(look{font: critDone, bold: true})
			if err != nil {
				return err
			}
			if err = r.f.SetCellStyle(sheetName, cell(8, i+2), cell(8, i+2), id); err != nil {
				return err
			}
		}
	}

	if err := r.percentColumn(sheetName, 7, len(list)); err != nil {
		return err
	}
	return r.filter(sheetName, len(columns), len(list))
}

func (r *report) milestones() error {
	columns := []string{"ID", "Milestone", "Phase", "Date", "Status", "Baseline", "Against baseline, days"}
	if err := r.table(milestoneSheet, columns, []float64{6, 46, 30, 13, 10, 13, 22}); err != nil {
		return err
	}

	var list []contract.Task
	for _, t := range r.c.Tasks {
		if t.IsMilestone && !t.IsSummary {
			list = append(list, t)
		}
	}
	sort.SliceStable(list, func(i, j int) bool {
		a, okA := dueDay(list[i])
		b, okB := dueDay(list[j])
		if okA != okB {
			return okA
		}
		if !a.Equal(b) {
			return a.Before(b)
		}
		return r.rowIDs[list[i].ID] < r.rowIDs[list[j].ID]
	})

	if len(list) == 0 {
		return r.f.SetCellValue(milestoneSheet, "B2", "The plan has no milestones.")
	}

	for i, t := range list {
		status := "Due"
		switch {
		case t.PercentComplete >= 100:
			status = "Done"
		case r.overdue(t):
			status = "Late"
		}

		var date, baseline, shift any
		due, hasDue := dueDay(t)
		if hasDue {
			date = due
		}
		if t.Baseline != nil {
			if b, ok := parseDay(t.Baseline.Finish); ok {
				baseline = b
				if hasDue {
					shift = calendarDays(b, due)
				}
			}
		}

		values := []any{r.rowIDs[t.ID], strings.TrimSpace(deref(t.Name)), r.phases[t.ID], date, status, baseline, shift}
		if err := r.put(milestoneSheet, i+2, values, 4, 6); err != nil {
			return err
		}
	}

	return r.filter(milestoneSheet, len(columns), len(list))
}

func trimmed(names map[int64]string) map[int64]string {
	for id, name := range names {
		names[id] = strings.TrimSpace(name)
	}
	return names
}
