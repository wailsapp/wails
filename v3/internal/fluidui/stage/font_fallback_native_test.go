package stage

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func fontFallbackNativeOptions() gpudraw.Options {
	return gpudraw.Options{FontFile: "../assets/Inter.ttf", FallbackFonts: []gpudraw.FontFile{
		{Path: "../../../pkg/fluidui/testdata/fonts/NotoSansArabic.ttf"},
		{Path: "../gpu/text/testdata/MPLUS1p-Regular.ttf"},
	}}
}

func newFontFallbackNativeBackend(t *testing.T, scale float64, options gpudraw.Options) *gpudraw.Backend {
	t.Helper()
	b, err := gpudraw.NewWithOptions(int(480*scale), int(112*scale), scale, options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	return b
}

func TestFontFallbackNativePrimaryMetricsAndPixels(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native font fallback pixel checks")
	}
	const label = "AV Wails · e\u0301 · Settings →"
	for _, scale := range []float64{1, 2} {
		fallback := newFontFallbackNativeBackend(t, scale, fontFallbackNativeOptions())
		primary, err := gpudraw.New(int(480*scale), int(112*scale), scale, "../assets/Inter.ttf")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(primary.Close)
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			for _, size := range []float64{14.5, 24} {
				t.Run(fmt.Sprintf("%gx/dark-%t/%gpx", scale, theme.Dark, size), func(t *testing.T) {
					gotW, gotH := fallback.Measure(label, size, 500)
					wantW, wantH := primary.Measure(label, size, 500)
					if gotW != wantW || gotH != wantH || gotW <= 0 || gotH <= 0 {
						t.Fatalf("fallback changed primary metrics: (%g,%g) != (%g,%g)", gotW, gotH, wantW, wantH)
					}
					box := fluidui.Rect{X: 11.35, Y: 9.35, W: 455, H: 72}
					for _, backend := range []*gpudraw.Backend{primary, fallback} {
						backend.Clear(theme.Background)
						backend.Text(box, label, size, 500, theme.Foreground, true, .15)
					}
					actual := fontFallbackNativePixels(fallback)
					if !fontFallbackNativeHasInk(actual) || !bytes.Equal(fontFallbackNativePixels(primary).Pix, actual.Pix) {
						t.Fatal("enabling fallback changed primary Latin pixels")
					}
				})
			}
		}
	}
}

func TestFontFallbackNativeGlyphsBaselineAndCache(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native font fallback glyph checks")
	}
	labels := []string{"AV 日本語 AV", "AV مرحبا AV", "か\u3099"}
	for _, scale := range []float64{1, 2} {
		b := newFontFallbackNativeBackend(t, scale, fontFallbackNativeOptions())
		face := fontFallbackNativeFace(t, scale)
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			for i, label := range labels {
				t.Run(fmt.Sprintf("%gx/dark-%t/%s", scale, theme.Dark, label), func(t *testing.T) {
					box := fluidui.Rect{X: 16, Y: 16, W: 448, H: 80}
					b.Clear(theme.Background)
					b.Text(box, label, 24, 400, theme.Foreground, false, 0)
					actual := fontFallbackNativePixels(b)
					expected := fontFallbackNativeDirectGlyphs(t, face, actual.Bounds(), box, scale, label, theme)
					assertFontFallbackNativePixels(t, actual, expected)
					_, primaryHeight := b.Measure("Inter", 24, 400)
					_, fallbackHeight := b.Measure(label, 24, 400)
					if fallbackHeight != primaryHeight {
						t.Fatalf("fallback changed primary line height: %g != %g", fallbackHeight, primaryHeight)
					}
					writeFontFallbackNativeCapture(t, fmt.Sprintf("dark-%t-%gx-label-%d", theme.Dark, scale, i), actual)
				})
			}
		}
		assertFontFallbackNativeLayerLifetime(t, b, scale)
	}
}

