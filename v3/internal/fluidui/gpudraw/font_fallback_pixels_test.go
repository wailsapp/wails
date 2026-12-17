//go:build gpu_pixels

package gpudraw

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestFallbackPreservesPrimaryPixels(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		b, err := NewWithOptions(int(480*scale), int(72*scale), scale, fallbackTestOptions())
		if err != nil {
			t.Fatal(err)
		}
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			box := fluidui.Rect{X: 11.35, Y: 9.35, W: 455, H: 44}
			draw := func() []byte {
				b.Clear(theme.Background)
				b.Text(box, "AV Wails · é · Settings →", 20, 500, theme.Foreground, true, .15)
				return textImagePixels(b.Image())
			}
			got := draw()
			fallback := b.text.fallback
			b.text.fallback = nil // Exercise the original GoTextFace path as the oracle.
			want := draw()
			b.text.fallback = fallback
			assertTextPixels(t, got, want, b.width)
		}
		b.Close()
	}
}

func TestFallbackAtlasMatchesGlyphCopies(t *testing.T) {
	options := fallbackTestOptions()
	labels := []string{"AV 日本語 AV", "AV مرحبا AV", "مرحبا 日本語 hello", "が"}
	colorLabels := make(map[string]bool)
	for _, format := range []struct{ file, label string }{
		{"svg", "\ue902"}, {"cbdt", "\ue903"}, {"sbix", "\ue901"}, {"colr", "\ue900"},
	} {
		options.FallbackFonts = append(options.FallbackFonts, FontFile{Path: "../gpu/text/testdata/chromacheck-" + format.file + ".ttf"})
		labels = append(labels, format.label)
		colorLabels[format.label] = true
	}
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		b, err := NewWithOptions(int(480*scale), int(96*scale), scale, options)
		if err != nil {
			t.Fatal(err)
		}
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			for _, direction := range []fluidui.Direction{fluidui.LeftToRight, fluidui.RightToLeft} {
				for _, label := range labels {
					t.Run(fmt.Sprintf("%gx/dark=%t/%s/%s", scale, theme.Dark, direction, label), func(t *testing.T) {
						box := fluidui.Rect{X: 11.35, Y: 9.35, W: 450, H: 70}
						b.Clear(theme.Background)
						b.WithTextDirection(direction, func() {
							for _, glyph := range text.AppendLazyGlyphs(nil, label, b.text.textFace(24*scale, 24, 500), nil) {
								if glyph.GID == 0 || colorLabels[label] && !glyph.Colored() {
									t.Fatal("fallback used a missing or monochrome glyph for a colour fixture")
								}
							}
							b.Opacity(.57, func() { b.Text(box, label, 24, 500, theme.Foreground, true, .15) })
						})
						got := textImagePixels(b.Image())
						want := directTextPixels(b, box, label, 24, theme, direction, true, .15, textPixelOpacity{paint: 1, group: .57})
						assertTextPixels(t, got, want, b.width)
						b.Clear(theme.Background)
						blank := textImagePixels(b.Image())
						drawn := false
						for i, value := range got {
							if value != blank[i] {
								drawn = true
								break
							}
						}
						if !drawn {
							t.Fatal("fallback glyphs produced a blank frame")
						}
					})
				}
			}
		}
		b.Close()
	}
}

func TestFallbackSharesFontsAcrossLayersAndResize(t *testing.T) {
	b, err := NewWithOptions(480, 96, 1, fallbackTestOptions())
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	layer, err := b.NewLayer(480, 96)
	if err != nil {
		t.Fatal(err)
	}
	defer layer.Close()
	box := fluidui.Rect{X: 12, Y: 12, W: 450, H: 60}
	theme := fluidui.NeutralDark()
	label := "AV 日本語 مرحبا"
	b.Text(box, label, 24, 500, theme.Foreground, false, 0)
	want := textImagePixels(b.Image())
	b.ResetStats()
	layer.Text(box, label, 24, 500, theme.Foreground, false, 0)
	assertTextPixels(t, textImagePixels(layer.(*Backend).Image()), want, b.width)
	if err := b.Resize(500, 120); err != nil {
		t.Fatal(err)
	}
	b.Clear(theme.Background)
	b.Text(box, label, 24, 500, theme.Foreground, false, 0)
	b.Flush()
	if b.Stats().TextureUploads != 0 {
		t.Fatal("layer or resize reuploaded unchanged fallback glyph textures")
	}
}

// Capture real widget painters through the same verified software-driver loop.
// Set FLUIDUI_FALLBACK_CAPTURE_DIR to retain inspection artifacts.
func TestFallbackWidgetCapture(t *testing.T) {
	directory := os.Getenv("FLUIDUI_FALLBACK_CAPTURE_DIR")
	if directory == "" {
		t.Skip("set FLUIDUI_FALLBACK_CAPTURE_DIR to save native widget captures")
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		t.Fatal(err)
	}
	options := fallbackTestOptions()
	options.SystemFonts = os.Getenv("FLUIDUI_SYSTEM_FONT_TESTS") == "1"
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		const width, height = 760, 320
		b, err := NewWithOptions(width, height, 1, options)
		if err != nil {
			t.Fatal(err)
		}
		r, err := fluidui.NewGPURenderer(uihost.Key{}, width, height, 1, theme, b)
		if err != nil {
			b.Close()
			t.Fatal(err)
		}
		r.Clear()
		r.Card(fluidui.Rect{X: 20, Y: 20, W: 720, H: 280})
		r.Text(fluidui.Rect{X: 44, Y: 40, W: 660, H: 36}, "Wails · 日本語 · مرحبا", 24, 500, theme.Foreground, false)
		r.Label(fluidui.Rect{X: 44, Y: 88, W: 660, H: 24}, "Native input · 名前 · الاسم")
		r.Input(fluidui.Rect{X: 44, Y: 122, W: 320, H: 40}, "こんにちは · Hello", "", fluidui.State{Focused: true})
		b.WithTextDirection(fluidui.RightToLeft, func() {
			r.Input(fluidui.Rect{X: 384, Y: 122, W: 332, H: 40}, "مرحبا بالعالم", "", fluidui.State{})
		})
		r.Textarea(fluidui.Rect{X: 44, Y: 188, W: 672, H: 86}, "Combining: é · が\nMixed scripts share the same baseline.", "", fluidui.State{})
		if options.SystemFonts {
			r.Text(fluidui.Rect{X: 410, Y: 40, W: 290, H: 40}, "👩🏽‍💻 🇦🇺 1️⃣ ❤️", 24, 500, theme.Foreground, false)
		}
		img := &image.RGBA{Pix: textImagePixels(b.Image()), Stride: width * 4, Rect: image.Rect(0, 0, width, height)}
		path := filepath.Join(directory, fmt.Sprintf("font-fallback-dark-%t.png", theme.Dark))
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, img)
		closeErr := file.Close()
		r.Close()
		if err != nil || closeErr != nil {
			t.Fatalf("write capture: %v %v", err, closeErr)
		}
		t.Log(path)
	}
}
