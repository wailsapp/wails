package constructor

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// Preview shows a view's dialogs and sheets over the window it shows, as the built
// app shows them over its own: a dialog centres in the window, a sheet slides in from
// the window's edge, and the dimmed backdrop covers the window and not the editor's
// panels. A modal elsewhere in the editor, its own dialogs, covers the editor.

// previewModalArea is where a modal panel of the window Preview shows lays itself
// out: the window's bounds on the canvas, as much of it as is in view, as the last
// layout left them. See tickPreviewOverlays.
func (e *Editor) previewModalArea(w *fluidui.Widget) (fluidui.Rect, bool) {
	if !e.Preview || w == nil || e.previewRun == nil || e.canvasNodes[w.ID] == nil {
		return fluidui.Rect{}, false
	}
	area := e.previewRun.area
	return area, area.W >= 120 && area.H >= 80
}

// previewWindowArea is where the window Preview shows is now.
func (e *Editor) previewWindowArea() fluidui.Rect {
	if e.canvasRoot == "" {
		return fluidui.Rect{}
	}
	root, ok := e.UI.Bounds(e.canvasRoot)
	if !ok {
		return fluidui.Rect{}
	}
	if view, ok := e.UI.Bounds(canvasScroll); ok {
		root = intersection(root, view)
	}
	return root
}

// tickPreviewOverlays keeps the area Preview's modals lay out in where the window
// ended up after a layout, which places the canvas after it has laid out the
// window's modals, and reports whether that moved it, for another layout.
func (e *Editor) tickPreviewOverlays() bool {
	s := e.previewRun
	if !e.Preview || s == nil {
		return false
	}
	area := e.previewWindowArea()
	if area == s.area {
		return false
	}
	s.area = area
	return true
}
