package gpudraw

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/glyphmask"
)

func hintedTestCache(t *testing.T) *fontCache {
	t.Helper()
	options := fallbackTestOptions()
	options.Hinting = HintingLight
	f, err := newFontCacheWithOptions(options)
	if errors.Is(err, glyphmask.ErrUnavailable) {
		t.Skipf("optional hinted fonts unavailable: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(f.close)
	return f
}

func TestHintingPreservesShapingAndFallbackSource(t *testing.T) {
	hinted := hintedTestCache(t)
	plain := fallbackTestCache(t)
	if hinted.mono != nil || hinted.monoBold != nil {
		t.Fatal("hinting loaded unused monospace faces")
	}
	for _, weight := range []int{400, 700} {
		source := hinted.monoSource(weight >= 600)
		if hinted.hinted.sources[source] == nil {
			t.Fatalf("missing rasteriser for monospace weight %d: %v", weight, hinted.hinted.err)
		}
	}
	for _, size := range []float64{11, 14, 17.5, 28, 40} {
		for _, label := range []string{"AV Wails Settings", "Slide 2", "日本語 مرحبا é"} {
			checkHintedShaping(t, hinted, plain, label, size)
		}
	}
}

func checkHintedShaping(t *testing.T, hinted, plain *fontCache, label string, size float64) {
	t.Helper()
	a := text.AppendLazyGlyphs(nil, label, hinted.textFace(size, size, 500), nil)
	b := text.AppendLazyGlyphs(nil, label, plain.textFace(size, size, 500), nil)
	if len(a) != len(b) {
		t.Fatal("hinting changed glyph count")
	}
	for i, g := range a {
		if g.OriginX != b[i].OriginX || g.OriginY != b[i].OriginY || g.AdvanceX != b[i].AdvanceX || g.ImageBounds != b[i].ImageBounds {
			t.Fatal("hinting changed layout")
		}
		if g.ImageBounds.Empty() {
			continue
		}
		face := g.GoTextFace()
		if face == nil || hinted.hinted.sources[face.Source] == nil {
			t.Fatalf("missing rasteriser for %q glyph %d", label, g.GID)
		}
	}
}

func TestHintingOptionsAndCacheBound(t *testing.T) {
	if _, err := newFontCacheWithOptions(Options{FontFile: "../assets/Inter.ttf", Hinting: 99}); err == nil {
		t.Fatal("accepted unknown hinting mode")
	}
	f := &hintedFonts{glyphs: make(map[hintedKey]hintedGlyph)}
	for i := 0; i < hintedGlyphLimit*2; i++ {
		f.remember(hintedKey{gid: uint32(i)}, hintedGlyph{})
	}
	if len(f.glyphs) != hintedGlyphLimit || len(f.order) != hintedGlyphLimit {
		t.Fatal("glyph cache is unbounded")
	}
	if _, ok := f.glyphs[hintedKey{gid: 0}]; ok {
		t.Fatal("old glyph was not evicted")
	}
}
