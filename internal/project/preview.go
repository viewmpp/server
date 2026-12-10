package project

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"server/internal/contract"
	"time"
)

const (
	previewMaxBars          = 10
	previewMinBarWidth      = 24 // 2.4% of timeline so short tasks remain legible
	previewBackfillCap      = 12
	previewBackfillMaxBytes = 8 << 20 // 8 MiB compressed budget per /projects load
	svgViewWidth            = 360.0
	svgViewHeight           = 112.0
	svgPadX                 = 16.0
	svgInnerWidth           = svgViewWidth - 2*svgPadX
)

const (
	BarTask      = 0
	BarSummary   = 1
	BarMilestone = 2
)

// Preview is a compact (~300 byte) schedule silhouette stored alongside a
// saved project so /projects can render real miniature Gantt charts without
// reading or decompressing full contracts.
type Preview struct {
	Tasks int          `json:"t"`
	Span  string       `json:"s,omitempty"`
	Bars  []PreviewBar `json:"b,omitempty"`
}

// PreviewBar stores one bar normalized to [0..1000] along the schedule timeline.
type PreviewBar struct {
	X    int `json:"x"`
	W    int `json:"w"`
	P    int `json:"p,omitempty"`
	Kind int `json:"k,omitempty"`
}

// SVGBar holds precomputed geometry for the 360x112 inline card SVG so the
// HTML template stays declarative and free of math.
type SVGBar struct {
	X       float64
	Y       float64
	W       float64
	H       float64
	R       float64
	FillW   float64
	Kind    int
	MidX    float64
	MidY    float64
	HasFill bool
}

// previewContract is a narrow JSON projection that skips notes, assignments,
// relations, resources, baselines and calendars so preview extraction uses a
// fraction of the RAM needed to decode a full contract.
type previewContract struct {
	Project struct {
		Start  *string `json:"start"`
		Finish *string `json:"finish"`
	} `json:"project"`
	Tasks []previewTask `json:"tasks"`
}

type previewTask struct {
	OutlineLevel    int     `json:"outline_level"`
	Start           *string `json:"start"`
	Finish          *string `json:"finish"`
	PercentComplete float64 `json:"percent_complete"`
	IsSummary       bool    `json:"is_summary"`
	IsMilestone     bool    `json:"is_milestone"`
}

type datedTask struct {
	start       time.Time
	finish      time.Time
	level       int
	percent     int
	isSummary   bool
	isMilestone bool
}

// BuildPreview extracts a compact silhouette from a decoded schedule contract.
func BuildPreview(c *contract.Contract) *Preview {
	if c == nil {
		return nil
	}
	pc := previewContract{
		Tasks: make([]previewTask, len(c.Tasks)),
	}
	pc.Project.Start = c.Project.Start
	pc.Project.Finish = c.Project.Finish
	for i, t := range c.Tasks {
		pc.Tasks[i] = previewTask{
			OutlineLevel:    t.OutlineLevel,
			Start:           t.Start,
			Finish:          t.Finish,
			PercentComplete: t.PercentComplete,
			IsSummary:       t.IsSummary,
			IsMilestone:     t.IsMilestone,
		}
	}
	return buildPreview(&pc)
}

// BuildPreviewFromJSON decodes only the schedule fields needed for a miniature
// preview. Valid contracts with zero tasks yield &Preview{Tasks: 0} so callers
// can store a 7-byte sentinel instead of leaving the DB column NULL and
// triggering repeated backfills.
func BuildPreviewFromJSON(raw []byte) *Preview {
	if len(raw) == 0 {
		return nil
	}
	var pc previewContract
	if err := json.Unmarshal(raw, &pc); err != nil {
		return nil
	}
	return buildPreview(&pc)
}