func TestFontFallbackNativeInstalledMacFonts(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" || os.Getenv("FLUIDUI_SYSTEM_FONT_TESTS") != "1" || runtime.GOOS != "darwin" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 and FLUIDUI_SYSTEM_FONT_TESTS=1 on macOS for installed-font smoke checks")
	}
	for _, path := range []string{"/System/Library/Fonts/GeezaPro.ttc", "/System/Library/Fonts/Hiragino Sans GB.ttc"} {
		if _, err := os.Stat(path); err != nil {
			t.Skipf("installed-font smoke requires %s: %v", path, err)
		}
	}
	options := gpudraw.Options{FontFile: "../assets/Inter.ttf", SystemFonts: true, FontCacheDir: t.TempDir()}
	b := newFontFallbackNativeBackend(t, 1, options)
	primary := newFontFallbackNativeBackend(t, 1, gpudraw.Options{FontFile: options.FontFile})
	if err := b.FontFallbackError(); err != nil {
		t.Fatal(err)
	}
	for i, label := range []string{"日本語", "مرحبا"} {
		t.Run(label, func(t *testing.T) {
			width, height := b.Measure(label, 24, 400)
			missingWidth, primaryHeight := primary.Measure(label, 24, 400)
			if width <= 0 || height != primaryHeight || width == missingWidth {
				t.Fatalf("installed fallback did not replace primary missing-glyph metrics: width=%g missing=%g height=%g primary=%g", width, missingWidth, height, primaryHeight)
			}
			for _, backend := range []*gpudraw.Backend{b, primary} {
				backend.Clear(fluidui.NeutralLight().Background)
				backend.Text(fluidui.Rect{X: 16, Y: 16, W: 448, H: 80}, label, 24, 400, fluidui.NeutralLight().Foreground, false, 0)
			}
			actual := fontFallbackNativePixels(b)
			if !fontFallbackNativeHasInk(actual) || bytes.Equal(actual.Pix, fontFallbackNativePixels(primary).Pix) {
				t.Fatal("installed fallback still painted the primary missing-glyph frame")
			}
			writeFontFallbackNativeCapture(t, fmt.Sprintf("installed-mac-label-%d", i), actual)
		})
	}
	if err := b.FontFallbackError(); err != nil {
		t.Logf("nonfatal optional font load diagnostic: %v", err)
	}
}

func fontFallbackNativeFace(t *testing.T, scale float64) text.Face {
	t.Helper()
	options := fontFallbackNativeOptions()
	paths := []string{options.FontFile, options.FallbackFonts[0].Path, options.FallbackFonts[1].Path}
	var faces []*text.GoTextFace
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		source, err := text.NewGoTextFaceSource(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		face := &text.GoTextFace{Source: source, Size: 24 * scale}
		face.SetVariation(text.Tag(0x77676874), 400)
		face.SetVariation(text.Tag(0x6f70737a), 24)
		faces = append(faces, face)
	}
	face, err := text.NewFallbackFace(faces[0], func(cluster []rune) *text.GoTextFace {
		for _, candidate := range faces {
			covered := true
			for _, ch := range cluster {
				_, ok := candidate.Source.UnsafeInternal().(*font.Face).NominalGlyph(ch)
				covered = covered && ok
			}
			if covered {
				return candidate
			}
		}
		t.Errorf("reference fonts lack cluster %q", string(cluster))
		return faces[0]
	})
	if err != nil {
		t.Fatal(err)
	}
	if face.Metrics() != faces[0].Metrics() {
		t.Fatal("fallback face changed primary baseline metrics")
	}
	return face
}

// Bypass gpudraw's resolver, atlas and texture shader. These explicit font
// choices draw the actual glyph images with Ebitengine's normal triangle path.
// The baseline is independently anchored to Inter's metrics in logical pixels, by the
// browser line-box rule (the one text-baselines-browser.json pins): the rounded ascent
// plus half the leading left by the rounded ascent and descent, floored.
func fontFallbackNativeDirectGlyphs(t *testing.T, face text.Face, bounds image.Rectangle, box fluidui.Rect, scale float64, label string, theme fluidui.Theme) *image.RGBA {
	t.Helper()
	m := face.Metrics()
	ascent, descent := math.Round(m.HAscent/scale), math.Round(m.HDescent/scale)
	baseline := math.Round(box.Y + ascent + math.Floor((box.H-ascent-descent)/2))
	// The glyph images are rasterized from the face's fractional ascent; keep them on
	// whole physical pixels, as the shaped run's origin is, or the linear filter blurs them.
	x, y := box.X*scale, math.Round(baseline*scale)-math.Floor(m.HAscent)
	ref := gpu.NewImage(bounds.Dx(), bounds.Dy())
	defer ref.Deallocate()
	ref.Fill(theme.Background)
	drawable := 0
	for _, glyph := range text.AppendLazyGlyphs(nil, label, face, &text.LayoutOptions{LineSpacing: m.HAscent + m.HDescent}) {
		if glyph.GID == 0 {
			t.Fatalf("reference shaped missing glyph in %q at byte %d", label, glyph.StartIndexInBytes)
		}
		if glyph.ImageBounds.Empty() {
			continue
		}
		// Coverage is realized at the glyph's final physical X, at quarter-pixel phase, as
		// the backend caches it; the returned bounds already hold the integer translation.
		img, imageBounds := glyph.ImageAtX(x)
		if img == nil {
			t.Fatal("supported fallback glyph has no rasterized image")
		}
		drawable++
		fontFallbackNativeGlyphQuad(ref, img, float64(imageBounds.Min.X), y+float64(imageBounds.Min.Y), theme.Foreground)
	}
	if drawable == 0 {
		t.Fatal("fallback reference painted no glyphs")
	}
	frame := image.NewRGBA(bounds)
	ref.ReadPixels(frame.Pix)
	return frame
}

