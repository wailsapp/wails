//go:build gpu_pixels

package gpudraw

import (
	"encoding/json"
	"image/color"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestGradientsMatchABrowser draws the CSS in testdata/gradient_browser_samples.json,
// which Chrome rendered at one device pixel per CSS pixel with an sRGB profile on a
// white page, and compares the pixels Chrome produced at nine points each way. The CSS
// goes through the same parsing a view's background does.
func TestGradientsMatchABrowser(t *testing.T) {
	data, err := os.ReadFile("testdata/gradient_browser_samples.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		W, H    int
		CSS     string
		Samples []struct {
			X, Y int
			RGB  [3]int
		}
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("no samples")
	}
	for _, c := range cases {
		t.Run(c.CSS, func(t *testing.T) {
			b, err := New(c.W, c.H, 1, "../assets/Manrope.ttf")
			if err != nil {
				t.Fatal(err)
			}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, c.W, c.H, 1, fluidui.NeutralLight(), b)
			if err != nil {
				b.Close()
				t.Fatal(err)
			}
			defer r.Close()
			b.Clear(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			parsed, err := viewdoc.ParseBackground(c.CSS)
			if err != nil {
				t.Fatal(err)
			}
			if err := r.DrawSurface(fluidui.Rect{W: float64(c.W), H: float64(c.H)}, fluidui.SurfaceStyle{Fill: viewdoc.BackgroundPaint(parsed)}); err != nil {
				t.Fatal(err)
			}
			pixels := textImagePixels(b.Image())
			worst := 0
			for _, s := range c.Samples {
				i := (s.Y*c.W + s.X) * 4
				for channel := range 3 {
					difference := abs(int(pixels[i+channel]) - s.RGB[channel])
					worst = max(worst, difference)
					// a hard stop falls between samples; two levels is what rounding leaves
					if difference > 2 {
						t.Errorf("at %d,%d channel %d: got %d, Chrome drew %d", s.X, s.Y, channel, pixels[i+channel], s.RGB[channel])
					}
				}
			}
			t.Logf("worst difference from Chrome: %d", worst)
		})
	}
}
