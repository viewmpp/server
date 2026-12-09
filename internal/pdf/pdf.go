package pdf

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"server/internal/contract"

	"github.com/go-pdf/fpdf"
)

//go:embed fonts/Inter-Regular.ttf
var interRegular []byte

//go:embed fonts/Inter-SemiBold.ttf
var interSemiBold []byte

const DefaultPaper = "a4"

var ErrPaper = errors.New("unknown paper size")

type Paper struct {
	Key    string
	Name   string
	Width  float64
	Height float64
	Pro    bool
}

var papers = []Paper{
	{Key: "a4", Name: "A4", Width: 297, Height: 210},
	{Key: "a3", Name: "A3", Width: 420, Height: 297, Pro: true},
	{Key: "letter", Name: "Letter", Width: 279.4, Height: 215.9},
	{Key: "tabloid", Name: "Tabloid", Width: 431.8, Height: 279.4, Pro: true},
}

func PaperFor(key string) (Paper, error) {
	if key == "" {
		key = DefaultPaper
	}

	for _, p := range papers {
		if p.Key == strings.ToLower(key) {
			return p, nil
		}
	}

	return Paper{}, fmt.Errorf("%w: %q", ErrPaper, key)
}

type Options struct {
	Paper    Paper
	FileName string
	Now      time.Time
	Branded  bool
}

const (
	family      = "Inter"
	margin      = 10.0
	headerH     = 15.0
	tier        = 5.0
	footerH     = 7.0
	rowH        = 4.6
	textSize    = 6.8
	smallSize   = 6.2
	idW         = 9.0
	dateW       = 19.0
	durationW   = 15.0
	minTaskW    = 48.0
	maxTaskW    = 110.0
	tableShare  = 0.42
	indentStep  = 2.6
	maxIndent   = 8
	pad         = 1.4
	critOutline = 0.3
	ellipsis    = "…"
)

type rgb struct{ r, g, b int }

var (
	inkColor     = rgb{32, 43, 37}
	mutedColor   = rgb{101, 112, 104}
	faintColor   = rgb{138, 147, 140}
	lineColor    = rgb{216, 223, 215}
	gridColor    = rgb{233, 237, 232}
	zebraColor   = rgb{248, 250, 247}
	headColor    = rgb{240, 243, 239}
	offDayColor  = rgb{241, 243, 240}
	taskColor    = rgb{169, 215, 182}
	taskDone     = rgb{78, 156, 104}
	critColor    = rgb{240, 178, 178}
	critDone     = rgb{205, 84, 90}
	summaryColor = rgb{43, 51, 46}
	statusColor  = rgb{91, 110, 214}
)

var weekdays = map[string]time.Weekday{
	"SUNDAY": time.Sunday, "MONDAY": time.Monday, "TUESDAY": time.Tuesday, "WEDNESDAY": time.Wednesday,
	"THURSDAY": time.Thursday, "FRIDAY": time.Friday, "SATURDAY": time.Saturday,
}

type row struct {
	number    int
	task      contract.Task
	start     time.Time
	finish    time.Time
	hasStart  bool
	hasFinish bool
}

type doc struct {
	f          *fpdf.Fpdf
	opt        Options
	calendar   contract.Calendar
	title      string
	rows       []row
	first      time.Time
	last       time.Time
	status     time.Time
	hasStatus  bool
	hasScale   bool
	scale      timescale
	offDays    map[time.Weekday]bool
	offDates   map[string]bool
	onDates    map[string]bool
	pageW      float64
	pageH      float64
	taskW      float64
	chartX     float64
	chartW     float64
	headTop    float64
	bodyTop    float64
	bodyBottom float64
	perPage    int
	pages      int
}

func Write(w io.Writer, c *contract.Contract, opt Options) error {
	if opt.Paper.Width == 0 {
		opt.Paper, _ = PaperFor(DefaultPaper)
	}
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}

	d := newDoc(c, opt)
	d.render()

	if err := d.f.Error(); err != nil {
		return err
	}

	return d.f.Output(w)
}

