package constructor

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

func TestTheCanvasStaysPutWhenTheDesignChanges(t *testing.T) {
	e := editorFixture(t)
	if err := e.Layout(fluidui.Rect{W: 1000, H: 520}); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	window := e.Document.CurrentWindow()
	// The page is what is selected, and it is taller than the view.
	e.selectNode(window.Root.ID)
	if err := e.Document.SetWindowSize(window.ID, "Resize window", window.Width, 800); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	e.canvas.SetViewport(flow.Viewport{X: 12, Y: -60, Zoom: 1})
	before := e.canvas.Viewport()
	window = e.Document.CurrentWindow()
	if err := e.Document.SetWindowSize(window.ID, "Resize window", window.Width, 840); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if after := e.canvas.Viewport(); after != before {
		t.Fatalf("the canvas moved from %+v to %+v", before, after)
	}
}
