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
