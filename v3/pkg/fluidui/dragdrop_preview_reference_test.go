//go:build reference && (linux || darwin || windows)

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package fluidui

import (
	"bytes"
	"image/color"
	"math"
	"testing"
)

func TestDragBoundsPreservesFullCardAndPainterClip(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		ui := NewUI()
		half := .5
		bounds := Rect{32, 8, 120, 104}
		event := DragEvent{Source: "card", X: 160, Y: 8, DataType: "card"}
		painted := false
		addWidget(t, ui, &Widget{
			ID: "card", Kind: CustomKind, Bounds: Rect{0, 0, 120, 104}, DragOpacity: &half,
			DragBounds: func(got DragEvent) Rect {
				if got.Source != event.Source || got.X != event.X || got.Y != event.Y || got.DataType != event.DataType {
					t.Fatalf("bounds callback received %+v, want %+v", got, event)
				}
				return bounds
			},
			DragPaint: func(r *Renderer, b Rect) {
				painted = true
				if b != bounds {
					t.Fatalf("painter bounds = %+v, want %+v", b, bounds)
				}
				// A sortable sidebar can impose a stricter viewport boundary,
				// even when its full-size preview extends beyond that boundary.
				r.clip(Rect{0, 0, 110, 128}, 0, func() {
					r.Fill(b.Inset(-20), 0, color.NRGBA{R: 255, A: 255})
					r.Fill(b, 0, color.NRGBA{B: 255, A: 255})
				})
			},
		})
		ui.drag = &dragSession{active: true, event: event}
		ui.drawDrag(r)
		if !painted {
			t.Fatal("custom preview was not painted")
		}
		// The bottom of the card survives the preview clip, and overlapping
		// primitives receive opacity as one group.
		wantOpacityPixel(t, r, 60, 96, color.RGBA{128, 128, 255, 255})
		wantOpacityPixel(t, r, 27, 96, color.RGBA{255, 128, 128, 255})
		wantOpacityPixel(t, r, 20, 96, color.RGBA{255, 128, 128, 255})
		wantOpacityPixel(t, r, 130, 96, color.RGBA{255, 255, 255, 255})
	})
}

func TestDragBoundsRejectsInvalidGeometry(t *testing.T) {
	for _, tc := range []struct {
		name   string
		bounds Rect
	}{
		{"zero-width", Rect{20, 20, 0, 80}},
		{"zero-height", Rect{20, 20, 80, 0}},
		{"negative-width", Rect{20, 20, -1, 80}},
		{"negative-height", Rect{20, 20, 80, -1}},
		{"nan-x", Rect{math.NaN(), 20, 80, 80}},
		{"nan-y", Rect{20, math.NaN(), 80, 80}},
		{"nan-width", Rect{20, 20, math.NaN(), 80}},
		{"nan-height", Rect{20, 20, 80, math.NaN()}},
		{"infinite-x", Rect{math.Inf(1), 20, 80, 80}},
		{"infinite-y", Rect{20, math.Inf(-1), 80, 80}},
		{"infinite-width", Rect{20, 20, math.Inf(1), 80}},
		{"infinite-height", Rect{20, 20, 80, math.Inf(1)}},
		{"overflow-right", Rect{math.MaxFloat64, 20, math.MaxFloat64, 80}},
		{"overflow-bottom", Rect{20, math.MaxFloat64, 80, math.MaxFloat64}},
		{"native-coordinate-overflow", Rect{math.MaxFloat32 * 2, 20, 80, 80}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opacityBackends(t, func(t *testing.T, r *Renderer) {
				ui := NewUI()
				before := r.Image()
				addWidget(t, ui, &Widget{
					ID: "card", Kind: CustomKind, Bounds: Rect{0, 0, 120, 104},
					DragBounds: func(DragEvent) Rect { return tc.bounds },
					DragPaint: func(*Renderer, Rect) {
						t.Error("invalid preview reached the painter")
					},
				})
				ui.drag = &dragSession{active: true, event: DragEvent{Source: "card", X: 20, Y: 20}}
				ui.drawDrag(r)
				if !bytes.Equal(before.Pix, r.Image().Pix) {
					t.Fatal("invalid preview changed the image")
				}
			})
		})
	}
}

