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

func TestSmoothWheelRetargetKeepsLayout(t *testing.T) {
	view := fluidui.NewUI()
	area := &fluidui.Widget{ID: "list", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 300, H: 200}, ContentHeight: 1000}
	if err := view.Add(area); err != nil {
		t.Fatal(err)
	}
	g := &Stage{UI: view, Width: 300, Height: 200, layoutReady: true}
	g.pointerLayoutReady, g.frameValid = true, true
	wheel := gpu.ScrollEvent{DeltaY: -1}
	dispatch := func(events ...gpu.ScrollEvent) bool { return g.dispatchScroll(events, 0, 0, 50, 50, false, true) }
	if !dispatch(wheel) {
		t.Fatal("new gesture must take the full input path")
	}
	if dispatch(wheel, wheel) || g.frameValid || !g.layoutReady || g.pointerLayoutReady || !g.fullPending {
		t.Fatal("retarget should repaint and refresh hover without reflow")
	}
	for range 90 {
		view.StepScroll(1.0 / 60)
	}
	if area.ScrollY != 120 {
		t.Fatalf("lost wheel steps: %g", area.ScrollY)
	}
	area.OnEvent = func(fluidui.Event) {}
	if !dispatch(wheel) || !dispatch(gpu.ScrollEvent{DeltaY: -10, Precise: true}, wheel) {
		t.Fatal("a new gesture, or a batch the application hears, skipped layout")
	}
	area.OnEvent, view.ReducedMotion = nil, true
	if !dispatch(wheel) {
		t.Fatal("instant scroll skipped layout")
	}
	view.ReducedMotion = false
	hear := func() {
		view.OnEvent = func(fluidui.Event) {}
		view.Dispatch(fluidui.Event{})
		view.OnEvent = nil
	}
	now := time.Now()
	for _, scroll := range []struct {
		name  string
		event gpu.ScrollEvent
		over  int // the update, one a second, that finds it over
	}{{"wheel", wheel, 2}, {"touchpad", gpu.ScrollEvent{DeltaY: -10, Precise: true}, 1}} {
		g = &Stage{UI: view, Width: 300, Height: 200}
		dispatch(scroll.event)
		// What a scroll brings under the pointer can be news to the application, and takes
		// a layout. An embedded surface has news after every layout, which must not.
		for _, test := range []struct{ scrolls, hears, keeps bool }{{true, false, true}, {true, true, false}, {false, true, true}} {
			g.layoutReady, g.pointerLayoutReady = true, false
			if test.scrolls && dispatch(scroll.event) {
				t.Fatalf("a %s scroll nobody hears took a layout", scroll.name)
			}
			if test.hears {
				hear()
			}
			if g.updatePointer(50, 50); g.layoutReady != test.keeps {
				t.Errorf("%s %+v: keeping the layout is %t", scroll.name, test, g.layoutReady)
			}
		}
		// The end of the scroll makes up for the layouts it did without, once, and that can
		// be news as well.
		for i := range 4 {
			view.Update(0)
			if g.stepScroll(now.Add(time.Duration(i) * time.Second)); g.layoutReady == (i == scroll.over) {
				t.Errorf("%s, update %d: keeping the layout is %t", scroll.name, i, g.layoutReady)
			}
			g.layoutReady, g.pointerLayoutReady = true, false
			hear()
			if g.updatePointer(50, 50); g.layoutReady == (i == scroll.over) {
				t.Errorf("%s, update %d with news: keeping the layout is %t", scroll.name, i, g.layoutReady)
			}
			g.layoutReady = true
		}
	}
}