func newDoc(c *contract.Contract, opt Options) *doc {
	d := &doc{opt: opt, calendar: c.Calendar, pageW: opt.Paper.Width, pageH: opt.Paper.Height}

	d.f = fpdf.NewCustom(&fpdf.InitType{OrientationStr: "P", UnitStr: "mm", Size: fpdf.SizeType{Wd: d.pageW, Ht: d.pageH}})
	d.f.SetMargins(margin, margin, margin)
	d.f.SetAutoPageBreak(false, 0)
	d.f.SetCellMargin(0)
	d.f.AddUTF8FontFromBytes(family, "", interRegular)
	d.f.AddUTF8FontFromBytes(family, "B", interSemiBold)
	d.f.SetCreator("View MPP", true)
	d.f.SetCreationDate(opt.Now)

	d.title = planTitle(c, opt.FileName)
	d.f.SetTitle(d.title, true)

	d.collect(c)
	d.layout()

	return d
}

var planExtensions = []string{".mpp", ".mpt", ".mpx", ".mpd", ".xml", ".xer", ".gan"}

func planTitle(c *contract.Contract, fileName string) string {
	if c.Project.Name != nil {
		if name := withoutPlanExtension(clean(*c.Project.Name)); name != "" {
			return name
		}
	}

	if name := clean(strings.TrimSuffix(fileName, filepath.Ext(fileName))); name != "" {
		return name
	}

	return "Project plan"
}

func withoutPlanExtension(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	for _, known := range planExtensions {
		if ext == known {
			return strings.TrimSpace(strings.TrimSuffix(name, filepath.Ext(name)))
		}
	}
	return name
}

func (d *doc) collect(c *contract.Contract) {
	numbers := c.RowIDs()

	nested := false
	for _, t := range c.Tasks {
		if t.OutlineLevel > 0 {
			nested = true
			break
		}
	}

	dated := false
	extend := func(t time.Time) {
		if !dated {
			d.first, d.last, dated = t, t, true
			return
		}
		if t.Before(d.first) {
			d.first = t
		}
		if t.After(d.last) {
			d.last = t
		}
	}

	for _, t := range c.Tasks {
		if nested && t.OutlineLevel == 0 {
			continue
		}

		r := row{number: numbers[t.ID], task: t}
		r.start, r.hasStart = parse(t.Start)
		r.finish, r.hasFinish = parse(t.Finish)
		if r.hasStart && r.hasFinish && r.finish.Before(r.start) {
			r.start, r.finish = r.finish, r.start
		}
		if r.hasStart {
			extend(r.start)
		}
		if r.hasFinish {
			extend(r.finish)
		}

		d.rows = append(d.rows, r)
	}

	d.hasScale = dated
	d.status, d.hasStatus = parse(c.Project.StatusDate)
}

func (d *doc) layout() {
	width := d.pageW - 2*margin
	fixed := idW + 2*dateW + durationW
	table := math.Max(fixed+minTaskW, math.Min(width*tableShare, fixed+maxTaskW))

	d.taskW = table - fixed
	d.chartX = margin + table
	d.chartW = width - table
	d.headTop = margin + headerH
	d.bodyTop = d.headTop + 2*tier
	d.bodyBottom = d.pageH - margin - footerH
	d.perPage = max(1, int((d.bodyBottom-d.bodyTop)/rowH))
	d.pages = max(1, (len(d.rows)+d.perPage-1)/d.perPage)

	if !d.hasScale {
		return
	}

	d.scale = pickScale(d.first, d.last, d.chartW)
	if d.scale.shade {
		d.readCalendar()
	}
}

