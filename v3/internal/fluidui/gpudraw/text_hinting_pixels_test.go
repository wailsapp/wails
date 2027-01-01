//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestHintedGlyphTexturePhasesAndReuse(t *testing.T) {
	f := hintedTestCache(t)
	glyph := text.AppendLazyGlyphs(nil, "S", f.textFace(14, 14, 500), nil)[0]
	var first []byte
	for phase := 0; phase < 4; phase++ {
		img, bounds := f.glyphImage(glyph, float64(phase)/4)
		if img == nil || bounds.Empty() {
			t.Fatal("missing hinted glyph")
		}
		pixels := textImagePixels(img)
		if phase == 0 {
			first = pixels
		} else if bytes.Equal(pixels, first) {
			t.Fatal("hinted texture lost subpixel phase")
		}
		for _, shift := range []int{-3, 1, 8} {
			got, box := f.glyphImage(glyph, float64(phase)/4+float64(shift))
			if got != img || box != bounds.Add(image.Pt(shift, 0)) {
				t.Fatal("integer movement rasterised a new glyph")
			}
		}
	}
	if len(f.hinted.glyphs) != 4 {
		t.Fatal("quarter-pixel cache was not reused")
	}
	if f.hinted.err != nil {
		t.Fatal(f.hinted.err)
	}
}

func TestHintedTextPreservesColorGlyphs(t *testing.T) {
	_ = hintedTestCache(t)
	options := fallbackTestOptions()
	for _, format := range []string{"svg", "cbdt", "sbix", "colr"} {
		options.FallbackFonts = append(options.FallbackFonts, FontFile{Path: "../gpu/text/testdata/chromacheck-" + format + ".ttf"})
	}
	plain, err := NewWithOptions(360, 72, 1, options)
	if err != nil {
		t.Fatal(err)
	}
	defer plain.Close()
	options.Hinting = HintingLight
	hinted, err := NewWithOptions(360, 72, 1, options)
	if err != nil {
		t.Fatal(err)
	}
	defer hinted.Close()
	for _, label := range []string{"\ue900", "\ue901", "\ue902", "\ue903"} {
		var captures [][]byte
		for _, b := range []*Backend{plain, hinted} {
			b.Clear(fluidui.NeutralLight().Background)
			b.Text(fluidui.Rect{X: 12, Y: 0, W: 336, H: 72}, label, 32, 400, fluidui.NeutralLight().Foreground, false, 0)
			captures = append(captures, textImagePixels(b.Image()))
		}
		if !bytes.Equal(captures[0], captures[1]) {
			t.Fatalf("hinting changed coloured glyph %q", label)
		}
	}
	if len(hinted.text.hinted.glyphs) != 0 {
		t.Fatal("colour glyph entered monochrome cache")
	}
}

func TestHintedTextLayerResizeAndRasterizationFailure(t *testing.T) {
	_ = hintedTestCache(t)
	options := fallbackTestOptions()
	options.Hinting = HintingLight
	b, err := NewWithOptions(360, 72, 1, options)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	box := fluidui.Rect{X: 12, Y: 0, W: 336, H: 72}
	theme := fluidui.NeutralLight()
	paint := func(target *Backend, label string) []byte {
		target.Clear(theme.Background)
		target.Text(box, label, 14, 500, theme.Foreground, false, 0)
		return textImagePixels(target.Image())
	}
	want := paint(b, "Hinted text")
	uploads := b.Stats().TextureUploads
	layer, err := b.NewLayer(360, 72)
	if err != nil {
		t.Fatal(err)
	}
	l := layer.(*Backend)
	if !bytes.Equal(want, paint(l, "Hinted text")) || b.Stats().TextureUploads != uploads {
		t.Fatal("layer did not reuse hinted glyph textures")
	}
	l.Close()
	if err := b.Resize(520, 96); err != nil {
		t.Fatal(err)
	}
	paint(b, "Hinted text")
	if b.Stats().TextureUploads != uploads {
		t.Fatal("resize discarded hinted glyphs")
	}
	// Simulate a failed native rasteriser on an uncached glyph: drawing still
	// uses the portable outline and records the failure for the application.
	b.text.hinted.sources[b.text.source].Close()
	fallback := paint(b, "Z")
	if b.FontHintingError() == nil {
		t.Fatal("missing rasterisation error")
	}
	saved := b.text.hinted
	b.text.hinted = nil
	portable := paint(b, "Z")
	b.text.hinted = saved
	if !bytes.Equal(fallback, portable) {
		t.Fatal("rasterisation failure lost text")
	}
}

type hintingFixture struct {
	Label                            string
	Size, Phase, Opacity, LineHeight float64
	Weight                           int
}

func TestHintedTextFrames(t *testing.T) {
	_ = hintedTestCache(t) // Skip only when the optional library is unavailable.
	data, err := os.ReadFile("../../../pkg/fluidui/testdata/font-hinting.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []hintingFixture
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	for _, scale := range []float64{1, 1.25, 2} {
		for _, hinting := range []FontHinting{HintingNone, HintingLight} {
			options := fallbackTestOptions()
			options.Hinting = hinting
			b, err := NewWithOptions(int(760*scale), int(672*scale), scale, options)
			if err != nil {
				t.Fatal(err)
			}
			for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
				t.Run(fmt.Sprintf("%gx/hint=%d/dark=%t", scale, hinting, theme.Dark), func(t *testing.T) {
					checkHintedFrame(t, b, fixtures, theme)
					saveHintedFrame(t, b, scale, hinting, theme.Dark)
				})
			}
			b.Close()
		}
	}
}

func checkHintedFrame(t *testing.T, b *Backend, fixtures []hintingFixture, theme fluidui.Theme) {
	t.Helper()
	draw := func() []byte {
		b.Clear(theme.Background)
		for i, f := range fixtures {
			paint := func() {
				b.Text(fluidui.Rect{X: 20 + f.Phase, Y: float64(i)*56 + (56-f.LineHeight)/2, W: 720, H: f.LineHeight}, f.Label, f.Size, f.Weight, theme.Foreground, false, 0)
			}
			if f.Opacity > 0 {
				b.Opacity(f.Opacity, paint)
			} else {
				paint()
			}
		}
		return textImagePixels(b.Image())
	}
	first := draw()
	uploads := b.Stats().TextureUploads
	second := draw()
	if !bytes.Equal(first, second) {
		t.Fatal("repeated hinted frame changed")
	}
	if b.Stats().TextureUploads != uploads {
		t.Fatal("warm frame uploaded glyphs again")
	}
	if err := b.FontHintingError(); err != nil {
		t.Fatal(err)
	}
}

func saveHintedFrame(t *testing.T, b *Backend, scale float64, hinting FontHinting, dark bool) {
	t.Helper()
	dir := os.Getenv("FLUIDUI_HINTING_CAPTURE_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(dir, fmt.Sprintf("font-hinting-%gx-%d-%t.png", scale, hinting, dark))
	f, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	pixels := textImagePixels(b.Image())
	if err := png.Encode(f, &image.RGBA{Pix: pixels, Stride: b.width * 4, Rect: image.Rect(0, 0, b.width, b.height)}); err != nil {
		t.Fatal(err)
	}
}
