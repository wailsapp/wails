package gpudraw

import (
	"image/color"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
)

// macOS font smoothing thickens a glyph by an amount that grows with its size in
// physical pixels, and much more for light text than for dark. The texture shader
// gives it as a curve on each glyph's coverage, c^(1/k); k is a straight line in
// the physical size for dark text and another for light text, blended by the
// text's luminance. The lines are fitted to what macOS 27 draws with Inter, in
// WebKit and Chrome alike, from 11 to 28 px at 1x and 2x, dark #1f2328 on white
// and light #e7e7e7 on #0d1117: the ink is within 2% at 2x and 4% at 1x.
const (
	smoothingDarkBase   = 0.491 // dark text
	smoothingDarkSlope  = 0.0628
	smoothingLightBase  = 0.825 // light text
	smoothingLightSlope = 0.1291
	// The luminances of the two text colours fitted, which the lines belong to.
	smoothingDarkLuminance  = 0.135
	smoothingLightLuminance = 0.906
	// Sizes outside the ones fitted keep the curve of the nearest one fitted.
	smoothingMinPixels = 8
	smoothingMaxPixels = 56
)

// smoothingCurve is k for a glyph of physicalPixels drawn in tint: how strongly the
// shader thickens its coverage. 1 or less leaves it as it is.
func smoothingCurve(physicalPixels float64, tint color.Color) float32 {
	p := min(max(physicalPixels, smoothingMinPixels), smoothingMaxPixels)
	dark := smoothingDarkBase + smoothingDarkSlope*p
	light := smoothingLightBase + smoothingLightSlope*p
	r, g, b, _ := paintcolor.StraightComponents(tint)
	luminance := 0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)
	t := min(max((luminance-smoothingDarkLuminance)/(smoothingLightLuminance-smoothingDarkLuminance), 0), 1)
	return float32(max(1, dark+(light-dark)*t))
}