func (d *doc) readCalendar() {
	d.offDays = make(map[time.Weekday]bool)
	for _, name := range d.calendar.NonWorkingWeekdays {
		if wd, ok := weekdays[name]; ok {
			d.offDays[wd] = true
		}
	}

	d.offDates = make(map[string]bool)
	d.onDates = make(map[string]bool)

	for _, ex := range d.calendar.Exceptions {
		from, ok := parse(ex.From)
		if !ok {
			continue
		}
		to, ok := parse(ex.To)
		if !ok {
			to = from
		}

		from = floor(from, unitDay)
		if from.Before(d.scale.from) {
			from = d.scale.from
		}
		if to.After(d.scale.to) {
			to = d.scale.to
		}

		for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
			key := day.Format(time.DateOnly)
			if ex.Working {
				d.onDates[key] = true
			} else {
				d.offDates[key] = true
			}
		}
	}
}

func (d *doc) render() {
	for p := 0; p < d.pages; p++ {
		lo := min(p*d.perPage, len(d.rows))
		hi := min(lo+d.perPage, len(d.rows))

		d.f.AddPage()
		d.page(d.rows[lo:hi], p+1)
	}
}

func (d *doc) page(rows []row, number int) {
	bottom := d.bodyTop + float64(len(rows))*rowH

	d.header()
	d.stripes(rows)
	d.columnHead()

	if d.hasScale {
		d.shade(bottom)
		d.grid(bottom)
		d.ruler()
	} else {
		d.font(false, smallSize)
		d.color(mutedColor)
		d.cell(d.chartX, d.headTop, d.chartW, 2*tier, "No dates in this plan", "CM")
	}

	d.table(rows)

	if d.hasScale {
		d.bars(rows, bottom)
		d.statusLine(bottom)
	}

	d.frame(bottom)

	if len(d.rows) == 0 {
		d.font(false, 8)
		d.color(mutedColor)
		d.cell(margin, d.bodyTop+6, d.pageW-2*margin, 6, "This plan has no tasks.", "CM")
	}

	d.footer(number)
}

func (d *doc) header() {
	width := d.pageW - 2*margin
	legendW := d.legendWidth()

	d.font(true, 12)
	d.color(inkColor)
	d.cell(margin, margin, width-legendW-8, 6, d.fit(d.title, width-legendW-8), "LM")

	d.font(false, 7.5)
	d.color(mutedColor)
	d.cell(margin, margin+6.5, width-legendW-8, 4.5, d.fit(d.meta(), width-legendW-8), "LM")

	d.legend(margin+width-legendW, margin+3)
}

func (d *doc) meta() string {
	var parts []string

	if d.hasScale {
		parts = append(parts, dayLabel(d.first)+" – "+dayLabel(d.last))
	}

	tasks := len(d.rows)
	if tasks == 1 {
		parts = append(parts, "1 task")
	} else {
		parts = append(parts, strconv.Itoa(tasks)+" tasks")
	}

	if d.hasStatus {
		parts = append(parts, "status date "+dayLabel(d.status))
	}

	return strings.Join(parts, " · ")
}

type legendItem struct {
	label string
	draw  func(x, y float64)
}

func (d *doc) legendItems() []legendItem {
	if !d.hasScale {
		return nil
	}

	items := []legendItem{
		{"Task", func(x, y float64) { d.swatch(x, y, taskColor, taskDone, false) }},
		{"Critical", func(x, y float64) { d.swatch(x, y, critColor, critDone, true) }},
		{"Summary", func(x, y float64) { d.summaryBar(x, x+5, y) }},
		{"Milestone", func(x, y float64) { d.diamond(x+2.5, y, summaryColor) }},
	}

	if d.statusVisible() {
		items = append(items, legendItem{"Status date", func(x, y float64) {
			d.f.SetLineWidth(0.3)
			d.stroke(statusColor)
			d.f.SetDashPattern([]float64{0.9, 0.7}, 0)
			d.f.Line(x+2.5, y-1.6, x+2.5, y+1.6)
			d.f.SetDashPattern([]float64{}, 0)
		}})
	}

	return items
}

const (
	swatchW   = 5.0
	swatchGap = 1.6
	itemGap   = 4.0
)

