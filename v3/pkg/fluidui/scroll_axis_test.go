package fluidui

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

func twoAxisFixture(t *testing.T, options *ScrollAreaOptions) (*UI, *Widget) {
	t.Helper()
	ui, w := scrollFixture(t, options)
	w.ContentWidth = 900
	ui.Viewport = w.Bounds
	if err := ui.ScrollTo(w.ID, 300, 300); err != nil {
		t.Fatal(err)
	}
	return ui, w
}

func swipe(ui *UI, phase ScrollPhase, dx, dy float64, momentum bool) {
	ui.HandleScroll(ScrollInput{X: 20, Y: 20, DeltaX: dx, DeltaY: dy, Phase: phase, Precise: true, Momentum: momentum})
}

func wantOffset(t *testing.T, w *Widget, x, y float64) {
	t.Helper()
	if w.ScrollX != x || w.ScrollY != y {
		t.Fatalf("offset (%g, %g), want (%g, %g)", w.ScrollX, w.ScrollY, x, y)
	}
}

func TestDiagonalGestureKeepsToItsAxisUntilItEnds(t *testing.T) {
	ui, w := twoAxisFixture(t, nil)
	swipe(ui, ScrollBegin, 0, 0, false)
	swipe(ui, ScrollUpdate, 10, 40, false)
	wantOffset(t, w, 300, 340)
	swipe(ui, ScrollUpdate, 40, 10, false) // (it has turned, and is still the same gesture)
	wantOffset(t, w, 300, 350)
	swipe(ui, ScrollEnd, 0, 0, false)
	swipe(ui, ScrollBegin, 20, 5, true)
	swipe(ui, ScrollUpdate, 15, 5, true)
	wantOffset(t, w, 300, 360)
	swipe(ui, ScrollEnd, 0, 0, true)

	swipe(ui, ScrollBegin, 0, 0, false)
	swipe(ui, ScrollUpdate, 40, 10, false)
	wantOffset(t, w, 340, 360)
	swipe(ui, ScrollUpdate, 10, 40, false)
	wantOffset(t, w, 350, 360)
}

func TestFirstSamplesJitterDoesNotDecideTheAxis(t *testing.T) {
	ui, w := twoAxisFixture(t, nil)
	swipe(ui, ScrollBegin, 0, 0, false)
	swipe(ui, ScrollUpdate, 3, 1, false) // (AppKit's filter gives this sample to X too)
	wantOffset(t, w, 303, 300)
	for range 3 {
		swipe(ui, ScrollUpdate, 0, 40, false)
	}
	swipe(ui, ScrollUpdate, 30, 0, false)
	wantOffset(t, w, 303, 420)
}

func TestEqualAxesAreVertical(t *testing.T) {
	ui, w := twoAxisFixture(t, nil)
	swipe(ui, ScrollBegin, 0, 0, false)
	swipe(ui, ScrollUpdate, 10, 10, false)
	wantOffset(t, w, 300, 310)
}

func TestWheelBurstKeepsToAnAxisUntilItIdles(t *testing.T) {
	ui, w := twoAxisFixture(t, &ScrollAreaOptions{Behavior: ScrollInstant})
	ui.Wheel(20, 20, 8, 40)
	ui.Wheel(20, 20, 40, 8)
	wantOffset(t, w, 300, 348)
	ui.StepScroll(scrollWheelIdle + .01)
	ui.Wheel(20, 20, 40, 8)
	wantOffset(t, w, 340, 348)
}

// Shift turns a wheel sideways, in the middle of a burst as easily as anywhere.
func TestWheelFollowsShiftWithinABurst(t *testing.T) {
	ui, w := twoAxisFixture(t, &ScrollAreaOptions{Behavior: ScrollInstant})
	ui.Wheel(20, 20, 40, 0)
	wantOffset(t, w, 340, 300)
	ui.Wheel(20, 20, 0, 40)
	wantOffset(t, w, 340, 340)
	ui.Wheel(20, 20, 40, 0)
	wantOffset(t, w, 380, 340)
}

// A trackpad's pure sideways sample is drift: only a wheel changes axis.
func TestGestureDoesNotFollowASampleWhollyOnTheOtherAxis(t *testing.T) {
	ui, w := twoAxisFixture(t, nil)
	swipe(ui, ScrollBegin, 0, 0, false)
	swipe(ui, ScrollUpdate, 0, 40, false)
	swipe(ui, ScrollUpdate, 40, 0, false)
	swipe(ui, ScrollUpdate, 0, 10, false)
	wantOffset(t, w, 300, 350)
}

func TestLockedAxisStretchesAtItsEdgeAndLeavesTheOtherAlone(t *testing.T) {
	ui, w := twoAxisFixture(t, nil)
	if err := ui.ScrollTo(w.ID, 300, 0); err != nil {
		t.Fatal(err)
	}
	swipe(ui, ScrollBegin, 0, 0, false)
	swipe(ui, ScrollUpdate, 10, -40, false)
	swipe(ui, ScrollUpdate, 30, -20, false)
	state, err := ui.ScrollState(w.ID)
	if err != nil {
		t.Fatal(err)
	}
	if state.Overscroll.Y >= 0 || state.Overscroll.X != 0 || state.Offset.X != 300 {
		t.Fatalf("%+v", state)
	}
}

