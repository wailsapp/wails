//go:build linux || darwin || windows

package fluidui

import (
	"fmt"
	"testing"
)

func drawTargetHighlight(ui *UI, r *Renderer, target string) {
	ui.drag = &dragSession{active: true, keyboard: true, event: DragEvent{Target: target, Accepted: true}}
	ui.drawDrag(r)
}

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

func TestDragHighlightUsesThemedAncestorClips(t *testing.T) {
	for _, base := range []float64{0, 10, 24} {
		t.Run(fmt.Sprintf("radius=%g", base), func(t *testing.T) {
			theme := NeutralLight()
			theme.Radius = base
			r, p := themeProbeRenderer(t, theme)
			ui := NewUI()
			parent := &Widget{ID: "parent", Kind: ScrollAreaKind, Bounds: Rect{20, 20, 160, 100}, Variant: Outline}
			addWidget(t, ui, parent)
			addWidget(t, ui, &Widget{ID: "target", Parent: parent.ID, Kind: CustomKind, Bounds: Rect{0, 0, 200, 200}, DropTypes: []string{"card"}})
			drawTargetHighlight(ui, r, "target")
			radius := max(0, base*.8-1)
			if got, ok := p.clips[parent.Bounds.Inset(1)]; !ok || got != radius {
				t.Fatalf("ancestor clip radius=%g present=%v, want %g", got, ok, radius)
			}
			for _, shape := range p.shapes {
				if shape.radius != base*.6 {
					t.Fatalf("drop highlight radius=%g, want %g", shape.radius, base*.6)
				}
			}
		})
	}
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
