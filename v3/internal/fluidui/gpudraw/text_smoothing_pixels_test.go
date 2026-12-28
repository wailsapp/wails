//go:build gpu_pixels

package gpudraw

import (
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// textInk draws label in fg on bg and returns its coverage, summed over the target, and
// how many pixels it touched.
func textInk(t *testing.T, smoothing fluidui.FontSmoothing, scale float64, bg, fg color.NRGBA) (float64, int) {
	t.Helper()
	b, err := NewWithOptions(int(260*scale), int(40*scale), scale, Options{FontFile: "../assets/Inter.ttf", Smoothing: smoothing})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	b.Clear(bg)
	b.Text(fluidui.Rect{X: 8, Y: 4, W: 244, H: 32}, "Hamburgefonstiv", 14, 400, fg, false, 0)
	b.Flush()
	pixels := textImagePixels(b.Image())
	lum := func(r, g, b uint8) float64 { return .2126*float64(r) + .7152*float64(g) + .0722*float64(b) }
	lb, lf := lum(bg.R, bg.G, bg.B), lum(fg.R, fg.G, fg.B)
	ink, touched := 0.0, 0
	for i := 0; i < len(pixels); i += 4 {
		c := (lum(pixels[i], pixels[i+1], pixels[i+2]) - lb) / (lf - lb)
		if c > 0.002 {
			ink += min(c, 1)
			touched++
		}
	}
	return ink, touched
}

// macOS draws Inter at 14px on a 2x display with about 25% more ink than antialiased
// text for light on dark, and 14% more for dark on light: see text_smoothing.go.
func TestMacOSSmoothingThickensTextAsMacOSDoes(t *testing.T) {
	for _, c := range []struct {
		name     string
		bg, fg   color.NRGBA
		low, top float64
	}{
		{"light on dark", fluidui.RGB(0x0D1117), fluidui.RGB(0xE7E7E7), 1.18, 1.34},
		{"dark on light", fluidui.RGB(0xFFFFFF), fluidui.RGB(0x1F2328), 1.08, 1.22},
	} {
		plain, plainTouched := textInk(t, fluidui.FontSmoothingAntialiased, 2, c.bg, c.fg)
		smooth, smoothTouched := textInk(t, fluidui.FontSmoothingMacOS, 2, c.bg, c.fg)
		ratio := smooth / plain
		if ratio < c.low || ratio > c.top {
			t.Errorf("%s: macOS smoothing drew %.2fx the ink, want %.2f-%.2f", c.name, ratio, c.low, c.top)
		}
		// The curve thickens coverage where there is some: no pixel the glyph missed gains ink.
		if smoothTouched > plainTouched+plainTouched/100 {
			t.Errorf("%s: smoothing touched %d pixels, antialiased %d", c.name, smoothTouched, plainTouched)
		}
	}
}

func TestLayersDrawTextWithTheBackendsSmoothing(t *testing.T) {
	b, err := NewWithOptions(16, 16, 1, Options{FontFile: "../assets/Inter.ttf", Smoothing: fluidui.FontSmoothingMacOS})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	layer, err := b.NewLayer(8, 8)
	if err != nil {
		t.Fatal(err)
	}
	defer layer.Close()
	if got := layer.(*Backend).smoothing; got != fluidui.FontSmoothingMacOS {
		t.Fatalf("layer smoothing %d", got)
	}
}