func (d *doc) legendWidth() float64 {
	items := d.legendItems()
	if len(items) == 0 {
		return 0
	}

	d.font(false, smallSize)
	total := 0.0
	for i, item := range items {
		total += swatchW + swatchGap + d.f.GetStringWidth(item.label)
		if i > 0 {
			total += itemGap
		}
	}

	return total
}

func (d *doc) legend(x, y float64) {
	d.font(false, smallSize)
	d.color(mutedColor)

	for _, item := range d.legendItems() {
		item.draw(x, y)
		x += swatchW + swatchGap
		w := d.f.GetStringWidth(item.label)
		d.cell(x, y-2, w, 4, item.label, "LM")
		x += w + itemGap
	}
}

func (d *doc) swatch(x, y float64, base, done rgb, outlined bool) {
	d.fill(base)
	d.roundRect(x, y-1.2, swatchW, 2.4, 0.6, true, "F")
	d.fill(done)
	d.roundRect(x, y-1.2, swatchW*0.45, 2.4, 0.6, false, "F")
	if outlined {
		d.outline(x, y-1.2, swatchW, 2.4, 0.6)
	}
}

func (d *doc) roundRect(x, y, w, h, r float64, roundRight bool, style string) {
	r = math.Min(r, math.Min(w, h)/2)
	if r <= 0 {
		d.f.Rect(x, y, w, h, style)
		return
	}

	const kappa = 0.5523
	c := kappa * r
	rr := 0.0
	if roundRight {
		rr = r
	}
	cr := kappa * rr

	d.f.MoveTo(x+r, y)
	d.f.LineTo(x+w-rr, y)
	if rr > 0 {
		d.f.CurveBezierCubicTo(x+w-rr+cr, y, x+w, y+rr-cr, x+w, y+rr)
	}
	d.f.LineTo(x+w, y+h-rr)
	if rr > 0 {
		d.f.CurveBezierCubicTo(x+w, y+h-rr+cr, x+w-rr+cr, y+h, x+w-rr, y+h)
	}
	d.f.LineTo(x+r, y+h)
	d.f.CurveBezierCubicTo(x+r-c, y+h, x, y+h-r+c, x, y+h-r)
	d.f.LineTo(x, y+r)
	d.f.CurveBezierCubicTo(x, y+r-c, x+r-c, y, x+r, y)
	d.f.ClosePath()
	d.f.DrawPath(style)
}

func (d *doc) stripes(rows []row) {
	d.fill(zebraColor)
	for i := range rows {
		if i%2 == 1 {
			d.f.Rect(margin, d.bodyTop+float64(i)*rowH, d.pageW-2*margin, rowH, "F")
		}
	}
}

func (d *doc) columnHead() {
	width := d.pageW - 2*margin

	d.fill(headColor)
	d.f.Rect(margin, d.headTop, width, 2*tier, "F")

	y := d.headTop + tier
	x := margin

	d.font(true, smallSize)
	d.color(mutedColor)
	d.cell(x, y, idW-pad, tier, "ID", "RM")
	x += idW
	d.cell(x+pad, y, d.taskW-2*pad, tier, "Task", "LM")
	x += d.taskW
	d.cell(x+pad, y, dateW-2*pad, tier, "Start", "LM")
	x += dateW
	d.cell(x+pad, y, dateW-2*pad, tier, "Finish", "LM")
	x += dateW
	d.cell(x+pad, y, durationW-2*pad, tier, "Duration", "RM")
}

