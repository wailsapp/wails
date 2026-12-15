//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

// Evaluate the fixture's rounded rectangle geometrically, without using the
// renderer's clip uniforms, shader or composition helpers.
func groupClipCoverage(x, y int, scale float64) float32 {
	px, py := float64(x)+.5, float64(y)+.5
	dx := max(16.25*scale-px, px-32.25*scale, 0)
	dy := max(14.5*scale-py, py-30.5*scale, 0)
	return float32(max(0, min(1, .5-(math.Hypot(dx, dy)-8*scale))))
}

func groupClipSamples(scale float64) []image.Point {
	points := []image.Point{
		{int(28 * scale), int(6.5 * scale)}, // straight top edge, overlapping children
		{int(28 * scale), int(20 * scale)},  // inside both children
		{int(12 * scale), int(20 * scale)},  // inside the red child only
		{int(44 * scale), int(20 * scale)},  // outside the rounded clip
	}
	// Every density needs a fractional boundary sample in the overlap, including
	// 2x where the straight top edge falls on an integer pixel boundary.
	best, distance := image.Point{}, math.Inf(1)
	for y := int(6.5 * scale); y <= int(14.5*scale); y++ {
		for x := int(32.25 * scale); x <= int(40.25*scale); x++ {
			if d := math.Abs(float64(groupClipCoverage(x, y, scale)) - .5); d < distance {
				best, distance = image.Pt(x, y), d
			}
		}
	}
	return append(points, best)
}

func checkGroupClipAgreement(t *testing.T, outer, inner []byte, width int, scale float64) {
	t.Helper()
	// Coverage zero or one commutes with group opacity. Preserve the original
	// exact whole-frame comparison everywhere that equality is valid.
	for i := 0; i < len(outer); i += 4 {
		x, y := (i/4)%width, (i/4)/width
		coverage := groupClipCoverage(x, y, scale)
		if (coverage == 0 || coverage == 1) && !bytes.Equal(outer[i:i+4], inner[i:i+4]) {
			t.Fatalf("opaque clip coverage at (%d,%d): outer=%v inner=%v", x, y, outer[i:i+4], inner[i:i+4])
		}
	}
	// Fractional coverage applies once to an outer group, but separately to
	// overlapping inner children. Both independently checked pixels must differ.
	points := groupClipSamples(scale)
	p := points[len(points)-1]
	coverage := groupClipCoverage(p.X, p.Y, scale)
	if coverage <= 0 || coverage >= 1 {
		t.Fatal("clip-order control has no fractional overlap sample")
	}
	i := (p.Y*width + p.X) * 4
	if bytes.Equal(outer[i:i+4], inner[i:i+4]) {
		t.Fatalf("distinct clip scopes lost fractional overlap coverage at %v", p)
	}
}

func checkGroupClipScope(t *testing.T, pixels []byte, width int, scale float64, outside, outer bool) {
	t.Helper()
	for _, p := range groupClipSamples(scale) {
		coverage := groupClipCoverage(p.X, p.Y, scale)
		if outside {
			coverage = 1 - coverage
		}
		want := groupClipReferencePixel(coverage, float64(p.X)+.5 >= 24*scale, outer)
		got := [4]byte{}
		copy(got[:], pixels[(p.Y*width+p.X)*4:])
		if got != want {
			t.Fatalf("clip outer=%t at %v coverage=%g: got=%v want=%v", outer, p, coverage, got, want)
		}
	}
}

// Use independent Ebitengine source-over operations to preserve the actual
// device's intermediate render-target quantization. No gpudraw shader is used.
func groupClipReferencePixel(coverage float32, blue, outer bool) [4]byte {
	redImage, blueImage := gpu.NewImage(1, 1), gpu.NewImage(1, 1)
	group, result := gpu.NewImage(1, 1), gpu.NewImage(1, 1)
	defer redImage.Dispose()
	defer blueImage.Dispose()
	defer group.Dispose()
	defer result.Dispose()
	redImage.Fill(color.RGBA{R: 255, A: 255})
	blueImage.Fill(color.RGBA{B: 255, A: 255})
	result.Fill(color.White)
	child := &gpu.DrawImageOptions{}
	if !outer {
		child.ColorScale.ScaleAlpha(coverage)
	}
	group.DrawImage(redImage, child)
	if blue {
		group.DrawImage(blueImage, child)
	}
	composite := &gpu.DrawImageOptions{}
	alpha := float32(.57)
	if outer {
		alpha *= coverage
	}
	composite.ColorScale.ScaleAlpha(alpha)
	result.DrawImage(group, composite)
	var pixel [4]byte
	result.ReadPixels(pixel[:])
	return pixel
}
