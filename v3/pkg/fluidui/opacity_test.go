//go:build linux || darwin || windows

package fluidui

import (
	"image/color"
	"math"
	"testing"
)

func opacityBackends(t *testing.T, test func(*testing.T, *Renderer)) {
	t.Helper()
	for _, backend := range []string{"cairo", "skia"} {
		t.Run(backend, func(t *testing.T) {
			var r *Renderer
			if backend == "skia" {
				r = testSkiaRenderer(t, 224, 128)
			} else {
				var err error
				r, err = NewRenderer(224, 128, 1, NeutralLight())
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(r.Close)
				r.Clear()
			}
			test(t, r)
		})
	}
}

func wantOpacityPixel(t *testing.T, r *Renderer, x, y int, want color.RGBA) {
	t.Helper()
	got := r.Image().RGBAAt(x, y)
	// The Skia raster compositor can differ by two bytes from ideal float
	// source-over math; Cairo stays within one byte. This still catches alpha
	// being applied separately to overlapping draws instead of once per group.
	for i, channel := range [][2]uint8{{got.R, want.R}, {got.G, want.G}, {got.B, want.B}, {got.A, want.A}} {
		if math.Abs(float64(channel[0])-float64(channel[1])) > 2 {
			t.Fatalf("pixel (%d,%d), channel %d: got %v, want %v", x, y, i, got, want)
		}
	}
}

func TestOpacityCompositesOverlappingPrimitivesOnce(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		r.WithOpacity(.5, func() {
			r.Fill(Rect{8, 8, 40, 32}, 0, color.NRGBA{R: 255, A: 255})
			r.Fill(Rect{24, 8, 40, 32}, 0, color.NRGBA{B: 255, A: 255})
		})
		wantOpacityPixel(t, r, 12, 20, color.RGBA{255, 128, 128, 255})
		wantOpacityPixel(t, r, 30, 20, color.RGBA{128, 128, 255, 255})
		wantOpacityPixel(t, r, 60, 20, color.RGBA{128, 128, 255, 255})
		wantOpacityPixel(t, r, 70, 20, color.RGBA{255, 255, 255, 255})
	})
}

func TestOpacityClampsAndRestoresExistingClip(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		for _, tc := range []struct {
			name  string
			alpha float64
			paint bool
		}{
			{"zero", 0, false}, {"negative", -1, false},
			{"one", 1, true}, {"above-one", 2, true},
			{"nan", math.NaN(), true}, {"positive-infinity", math.Inf(1), true},
			{"negative-infinity", math.Inf(-1), false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				r.Clear()
				painted := false
				r.WithOpacity(tc.alpha, func() {
					painted = true
					r.Fill(Rect{0, 0, 32, 32}, 0, color.NRGBA{B: 255, A: 255})
				})
				if painted != tc.paint {
					t.Fatalf("draw callback called = %t, want %t", painted, tc.paint)
				}
				want := color.RGBA{255, 255, 255, 255}
				if tc.paint {
					want = color.RGBA{0, 0, 255, 255}
				}
				wantOpacityPixel(t, r, 16, 16, want)
			})
		}
		r.Clear()
		r.clip(Rect{10, 10, 20, 20}, 0, func() {
			r.WithOpacity(.5, func() {
				r.Fill(Rect{0, 0, 60, 60}, 0, color.NRGBA{B: 255, A: 255})
			})
		})
		wantOpacityPixel(t, r, 20, 20, color.RGBA{128, 128, 255, 255})
		wantOpacityPixel(t, r, 40, 20, color.RGBA{255, 255, 255, 255})
		r.Fill(Rect{40, 10, 10, 10}, 0, color.NRGBA{R: 255, A: 255})
		wantOpacityPixel(t, r, 45, 15, color.RGBA{255, 0, 0, 255})
	})
}

func TestWidgetOpacityCompositesDescendantsAndPreservesOverflow(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		ui := NewUI()
		half, zero := .5, 0.0
		addWidget(t, ui, &Widget{ID: "parent", Kind: FlexKind, Bounds: Rect{8, 8, 40, 40}, Opacity: &half})
		addWidget(t, ui, &Widget{ID: "red", Parent: "parent", Kind: CustomKind, Bounds: Rect{0, 0, 64, 40}, Paint: func(r *Renderer, b Rect) {
			r.Fill(b, 0, color.NRGBA{R: 255, A: 255})
		}})
		addWidget(t, ui, &Widget{ID: "nested", Parent: "parent", Kind: FlexKind, Bounds: Rect{0, 0, 20, 40}, Opacity: &half})
		addWidget(t, ui, &Widget{ID: "blue", Parent: "nested", Kind: CustomKind, Bounds: Rect{0, 0, 20, 40}, Paint: func(r *Renderer, b Rect) {
			r.Fill(b, 0, color.NRGBA{B: 255, A: 255})
		}})
		addWidget(t, ui, &Widget{ID: "transparent", Kind: CustomKind, Bounds: Rect{80, 8, 20, 20}, Opacity: &zero, Paint: func(r *Renderer, b Rect) {
			t.Error("zero-opacity widget painted")
		}})
		addWidget(t, ui, &Widget{ID: "default", Kind: CustomKind, Bounds: Rect{112, 8, 20, 20}, Paint: func(r *Renderer, b Rect) {
			r.Fill(b, 0, color.NRGBA{R: 255, A: 255})
		}})
		// Exercise painting independently of the flex layout's automatic sizes.
		ui.drawTree(r, "")
		wantOpacityPixel(t, r, 16, 20, color.RGBA{191, 128, 191, 255})
		wantOpacityPixel(t, r, 40, 20, color.RGBA{255, 128, 128, 255})
		wantOpacityPixel(t, r, 64, 20, color.RGBA{255, 128, 128, 255})
		wantOpacityPixel(t, r, 88, 16, color.RGBA{255, 255, 255, 255})
		wantOpacityPixel(t, r, 120, 16, color.RGBA{255, 0, 0, 255})
	})
}

func TestDragCustomPreviewUsesGroupOpacityAndClearsOnCancel(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		ui := NewUI()
		half := .5
		addWidget(t, ui, &Widget{ID: "source", Kind: CustomKind, Bounds: Rect{8, 8, 48, 24}, Draggable: true, DragOpacity: &half, Paint: func(r *Renderer, b Rect) {
			r.Fill(b, 0, color.NRGBA{R: 255, A: 255})
		}, DragPaint: func(r *Renderer, b Rect) {
			r.Fill(b, 0, color.NRGBA{R: 255, A: 255})
			r.Fill(b, 0, color.NRGBA{B: 255, A: 255})
		}})
		ui.PointerDown(12, 12)
		ui.PointerMove(80, 24)
		if _, active := ui.DragState(); !active {
			t.Fatal("pointer movement did not start a drag")
		}
		ui.Draw(r)
		wantOpacityPixel(t, r, 100, 44, color.RGBA{128, 128, 255, 255})
		wantOpacityPixel(t, r, 210, 44, color.RGBA{255, 255, 255, 255})
		ui.CancelDrag()
		r.Clear()
		ui.Draw(r)
		wantOpacityPixel(t, r, 100, 44, color.RGBA{255, 255, 255, 255})
		wantOpacityPixel(t, r, 16, 16, color.RGBA{255, 0, 0, 255})
	})
}
