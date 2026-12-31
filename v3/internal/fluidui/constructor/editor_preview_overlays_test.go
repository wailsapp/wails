package constructor

import (
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

// Preview shows a view's dialog and sheet over the window it shows, not over the
// editor: the dialog centres in the window and the sheet stands at the window's right
// edge, its height the window's. Back in the design they are cards to edit again, and
// the editor's own dialogs still cover the editor.
func TestPreviewShowsDialogsAndSheetsOverItsWindow(t *testing.T) {
	e, _ := openPreviewTasks(t, func(views string) {
		replaceIn(t, filepath.Join(views, "tasks"+viewdoc.ViewFileSuffix), `{"id": "history", "type": "data-source"`,
			`{"id": "ask", "type": "dialog", "props": {"title": "Sure?", "open": true}, "children": [{"id": "ask_text", "type": "text", "props": {"text": "Really?"}}]},
        {"id": "side", "type": "sheet", "props": {"title": "Filters", "open": true, "side": "right"}, "children": [{"id": "side_text", "type": "text", "props": {"text": "Pick"}}]},
        {"id": "history", "type": "data-source"`)
	})
	e.Tick()
	window, ok := e.UI.Bounds(e.canvasRoot)
	if !ok {
		t.Fatal("the canvas shows no window")
	}
	within := func(name string, b fluidui.Rect) {
		t.Helper()
		if b.W <= 0 || b.X < window.X-0.5 || b.Y < window.Y-0.5 || b.X+b.W > window.X+window.W+0.5 || b.Y+b.H > window.Y+window.H+0.5 {
			t.Fatalf("the %s is at %+v, outside the window at %+v", name, b, window)
		}
	}
	ask, _ := e.UI.Bounds(viewdoc.WidgetID("ask"))
	within("dialog", ask)
	if centre, middle := ask.X+ask.W/2, window.X+window.W/2; centre < middle-1 || centre > middle+1 {
		t.Fatalf("the dialog's centre is at %.1f, the window's at %.1f", centre, middle)
	}
	side, _ := e.UI.Bounds(viewdoc.WidgetID("side"))
	within("sheet", side)
	if right := window.X + window.W; side.X+side.W < right-1 || side.H < window.H-1 {
		t.Fatalf("the sheet is at %+v, not at the right edge of the window at %+v", side, window)
	}
	// Zoomed out and moved, the canvas takes its window's dialog with it.
	e.canvas.SetViewport(flow.Viewport{X: 160, Y: 40, Zoom: 0.75})
	e.Tick()
	window, _ = e.UI.Bounds(e.canvasRoot)
	ask, _ = e.UI.Bounds(viewdoc.WidgetID("ask"))
	within("dialog, zoomed out", ask)
	if area, ok := e.previewModalArea(e.widgets["editor:project-dialog"]); ok {
		t.Fatalf("the editor's own dialog is kept to %+v", area)
	}

	pressWidget(t, e, "editor:preview")
	if _, ok := e.previewModalArea(e.canvasNodes[viewdoc.WidgetID("ask")]); ok {
		t.Fatal("the design's dialog is kept to the window, as Preview's is")
	}
}
