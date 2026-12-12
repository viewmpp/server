package xlsx

import (
	"fmt"
	"io"
	"math"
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

	headFill     = "E7F0EC"
	workColor    = "ABDCC7"
	workDone     = "27765B"
	critColor    = "F4B9B4"
	critDone     = "A73942"
	summaryColor = "536963"
	markColor    = "CC6D19"
	inkColor     = "1A302A"
	offColor     = "F1F4F3"
	offHead      = "DDE6E2"
	gapColor     = "FFFFFF"
	mutedInk     = "526961"
	pine         = "153D34"
	mint         = "BEE9D4"
	pale         = "F4F8F6"
	rose         = "FCEDEB"
	amber        = "8A500C"
	sand         = "FFF2DE"
	hairline     = "E1EAE6"

	dayScaleLimit  = 92
	weekScaleLimit = 3 * 366
)

var taskColumns = []string{"ID", "Task", "Start", "Finish", "Complete"}

var taskWidths = []float64{7, 44, 15, 15, 12}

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
	wrap     bool
	rule     bool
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

	late := r.lateTasks()
	if err := r.summary(late); err != nil {
		return err
	}
	if err := r.timeline(); err != nil {
		return err
	}
	if err := r.writeLate(lateSheet, late); err != nil {
		return err
	}
	if err := r.milestones(); err != nil {
		return err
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
	if l.font == "" {
		l.font = inkColor
	}
	if l.size == 0 {
		l.size = 10
	}
	if id, ok := r.looks[l]; ok {
		return id, nil
	}

	s := &excelize.Style{}
	if l.fill != "" {
		s.Fill = excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{l.fill}}
	}
	s.Font = &excelize.Font{Family: "Calibri", Bold: l.bold, Color: l.font, Size: l.size}
	s.Alignment = &excelize.Alignment{Vertical: "center", WrapText: l.wrap, Indent: l.indent}
	if l.centered {
		s.Alignment.Horizontal = "center"
	} else if l.indent > 0 {
		s.Alignment.Horizontal = "left"
	}
	if l.rule {
		s.Border = append(s.Border, excelize.Border{Type: "bottom", Color: hairline, Style: 1})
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
	return "As of " + r.asOf.Format(shownDate) + ", export date (UTC)"
}

func (r *report) asOfLine() string {
	if r.given {
		return "As of " + r.asOf.Format(shownDate) + ", the status date in the file"
	}
	return "As of " + r.asOf.Format(shownDate) + ". Using the export date (UTC) because the file has no status date."
}

type tally struct {
	tasks, done, started, waiting, critical    int
	milestones, milestonesDone, milestonesLate int
	baseline                                   time.Time
	hasBaseline                                bool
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
		return 5.4
	}
	return 3.6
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
		return t.Format("Jan")
	}
	return t.Day()
}

func (s scale) pagesWide() int {
	const pageColumns = 160
	fixed := taskWidths[2] + taskWidths[3] + taskWidths[4]
	width := fixed + float64(s.periods())*s.width()
	return max(1, int(math.Ceil(width/pageColumns)))
}

func (s scale) printLabel(i int) string {
	at := s.starts[i]
	if s.unit == byMonth {
		if i == 0 || at.Month() == time.January || at.Month() == time.July {
			return at.Format("2006")
		}
		return ""
	}
	if i == 0 || s.begins(i) || (s.unit == byDay && (at.Day()-1)%7 == 0) {
		return at.Format("Jan\n'06")
	}
	return ""
}

