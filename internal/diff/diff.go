package diff

import (
	"cmp"
	"math"
	"server/internal/contract"
	"slices"
	"strings"
	"time"
)

type Ref struct {
	ID      int64  `json:"id"`
	Code    string `json:"code,omitempty"`
	Row     int    `json:"row"`
	Name    string `json:"name"`
	Outline string `json:"outline,omitempty"`
}

type Match struct {
	Previous Ref `json:"previous"`
	Current  Ref `json:"current"`
}

type Change[T any] struct {
	Old T `json:"old"`
	New T `json:"new"`
}

type Shift struct {
	Old     *string `json:"old"`
	New     *string `json:"new"`
	Minutes int64   `json:"minutes"`
}

type Edit struct {
	Task      Ref                       `json:"task"`
	Code      *Change[string]           `json:"code,omitempty"`
	Name      *Change[string]           `json:"name,omitempty"`
	Parent    *Change[*Ref]             `json:"parent,omitempty"`
	Duration  *Change[*contract.Amount] `json:"duration,omitempty"`
	Complete  *Change[float64]          `json:"percent_complete,omitempty"`
	Milestone *Change[bool]             `json:"milestone,omitempty"`
}

type Move struct {
	Task   Ref    `json:"task"`
	Start  *Shift `json:"start,omitempty"`
	Finish *Shift `json:"finish,omitempty"`
}

type Link struct {
	Type string           `json:"type"`
	Lag  *contract.Amount `json:"lag"`
}

type LinkChange struct {
	Predecessor Ref   `json:"predecessor"`
	Successor   Ref   `json:"successor"`
	Old         *Link `json:"old"`
	New         *Link `json:"new"`
}

type Report struct {
	Start     *Shift       `json:"start"`
	Finish    *Shift       `json:"finish"`
	Added     []Ref        `json:"added"`
	Removed   []Ref        `json:"removed"`
	Edited    []Edit       `json:"edited"`
	Links     []LinkChange `json:"links"`
	Moved     []Move       `json:"moved"`
	Entered   []Ref        `json:"entered_critical"`
	Left      []Ref        `json:"left_critical"`
	Rollups   []Move       `json:"rollups"`
	Uncertain []Match      `json:"uncertain"`
}

type version struct {
	contract *contract.Contract
	tasks    map[int64]*contract.Task
	order    []*contract.Task
	rows     map[int64]int
	project  *int64
}

func newVersion(c *contract.Contract) *version {
	v := &version{
		contract: c,
		tasks:    make(map[int64]*contract.Task, len(c.Tasks)),
		order:    make([]*contract.Task, 0, len(c.Tasks)),
		rows:     c.RowIDs(),
	}

	var roots []*contract.Task
	for i := range c.Tasks {
		t := &c.Tasks[i]
		if _, seen := v.tasks[t.ID]; !seen {
			v.tasks[t.ID] = t
			v.order = append(v.order, t)
		}
		if t.ParentID == nil {
			roots = append(roots, t)
		}
	}
	if len(roots) == 1 && roots[0].IsSummary {
		v.project = &roots[0].ID
	}

	return v
}

func (v *version) isProject(id int64) bool {
	return v.project != nil && *v.project == id
}

func (v *version) ref(t *contract.Task) Ref {
	return Ref{ID: t.ID, Code: deref(t.Code), Row: v.rows[t.ID], Name: deref(t.Name), Outline: deref(t.OutlineNumber)}
}

func (v *version) codes() map[string]int64 {
	out := make(map[string]int64)
	repeated := make(map[string]bool)

	for _, t := range v.order {
		code := deref(t.Code)
		if code == "" || v.isProject(t.ID) {
			continue
		}
		if _, seen := out[code]; seen {
			repeated[code] = true
			continue
		}
		out[code] = t.ID
	}

	for code := range repeated {
		delete(out, code)
	}
	return out
}

type match struct {
	toCur map[int64]int64
	toOld map[int64]int64
	guess map[int64]bool
}

func (m match) link(old, cur int64, guessed bool) {
	m.toCur[old] = cur
	m.toOld[cur] = old
	if guessed {
		m.guess[cur] = true
	}
}