func (d *doc) ruler() {
	s := d.scale

	d.f.ClipRect(d.chartX, d.headTop, d.chartW, 2*tier, false)

	d.f.SetLineWidth(0.2)
	d.stroke(lineColor)
	d.f.Line(d.chartX, d.headTop+tier, d.chartX+d.chartW, d.headTop+tier)

	d.font(true, smallSize)
	d.color(inkColor)
	upper := d.labelFormat(s.upper, true, 2*pad)
	for t := floor(s.from, s.upper); t.Before(s.to); t = step(t, s.upper) {
		x1 := d.x(laterOf(t, s.from))
		x2 := d.x(earlierOf(step(t, s.upper), s.to))
		if t.After(s.from) {
			d.f.Line(x1, d.headTop, x1, d.headTop+2*tier)
		}
		d.label(labels(t, s.upper, true), upper, x1+pad, d.headTop, x2-x1-2*pad, "LM")
	}

	d.font(false, smallSize)
	d.color(mutedColor)
	lower := d.labelFormat(s.lower, false, 0)
	for t := s.from; t.Before(s.to); t = step(t, s.lower) {
		x1 := d.x(t)
		x2 := d.x(step(t, s.lower))
		if x2-x1 < 0.8 {
			continue
		}
		if t.After(s.from) {
			d.f.Line(x1, d.headTop+tier, x1, d.headTop+2*tier)
		}
		d.label(labels(t, s.lower, false), lower, x1, d.headTop+tier, x2-x1, "CM")
	}

	d.f.ClipEnd()
}

func (d *doc) labelFormat(u unit, upper bool, inset float64) int {
	s := d.scale
	formats := len(labels(s.from, u, upper))

	for i := 0; i < formats; i++ {
		fits := true
		for t := floor(s.from, u); t.Before(s.to) && fits; t = step(t, u) {
			next := step(t, u)
			if t.Before(s.from) || next.After(s.to) {
				continue
			}
			if d.f.GetStringWidth(labels(t, u, upper)[i]) > d.x(next)-d.x(t)-inset {
				fits = false
			}
		}
		if fits {
			return i
		}
	}

	return formats - 1
}

func (d *doc) label(candidates []string, from int, x, y, w float64, align string) {
	for _, text := range candidates[min(from, len(candidates)-1):] {
		if d.f.GetStringWidth(text) <= w {
			d.cell(x, y, w, tier, text, align)
			return
		}
	}
}

func (d *doc) shade(bottom float64) {
	if !d.scale.shade || bottom <= d.bodyTop {
		return
	}

	d.fill(offDayColor)
	for day := d.scale.from; day.Before(d.scale.to); day = day.AddDate(0, 0, 1) {
		if d.offDay(day) {
			x1, x2 := d.x(day), d.x(day.AddDate(0, 0, 1))
			d.f.Rect(x1, d.bodyTop, x2-x1, bottom-d.bodyTop, "F")
		}
	}
}

func (d *doc) offDay(day time.Time) bool {
	key := day.Format(time.DateOnly)
	if d.offDates[key] {
		return true
	}
	if d.onDates[key] {
		return false
	}
	return d.offDays[day.Weekday()]
}

func (d *doc) grid(bottom float64) {
	if bottom <= d.bodyTop {
		return
	}

	s := d.scale
	d.f.SetLineWidth(0.15)

	d.stroke(gridColor)
	for t := step(s.from, s.lower); t.Before(s.to); t = step(t, s.lower) {
		if d.x(step(t, s.lower))-d.x(t) < 1.6 {
			break
		}
		d.f.Line(d.x(t), d.bodyTop, d.x(t), bottom)
	}

	d.stroke(lineColor)
	for t := step(floor(s.from, s.upper), s.upper); t.Before(s.to); t = step(t, s.upper) {
		if t.After(s.from) {
			d.f.Line(d.x(t), d.bodyTop, d.x(t), bottom)
		}
	}
}

