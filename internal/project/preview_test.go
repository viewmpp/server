package project

import (
	"encoding/json"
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
}

func TestBuildPreviewHandlesEmptyAndMinimalContracts(t *testing.T) {
	if got := BuildPreviewFromJSON([]byte(`{"contract_version":1}`)); got != nil {
		t.Errorf("minimal contract without tasks produced %+v, want nil", got)
	}
	if got := BuildPreviewFromJSON([]byte(`not json`)); got != nil {
		t.Errorf("invalid json produced %+v, want nil", got)
	}
}
