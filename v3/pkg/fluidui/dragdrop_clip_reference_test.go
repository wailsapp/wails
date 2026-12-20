//go:build reference && (linux || darwin || windows)

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package fluidui

import (
	"testing"
)

func TestDragHighlightEscapesAncestorScrollClipThroughPortal(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		ui := NewUI()
		addWidget(t, ui, &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{0, 0, 40, 40}})
		addWidget(t, ui, &Widget{ID: "popup", Parent: "scroll", Kind: PopoverKind, Bounds: Rect{50, 0, 160, 100}, Open: true})
		addWidget(t, ui, &Widget{ID: "target", Parent: "popup", Kind: CustomKind, Bounds: Rect{10, 10, 120, 60}, DropTypes: []string{"card"}})
		x, y := 80., 30.
		if !ui.pointVisible(ui.byID["target"], x, y) {
			t.Fatal("fixture target should be visible outside its portal ancestor scroll area")
		}
		drawTargetHighlight(ui, r, "target")
		if got := r.Image().RGBAAt(int(x), int(y)); got.R >= 250 {
			t.Fatalf("visible portal drop target lost its highlight to ancestor clip: %v", got)
		}
	})
}

func TestDragHighlightClipsAtResizablePanelAndCarousel(t *testing.T) {
	for _, kind := range []Kind{ResizableKind, CarouselKind} {
		t.Run(string(kind), func(t *testing.T) {
			opacityBackends(t, func(t *testing.T, r *Renderer) {
				ui := NewUI()
				width := 100.
				if kind == ResizableKind {
					width = 201
				}
				group := &Widget{ID: "group", Kind: kind, Bounds: Rect{0, 0, width, 100}}
				addWidget(t, ui, group)
				addWidget(t, ui, &Widget{ID: "panel", Parent: "group", Kind: FlexKind})
				if kind == ResizableKind {
					addWidget(t, ui, &Widget{ID: "other", Parent: "group", Kind: FlexKind})
				}
				layoutAt(t, ui, 224, 128)
				// A deliberately overflowing child has a visible left part and a
				// clipped right part, for both container types.
				addWidget(t, ui, &Widget{ID: "target", Parent: "panel", Kind: CustomKind, Bounds: Rect{70, 20, 80, 40}, DropTypes: []string{"card"}})
				if ui.pointVisible(ui.byID["target"], 130, 40) {
					t.Fatal("fixture target should be clipped beyond the panel")
				}
				drawTargetHighlight(ui, r, "target")
				img := r.Image()
				if got := img.RGBAAt(80, 40); got.R >= 250 {
					t.Fatalf("visible portion lacks highlight: %v", got)
				}
				if got := img.RGBAAt(130, 40); got.R != 255 || got.G != 255 || got.B != 255 {
					t.Fatalf("drop highlight escaped its panel clip: %v", got)
				}
			})
		})
	}
}
