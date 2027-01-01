package gpudraw

import (
	"fmt"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestDirectionLabelsKeepGlyphCoverageOnPhysicalPixels(t *testing.T) {
	cache := testFontCache(t)
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		for _, direction := range []fluidui.Direction{fluidui.LeftToRight, fluidui.RightToLeft} {
			cache.direction = direction
			face := cache.face(14*scale, 14, 500)
			metrics := face.Metrics()
			options := text.LayoutOptions{LineSpacing: metrics.HAscent + metrics.HDescent}
			if direction == fluidui.RightToLeft {
				options.PrimaryAlign = text.AlignEnd
			}
			for _, label := range []string{"First", "Second", "Third"} {
				// Lazy glyph metadata includes the real raster bounds and shaped
				// subpixel advances without creating any GPU images.
				glyphs := text.AppendLazyGlyphs(nil, label, face, &options)
				if len(glyphs) == 0 {
					t.Fatalf("Inter label %q produced no glyphs", label)
				}
				for _, center := range []bool{false, true} {
					for _, tracking := range []float64{0, .2} {
						t.Run(fmt.Sprintf("%s/%s/%gx/center=%t/tracking=%g", direction, label, scale, center, tracking), func(t *testing.T) {
							width := trackingOffsets(glyphs, tracking*scale, nil) / scale
							box := fluidui.Rect{X: 10.375, Y: 7.25, W: width + 32.375, H: 36}
							x, y := textOrigin(box, width, metrics.HAscent, metrics.HDescent, scale, center)
							if !center && direction == fluidui.RightToLeft {
								x += box.W - width
							}
							var first fluidui.Rect
							trackingOffsets(glyphs, tracking*scale, func(index int, offset float64) {
								bounds := glyphs[index].ImageBounds
								if bounds.Empty() || glyphs[index].GID == 0 {
									t.Fatal("test label must contain drawable Inter glyphs")
								}
								dst := glyphDestination(bounds, x+offset/scale, y, scale)
								px, py := dst.X*scale, dst.Y*scale
								if math.Abs(px-math.Round(px)) > 1e-8 || math.Abs(py-math.Round(py)) > 1e-8 {
									t.Fatalf("glyph %d is between physical pixels: (%g, %g)", index, px, py)
								}
								if math.Abs(dst.W*scale-float64(bounds.Dx())) > 1e-8 || math.Abs(dst.H*scale-float64(bounds.Dy())) > 1e-8 {
									t.Fatalf("glyph %d coverage was scaled: %+v versus %v", index, dst, bounds)
								}
								if math.Abs(px-(x*scale+offset+float64(bounds.Min.X))) > .5+1e-8 || math.Abs(py-(y*scale+float64(bounds.Min.Y))) > .5+1e-8 {
									t.Fatalf("glyph %d moved by more than half a physical pixel", index)
								}
								if index == 0 {
									first = dst
								}
								if tracking == 0 && (math.Abs((dst.X-first.X)*scale-float64(bounds.Min.X-glyphs[0].ImageBounds.Min.X)) > 1e-8 || math.Abs((dst.Y-first.Y)*scale-float64(bounds.Min.Y-glyphs[0].ImageBounds.Min.Y)) > 1e-8) {
									t.Fatalf("glyph %d lost its shaped position relative to the first glyph", index)
								}
							})
						})
					}
				}
			}
		}
	}
	if len(cache.seen) != 0 || len(cache.pages) != 0 {
		t.Fatal("placement tests allocated GPU glyph textures")
	}
}