func (m match) curParent(oldParent *Ref) int64 {
	id := parentID(oldParent)
	if id < 0 {
		return id
	}
	if cur, ok := m.toCur[id]; ok {
		return cur
	}
	return -2
}

func pairTasks(old, cur *version) match {
	m := match{toCur: map[int64]int64{}, toOld: map[int64]int64{}, guess: map[int64]bool{}}

	if old.project != nil && cur.project != nil {
		m.link(*old.project, *cur.project, false)
	}

	oldCodes, curCodes := old.codes(), cur.codes()
	for _, t := range cur.order {
		code := deref(t.Code)
		before, inOld := oldCodes[code]
		if code == "" || !inOld || curCodes[code] != t.ID {
			continue
		}
		if _, taken := m.toCur[before]; taken {
			continue
		}
		m.link(before, t.ID, false)
	}

	for _, t := range cur.order {
		if _, done := m.toOld[t.ID]; done || cur.isProject(t.ID) {
			continue
		}
		before, exists := old.tasks[t.ID]
		if !exists || old.isProject(t.ID) {
			continue
		}
		if _, taken := m.toCur[t.ID]; taken {
			continue
		}
		if codesDiffer(before, t) && deref(before.Name) != deref(t.Name) {
			continue
		}
		m.link(t.ID, t.ID, false)
	}

	if len(oldCodes) == 0 || len(curCodes) == 0 {
		return m
	}

	pool := make(map[string][]*contract.Task)
	for _, t := range old.order {
		if _, done := m.toCur[t.ID]; done || old.isProject(t.ID) {
			continue
		}
		if key := nameKey(t.Name); key != "" {
			pool[key] = append(pool[key], t)
		}
	}

	for _, t := range cur.order {
		if _, done := m.toOld[t.ID]; done || cur.isProject(t.ID) {
			continue
		}
		key := nameKey(t.Name)
		candidates := pool[key]
		if key == "" || len(candidates) == 0 {
			continue
		}

		best := 0
		for i := range candidates {
			if distance(candidates[i].Start, t.Start) < distance(candidates[best].Start, t.Start) {
				best = i
			}
		}

		m.link(candidates[best].ID, t.ID, true)
		pool[key] = slices.Delete(candidates, best, best+1)
	}

	return m
}

func codesDiffer(a, b *contract.Task) bool {
	x, y := deref(a.Code), deref(b.Code)
	return x != "" && y != "" && x != y
}

func nameKey(name *string) string {
	return strings.ToLower(strings.Join(strings.Fields(deref(name)), " "))
}

func distance(a, b *string) time.Duration {
	if a == nil || b == nil {
		return math.MaxInt64
	}
	x, errA := time.Parse(contract.DateLayout, *a)
	y, errB := time.Parse(contract.DateLayout, *b)
	if errA != nil || errB != nil {
		return math.MaxInt64
	}
	if d := x.Sub(y); d >= 0 {
		return d
	}
	return y.Sub(x)
}

func (v *version) parentRef(t *contract.Task) *Ref {
	if t.ParentID == nil || v.isProject(*t.ParentID) {
		return nil
	}
	parent, ok := v.tasks[*t.ParentID]
	if !ok {
		return nil
	}
	r := v.ref(parent)
	return &r
}

func (v *version) projectDates() (start, finish *string) {
	start, finish = v.contract.Project.Start, v.contract.Project.Finish
	if v.project != nil {
		row := v.tasks[*v.project]
		if start == nil {
			start = row.Start
		}
		if finish == nil {
			finish = row.Finish
		}
	}
	return start, finish
}

