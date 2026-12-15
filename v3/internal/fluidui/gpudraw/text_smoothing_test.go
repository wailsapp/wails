package gpudraw

import (
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestSmoothingCurveFollowsSizeAndTextColour(t *testing.T) {
	light, dark := fluidui.RGB(0xE7E7E7), fluidui.RGB(0x1F2328)
	for _, px := range []float64{11, 14, 28, 56} {
		if l, d := smoothingCurve(px, light), smoothingCurve(px, dark); l <= d || d < 1 {
			t.Fatalf("%gpx: light text curve %v, dark %v; light text must thicken more, and neither thin", px, l, d)
		}
	}
	if smoothingCurve(28, light) <= smoothingCurve(14, light) {
		t.Fatal("larger text must thicken more")
	}
	// Outside the sizes fitted, the nearest fitted curve holds.
	if smoothingCurve(200, light) != smoothingCurve(smoothingMaxPixels, light) || smoothingCurve(2, dark) != smoothingCurve(smoothingMinPixels, dark) {
		t.Fatal("sizes beyond those fitted are not held at the nearest fitted one")
	}
	// Colours past the two fitted hold at theirs, and a translucent tint is judged by its colour.
	if smoothingCurve(14, color.NRGBA{255, 255, 255, 255}) != smoothingCurve(14, fluidui.RGB(0xF4F4F4)) || smoothingCurve(14, color.NRGBA{0, 0, 0, 255}) != smoothingCurve(14, fluidui.RGB(0x101010)) {
		t.Fatal("colours beyond the fitted ones are not held at them")
	}
	if smoothingCurve(14, color.NRGBA{0xE7, 0xE7, 0xE7, 128}) != smoothingCurve(14, light) {
		t.Fatal("opacity changed the curve")
	}
}

func TestUnknownFontSmoothingIsRefused(t *testing.T) {
	if _, err := NewWithOptions(8, 8, 1, Options{FontFile: "../assets/Inter.ttf", Smoothing: fluidui.FontSmoothing(9)}); err == nil {
		t.Fatal("an unknown smoothing mode was accepted")
	}
}
