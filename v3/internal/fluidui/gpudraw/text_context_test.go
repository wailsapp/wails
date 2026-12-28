package gpudraw

import (
	"math"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestBundledMonospaceUsesRealEqualAdvanceFaces(t *testing.T) {
	cache := testFontCache(t)
	b := &Backend{text: cache, scale: 1}
	sansNarrow, _ := b.Measure("iiii", 14, 400)
	sansWide, _ := b.Measure("WWWW", 14, 400)
	if sansNarrow == sansWide {
		t.Fatal("reference sans face should have proportional advances")
	}
	for _, size := range []float64{10, 14, 32} {
		b.WithFontFamily(fluidui.MonospaceFont, func() {
			for _, weight := range []int{400, 700} {
				narrow, _ := b.Measure("iiii", size, weight)
				wide, _ := b.Measure("WWWW", size, weight)
				if narrow <= 0 || math.Abs(narrow-wide) > 1.0/64 {
					t.Fatalf("Ioskeley Mono Term size=%g weight=%d unequal widths: %g %g", size, weight, narrow, wide)
				}
				if cache.face(size, size, weight).Source == cache.source {
					t.Fatal("monospace silently reused the proportional Inter source")
				}
			}
			if cache.face(size, size, 400).Source == cache.face(size, size, 700).Source {
				t.Fatal("bold code font should use its real bundled bold face")
			}
		})
	}
	if width, _ := b.Measure("iiii", 14, 400); width != sansNarrow || len(cache.seen) != 0 {
		t.Fatal("font context leaked or font measurement allocated GPU textures")
	}
}

func TestDefaultMonospaceCoversTerminalAndBoxDrawingGlyphs(t *testing.T) {
	cache := testFontCache(t)
	for _, sample := range []string{"▐▛███▛█", "┌─┐│└┘", "▸▹←↑→↓"} {
		if ok, _ := sourceSupports(cache.monoSource(false), []rune(sample)); !ok {
			t.Errorf("Ioskeley Mono Term is missing glyphs in %q", sample)
		}
	}
}

func TestParagraphDirectionShapesSupportedGlyphRuns(t *testing.T) {
	cache := testFontCache(t)
	b := &Backend{text: cache, scale: 1}
	// The middle Latin run uses a Unicode RTL override, keeping the test's
	// visible glyphs inside Inter's coverage while exercising mixed bidi order.
	const label = "abc \u202EDEF\u202C xyz"
	x := func(glyphs []text.LazyGlyph, index int) float64 {
		for _, glyph := range glyphs {
			if glyph.StartIndexInBytes == index {
				if glyph.GID == 0 {
					t.Fatal("test text resolved to a missing-glyph box")
				}
				return glyph.OriginX
			}
		}
		t.Fatalf("missing logical cluster %d", index)
		return 0
	}
	for _, scale := range []float64{1, 2} {
		face := cache.face(14*scale, 14, 400)
		ltr := text.AppendLazyGlyphs(nil, label, face, nil)
		if x(ltr, 0) >= x(ltr, strings.Index(label, "xyz")) {
			t.Fatal("LTR paragraph should place the first Latin run on the left")
		}
		b.WithTextDirection(fluidui.RightToLeft, func() {
			rtlFace := cache.face(14*scale, 14, 400)
			if rtlFace == face || rtlFace.Direction != text.DirectionRightToLeft {
				t.Fatal("paragraph direction did not select a separately keyed RTL face")
			}
			rtl := text.AppendLazyGlyphs(nil, label, rtlFace, &text.LayoutOptions{PrimaryAlign: text.AlignEnd})
			if x(rtl, 0) <= x(rtl, strings.Index(label, "xyz")) {
				t.Fatal("RTL paragraph did not reverse the outer run ordering")
			}
			if x(rtl, strings.Index(label, "D")) <= x(rtl, strings.Index(label, "F")) {
				t.Fatal("RTL run lost its internal glyph order")
			}
			width := trackingOffsets(rtl, 0, nil)
			measured, _ := text.Measure(label, rtlFace, 0)
			if math.Abs(width-measured) > 1.0/64 {
				t.Fatalf("RTL glyph coordinates do not share the measured left-origin span: %g vs %g", width, measured)
			}
		})
		if cache.face(14*scale, 14, 400) != face {
			t.Fatal("paragraph direction leaked outside its scope")
		}
	}
	if len(cache.seen) != 0 {
		t.Fatal("bidi shaping created GPU textures")
	}
}

func TestTextContextRestoresAfterPanic(t *testing.T) {
	cache := testFontCache(t)
	b := &Backend{text: cache, scale: 1}
	func() {
		defer func() { _ = recover() }()
		b.WithFontFamily(fluidui.MonospaceFont, func() {
			b.WithTextDirection(fluidui.RightToLeft, func() { panic("abort draw") })
		})
	}()
	if cache.family != "" || cache.direction != "" {
		t.Fatal("font or direction context leaked after an aborted draw")
	}
}
