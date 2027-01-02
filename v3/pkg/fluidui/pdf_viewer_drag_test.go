package fluidui

import "testing"

// TestPDFPageDragScrolls holds that a mouse drag on the page surface moves the
// page with the pointer and stops at its edges, and that a finger, which the
// scroll area already follows, does not move it twice.
func TestPDFPageDragScrolls(t *testing.T) {
	provider := newHeldPDFProvider(t)
	p := NewPDFViewer("pdf", PDFViewerProps{Provider: provider, Zoom: 2})
	finishPDFRequest(t, p, pdfRequest(t, provider.renders), nil)
	ui := NewUI()
	if err := ui.AddTree(p.Element); err != nil {
		t.Fatal(err)
	}
	// The held provider's page is tiny: give the surface a large one.
	p.pageWidget.Bounds = Rect{W: 1200, H: 1600}
	p.surface.ContentWidth, p.surface.ContentHeight = 1200, 1600
	if err := ui.Layout(Rect{W: 700, H: 500}); err != nil {
		t.Fatal(err)
	}
	b := ui.worldBounds(p.surface)
	x, y := b.X+b.W/2, b.Y+b.H/2
	drag := func(down, move, up func(float64, float64), dx, dy, wantX, wantY float64) {
		t.Helper()
		down(x, y)
		for i := 1; i <= 4; i++ {
			move(x+dx*float64(i)/4, y+dy*float64(i)/4)
		}
		up(x+dx, y+dy)
		if p.surface.ScrollX != wantX || p.surface.ScrollY != wantY {
			t.Fatalf("after a drag of %v,%v the offset is %v,%v, want %v,%v", dx, dy, p.surface.ScrollX, p.surface.ScrollY, wantX, wantY)
		}
		if p.dragging {
			t.Fatal("released drag is still dragging")
		}
	}
	ui.PointerMove(x, y)
	if got := ui.Cursor(); got != CursorGrab {
		t.Fatalf("cursor over a page that scrolls is %v, want grab", got)
	}
	drag(ui.PointerDown, ui.PointerMove, ui.PointerUp, -60, -90, 60, 90)
	drag(ui.PointerDown, ui.PointerMove, ui.PointerUp, 20, 30, 40, 60)
	drag(ui.PointerDown, ui.PointerMove, ui.PointerUp, 500, 500, 0, 0)
	drag(ui.TouchDown, ui.TouchMove, ui.TouchUp, 0, -90, 0, 90)
}