func (d *doc) table(rows []row) {
	for i, r := range rows {
		y := d.bodyTop + float64(i)*rowH
		t := r.task
		x := margin

		d.font(false, textSize)
		d.color(mutedColor)
		d.cell(x, y, idW-pad, rowH, strconv.Itoa(r.number), "RM")
		x += idW

		d.font(t.IsSummary, textSize)
		d.color(inkColor)
		indent := float64(min(max(t.OutlineLevel-1, 0), maxIndent)) * indentStep
		avail := d.taskW - 2*pad - indent
		name := ""
		if t.Name != nil {
			name = clean(*t.Name)
		}
		d.cell(x+pad+indent, y, avail, rowH, d.fit(name, avail), "LM")
		x += d.taskW

		if r.hasStart {
			d.cell(x+pad, y, dateW-2*pad, rowH, dayLabel(r.start), "LM")
		}
		x += dateW
		if r.hasFinish {
			d.cell(x+pad, y, dateW-2*pad, rowH, dayLabel(r.finish), "LM")
		}
		x += dateW
		d.cell(x+pad, y, durationW-2*pad, rowH, d.fit(durationLabel(t.Duration), durationW-2*pad), "RM")
	}
}

func (d *doc) bars(rows []row, bottom float64) {
	if bottom <= d.bodyTop {
		return
	}

	d.f.ClipRect(d.chartX, d.bodyTop, d.chartW, bottom-d.bodyTop, false)
	for i, r := range rows {
		d.bar(r, d.bodyTop+float64(i)*rowH+rowH/2)
	}
	d.f.ClipEnd()
}

func (d *doc) bar(r row, mid float64) {
	t := r.task

	if t.IsMilestone && (r.hasStart || r.hasFinish) {
		at := r.start
		if !r.hasStart {
			at = r.finish
		}
		color := summaryColor
		if t.IsCritical {
			color = critDone
		}
		d.diamond(d.x(at), mid, color)
		return
	}

	if !r.hasStart || !r.hasFinish {
		return
	}

	x1, x2 := d.x(r.start), d.x(r.finish)
	if x2-x1 < 0.6 {
		x2 = x1 + 0.6
	}

	if t.IsSummary {
		d.summaryBar(x1, x2, mid)
		return
	}

	base, done := taskColor, taskDone
	if t.IsCritical {
		base, done = critColor, critDone
	}

	const h = 2.6
	top := mid - h/2
	radius := math.Min(0.7, (x2-x1)/2)

	d.fill(base)
	d.roundRect(x1, top, x2-x1, h, radius, true, "F")

	if p := math.Min(t.PercentComplete, 100); p > 0 {
		d.fill(done)
		d.roundRect(x1, top, (x2-x1)*p/100, h, radius, p >= 100, "F")
	}

	if t.IsCritical {
		d.outline(x1, top, x2-x1, h, radius)
	}
}

func (d *doc) outline(x, y, w, h, r float64) {
	d.f.SetLineWidth(critOutline)
	d.stroke(critDone)
	d.roundRect(x, y, w, h, r, true, "D")
}

func (d *doc) summaryBar(x1, x2, mid float64) {
	const h = 1.1
	top := mid - h

	d.fill(summaryColor)
	d.f.Rect(x1, top, x2-x1, h, "F")

	tip := math.Min(1.2, (x2-x1)/2)
	d.f.Polygon([]fpdf.PointType{{X: x1, Y: top + h}, {X: x1, Y: top + h + 1.2}, {X: x1 + tip, Y: top + h}}, "F")
	d.f.Polygon([]fpdf.PointType{{X: x2, Y: top + h}, {X: x2, Y: top + h + 1.2}, {X: x2 - tip, Y: top + h}}, "F")
}

func (d *doc) diamond(x, y float64, color rgb) {
	const r = 1.55

	d.fill(color)
	d.f.Polygon([]fpdf.PointType{{X: x, Y: y - r}, {X: x + r, Y: y}, {X: x, Y: y + r}, {X: x - r, Y: y}}, "F")
}

func (d *doc) statusVisible() bool {
	return d.hasStatus && d.hasScale && !d.status.Before(d.scale.from) && d.status.Before(d.scale.to)
}