func TestDragBoundsNilPreservesDefaultPreview(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		for _, tc := range []struct {
			name  string
			width float64
			want  float64
		}{
			{"minimum", 40, 100}, {"source-width", 160, 160}, {"maximum", 300, 240},
		} {
			t.Run(tc.name, func(t *testing.T) {
				r.Clear()
				ui := NewUI()
				addWidget(t, ui, &Widget{ID: "card", Kind: CustomKind, Text: "Study", Bounds: Rect{0, 0, tc.width, 104}})
				ui.drag = &dragSession{active: true, event: DragEvent{Source: "card", X: 8, Y: 12}}
				ui.drawDrag(r)
				got := r.Image()
				r.Clear()
				bounds := Rect{20, 24, tc.want, 36}
				r.clip(bounds.Inset(-8), 0, func() {
					r.WithOpacity(.65, func() {
						r.Button(bounds, "Study", Outline, State{})
					})
				})
				if !bytes.Equal(got.Pix, r.Image().Pix) {
					t.Fatal("default label preview changed")
				}
			})
		}
	})
}

func TestDragWithinClipsGhostAndHighlightToVisibleContainer(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		ui, _ := constrainedDragFixture(t)
		one := 1.
		source := ui.byID["card"]
		source.DragOpacity = &one
		source.DragBounds = func(DragEvent) Rect { return Rect{0, 0, 200, 128} }
		source.DragPaint = func(r *Renderer, b Rect) { r.Fill(b, 0, color.NRGBA{B: 255, A: 255}) }
		event := DragEvent{Source: "card", Target: "inside", Accepted: true, X: 30, Y: 85}
		ui.drag = &dragSession{active: true, event: event}
		ui.drawDrag(r)
		wantOpacityPixel(t, r, 30, 85, color.RGBA{0, 0, 255, 255})
		wantOpacityPixel(t, r, 30, 110, color.RGBA{255, 255, 255, 255})
		wantOpacityPixel(t, r, 130, 85, color.RGBA{255, 255, 255, 255})
		// Keyboard dragging has only a highlight; deliberately oversize its
		// target to verify confinement independently of the ghost.
		r.Clear()
		ui.drag.keyboard = true
		ui.byID["inside"].Bounds = Rect{0, 0, 180, 120}
		ui.drawDrag(r)
		if got := r.Image().RGBAAt(30, 85); got.R == 255 && got.G == 255 && got.B == 255 {
			t.Fatal("visible drop highlight disappeared")
		}
		wantOpacityPixel(t, r, 30, 110, color.RGBA{255, 255, 255, 255})
		wantOpacityPixel(t, r, 130, 85, color.RGBA{255, 255, 255, 255})
	})
}

func TestDragWithinMissingOrHiddenContainerSuppressesDrag(t *testing.T) {
	for _, missing := range []bool{false, true} {
		opacityBackends(t, func(t *testing.T, r *Renderer) {
			ui, _ := constrainedDragFixture(t)
			if missing {
				ui.byID["card"].DragWithin = "missing"
			} else {
				ui.byID["sidebar"].Hidden = true
			}
			ui.byID["card"].DragPaint = func(*Renderer, Rect) { t.Error("unavailable container painted a ghost") }
			event := DragEvent{Source: "card", Target: "inside", DataType: "card", Accepted: true, X: 30, Y: 85}
			ui.drag = &dragSession{active: true, event: event}
			before := r.Image()
			ui.drawDrag(r)
			if !bytes.Equal(before.Pix, r.Image().Pix) || ui.dropTarget(event) != nil || ui.acceptsDrop(ui.byID["inside"], event) {
				t.Fatal("unavailable drag container allowed painting or a drop")
			}
		})
	}
}
