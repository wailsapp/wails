package gpudraw

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/assets/cjk"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/glyphmask"
)

// cjkRegular returns the optional CJK font from the local cache. It downloads it
// only when FLUIDUI_FETCH_FONTS=1; otherwise the test is skipped.
func cjkRegular(t *testing.T) []byte {
	t.Helper()
	data, err := cjk.Load(context.Background(), os.Getenv("FLUIDUI_FETCH_FONTS") == "1")
	if err != nil {
		t.Skipf("CJK font not available (%v); set FLUIDUI_FETCH_FONTS=1 to download and cache it", err)
	}
	return data
}

func TestEmbeddedFallbackRegistersHintedSource(t *testing.T) {
	regular := cjkRegular(t)
	options := Options{FallbackFontData: []FontData{{Bytes: regular}}}
	plain, err := newFontCacheWithOptions(options)
	if err != nil {
		t.Fatal(err)
	}
	defer plain.close()
	options.Hinting = HintingLight
	hinted, err := newFontCacheWithOptions(options)
	if errors.Is(err, glyphmask.ErrUnavailable) {
		t.Skipf("optional hinted fonts unavailable: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer hinted.close()
	checkHintedShaping(t, hinted, plain, "FluidUI 你好日本語한국어", 20)
}

func TestEmbeddedFallbackSelectsRealCJKGlyphs(t *testing.T) {
	regular := cjkRegular(t)
	f, err := newFontCacheWithOptions(Options{FontData: assets.Manrope,
		FallbackFontData: []FontData{{Bytes: regular}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer f.close()
	fallback := f.fallback.explicit[0]
	for _, label := range []string{"你好世界", "日本語かなカナ", "繁體中文", "한국어"} {
		glyphs := text.AppendLazyGlyphs(nil, label, f.textFace(20, 20, 400), nil)
		if len(glyphs) < len([]rune(label)) {
			t.Fatalf("missing shaped glyphs in %q: %d", label, len(glyphs))
		}
		for _, glyph := range glyphs {
			if glyph.GID == 0 || glyph.GoTextFace().Source != fallback {
				t.Fatalf("%q selected missing/primary glyph: %+v", label, glyph)
			}
			if supported, _ := fallback.GlyphSupport(glyph.GID); !supported {
				t.Fatalf("%q glyph %d has no renderable outline", label, glyph.GID)
			}
		}
	}
	primary := f.face(20, 20, 400)
	compareGlyphLayout(t, text.AppendLazyGlyphs(nil, "FluidUI AV 123", f.textFace(20, 20, 400), nil),
		text.AppendLazyGlyphs(nil, "FluidUI AV 123", primary, nil))
	if len(f.seen) != 0 {
		t.Fatal("font selection allocated GPU textures")
	}
}

func TestEmbeddedFallbackRejectsMalformedDataAndCollectionIndex(t *testing.T) {
	for _, data := range []FontData{{}, {Bytes: []byte("invalid")}, {Bytes: assets.Manrope, Index: -1}, {Bytes: assets.Manrope, Index: 1}} {
		f, err := newFontCacheWithOptions(Options{FallbackFontData: []FontData{data}})
		if err == nil {
			f.close()
			t.Fatal("invalid embedded fallback accepted")
		}
		if !strings.Contains(err.Error(), "embedded fallback font 0") {
			t.Fatalf("missing fallback context: %v", err)
		}
	}
}

func TestEmbeddedFallbackFollowsExplicitFileOrder(t *testing.T) {
	regular := cjkRegular(t)
	f, err := newFontCacheWithOptions(Options{
		FallbackFonts:    []FontFile{{Path: "../assets/Manrope.ttf"}},
		FallbackFontData: []FontData{{Bytes: assets.Manrope}, {Bytes: regular}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer f.close()
	if len(f.fallback.explicit) != 3 || len(f.fallback.files) != 1 {
		t.Fatal("file and embedded fallbacks were not retained independently")
	}
	if got := f.fallback.choose([]rune("A"), "", 400, false); got != f.fallback.explicit[0] {
		t.Fatal("embedded fallback displaced the first explicit file")
	}
}
