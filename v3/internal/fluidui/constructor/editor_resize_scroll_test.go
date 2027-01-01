package constructor

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestResizeHandlesStayOnTheSelectionWhileTheCanvasScrolls scrolls the design and pans the
// canvas with a look that eases what a layout moves. The handles are on the outline in
// every frame, not sliding after it, and nothing else on the canvas slides either.
func TestResizeHandlesStayOnTheSelectionWhileTheCanvasScrolls(t *testing.T) {
	e := editorFixture(t)
	if err := e.Layout(fluidui.Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	e.UI.Motion = fluidui.DefaultMotion()
	e.Tick()
	id := e.Document.CurrentWindow().Root.Children[0].ID
	e.selectNodeWithModifiers(id, fluidui.Modifiers{})
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	view, ok := e.UI.Bounds(canvasScroll)
	if !ok {
		t.Fatal("no canvas")
	}
	before := e.selectionBox(id)
	for step := 0; step < 6; step++ {
		// A frame, in the order the window has one.
		e.UI.HandleScroll(fluidui.ScrollInput{X: view.X + view.W/2, Y: view.Y + view.H/2, DeltaY: 30, Precise: true})
		e.Tick()
		if err := e.UI.Layout(e.bounds); err != nil {
			t.Fatal(err)
		}
		e.UI.AnimationTime += 1. / 60
		e.UI.StepEffects()
		box := e.selectionBox(id)
		handle, ok := e.UI.Bounds("design-resize:se")
		if !ok {
			t.Fatal("no handle")
		}
		if want := handleBox(box, 1, 1); handle != want {
			t.Fatalf("step %d: the handle is at %+v and the selection's corner at %+v", step, handle, want)
		}
	}
	if after := e.selectionBox(id); after == before {
		t.Fatalf("the design did not scroll: the selection stayed at %+v", after)
	}
	// And the canvas itself panned under it.
	for step := 0; step < 6; step++ {
		view := e.canvas.Viewport()
		view.X, view.Y = view.X+7, view.Y-11
		e.canvas.SetViewport(view)
		e.Tick()
		if err := e.UI.Layout(e.bounds); err != nil {
			t.Fatal(err)
		}
		e.UI.AnimationTime += 1. / 60
		e.UI.StepEffects()
		if handle, _ := e.UI.Bounds("design-resize:se"); handle != handleBox(e.selectionBox(id), 1, 1) {
			t.Fatalf("pan %d: the handle is at %+v and the selection's corner at %+v", step, handle, handleBox(e.selectionBox(id), 1, 1))
		}
		name := windowEdgeID("e")
		mark, _ := e.UI.Bounds(name)
		// Gone under the panels, it is neither drawn nor hit.
		if w, _ := e.UI.Lookup(name); !w.Hidden && w.Bounds.W > 0 && mark != w.Bounds {
			t.Fatalf("pan %d: %s is shown at %+v on its way to %+v", step, name, mark, w.Bounds)
		}
	}
}