func buildPreview(c *previewContract) *Preview {
	if c == nil {
		return nil
	}
	if len(c.Tasks) == 0 {
		return &Preview{Tasks: 0}
	}

	var dated []datedTask
	var minStart, maxFinish time.Time
	hasLevelAboveZero := false

	for _, t := range c.Tasks {
		if t.OutlineLevel > 0 {
			hasLevelAboveZero = true
		}
		s, okS := parseContractDate(t.Start)
		f, okF := parseContractDate(t.Finish)
		if !okS && !okF {
			continue
		}
		if !okS {
			s = f
		}
		if !okF || f.Before(s) {
			f = s
		}

		if minStart.IsZero() || s.Before(minStart) {
			minStart = s
		}
		if maxFinish.IsZero() || f.After(maxFinish) {
			maxFinish = f
		}

		pct := int(math.Round(t.PercentComplete))
		if pct < 0 {
			pct = 0
		} else if pct > 100 {
			pct = 100
		}

		dated = append(dated, datedTask{
			start:       s,
			finish:      f,
			level:       t.OutlineLevel,
			percent:     pct,
			isSummary:   t.IsSummary,
			isMilestone: t.IsMilestone || f.Equal(s),
		})
	}

	if ps, ok := parseContractDate(c.Project.Start); ok && (minStart.IsZero() || ps.Before(minStart)) {
		minStart = ps
	}
	if pf, ok := parseContractDate(c.Project.Finish); ok && (maxFinish.IsZero() || pf.After(maxFinish)) {
		maxFinish = pf
	}

	out := &Preview{
		Tasks: len(c.Tasks),
	}
	if !minStart.IsZero() && !maxFinish.IsZero() {
		out.Span = formatSpan(minStart, maxFinish)
	}

	if len(dated) == 0 || minStart.IsZero() || maxFinish.IsZero() {
		return out
	}

	// Drop the synthetic project root row (level 0) when child rows exist so
	// the preview shows the actual phase cascade rather than a full-width bar.
	candidates := dated
	if hasLevelAboveZero {
		var trimmed []datedTask
		for _, d := range dated {
			if d.level > 0 {
				trimmed = append(trimmed, d)
			}
		}
		if len(trimmed) > 0 {
			candidates = trimmed
		}
	}

	picked := pickPreviewRows(candidates, previewMaxBars)
	total := maxFinish.Sub(minStart).Seconds()

	bars := make([]PreviewBar, 0, len(picked))
	for _, d := range picked {
		x := 0
		if total > 0 {
			x = int(math.Round(d.start.Sub(minStart).Seconds() / total * 1000))
		}
		x = clampInt(x, 0, 1000)

		if d.isMilestone && !d.isSummary {
			bars = append(bars, PreviewBar{
				X:    clampInt(x, 14, 986),
				W:    0,
				P:    d.percent,
				Kind: BarMilestone,
			})
			continue
		}

		w := 1000
		if total > 0 {
			w = int(math.Round(d.finish.Sub(d.start).Seconds() / total * 1000))
		}
		w = clampInt(w, previewMinBarWidth, 1000)
		if x+w > 1000 {
			x = max(0, 1000-w)
		}

		kind := BarTask
		if d.isSummary {
			kind = BarSummary
		}

		bars = append(bars, PreviewBar{
			X:    x,
			W:    w,
			P:    d.percent,
			Kind: kind,
		})
	}

	out.Bars = bars
	return out
}

func encodePreview(rawContract []byte) sql.NullString {
	return marshalPreview(BuildPreviewFromJSON(rawContract))
}

func marshalPreview(p *Preview) sql.NullString {
	if p == nil {
		return sql.NullString{}
	}
	b, err := json.Marshal(p)
	if err != nil {
		return sql.NullString{}
	}
	return sql.NullString{String: string(b), Valid: true}
}

func decodePreview(raw []byte) *Preview {
	if len(raw) == 0 {
		return nil
	}
	var p Preview
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil
	}
	return &p
}

// HasProgress reports whether any preview bar carries non-zero completion.
func (p *Preview) HasProgress() bool {
	if p == nil {
		return false
	}
	for _, b := range p.Bars {
		if b.P > 0 {
			return true
		}
	}
	return false
}

// Summary formats a concise factual subtitle such as "62 tasks · Jun – Jul 2026".
func (p *Preview) Summary() string {
	if p == nil || p.Tasks <= 0 {
		return ""
	}
	label := fmt.Sprintf("%d tasks", p.Tasks)
	if p.Tasks == 1 {
		label = "1 task"
	}
	if p.Span != "" {
		return label + " · " + p.Span
	}
	return label
}

