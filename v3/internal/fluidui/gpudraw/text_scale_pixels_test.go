//go:build gpu_pixels

package gpudraw

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
	"strings"
	"testing"
)

func TestFractionalScaleTextFitsMeasuredWidth(t *testing.T) {
	// These full-width glyphs have no right overhang. A repeated label exposes
	// accumulated spacing errors independently of the glyph-copy test oracle.
	label := strings.Repeat("日本語", 5)
	for _, scale := range []float64{.75, 1.25, 1.5, 1.75} {
		for _, size := range []float64{10, 11, 14, 14.5} {
			t.Run(fmt.Sprintf("%gpx/%gx", size, scale), func(t *testing.T) {
				b, err := NewWithOptions(int(600*scale), int(72*scale), scale, fallbackTestOptions())
				if err != nil {
					t.Fatal(err)
				}
				defer b.Close()
				width, _ := b.Measure(label, size, 400)
				b.Clear(color.NRGBA{})
				b.Text(fluidui.Rect{X: 8, Y: 8, W: 580, H: 56}, label, size, 400, color.NRGBA{255, 255, 255, 255}, false, 0)
				pixels := textImagePixels(b.Image())
				right := -1
				for i := 3; i < len(pixels); i += 4 {
					if pixels[i] != 0 {
						right = max(right, (i/4)%b.width)
					}
				}
				// Allow the glyph mask's antialias fringe and integer placement.
				limit := int(math.Ceil((8+width)*scale)) + 1
				if right < 0 || right > limit {
					t.Fatalf("rendered right edge %d exceeds measured text edge %d", right, limit)
				}
			})
		}
	}
}
