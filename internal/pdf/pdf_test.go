package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"server/internal/contract"
)

var now = time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)

func example(t *testing.T, name string) *contract.Contract {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join("..", "examples", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := contract.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func plan(n int, level func(i int) int) *contract.Contract {
	c := &contract.Contract{Version: contract.Version}
	base := time.Date(2026, 1, 5, 8, 0, 0, 0, time.UTC)

	for i := 0; i < n; i++ {
		start := base.AddDate(0, 0, i%90).Format(contract.DateLayout)
		finish := base.AddDate(0, 0, i%90+4).Format(contract.DateLayout)
		name := fmt.Sprintf("Task %d", i+1)
		c.Tasks = append(c.Tasks, contract.Task{
			ID: int64(i + 1), Name: &name, OutlineLevel: level(i), Start: &start, Finish: &finish,
			Duration: &contract.Amount{Value: 5, Units: "DAYS"}, PercentComplete: float64(i % 101),
			IsCritical: i%5 == 0, IsMilestone: i%17 == 0, IsSummary: i%11 == 0,
		})
	}

	return c
}

func flat(int) int { return 1 }

func render(t *testing.T, c *contract.Contract, key string) []byte {
	t.Helper()

	p, err := PaperFor(key)
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := Write(&buf, c, Options{Paper: p, FileName: "plan.mpp", Now: now}); err != nil {
		t.Fatalf("%s: %v", key, err)
	}
	if !bytes.HasPrefix(buf.Bytes(), []byte("%PDF-")) || !bytes.Contains(buf.Bytes(), []byte("%%EOF")) {
		t.Fatalf("%s: the output is not a complete PDF", key)
	}

	return buf.Bytes()
}

func TestEveryExampleRendersOnEveryPaper(t *testing.T) {
	for _, name := range []string{"office-fit-out", "substation", "viaduct"} {
		c := example(t, name)
		for _, p := range papers {
			t.Run(name+"/"+p.Key, func(t *testing.T) {
				render(t, c, p.Key)
			})
		}
	}
}

func TestRowsBreakAcrossPagesWithTheRightCount(t *testing.T) {
	a4, _ := PaperFor("a4")
	per := newDoc(plan(1, flat), Options{Paper: a4}).perPage

	for _, n := range []int{0, 1, per, per + 1, 3*per - 1} {
		c := plan(n, flat)
		d := newDoc(c, Options{Paper: a4, Now: now})
		d.render()

		want := max(1, (n+per-1)/per)
		if d.pages != want || d.f.PageCount() != want {
			t.Errorf("%d tasks: planned %d pages, drew %d, want %d", n, d.pages, d.f.PageCount(), want)
		}
	}
}

func TestRowsPerPageMatchWhatTheLandingPageSays(t *testing.T) {
	want := map[string]int{"a4": 34, "a3": 53, "letter": 35, "tabloid": 49}

	for key, rows := range want {
		p, _ := PaperFor(key)
		if got := newDoc(plan(1, flat), Options{Paper: p}).perPage; got != rows {
			t.Errorf("%s holds %d rows; /mpp-to-pdf says %d, change one of them", key, got, rows)
		}
	}
}

func TestALargerSheetHoldsMoreRows(t *testing.T) {
	a4, _ := PaperFor("a4")
	a3, _ := PaperFor("a3")

	c := plan(1, flat)
	if small, large := newDoc(c, Options{Paper: a4}).perPage, newDoc(c, Options{Paper: a3}).perPage; large <= small {
		t.Errorf("A3 holds %d rows, A4 holds %d", large, small)
	}
}

var textObject = regexp.MustCompile(`(?s)BT .*? ET`)
var saveOp = regexp.MustCompile(`(?m)(^|\s)q(\s|$)`)
var restoreOp = regexp.MustCompile(`(?m)(^|\s)Q(\s|$)`)

func TestEverySavedGraphicsStateIsRestored(t *testing.T) {
	a4, _ := PaperFor("a4")
	d := newDoc(example(t, "office-fit-out"), Options{Paper: a4, Now: now})
	d.f.SetCompression(false)
	d.render()

	var buf bytes.Buffer
	if err := d.f.Output(&buf); err != nil {
		t.Fatal(err)
	}

	body := textObject.ReplaceAllString(buf.String(), "")
	saves, restores := len(saveOp.FindAllString(body, -1)), len(restoreOp.FindAllString(body, -1))
	if saves != restores {
		t.Errorf("%d saves and %d restores: a clip left open hides everything drawn after it", saves, restores)
	}
}

func TestPlansWithoutTasksOrDatesStillRender(t *testing.T) {
	render(t, &contract.Contract{Version: contract.Version}, "a4")

	name := "Undated"
	undated := &contract.Contract{Version: contract.Version, Tasks: []contract.Task{{ID: 1, Name: &name, OutlineLevel: 1}}}
	render(t, undated, "a4")

	if newDoc(undated, Options{Paper: papers[0]}).hasScale {
		t.Error("a plan with no dates got a time scale")
	}
}

func TestNamesInAnyScriptDoNotBreakTheFile(t *testing.T) {
	c := plan(3, flat)
	for i, name := range []string{"Разработка котлована опоры №1", "工程 计划 第三阶段", "Ελληνικά and émoji 🚧"} {
		n := name
		c.Tasks[i].Name = &n
	}

	render(t, c, "a4")

	project := "Fit-out ⚠️ 🏗️ phase\t2\n"
	c.Project.Name = &project
	render(t, c, "a4")
}

func TestTextLosesWhatTheFontCannotCarry(t *testing.T) {
	cases := map[string]string{
		"Pour slab 🚧 level 3":     "Pour slab level 3",
		"Snag list ⚠️":            "Snag list ⚠",
		"Line one\nline two\ttab": "Line one line two tab",
		"Опора №2 (русловая)":     "Опора №2 (русловая)",
		"family 👨‍👩‍👧 day":        "family day",
		"  spaced   out  ":        "spaced out",
	}

	for in, want := range cases {
		if got := clean(in); got != want {
			t.Errorf("clean(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTheProjectSummaryRowIsLeftOutOnlyWhenThereIsAnOutline(t *testing.T) {
	nested := plan(5, func(i int) int { return min(i, 1) })
	if got := len(newDoc(nested, Options{Paper: papers[0]}).rows); got != 4 {
		t.Errorf("nested plan kept %d rows, want 4 without the level 0 summary", got)
	}

	level0 := plan(5, func(int) int { return 0 })
	if got := len(newDoc(level0, Options{Paper: papers[0]}).rows); got != 5 {
		t.Errorf("flat plan kept %d rows, want all 5", got)
	}
}

func TestTheTitle(t *testing.T) {
	str := func(s string) *string { return &s }

	cases := []struct {
		project *string
		file    string
		want    string
	}{
		{str("Fenchurch St - level 4 fit-out"), "x.mpp", "Fenchurch St - level 4 fit-out"},
		{str("Виадук через Каменку - этап 2.mpp"), "x.mpp", "Виадук через Каменку - этап 2"},
		{str("Version 2.5"), "x.mpp", "Version 2.5"},
		{str("   "), "Hospital Expansion Project.xer", "Hospital Expansion Project"},
		{nil, "", "Project plan"},
	}

	for _, c := range cases {
		got := planTitle(&contract.Contract{Project: contract.Project{Name: c.project}}, c.file)
		if got != c.want {
			t.Errorf("title = %q, want %q", got, c.want)
		}
	}
}

func TestPaperFor(t *testing.T) {
	if p, err := PaperFor(""); err != nil || p.Key != "a4" {
		t.Errorf("empty choice gave %v, %v; want A4", p, err)
	}
	if p, err := PaperFor("LETTER"); err != nil || p.Width != 279.4 {
		t.Errorf("LETTER gave %v, %v", p, err)
	}
	if _, err := PaperFor("a5"); !errors.Is(err, ErrPaper) {
		t.Errorf("a5 gave %v, want ErrPaper", err)
	}
}

func TestTheScaleFollowsTheLengthOfThePlan(t *testing.T) {
	start := time.Date(2026, 3, 2, 8, 0, 0, 0, time.UTC)

	cases := []struct {
		span  time.Duration
		lower unit
		shade bool
	}{
		{10 * 24 * time.Hour, unitDay, true},
		{120 * 24 * time.Hour, unitWeek, false},
		{2 * 365 * 24 * time.Hour, unitMonth, false},
		{8 * 365 * 24 * time.Hour, unitQuarter, false},
		{120 * 365 * 24 * time.Hour, unitYear, false},
	}

	for _, c := range cases {
		s := pickScale(start, start.Add(c.span), 160)
		if s.lower != c.lower || s.shade != c.shade {
			t.Errorf("%v on 160 mm: lower %v shade %v, want %v %v", c.span, s.lower, s.shade, c.lower, c.shade)
		}
		if !s.from.Before(start) || !s.to.After(start.Add(c.span)) {
			t.Errorf("%v: scale %v..%v does not leave room around the plan", c.span, s.from, s.to)
		}
	}
}

func TestDurationLabels(t *testing.T) {
	cases := map[string]*contract.Amount{
		"":           nil,
		"1 day":      {Value: 1, Units: "DAYS"},
		"12 days":    {Value: 12, Units: "DAYS"},
		"2.5 edays":  {Value: 2.5, Units: "ELAPSED_DAYS"},
		"0.33 hours": {Value: 1.0 / 3, Units: "HOURS"},
	}

	for want, a := range cases {
		if got := durationLabel(a); got != want {
			t.Errorf("durationLabel(%v) = %q, want %q", a, got, want)
		}
	}
}

func TestTheLargestPlanTheContractAllowsRenders(t *testing.T) {
	c := plan(contract.MaxTasks, func(i int) int { return 1 + i%4 })
	out := render(t, c, "a4")

	if !strings.Contains(string(out[:1024]), "%PDF-") {
		t.Fatal("not a PDF")
	}
}