// SVGBars converts normalized permille bars into 360x112 SVG geometry.
func (p *Preview) SVGBars() []SVGBar {
	if p == nil || len(p.Bars) == 0 {
		return nil
	}

	n := len(p.Bars)
	step := 10.5
	if n <= 5 {
		step = 13.5
	} else if n <= 7 {
		step = 11.8
	} else if n >= 9 {
		step = 9.2
	}

	barH := 5.2
	if n <= 6 {
		barH = 6.0
	} else if n >= 9 {
		barH = 4.6
	}

	totalH := float64(n-1)*step + barH
	topY := (svgViewHeight - totalH) / 2

	out := make([]SVGBar, 0, n)
	for i, b := range p.Bars {
		rowY := round1(topY + float64(i)*step)
		midY := round1(rowY + barH/2)

		if b.Kind == BarMilestone {
			mx := round1(svgPadX + float64(b.X)/1000.0*svgInnerWidth)
			size := 5.2
			out = append(out, SVGBar{
				X:    round1(mx - size/2),
				Y:    round1(midY - size/2),
				W:    size,
				H:    size,
				R:    1.2,
				Kind: BarMilestone,
				MidX: mx,
				MidY: midY,
			})
			continue
		}

		x := round1(svgPadX + float64(b.X)/1000.0*svgInnerWidth)
		w := round1(float64(b.W) / 1000.0 * svgInnerWidth)
		if w < 7 {
			w = 7
		}
		if x+w > svgViewWidth-svgPadX {
			x = round1(svgViewWidth - svgPadX - w)
		}

		h := barH
		y := rowY
		if b.Kind == BarSummary {
			h = round1(barH * 0.78)
			y = round1(midY - h/2)
		}

		var fillW float64
		if b.P >= 3 {
			fillW = round1(w * float64(b.P) / 100.0)
			minFill := math.Min(w, h*1.6)
			if fillW < minFill {
				fillW = round1(minFill)
			}
		}

		out = append(out, SVGBar{
			X:       x,
			Y:       y,
			W:       w,
			H:       h,
			R:       round1(h / 2),
			FillW:   fillW,
			Kind:    b.Kind,
			MidX:    round1(x + w/2),
			MidY:    midY,
			HasFill: fillW > 0,
		})
	}
	return out
}

func pickPreviewRows(rows []datedTask, maxBars int) []datedTask {
	if len(rows) <= maxBars {
		return rows
	}

	minLevel := rows[0].level
	for _, r := range rows[1:] {
		if r.level < minLevel {
			minLevel = r.level
		}
	}

	var topSummaries []datedTask
	for _, r := range rows {
		if r.isSummary && r.level == minLevel {
			topSummaries = append(topSummaries, r)
		}
	}
	if len(topSummaries) >= 4 {
		return sampleEvenly(topSummaries, maxBars)
	}

	var shallow []datedTask
	for _, r := range rows {
		if r.level <= minLevel+1 {
			shallow = append(shallow, r)
		}
	}
	if len(shallow) >= 4 {
		return sampleEvenly(shallow, maxBars)
	}

	return sampleEvenly(rows, maxBars)
}

func sampleEvenly(rows []datedTask, maxBars int) []datedTask {
	if len(rows) <= maxBars {
		return rows
	}
	out := make([]datedTask, maxBars)
	last := float64(len(rows) - 1)
	for i := 0; i < maxBars; i++ {
		idx := int(math.Round(float64(i) * last / float64(maxBars-1)))
		out[i] = rows[idx]
	}
	return out
}

func parseContractDate(v *string) (time.Time, bool) {
	if v == nil || *v == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(contract.DateLayout, *v); err == nil {
		return t, true
	}
	if len(*v) >= 10 {
		if t, err := time.Parse("2006-01-02", (*v)[:10]); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func formatSpan(start, finish time.Time) string {
	if start.Year() == finish.Year() {
		if start.Month() == finish.Month() {
			return start.Format("Jan 2006")
		}
		return start.Format("Jan") + " – " + finish.Format("Jan 2006")
	}
	return start.Format("Jan 2006") + " – " + finish.Format("Jan 2006")
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}
