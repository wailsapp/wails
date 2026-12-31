package fluidui

import "testing"

// A UI's ModalArea keeps a modal panel within an area of the viewport, as an editor
// keeps a previewed window's dialogs and sheets over that window: a sheet stands at
// the area's edge and a dialog centres in it, and a panel it reports false for keeps
// the whole viewport.
func TestAModalAreaKeepsAPanelWithinIt(t *testing.T) {
	ui := NewUI()
	area := Rect{X: 300, Y: 200, W: 600, H: 400}
	ui.ModalArea = func(w *Widget) (Rect, bool) { return area, w.ID != "own" }
	addWidget(t, ui, &Widget{ID: "sheet", Kind: SheetKind, Text: "Filters", Open: true, Sheet: &SheetOptions{Side: SheetRight, Extent: 200}})
	addWidget(t, ui, &Widget{ID: "own", Kind: SheetKind, Text: "Settings", Open: true, Sheet: &SheetOptions{Side: SheetRight, Extent: 200}})
	if err := ui.Layout(Rect{W: 1400, H: 900}); err != nil {
		t.Fatal(err)
	}
	if got, want := mustBounds(t, ui, "sheet"), (Rect{X: 700, Y: 200, W: 200, H: 400}); got != want {
		t.Fatalf("the sheet is at %+v, not at the area's right edge, %+v", got, want)
	}
	if got, want := mustBounds(t, ui, "own"), (Rect{X: 1200, Y: 0, W: 200, H: 900}); got != want {
		t.Fatalf("a sheet kept to the viewport is at %+v, not %+v", got, want)
	}
	if got := ui.modalViewport(nil, ui.byID["sheet"]); got != area {
		t.Fatalf("the sheet dims %+v, not its area", got)
	}
}

func mustBounds(t *testing.T, ui *UI, id string) Rect {
	t.Helper()
	b, ok := ui.Bounds(id)
	if !ok {
		t.Fatalf("no bounds for %s", id)
	}
	return b
}
