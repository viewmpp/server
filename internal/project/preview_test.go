package project

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"server/internal/examples"
	"strings"
	"testing"
	"time"
)

func TestBuildPreviewProducesCompactSilhouetteForRealSchedules(t *testing.T) {
	now := time.Date(2026, time.July, 1, 0, 0, 0, 0, time.UTC)
	for _, sample := range examples.All() {
		t.Run(sample.Name, func(t *testing.T) {
			raw, err := sample.Contract(now)
			if err != nil {
				t.Fatalf("load sample %s: %v", sample.Name, err)
			}

			p := BuildPreviewFromJSON(raw)
			if p == nil {
				t.Fatal("preview is nil")
			}
			if p.Tasks != sample.Stats().Tasks {
				t.Errorf("tasks = %d, want %d", p.Tasks, sample.Stats().Tasks)
			}
			if len(p.Bars) < 4 || len(p.Bars) > previewMaxBars {
				t.Errorf("bars = %d, want 4..%d", len(p.Bars), previewMaxBars)
			}
			if p.Span == "" {
				t.Error("span is empty")
			}
			if !strings.Contains(p.Summary(), "tasks") {
				t.Errorf("summary = %q, want task count", p.Summary())
			}

			encoded, err := json.Marshal(p)
			if err != nil {
				t.Fatalf("marshal preview: %v", err)
			}
			if len(encoded) > 512 {
				t.Errorf("encoded preview is %d bytes, want <= 512 bytes for fast 100+ project lists", len(encoded))
			}

			svg := p.SVGBars()
			if len(svg) != len(p.Bars) {
				t.Fatalf("svg bars = %d, want %d", len(svg), len(p.Bars))
			}
			for i, b := range svg {
				if b.X < 0 || b.X+b.W > svgViewWidth+0.1 {
					t.Errorf("bar %d horizontal bounds out of viewBox: x=%v w=%v", i, b.X, b.W)
				}
				if b.Y < 0 || b.Y+b.H > svgViewHeight+0.1 {
					t.Errorf("bar %d vertical bounds out of viewBox: y=%v h=%v", i, b.Y, b.H)
				}
			}
		})
	}

	for _, fixture := range []string{"hospital-v1.json", "hospital-v2.json"} {
		t.Run(fixture, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("..", "diff", "testdata", fixture))
			if err != nil {
				t.Fatalf("read %s: %v", fixture, err)
			}
			p := BuildPreviewFromJSON(raw)
			if p == nil || p.Tasks == 0 || len(p.Bars) == 0 {
				t.Fatalf("preview for %s = %+v, want populated preview", fixture, p)
			}
			encoded, err := json.Marshal(p)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if len(encoded) > 512 {
				t.Errorf("%s preview = %d bytes, want <= 512", fixture, len(encoded))
			}
		})
	}
}

func TestBuildPreviewHandlesLargeEmptyAndInvalidContracts(t *testing.T) {
	// Empty valid contract produces a 7-byte sentinel so backfill never retries it.
	empty := BuildPreviewFromJSON([]byte(`{"contract_version":1,"tasks":[]}`))
	if empty == nil || empty.Tasks != 0 || empty.Summary() != "" || len(empty.SVGBars()) != 0 {
		t.Fatalf("empty contract preview = %+v, want zero-task sentinel", empty)
	}
	ns := marshalPreview(empty)
	if !ns.Valid || ns.String != `{"t":0}` {
		t.Fatalf("sentinel = %+v, want valid {\"t\":0}", ns)
	}
	if decoded := decodePreview([]byte(ns.String)); decoded == nil || decoded.Tasks != 0 {
		t.Fatalf("decode sentinel = %+v, want non-nil zero-task preview", decoded)
	}

	if got := BuildPreviewFromJSON([]byte(`not json`)); got != nil {
		t.Errorf("invalid json produced %+v, want nil", got)
	}

	// 10,000-task schedule stays bounded to <= 10 bars and <= 512 bytes.
	var sb strings.Builder
	sb.WriteString(`{"contract_version":1,"tasks":[`)
	base := time.Date(2026, time.January, 1, 8, 0, 0, 0, time.UTC)
	for i := 0; i < 10000; i++ {
		if i > 0 {
			sb.WriteByte(',')
		}
		s := base.AddDate(0, 0, i/10).Format("2006-01-02T15:04:05")
		f := base.AddDate(0, 0, i/10+14).Format("2006-01-02T15:04:05")
		fmt.Fprintf(&sb, `{"outline_level":1,"start":%q,"finish":%q,"percent_complete":50}`, s, f)
	}
	sb.WriteString(`]}`)

	huge := BuildPreviewFromJSON([]byte(sb.String()))
	if huge == nil || huge.Tasks != 10000 || len(huge.Bars) != previewMaxBars {
		t.Fatalf("10k preview = %+v", huge)
	}
	encoded, err := json.Marshal(huge)
	if err != nil {
		t.Fatalf("marshal 10k: %v", err)
	}
	if len(encoded) > 512 {
		t.Errorf("10k preview = %d bytes, want <= 512", len(encoded))
	}
}

func TestInPlaceholders(t *testing.T) {
	if got := inPlaceholders(1); got != "$1" {
		t.Errorf("inPlaceholders(1) = %q, want $1", got)
	}
	if got := inPlaceholders(4); got != "$1,$2,$3,$4" {
		t.Errorf("inPlaceholders(4) = %q, want $1,$2,$3,$4", got)
	}
}
