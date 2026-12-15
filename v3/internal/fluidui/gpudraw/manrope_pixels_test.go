//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"os"
	"testing"
)

// TestManropeBrowserSamples uses the exact file and typography of the matching
// Chromium fixture. Framebuffer reads run only after TestMain verifies software.
func TestManropeBrowserSamples(t *testing.T) {
	dir := os.Getenv("FLUIDUI_MANROPE_CAPTURE_DIR")
	if dir == "" {
		t.Skip("set FLUIDUI_MANROPE_CAPTURE_DIR for browser comparison")
	}
	data, err := os.ReadFile("../../../pkg/fluidui/testdata/manrope-text.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []struct {
		Label  string
		Size   float64
		Weight int
	}
	if err = json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	for _, scale := range []float64{1, 1.5, 2} {
		for _, hint := range []FontHinting{HintingNone, HintingLight} {
			b, err := NewWithOptions(int(850*scale), int(420*scale), scale, Options{FontFile: "../assets/Manrope.ttf", Hinting: hint})
			if err != nil {
				t.Fatal(err)
			}
			for _, dark := range []bool{false, true} {
				theme := borealis.Light()
				if dark {
					theme = borealis.Dark()
				}
				paint := func() []byte {
					b.Clear(theme.Background)
					for i, f := range fixtures {
						b.Text(fluidui.Rect{X: 20, Y: float64(i * 60), W: 810, H: 60}, f.Label, f.Size, f.Weight, theme.Foreground, false, 0)
					}
					return textImagePixels(b.Image())
				}
				pixels := paint()
				uploads := b.Stats().TextureUploads
				if !bytes.Equal(pixels, paint()) || uploads != b.Stats().TextureUploads {
					t.Fatal("glyph cache not reused")
				}
				if err := b.FontHintingError(); err != nil {
					t.Fatal(err)
				}
				t.Setenv("FLUIDUI_AURORA_CAPTURE_DIR", dir)
				saveAurora(t, pixels, image.Pt(int(850*scale), int(420*scale)), fmt.Sprintf("native-%g-%d-%t", scale, hint, dark))
			}
			b.Close()
		}
	}
}
