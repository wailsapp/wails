package constructor

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Dragging the divider beside the code, each frame's layout keeps the text to the panel's
// right edge, without waiting for the editor's next tick.
func TestTheCodeKeepsToThePanelWhileADividerIsDragged(t *testing.T) {
	e, _ := treeFixture(t)
	e.code.moveTo = "settings.json"
	e.Tick()
	start, ok := e.Workspace.ContentBounds(codePanelID)
	if !ok {
		t.Fatal("no code panel")
	}
	viewport := e.UI.Viewport
	// The divider is in the gap left of the panel.
	grabbed := false
	y := start.Y + start.H/2
	for x := start.X - 1; x > start.X-24 && !grabbed; x-- {
		e.UI.PointerMove(x, y)
		e.UI.PointerDown(x, y)
		e.UI.PointerMove(x+30, y)
		if e.reportLayout(t, viewport); func() bool { b, _ := e.Workspace.ContentBounds(codePanelID); return b.X != start.X }() {
			grabbed = true
			for step := 1; step <= 8; step++ {
				e.UI.PointerMove(x+30+float64(step*7), y)
				e.reportLayout(t, viewport)
				panel, _ := e.Workspace.ContentBounds(codePanelID)
				source, _ := e.UI.Bounds(codeSource)
				if got, want := source.X+source.W, panel.X+panel.W-10; abs(got-want) > .5 {
					t.Fatalf("step %d: the text ends at %v, the panel's edge less its inset at %v", step, got, want)
				}
				if abs(source.X-(panel.X+10)) > .5 {
					t.Fatalf("step %d: the text starts at %v, not %v", step, source.X, panel.X+10)
				}
			}
		}
		e.UI.PointerUp(x, y)
		e.Tick()
	}
	if !grabbed {
		t.Fatal("found no divider to drag")
	}
}

func (e *Editor) reportLayout(t *testing.T, viewport fluidui.Rect) {
	t.Helper()
	if err := e.UI.Layout(viewport); err != nil {
		t.Fatal(err)
	}
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// The same for the canvas, dragging the divider between the library and it.
func TestTheCanvasKeepsToItsPanelWhileADividerIsDragged(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1280, H: 800})
	e.ShowStage(stageDesign)
	e.Tick()
	start, ok := e.Workspace.ContentBounds("canvas")
	if !ok {
		t.Fatal("no canvas panel")
	}
	viewport := e.UI.Viewport
	y := start.Y + start.H/2
	for x := start.X - 1; x > start.X-24; x-- {
		e.UI.PointerMove(x, y)
		e.UI.PointerDown(x, y)
		e.UI.PointerMove(x+30, y)
		e.reportLayout(t, viewport)
		if b, _ := e.Workspace.ContentBounds("canvas"); b.X == start.X {
			e.UI.PointerUp(x, y)
			e.Tick()
			continue
		}
		for step := 1; step <= 6; step++ {
			e.UI.PointerMove(x+30+float64(step*9), y)
			e.reportLayout(t, viewport)
			panel, _ := e.Workspace.ContentBounds("canvas")
			back, _ := e.UI.Bounds(canvasBackground)
			if abs(back.W-panel.W) > .5 || abs(back.X-panel.X) > .5 {
				t.Fatalf("step %d: the canvas is %+v in a panel at %+v", step, back, panel)
			}
		}
		e.UI.PointerUp(x, y)
		return
	}
	t.Fatal("found no divider to drag")
}
