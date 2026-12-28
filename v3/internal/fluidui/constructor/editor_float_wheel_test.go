package constructor

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The wheel over a floating Inspector moved the canvas underneath, and the Inspector's
// list did not scroll.
func TestTheWheelOverAFloatingPanelIsThePanels(t *testing.T) {
	f := tourFixture(t)
	e := f.e
	canvas := editorBounds(t, e, e.Workspace.ContentID("canvas"))
	if err := e.Workspace.Float("inspector", fluidui.Rect{W: 320, H: 260}); err != nil {
		t.Fatal(err)
	}
	f.settle(t)
	origin := e.Workspace.Floats()["inspector"]
	if err := e.Workspace.Float("inspector", fluidui.Rect{X: canvas.X - origin.X + 100, Y: canvas.Y - origin.Y + 80, W: 320, H: 260}); err != nil {
		t.Fatal(err)
	}
	f.settle(t)
	frame := e.Workspace.Floats()["inspector"]
	if !canvas.Contains(frame.X+frame.W/2, frame.Y+frame.H/2) {
		t.Fatalf("the float at %v is not over the canvas at %v", frame, canvas)
	}
	zoom, before := e.zoom, e.canvas.Viewport()
	x, y := frame.X+frame.W/2, frame.Y+frame.H*.7
	for range 3 {
		e.UI.Wheel(x, y, 0, 120)
		for range 60 {
			e.UI.StepScroll(1. / 60)
		}
		f.settle(t)
	}
	if e.zoom != zoom || e.canvas.Viewport() != before {
		t.Fatalf("the canvas moved under the panel: zoom %v→%v, %+v→%+v", zoom, e.zoom, before, e.canvas.Viewport())
	}
}

// The wheel over a component in the design moves the canvas, as it does beside one.
func TestTheWheelOverAComponentMovesTheCanvas(t *testing.T) {
	f := tourFixture(t)
	e := f.e
	f.settle(t)
	var hit fluidui.Rect
	for _, w := range e.UI.Inspect() {
		if len(w.ID) > len("design-hit:") && w.ID[:len("design-hit:")] == "design-hit:" && w.Bounds.W > 20 && w.Bounds.H > 10 {
			hit = w.Bounds
			break
		}
	}
	if hit.W == 0 {
		t.Fatal("nothing on the canvas to point at")
	}
	before := e.canvas.Viewport()
	e.UI.Wheel(hit.X+hit.W/2, hit.Y+hit.H/2, 40, 0)
	f.settle(t)
	if after := e.canvas.Viewport(); after.X != before.X-40 {
		t.Fatalf("the canvas did not move: %+v→%+v", before, after)
	}
}