func Compare(previous, current *contract.Contract) Report {
	old, cur := newVersion(previous), newVersion(current)

	r := Report{
		Added:     []Ref{},
		Removed:   []Ref{},
		Edited:    []Edit{},
		Links:     []LinkChange{},
		Moved:     []Move{},
		Entered:   []Ref{},
		Left:      []Ref{},
		Rollups:   []Move{},
		Uncertain: []Match{},
	}

	oldStart, oldFinish := old.projectDates()
	curStart, curFinish := cur.projectDates()
	r.Start = shift(oldStart, curStart)
	r.Finish = shift(oldFinish, curFinish)

	m := pairTasks(old, cur)

	for _, t := range cur.order {
		if cur.isProject(t.ID) {
			continue
		}

		was, existed := m.toOld[t.ID]
		if !existed {
			r.Added = append(r.Added, cur.ref(t))
			continue
		}
		if old.isProject(was) {
			continue
		}

		before := old.tasks[was]
		compareTask(&r, old, cur, m, before, t)

		if m.guess[t.ID] {
			r.Uncertain = append(r.Uncertain, Match{Previous: old.ref(before), Current: cur.ref(t)})
		}
	}

	for _, t := range old.order {
		if old.isProject(t.ID) {
			continue
		}
		if _, kept := m.toCur[t.ID]; !kept {
			r.Removed = append(r.Removed, old.ref(t))
		}
	}

	r.Links = compareLinks(old, cur, m)

	byMagnitude := func(a, b Move) int {
		return cmp.Or(
			cmp.Compare(magnitude(b.Finish), magnitude(a.Finish)),
			cmp.Compare(magnitude(b.Start), magnitude(a.Start)),
		)
	}
	slices.SortStableFunc(r.Moved, byMagnitude)
	slices.SortStableFunc(r.Rollups, byMagnitude)

	return r
}

func Overlap(previous, current *contract.Contract) float64 {
	old, cur := newVersion(previous), newVersion(current)
	m := pairTasks(old, cur)

	shared := 0
	for _, t := range cur.order {
		was, ok := m.toOld[t.ID]
		if ok && !m.guess[t.ID] && deref(old.tasks[was].Name) == deref(t.Name) {
			shared++
		}
	}

	larger := max(len(old.order), len(current.Tasks))
	if larger == 0 {
		return 1
	}
	return float64(shared) / float64(larger)
}

func compareTask(r *Report, old, cur *version, m match, before, after *contract.Task) {
	edit := Edit{Task: cur.ref(after)}
	edited := false

	if codesDiffer(before, after) {
		edit.Code = &Change[string]{Old: deref(before.Code), New: deref(after.Code)}
		edited = true
	}

	if deref(before.Name) != deref(after.Name) {
		edit.Name = &Change[string]{Old: deref(before.Name), New: deref(after.Name)}
		edited = true
	}

	oldParent, newParent := old.parentRef(before), cur.parentRef(after)
	if m.curParent(oldParent) != parentID(newParent) {
		edit.Parent = &Change[*Ref]{Old: oldParent, New: newParent}
		edited = true
	}

	summary := before.IsSummary || after.IsSummary

	if !summary {
		if !sameAmount(before.Duration, after.Duration) {
			edit.Duration = &Change[*contract.Amount]{Old: before.Duration, New: after.Duration}
			edited = true
		}
		if !near(before.PercentComplete, after.PercentComplete) {
			edit.Complete = &Change[float64]{Old: before.PercentComplete, New: after.PercentComplete}
			edited = true
		}
		if before.IsMilestone != after.IsMilestone {
			edit.Milestone = &Change[bool]{Old: before.IsMilestone, New: after.IsMilestone}
			edited = true
		}
	}

	if edited {
		r.Edited = append(r.Edited, edit)
	}

	move := Move{Task: cur.ref(after), Start: shift(before.Start, after.Start), Finish: shift(before.Finish, after.Finish)}
	if move.Start != nil || move.Finish != nil {
		if summary {
			r.Rollups = append(r.Rollups, move)
		} else {
			r.Moved = append(r.Moved, move)
		}
	}

	if !summary && before.IsCritical != after.IsCritical {
		if after.IsCritical {
			r.Entered = append(r.Entered, cur.ref(after))
		} else {
			r.Left = append(r.Left, cur.ref(after))
		}
	}
}

type pair struct {
	predecessor int64
	successor   int64
}

