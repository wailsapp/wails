package stage

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestScrollNativeNormalization(t *testing.T) {
	tests := []struct {
		name     string
		event    gpu.ScrollEvent
		shift    bool
		dx, dy   float64
		phase    fluidui.ScrollPhase
		momentum bool
	}{
		{"mac precise", gpu.ScrollEvent{DeltaY: 2.5, Precise: true, Phase: 4}, false, 0, -2.5, fluidui.ScrollUpdate, false},
		{"wheel line", gpu.ScrollEvent{DeltaY: -1}, false, 0, 40, fluidui.ScrollDelta, false},
		{"shift horizontal", gpu.ScrollEvent{DeltaY: -1}, true, 40, 0, fluidui.ScrollDelta, false},
		{"diagonal", gpu.ScrollEvent{DeltaX: -.5, DeltaY: -2, Precise: true}, true, .5, 2, fluidui.ScrollDelta, false},
		{"zero begin", gpu.ScrollEvent{Precise: true, Phase: 1}, false, 0, 0, fluidui.ScrollBegin, false},
		{"may begin", gpu.ScrollEvent{Precise: true, Phase: 32}, false, 0, 0, fluidui.ScrollBegin, false},
		{"zero release", gpu.ScrollEvent{Precise: true, Phase: 8}, false, 0, 0, fluidui.ScrollEnd, false},
		{"cancel priority", gpu.ScrollEvent{Precise: true, Phase: 24}, false, 0, 0, fluidui.ScrollCancel, false},
		{"momentum begin", gpu.ScrollEvent{DeltaY: -3, Precise: true, MomentumPhase: 1}, false, 0, 3, fluidui.ScrollBegin, true},
		{"momentum release", gpu.ScrollEvent{Precise: true, MomentumPhase: 8}, false, 0, 0, fluidui.ScrollEnd, true},
		{"browser pixel", gpu.ScrollEvent{DeltaY: -12, Precise: true}, false, 0, 12, fluidui.ScrollDelta, false},
		{"browser page", gpu.ScrollEvent{DeltaX: -1, DeltaY: -1, Page: true}, false, 320, 240, fluidui.ScrollDelta, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := nativeScrollInput(tt.event, 50, 60, 320, 240, tt.shift)
			if got.X != 50 || got.Y != 60 || got.DeltaX != tt.dx || got.DeltaY != tt.dy || got.Phase != tt.phase || got.Momentum != tt.momentum || got.Precise != tt.event.Precise {
				t.Fatalf("normalization: %+v", got)
			}
		})
	}
}

func TestScrollClockInvalidatesResizeCacheAndSettles(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	w := &fluidui.Widget{ID: "scroll", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 200, H: 150}, ContentHeight: 800}
	if err := g.UI.Add(w); err != nil {
		t.Fatal(err)
	}
	now := time.Now()

	g.frameValid = true
	g.UI.Wheel(20, 20, 0, 120)
	g.scrollUpdated = now
	g.stepScroll(now.Add(time.Second / 60))
	if g.frameValid || w.ScrollY <= 0 || w.ScrollY >= 120 {
		t.Fatalf("clock did not invalidate moving cache: %g", w.ScrollY)
	}
	for i := 2; i <= 180; i++ {
		g.stepScroll(now.Add(time.Duration(i) * time.Second / 60))
	}
	g.frameValid = true
	g.stepScroll(now.Add(4 * time.Second))
	if !g.frameValid || w.ScrollY != 120 {
		t.Fatal("settled scroll invalidated cache")
	}
}

func TestScriptedUpdateAdvancesScrollWithoutPhysicalInput(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	w := &fluidui.Widget{ID: "scroll", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 200, H: 150}, ContentHeight: 800}
	if err := g.UI.Add(w); err != nil {
		t.Fatal(err)
	}
	g.UI.Wheel(20, 20, 0, 120)
	g.scrollUpdated = time.Now().Add(-50 * time.Millisecond)
	g.ScriptedInput = func(*fluidui.UI) error {
		if w.ScrollY <= 0 {
			t.Fatal("scripted adapter omitted physics")
		}
		return nil
	}
	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
}
