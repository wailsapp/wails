//go:build gpu_pixels

package gpudraw

import (
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestMain in text_pixels_test.go verifies the initialised software device before
// this test can read a framebuffer. Browser samples come from native CSS draws
// through both CPU and verified SwiftShader rasterisation. Keep both references:
// Chromium's two paths can disagree. Issue #30 retains the one-byte bound.
func TestPaintOpacityMatchesBrowserSamples(t *testing.T) {
	var fixtures []struct {
		Name, Kind string
		Alphas     []float64
	}
	references := []struct {
		name    string
		samples map[string][][4]uint8
	}{{name: "cpu"}, {name: "swiftshader"}}
	for file, value := range map[string]any{
		"paint-opacity.json":                     &fixtures,
		"paint-opacity-browser.json":             &references[0].samples,
		"paint-opacity-swiftshader-browser.json": &references[1].samples,
	} {
		readBrowserFixture(t, file, value)
	}
	b, err := New(96, 56, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	for _, theme := range []struct {
		name       string
		background color.NRGBA
	}{{"light", color.NRGBA{255, 255, 255, 255}}, {"dark", color.NRGBA{10, 10, 10, 255}}} {
		for _, fixture := range fixtures {
			t.Run(theme.name+"/"+fixture.Name, func(t *testing.T) {
				b.Clear(theme.background)
				var red, blue color.Color = color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}
				switch fixture.Kind {
				case "paint":
					for _, alpha := range fixture.Alphas {
						red = paintcolor.WithOpacity(red, alpha)
						blue = paintcolor.WithOpacity(blue, alpha)
					}
				case "rgba64":
					red = color.RGBA64{12345, 4567, 123, 32768}
					blue = red
				case "nrgba64":
					red = color.NRGBA64{R: 65535, A: 321}
					blue = red
				}
				draw := func() {
					b.Fill(fluidui.Rect{X: 8, Y: 8, W: 40, H: 32}, 0, red)
					b.Fill(fluidui.Rect{X: 24, Y: 8, W: 40, H: 32}, 0, blue)
				}
				if fixture.Kind == "group" {
					for i := len(fixture.Alphas) - 1; i >= 0; i-- {
						alpha, child := fixture.Alphas[i], draw
						draw = func() { b.Opacity(alpha, child) }
					}
				}
				draw()
				pixels := textImagePixels(b.Image())
				var actual [4][4]uint8
				for i, x := range []int{12, 30, 60, 80} {
					copy(actual[i][:], pixels[(20*96+x)*4:(20*96+x)*4+4])
				}
				for _, reference := range references {
					t.Run(reference.name, func(t *testing.T) {
						checkBrowserColorSamples(t, actual[:], reference.samples[theme.name+"/"+fixture.Name])
					})
				}
			})
		}
	}
}

func readBrowserFixture(t *testing.T, file string, value any) {
	t.Helper()
	data, err := os.ReadFile("../../../pkg/fluidui/testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, value); err != nil {
		t.Fatal(err)
	}
}

func checkBrowserColorSamples(t *testing.T, actual, want [][4]uint8) {
	t.Helper()
	if len(want) != len(actual) {
		t.Fatal("missing independent browser samples")
	}
	t.Logf("rendered=%v browser=%v", actual, want)
	for i := range actual {
		for channel, expected := range want[i] {
			got := actual[i][channel]
			if delta := int(got) - int(expected); delta < -1 || delta > 1 {
				t.Errorf("sample %d channel %d=%d, browser=%d", i, channel, got, expected)
			}
		}
	}
}

func TestFractionalTextPaintMatchesGlyphCopies(t *testing.T) {
	options := fallbackTestOptions()
	labels := []string{"F"}
	for _, format := range []struct{ file, label string }{
		{"svg", "\ue902"}, {"cbdt", "\ue903"}, {"sbix", "\ue901"}, {"colr", "\ue900"},
	} {
		options.FallbackFonts = append(options.FallbackFonts, FontFile{Path: "../gpu/text/testdata/chromacheck-" + format.file + ".ttf"})
		labels = append(labels, format.label)
	}
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		b, err := NewWithOptions(int(160*scale), int(72*scale), scale, options)
		if err != nil {
			t.Fatal(err)
		}
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			for _, label := range labels {
				for _, alpha := range []float64{.3334, .0029} {
					t.Run(fmt.Sprintf("%gx/dark=%t/%s/alpha=%g", scale, theme.Dark, label, alpha), func(t *testing.T) {
						glyphs := text.AppendLazyGlyphs(nil, label, b.text.textFace(24*scale, 24, 500), nil)
						if len(glyphs) != 1 || glyphs[0].GID == 0 || label != "F" && !glyphs[0].Colored() {
							t.Fatal("fixture did not resolve the expected real glyph")
						}
						box := fluidui.Rect{X: 11.35, Y: 9.35, W: 130, H: 44}
						b.Clear(theme.Background)
						b.Text(box, label, 24, 500, paintcolor.WithOpacity(theme.Foreground, alpha), false, 0)
						want := directTextPixels(b, box, label, 24, theme, fluidui.LeftToRight, false, 0, textPixelOpacity{paint: alpha, group: 1})
						assertTextPixels(t, textImagePixels(b.Image()), want, b.width)
					})
				}
			}
		}
		b.Close()
	}
}