func (d *doc) statusLine(bottom float64) {
	if !d.statusVisible() || bottom <= d.bodyTop {
		return
	}

	x := d.x(d.status)
	d.f.SetLineWidth(0.3)
	d.stroke(statusColor)
	d.f.SetDashPattern([]float64{0.9, 0.7}, 0)
	d.f.Line(x, d.bodyTop, x, bottom)
	d.f.SetDashPattern([]float64{}, 0)
}

func (d *doc) frame(bottom float64) {
	width := d.pageW - 2*margin

	d.f.SetLineWidth(0.2)
	d.stroke(lineColor)
	d.f.Rect(margin, d.headTop, width, bottom-d.headTop, "D")
	d.f.Line(margin, d.bodyTop, margin+width, d.bodyTop)

	x := margin
	for _, w := range []float64{idW, d.taskW, dateW, dateW, durationW} {
		x += w
		d.f.Line(x, d.headTop, x, bottom)
	}
}

func (d *doc) footer(number int) {
	width := d.pageW - 2*margin
	y := d.pageH - margin - 4

	d.font(false, smallSize)
	d.color(faintColor)

	if d.opt.Branded {
		site := "viewmpp.com"
		siteW := d.f.GetStringWidth(site)
		d.cell(margin, y, siteW, 4, site, "LM")
		d.f.LinkString(margin, y, siteW, 4, "https://viewmpp.com")
	}

	d.cell(margin, y, width, 4, "Exported "+dayLabel(d.opt.Now)+" · "+d.opt.Paper.Name, "CM")
	d.cell(margin, y, width, 4, fmt.Sprintf("Page %d of %d", number, d.pages), "RM")
}

func (d *doc) x(t time.Time) float64 {
	span := d.scale.to.Sub(d.scale.from).Hours()
	if span <= 0 {
		return d.chartX
	}
	return d.chartX + t.Sub(d.scale.from).Hours()/span*d.chartW
}

func (d *doc) fit(text string, width float64) string {
	if width <= 0 || text == "" {
		return ""
	}
	if d.f.GetStringWidth(text) <= width {
		return text
	}

	runes := []rune(text)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if d.f.GetStringWidth(string(runes[:mid])+ellipsis) <= width {
			lo = mid
		} else {
			hi = mid - 1
		}
	}

	if lo == 0 {
		return ""
	}

	return strings.TrimRight(string(runes[:lo]), " ") + ellipsis
}

func (d *doc) cell(x, y, w, h float64, text, align string) {
	d.f.SetXY(x, y)
	d.f.CellFormat(w, h, text, "", 0, align, false, 0, "")
}

func (d *doc) font(bold bool, size float64) {
	style := ""
	if bold {
		style = "B"
	}
	d.f.SetFont(family, style, size)
}

func (d *doc) fill(c rgb)   { d.f.SetFillColor(c.r, c.g, c.b) }
func (d *doc) stroke(c rgb) { d.f.SetDrawColor(c.r, c.g, c.b) }
func (d *doc) color(c rgb)  { d.f.SetTextColor(c.r, c.g, c.b) }

func parse(value *string) (time.Time, bool) {
	if value == nil {
		return time.Time{}, false
	}

	t, err := time.Parse(contract.DateLayout, *value)
	if err != nil {
		return time.Time{}, false
	}

	return t, true
}

func laterOf(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func earlierOf(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r > 0xFFFF, unicode.IsControl(r), r == '‍', r >= '︀' && r <= '️':
			return ' '
		}
		return r
	}, s)

	return strings.Join(strings.Fields(s), " ")
}

func dayLabel(t time.Time) string {
	return t.Format("2 Jan 2006")
}

func durationLabel(a *contract.Amount) string {
	if a == nil {
		return ""
	}

	unit := strings.ToLower(a.Units)
	if rest, ok := strings.CutPrefix(unit, "elapsed_"); ok {
		unit = "e" + rest
	}

	value := math.Round(a.Value*100) / 100
	if value == 1 {
		unit = strings.TrimSuffix(unit, "s")
	}

	return strconv.FormatFloat(value, 'f', -1, 64) + " " + unit
}