func fontFallbackNativeGlyphQuad(target, glyph *gpu.Image, x, y float64, tint color.NRGBA) {
	b := glyph.Bounds()
	vertices := []gpu.Vertex{
		{DstX: float32(x), DstY: float32(y), SrcX: float32(b.Min.X), SrcY: float32(b.Min.Y)},
		{DstX: float32(x + float64(b.Dx())), DstY: float32(y), SrcX: float32(b.Max.X), SrcY: float32(b.Min.Y)},
		{DstX: float32(x), DstY: float32(y + float64(b.Dy())), SrcX: float32(b.Min.X), SrcY: float32(b.Max.Y)},
		{DstX: float32(x + float64(b.Dx())), DstY: float32(y + float64(b.Dy())), SrcX: float32(b.Max.X), SrcY: float32(b.Max.Y)},
	}
	for i := range vertices {
		vertices[i].ColorR, vertices[i].ColorG, vertices[i].ColorB, vertices[i].ColorA = float32(tint.R)/255, float32(tint.G)/255, float32(tint.B)/255, 1
	}
	target.DrawTriangles(vertices, []uint16{0, 1, 2, 1, 3, 2}, glyph, &gpu.DrawTrianglesOptions{Filter: gpu.FilterLinear})
}

func assertFontFallbackNativePixels(t *testing.T, actual, expected *image.RGBA) {
	t.Helper()
	if actual.Bounds() != expected.Bounds() {
		t.Fatal("fallback reference dimensions differ")
	}
	if !fontFallbackNativeHasInk(actual) {
		t.Fatal("fallback produced a blank native frame")
	}
	for i, value := range actual.Pix {
		// Hardware bilinear filtering and the custom texture shader can round
		// a coverage byte differently. A displaced or missing glyph exceeds 1.
		if delta := int(value) - int(expected.Pix[i]); delta < -1 || delta > 1 {
			t.Fatalf("fallback glyph/baseline mismatch at pixel (%d,%d), channel %d: %d != %d", (i/4)%actual.Bounds().Dx(), i/(4*actual.Bounds().Dx()), i%4, value, expected.Pix[i])
		}
	}
}

func fontFallbackNativeHasInk(frame *image.RGBA) bool {
	background := frame.RGBAAt(0, 0)
	for y := frame.Bounds().Min.Y; y < frame.Bounds().Max.Y; y++ {
		for x := frame.Bounds().Min.X; x < frame.Bounds().Max.X; x++ {
			if frame.RGBAAt(x, y) != background {
				return true
			}
		}
	}
	return false
}

func assertFontFallbackNativeLayerLifetime(t *testing.T, b *gpudraw.Backend, scale float64) {
	t.Helper()
	theme := fluidui.NeutralLight()
	box := fluidui.Rect{X: 16, Y: 16, W: 448, H: 80}
	draw := func(target *gpudraw.Backend) *image.RGBA {
		target.Clear(theme.Background)
		target.Text(box, "AV 日本語 مرحبا", 24, 400, theme.Foreground, false, 0)
		return fontFallbackNativePixels(target)
	}
	want := draw(b)
	layer, err := b.NewLayer(int(480*scale), int(112*scale))
	if err != nil {
		t.Fatal(err)
	}
	defer layer.Close()
	b.ResetStats()
	if !bytes.Equal(want.Pix, draw(layer.(*gpudraw.Backend)).Pix) {
		t.Fatal("GPU layer changed fallback glyph pixels")
	}
	larger, err := b.NewLayer(int(512*scale), int(128*scale))
	if err != nil {
		t.Fatal(err)
	}
	defer larger.Close()
	if tooltipPlacementNativeChanged(want, draw(larger.(*gpudraw.Backend)), want.Bounds()) != 0 || b.Stats().TextureUploads != 0 {
		t.Fatal("different-sized layers changed cached fallback pixels or uploaded unchanged glyphs")
	}
	b.Close()
	if !bytes.Equal(want.Pix, draw(layer.(*gpudraw.Backend)).Pix) {
		t.Fatal("closing the parent invalidated the layer's shared fallback fonts")
	}
}

func fontFallbackNativePixels(b *gpudraw.Backend) *image.RGBA {
	frame := image.NewRGBA(b.Image().Bounds())
	b.Image().ReadPixels(frame.Pix)
	return frame
}

func writeFontFallbackNativeCapture(t *testing.T, name string, frame *image.RGBA) {
	t.Helper()
	dir := os.Getenv("FLUIDUI_FALLBACK_CAPTURE_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	var data bytes.Buffer
	if err := png.Encode(&data, frame); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".png"), data.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
}
