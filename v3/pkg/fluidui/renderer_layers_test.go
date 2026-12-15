//go:build linux || darwin || windows

package fluidui

import (
	"fmt"
	"image/color"
	"math"
	"testing"
)

func layerTestRenderer(t *testing.T, backend string, width, height int, scale float64) *Renderer {
	t.Helper()
	if backend == "skia" {
		r := testSkiaRenderer(t, width, height)
		if scale != 1 {
			r.skia.Scale(scale)
			r.scale = scale
		}
		return r
	}
	r, err := NewRenderer(width, height, scale, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	r.Clear()
	return r
}

func TestRendererLayersReuseResizeAndClose(t *testing.T) {
	for _, backend := range []string{"cairo", "skia"} {
		t.Run(backend, func(t *testing.T) {
			r := layerTestRenderer(t, backend, 20, 20, 2)
			first, err := r.layer("scene", 8, 6)
			if err != nil {
				t.Fatal(err)
			}
			first.Fill(Rect{0, 0, 1, 1}, 0, color.NRGBA{R: 255, A: 255})
			if got := first.Image().RGBAAt(1, 1); got != (color.RGBA{255, 0, 0, 255}) {
				t.Fatalf("layer did not inherit physical scale: %v", got)
			}
			r.Theme, r.Font = NeutralDark(), "Test family"
			again, err := r.layer("scene", 8, 6)
			if err != nil || again != first || again.Theme != r.Theme || again.Font != r.Font {
				t.Fatalf("same-sized layer was not reused with current theme/font: %p %p %v", first, again, err)
			}
			resized, err := r.layer("scene", 10, 6)
			if err != nil || resized == first || first.open() {
				t.Fatalf("resize failed to replace/close previous layer: %v", err)
			}
			resized.Close()
			reopened, err := r.layer("scene", 10, 6)
			if err != nil || reopened == resized || !reopened.open() {
				t.Fatalf("closed cached layer was not replaced: %v", err)
			}
			nested, err := reopened.layer("nested", 2, 2)
			if err != nil {
				t.Fatal(err)
			}
			r.Close()
			r.Close()
			if reopened.open() || nested.open() || len(r.layers) != 0 {
				t.Fatal("parent close left layers open")
			}
			if _, err := r.layer("closed", 2, 2); err == nil {
				t.Fatal("closed renderer created a layer")
			}
		})
	}
}

func TestRendererLayerSamplingAndMutablePixels(t *testing.T) {
	for _, backend := range []string{"cairo", "skia"} {
		t.Run(backend, func(t *testing.T) {
			r := layerTestRenderer(t, backend, 12, 8, 1)
			source, err := r.layer("scene", 2, 1)
			if err != nil {
				t.Fatal(err)
			}
			source.Fill(Rect{0, 0, 1, 1}, 0, color.NRGBA{R: 255, A: 255})
			source.Fill(Rect{1, 0, 1, 1}, 0, color.NRGBA{B: 255, A: 255})
			if err := r.drawLayer(Rect{0, 0, 4, 4}, source, ImageFill, 0); err != nil {
				t.Fatal(err)
			}
			want := []color.RGBA{{255, 0, 0, 255}, {191, 0, 64, 255}, {64, 0, 191, 255}, {0, 0, 255, 255}}
			image := r.Image()
			for x, color := range want {
				got := image.RGBAAt(x, 2)
				if math.Abs(float64(got.R)-float64(color.R)) > 1 || math.Abs(float64(got.B)-float64(color.B)) > 1 || got.G != 0 || got.A != 255 {
					t.Errorf("bilinear sample %d = %v, want %v", x, got, color)
				}
			}
			source.Fill(Rect{0, 0, 2, 1}, 0, color.NRGBA{G: 255, A: 255})
			if err := r.drawLayer(Rect{4, 0, 4, 4}, source, ImageFill, 0); err != nil {
				t.Fatal(err)
			}
			if got := r.Image().RGBAAt(6, 2); got != (color.RGBA{0, 255, 0, 255}) {
				t.Fatalf("reused source contained stale pixels: %v", got)
			}
			if err := r.drawLayer(Rect{0, 4, 8, 4}, source, ImageContain, 2); err != nil {
				t.Fatal(err)
			}
			if got := r.Image().RGBAAt(0, 4); got.G != 255 || got.R == 0 || got.B == 0 {
				t.Fatalf("rounded clipping did not preserve background: %v", got)
			}
			// Blits must restore the caller's transform and clipping state.
			r.Fill(Rect{10, 6, 2, 2}, 0, color.NRGBA{B: 255, A: 255})
			if got := r.Image().RGBAAt(11, 7); got != (color.RGBA{0, 0, 255, 255}) {
				t.Fatalf("layer blit leaked drawing state: %v", got)
			}
		})
	}
}

func TestRendererLayerRejectsInvalidUse(t *testing.T) {
	r := layerTestRenderer(t, "cairo", 20, 20, 1)
	for _, size := range [][2]int{{0, 1}, {1, -1}, {16385, 1}} {
		if _, err := r.layer("invalid", size[0], size[1]); err == nil {
			t.Fatalf("accepted layer size %v", size)
		}
	}
	if _, err := r.layer("", 1, 1); err == nil {
		t.Fatal("accepted empty name")
	}
	for i := 0; i < 8; i++ {
		if _, err := r.layer(fmt.Sprint(i), 1, 1); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.layer("excess", 1, 1); err == nil {
		t.Fatal("layer cache was not bounded")
	}
	source := r.layers["0"]
	if err := r.drawLayer(Rect{0, 0, 2, 2}, r, ImageFill, 0); err == nil {
		t.Fatal("accepted self draw")
	}
	if err := r.drawLayer(Rect{0, 0, 2, 2}, nil, ImageFill, 0); err == nil {
		t.Fatal("accepted nil source")
	}
	for _, rect := range []Rect{{0, 0, math.NaN(), 1}, {math.Inf(1), 0, 1, 1}, {0, 0, math.MaxFloat64, 1}} {
		if err := r.drawLayer(rect, source, ImageFill, 0); err == nil {
			t.Fatalf("accepted invalid bounds: %+v", rect)
		}
	}
	if err := r.drawLayer(Rect{0, 0, 2, 2}, source, "invalid", 0); err == nil {
		t.Fatal("accepted unknown fit")
	}
	source.Close()
	if err := r.drawLayer(Rect{0, 0, 2, 2}, source, ImageFill, 0); err == nil {
		t.Fatal("accepted closed source")
	}
	r.Close()
	if err := r.drawLayer(Rect{0, 0, 2, 2}, source, ImageFill, 0); err == nil {
		t.Fatal("accepted closed destination")
	}
}
