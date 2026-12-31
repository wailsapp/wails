package gpudraw

import (
	"fmt"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
)

func TestDrawnTextAdvancesMatchLayoutAcrossDeviceScales(t *testing.T) {
	f := fallbackTestCache(t)
	for _, size := range []float64{10, 11, 14, 14.5, 20} {
		for _, scale := range []float64{.75, 1, 1.25, 1.5, 1.75, 2} {
			for _, label := range []string{"AV Wails Settings", "AV 日本語 AV", "مرحبا 日本語 hello"} {
				t.Run(fmt.Sprintf("%gpx/%gx/%s", size, scale, label), func(t *testing.T) {
					want, _ := text.Measure(label, f.textFace(size, size, 400), 0)
					// Keep optical size in logical pixels, just like Backend.Text.
					glyphs := text.AppendLazyGlyphs(nil, label, f.textFace(size*scale, size, 400), nil)
					var right float64
					for _, glyph := range glyphs {
						right = max(right, glyph.OriginX+glyph.AdvanceX)
					}
					got := right / scale
					// Fallback/script runs round independently. The browser width
					// fixtures enforce the tighter bound for a single shaped run.
					bound := float64(len(glyphs)+1) / 64 * (1 + 1/scale)
					if math.Abs(got-want) > bound {
						t.Fatalf("drawn logical width %g differs from layout %g (scale %g; bound %g)", got, want, scale, bound)
					}
					t.Logf("drawn=%g layout=%g delta=%g", got, want, got-want)
				})
			}
		}
	}
}