func links(c *contract.Contract) (map[pair]*contract.Relation, []pair) {
	byPair := make(map[pair]*contract.Relation, len(c.Relations))
	order := make([]pair, 0, len(c.Relations))
	for i := range c.Relations {
		rel := &c.Relations[i]
		key := pair{rel.PredecessorID, rel.SuccessorID}
		if _, seen := byPair[key]; seen {
			continue
		}
		byPair[key] = rel
		order = append(order, key)
	}
	return byPair, order
}

func compareLinks(old, cur *version, m match) []LinkChange {
	oldLinks, oldOrder := links(old.contract)
	after, afterOrder := links(cur.contract)

	before := make(map[pair]*contract.Relation, len(oldLinks))
	beforeOrder := make([]pair, 0, len(oldOrder))
	for _, key := range oldOrder {
		p, okP := m.toCur[key.predecessor]
		s, okS := m.toCur[key.successor]
		if !okP || !okS {
			continue
		}
		translated := pair{p, s}
		if _, seen := before[translated]; seen {
			continue
		}
		before[translated] = oldLinks[key]
		beforeOrder = append(beforeOrder, translated)
	}

	matched := func(id int64) bool {
		_, ok := m.toOld[id]
		return ok
	}

	var out []LinkChange
	add := func(key pair, was, is *contract.Relation) {
		if !matched(key.predecessor) || !matched(key.successor) {
			return
		}
		out = append(out, LinkChange{
			Predecessor: cur.ref(cur.tasks[key.predecessor]),
			Successor:   cur.ref(cur.tasks[key.successor]),
			Old:         link(was),
			New:         link(is),
		})
	}

	for _, key := range afterOrder {
		is := after[key]
		was, existed := before[key]
		switch {
		case !existed:
			add(key, nil, is)
		case was.Type != is.Type || !sameAmount(was.Lag, is.Lag):
			add(key, was, is)
		}
	}
	for _, key := range beforeOrder {
		if _, kept := after[key]; !kept {
			add(key, before[key], nil)
		}
	}

	if out == nil {
		return []LinkChange{}
	}
	return out
}

func link(rel *contract.Relation) *Link {
	if rel == nil {
		return nil
	}
	return &Link{Type: rel.Type, Lag: rel.Lag}
}

func shift(old, cur *string) *Shift {
	if deref(old) == deref(cur) && (old == nil) == (cur == nil) {
		return nil
	}

	s := &Shift{Old: old, New: cur}
	if old != nil && cur != nil {
		a, errA := time.Parse(contract.DateLayout, *old)
		b, errB := time.Parse(contract.DateLayout, *cur)
		if errA == nil && errB == nil {
			s.Minutes = int64(b.Sub(a) / time.Minute)
		}
	}
	return s
}

func magnitude(s *Shift) int64 {
	if s == nil {
		return 0
	}
	if s.Minutes < 0 {
		return -s.Minutes
	}
	return s.Minutes
}

func parentID(r *Ref) int64 {
	if r == nil {
		return -1
	}
	return r.ID
}

var workingMinutes = map[string]float64{
	"MINUTES": 1,
	"HOURS":   60,
	"DAYS":    480,
	"WEEKS":   2400,
	"MONTHS":  9600,
	"YEARS":   115200,
}

var elapsedMinutes = map[string]float64{
	"ELAPSED_MINUTES": 1,
	"ELAPSED_HOURS":   60,
	"ELAPSED_DAYS":    1440,
	"ELAPSED_WEEKS":   10080,
	"ELAPSED_MONTHS":  43200,
	"ELAPSED_YEARS":   525600,
}

func sameAmount(a, b *contract.Amount) bool {
	if isZero(a) && isZero(b) {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.Units == b.Units {
		return near(a.Value, b.Value)
	}
	for _, scale := range []map[string]float64{workingMinutes, elapsedMinutes} {
		x, okA := scale[a.Units]
		y, okB := scale[b.Units]
		if okA && okB {
			return near(a.Value*x, b.Value*y)
		}
	}
	return false
}

func isZero(a *contract.Amount) bool {
	return a == nil || a.Value == 0
}

func near(a, b float64) bool {
	return math.Abs(a-b) <= 1e-9*max(1, math.Abs(a), math.Abs(b))
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
