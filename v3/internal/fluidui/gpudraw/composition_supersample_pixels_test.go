//go:build gpu_pixels

package gpudraw

import (
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestAScaledUpGroupKeepsItsEdgesSharp: a group shown four times larger is drawn at
// that size, not stretched from a small bitmap, so a shape's edge stays about one pixel
// of blend wide rather than a smear the width of the scale.
func TestAScaledUpGroupKeepsItsEdgesSharp(t *testing.T) {
	b, err := New(128, 32, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	b.Clear(color.NRGBA{})
	group := fluidui.Rect{W: 32, H: 8}
	b.Compose(group, fluidui.Composition{Opacity: 1, Transform: fluidui.Transform{ScaleX: 4, ScaleY: 4}}, func() {
		b.Fill(fluidui.Rect{X: 10.5, Y: 0, W: 10, H: 8}, 0, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	})
	pixels := textImagePixels(b.Image())
	blended := 0
	for x := range 128 {
		if a := pixels[(16*128+x)*4+3]; a > 24 && a < 232 {
			blended++
		}
	}
	if blended > 2 {
		t.Fatalf("%d pixels of the row are part-covered: the group was stretched, not drawn at its size", blended)
	}
}