// The sample still finds the inner area, which could take its sideways part. Its axis is
// vertical, though, and that is at its end, so the gesture goes up the chain along it.
func TestStraySidewaysSampleDoesNotHoldAGestureAtAnEdge(t *testing.T) {
	ui, outer := twoAxisFixture(t, &ScrollAreaOptions{Behavior: ScrollInstant})
	inner := &Widget{ID: "inner", Kind: ScrollAreaKind, Parent: outer.ID, Bounds: Rect{300, 300, 200, 150}, ContentWidth: 500, ContentHeight: 500, ScrollArea: &ScrollAreaOptions{Behavior: ScrollInstant, VerticalElasticity: ScrollElasticNone}}
	addWidget(t, ui, inner)
	outerX, outerY := outer.ScrollX, outer.ScrollY
	ui.Wheel(20, 20, 0, 40)
	if inner.ScrollY != 40 {
		t.Fatalf("the inner area did not take the wheel: %g", inner.ScrollY)
	}
	if err := ui.ScrollTo(inner.ID, 100, 350); err != nil {
		t.Fatal(err)
	}
	ui.StepScroll(scrollWheelIdle + .01)
	ui.Wheel(20, 20, 8, 40) // (vertical, at the inner area's end, with room sideways)
	if outer.ScrollX != outerX || inner.ScrollX != 100 {
		t.Fatalf("the sideways part moved something: outer %g, inner %g", outer.ScrollX, inner.ScrollX)
	}
	if outer.ScrollY <= outerY {
		t.Fatalf("the vertical part did not reach the outer area: %g", outer.ScrollY)
	}
}

func TestOneAxisAreaIsUnchanged(t *testing.T) {
	ui, w := scrollFixture(t, nil)
	ui.Viewport = w.Bounds
	swipe(ui, ScrollBegin, 0, 0, false)
	swipe(ui, ScrollUpdate, 40, 30, false) // (a sideways latch would throw the 30 away)
	swipe(ui, ScrollUpdate, 40, 30, false)
	wantOffset(t, w, 0, 60)
}

func TestFreeAxesAreaMovesDiagonally(t *testing.T) {
	ui, w := twoAxisFixture(t, &ScrollAreaOptions{FreeAxes: true})
	swipe(ui, ScrollBegin, 0, 0, false)
	swipe(ui, ScrollUpdate, 10, 40, false)
	swipe(ui, ScrollUpdate, 40, 10, false)
	wantOffset(t, w, 350, 350)
}

func TestPanZoomKeepsDiagonalGestures(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 400, H: 300}
	canvas, err := ui.AddPanZoom(PanZoomOptions{ID: "canvas", Bounds: Rect{W: 400, H: 300}})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	canvas.SetViewport(flow.Viewport{Zoom: 1})
	swipe(ui, ScrollBegin, 0, 0, false)
	swipe(ui, ScrollUpdate, 10, 40, false)
	swipe(ui, ScrollUpdate, 40, 10, false)
	if v := canvas.Viewport(); v.X != -50 || v.Y != -50 {
		t.Fatalf("the canvas took only part of a diagonal gesture: %+v", v)
	}
}

func TestEmbeddedSurfaceGetsTheGestureAsItIs(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 400, H: 300}
	var got [2]float64
	surface := idNewEmbeddedSurface("surface", EmbeddedSurfaceProps{Wheel: func(_, _, dx, dy float64) bool {
		got[0], got[1] = got[0]+dx, got[1]+dy
		return true
	}}).Widget
	surface.Bounds = Rect{W: 400, H: 300}
	addWidget(t, ui, surface)
	swipe(ui, ScrollBegin, 0, 0, false)
	swipe(ui, ScrollUpdate, 10, 40, false)
	if got != [2]float64{10, 40} {
		t.Fatalf("%v", got)
	}
}

type wheelElement struct{ dx, dy []float64 }

func (e *wheelElement) Measure(ElementConstraints) ElementSize { return ElementSize{200, 100} }
func (e *wheelElement) Layout(ElementSize)                     {}
func (e *wheelElement) Paint(*Renderer, CustomPaintContext)    {}
func (e *wheelElement) HandleEvent(_ CustomElementContext, event CustomElementEvent) bool {
	if event.Kind != CustomWheel {
		return false
	}
	e.dx, e.dy = append(e.dx, event.DeltaX), append(e.dy, event.DeltaY)
	return true
}

func TestCustomElementKeepsItsWheelAxisOnRequest(t *testing.T) {
	for _, keep := range []bool{false, true} {
		ui := NewUI()
		ui.Viewport = Rect{W: 400, H: 300}
		element := &wheelElement{}
		if err := ui.AddTree(idNewCustomElement("element", element, CustomElementOptions{KeepWheelAxis: keep})); err != nil {
			t.Fatal(err)
		}
		if err := ui.Layout(ui.Viewport); err != nil {
			t.Fatal(err)
		}
		swipe(ui, ScrollBegin, 0, 0, false)
		swipe(ui, ScrollUpdate, 40, 10, false)
		swipe(ui, ScrollUpdate, 10, 40, false)
		if len(element.dx) != 2 {
			t.Fatalf("keep %v: %v %v", keep, element.dx, element.dy)
		}
		if keep && (element.dy[0] != 0 || element.dy[1] != 0 || element.dx[1] != 10) {
			t.Fatalf("kept: %v %v", element.dx, element.dy)
		}
		if !keep && (element.dy[0] != 10 || element.dy[1] != 40) {
			t.Fatalf("free: %v %v", element.dx, element.dy)
		}
	}
}
