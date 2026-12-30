//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package fluidui

import (
	"image/color"
	"testing"
)

func TestStrokeDashedLeavesGaps(t *testing.T) {
	r, err := NewRenderer(100, 20, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.Clear()
	r.StrokeDashed([][2]float64{{0, 10}, {100, 10}}, 4, color.NRGBA{A: 255}, []float64{10, 10}, 0)
	img := r.Image()
	on, off := img.RGBAAt(5, 10), img.RGBAAt(15, 10)
	if on == off {
		t.Fatalf("no gap: %v and %v", on, off)
	}
}