func (r *report) timeline() error {
	if _, err := r.f.NewSheet(timelineSheet); err != nil {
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
	wide := sc.pagesWide()
	if err := r.page(timelineSheet, wide); err != nil {
		return err
	}
	sw, err := r.f.NewStreamWriter(timelineSheet)
	if err != nil {
		return err
	}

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

	top, err := r.style(look{font: gapColor, fill: pine, bold: true, centered: true, size: 10})
	if err != nil {
		return err
	}
	head, err := r.style(look{fill: headFill, centered: true, bold: true, font: pine})
	if err != nil {
		return err
	}
	upper := make([]any, lead+periods)
	lower := make([]any, lead+periods)
	for i, label := range taskColumns {
		upper[i] = excelize.Cell{StyleID: top}
		lower[i] = excelize.Cell{StyleID: head, Value: label}
	}
	upper[1] = excelize.Cell{StyleID: top, Value: r.asOfShort()}
	unitLabel := []string{"Daily", "Weekly  /  Monday start", "Monthly"}[sc.unit]
	if !dated {
		unitLabel = "Undated plan"
	}
	upper[2] = excelize.Cell{StyleID: top, Value: unitLabel}
	if err := sw.MergeCell("C1", "E1"); err != nil {
		return err
	}
	off := r.offPeriods(sc)
	for i := 0; i < periods; i++ {
		upper[lead+i] = excelize.Cell{StyleID: top}
		if wide > 1 {
			id, err := r.style(look{fill: pine, font: gapColor, bold: true, centered: true, wrap: true, size: 8})
			if err != nil {
				return err
			}
			upper[lead+i] = excelize.Cell{StyleID: id, Value: sc.printLabel(i)}
		} else if i == 0 || sc.begins(i) {
			end := i + 1
			for end < periods && !sc.begins(end) {
				end++
			}
			label := sc.upper(i)
			style := top
			if end-i == 1 || (end-i < 3 && sc.unit != byMonth) {
				label = sc.starts[i].Format("Jan")
				if sc.unit == byMonth {
					label = sc.starts[i].Format("06")
				}
				style, err = r.style(look{fill: pine, font: mint, centered: true, bold: true, size: 8})
				if err != nil {
					return err
				}
			}
			upper[lead+i] = excelize.Cell{StyleID: style, Value: label}
			if end > i+1 {
				if err := sw.MergeCell(cell(lead+i+1, 1), cell(lead+end, 1)); err != nil {
					return err
				}
			}
		}
		fill := headFill
		if off[i] {
			fill = offHead
		}
		style, err := r.style(look{fill: fill, centered: true, bold: i == mark, font: markIf(i == mark), marker: i == mark, size: 9})
		if err != nil {
			return err
		}
		lower[lead+i] = excelize.Cell{StyleID: style, Value: sc.lower(i)}
	}
	if err = sw.SetRow("A1", upper, excelize.RowOpts{Height: 27}); err != nil {
		return err
	}
	if err = sw.SetRow("A2", lower, excelize.RowOpts{Height: 22}); err != nil {
		return err
	}

	row := 2
	for _, task := range r.c.Tasks {
		row++
		values, err := r.taskRow(task, sc, mark, off)
		if err != nil {
			return err
		}
		width := int(taskWidths[1]) - 5 - 3*taskIndent(task)
		height := textHeight(strings.TrimSpace(deref(task.Name)), width) - 4
		if task.IsSummary {
			height = max(height, 22)
		}
		if err = sw.SetRow(cell(1, row), values, excelize.RowOpts{Height: height}); err != nil {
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

func taskIndent(task contract.Task) int {
	return min(max(task.OutlineLevel-1, 0), maxVisibleOutlineLevel)
}

func (r *report) taskRow(task contract.Task, sc scale, mark int, off []bool) ([]any, error) {
	lead := len(taskColumns)
	periods := sc.periods()
	values := make([]any, lead+periods)

	bold := task.IsSummary
	fill := ""
	if bold {
		fill = headFill
	}
	text, err := r.style(look{bold: bold, centered: true, font: mutedInk, fill: fill, rule: true})
	if err != nil {
		return nil, err
	}
	named, err := r.style(look{bold: bold, indent: taskIndent(task), wrap: true, fill: fill, rule: true})
	if err != nil {
		return nil, err
	}
	date, err := r.style(look{bold: bold, date: true, centered: true, fill: fill, rule: true})
	if err != nil {
		return nil, err
	}
	share, err := r.style(look{bold: bold, percent: true, centered: true, fill: fill, rule: true})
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

func (r *report) writeLate(sheetName string, list []lateTask) error {
	columns := []string{"ID", "Task", "Phase", "Start", "Finish", "Days late", "Complete", "Critical", "Resources"}
	sizes := []float64{8, 40, 26, 16, 16, 15, 15, 13, 28}
	if sheetName == pastDueSheet {
		columns = append(columns, "As of")
		sizes = append(sizes, 16)
	}
	table, err := r.table(sheetName, columns, sizes)
	if err != nil {
		return err
	}

	if len(list) == 0 {
		return table.empty("No task is past its finish date on " + r.asOf.Format(shownDate) + ".")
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
		styles := map[int]look{
			1: {font: mutedInk},
			3: {font: mutedInk},
			6: {font: amber, fill: sand, bold: true},
			7: {percent: true},
		}
		if t.IsCritical {
			styles[2] = look{bold: true}
			styles[8] = look{font: critDone, bold: true, fill: rose}
		}
		if err := table.put(i, values, styles); err != nil {
			return err
		}
	}
	return table.filter(len(list))
}

func shiftStyle(days int) look {
	if days > 0 {
		return look{font: amber, fill: sand, bold: true}
	}
	if days < 0 {
		return look{font: workDone, bold: true}
	}
	return look{}
}

func (r *report) milestones() error {
	columns := []string{"ID", "Milestone", "Phase", "Date", "Status", "Baseline", "Against baseline, days"}
	table, err := r.table(milestoneSheet, columns, []float64{8, 44, 30, 16, 15, 16, 26})
	if err != nil {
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
		return table.empty("The plan has no milestones.")
	}

	_, next := r.nextMilestone()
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
		styles := map[int]look{1: {font: mutedInk}, 3: {font: mutedInk}}
		switch status {
		case "Late":
			styles[5] = look{bold: true, font: critDone, fill: rose}
		case "Done":
			styles[5] = look{font: mutedInk}
		case "Due":
			if hasDue && due.Equal(next) {
				for _, col := range []int{2, 4, 5} {
					styles[col] = look{bold: true, font: pine, fill: headFill}
				}
			}
		}
		if diff, ok := shift.(int); ok {
			styles[7] = shiftStyle(diff)
		}
		if err := table.put(i, values, styles); err != nil {
			return err
		}
	}

	return table.filter(len(list))
}

func trimmed(names map[int64]string) map[int64]string {
	for id, name := range names {
		names[id] = strings.TrimSpace(name)
	}
	return names
}
