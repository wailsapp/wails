package gpudraw

import (
	"encoding/json"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/fontscan"
)

func fallbackTestOptions() Options {
	return Options{FontFile: "../assets/Inter.ttf", FallbackFonts: []FontFile{
		{Path: "../../../pkg/fluidui/testdata/fonts/NotoSansArabic.ttf"},
		{Path: "../gpu/text/testdata/MPLUS1p-Regular.ttf"},
	}}
}

func fallbackTestCache(t *testing.T) *fontCache {
	t.Helper()
	f, err := newFontCacheWithOptions(fallbackTestOptions())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(f.close)
	return f
}

func TestFallbackKeepsPrimaryMetricsAndGlyphPositions(t *testing.T) {
	f := fallbackTestCache(t)
	for _, direction := range []fluidui.Direction{fluidui.LeftToRight, fluidui.RightToLeft} {
		f.direction = direction
		for _, size := range []float64{14, 28} {
			primary, fallback := f.face(size, 14, 400), f.textFace(size, 14, 400)
			if primary.Metrics() != fallback.Metrics() {
				t.Fatal("fallback changed primary line metrics")
			}
			for _, label := range []string{"AV Wails in motion", "é 123", "", "abc \u202eDEF\u202c xyz"} {
				wantW, wantH := text.Measure(label, primary, 20)
				gotW, gotH := text.Measure(label, fallback, 20)
				if gotW != wantW || gotH != wantH {
					t.Fatalf("primary measurement changed: %q (%g,%g) != (%g,%g)", label, gotW, gotH, wantW, wantH)
				}
				got := text.AppendLazyGlyphs(nil, label, fallback, nil)
				want := text.AppendLazyGlyphs(nil, label, primary, nil)
				compareGlyphLayout(t, got, want)
			}
		}
	}
	if len(f.seen) != 0 {
		t.Fatal("font measurement/shaping allocated GPU textures")
	}
}

func compareGlyphLayout(t *testing.T, got, want []text.LazyGlyph) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("glyph count %d, want %d", len(got), len(want))
	}
	for i := range got {
		a, b := got[i], want[i]
		if a.GID != b.GID || a.StartIndexInBytes != b.StartIndexInBytes || a.EndIndexInBytes != b.EndIndexInBytes || a.OriginX != b.OriginX || a.OriginY != b.OriginY || a.AdvanceX != b.AdvanceX || a.ImageBounds != b.ImageBounds {
			t.Fatalf("glyph %d layout changed: %+v != %+v", i, a, b)
		}
	}
}

func TestFallbackShapesMixedScriptsAndKeepsLogicalIndices(t *testing.T) {
	f := fallbackTestCache(t)
	for _, direction := range []fluidui.Direction{fluidui.LeftToRight, fluidui.RightToLeft} {
		f.direction = direction
		face := f.textFace(20, 20, 400)
		for _, label := range []string{"AV 日本語 AV", "AV مرحبا AV", "AV が AV", "مرحبا 日本語 hello", "日本語\nمرحبا"} {
			glyphs := text.AppendLazyGlyphs(nil, label, face, &text.LayoutOptions{LineSpacing: 26, PrimaryAlign: text.AlignStart})
			for _, g := range glyphs {
				if g.GID == 0 && !g.ImageBounds.Empty() {
					t.Fatalf("missing glyph in %q at byte %d", label, g.StartIndexInBytes)
				}
				if g.StartIndexInBytes < 0 || g.EndIndexInBytes > len(label) || g.StartIndexInBytes >= g.EndIndexInBytes {
					t.Fatalf("invalid cluster bounds %+v for %q", g, label)
				}
			}
			width, _ := text.Measure(label, face, 26)
			left := math.Inf(1)
			right := math.Inf(-1)
			for _, g := range glyphs {
				left = min(left, g.OriginX)
				right = max(right, g.OriginX+g.AdvanceX)
			}
			if math.Abs(right-left-width) > 1./64 {
				t.Fatalf("draw/measure span mismatch for %q: %g != %g", label, right-left, width)
			}
		}
	}
	face := f.textFace(20, 20, 400)
	const label = "abc مرحبا xyz"
	glyphs := text.AppendLazyGlyphs(nil, label, face, &text.LayoutOptions{PrimaryAlign: text.AlignEnd})
	x := func(at int) float64 {
		for _, g := range glyphs {
			if g.StartIndexInBytes == at {
				return g.OriginX
			}
		}
		t.Fatalf("missing cluster %d", at)
		return 0
	}
	if x(0) <= x(strings.Index(label, "xyz")) {
		t.Fatal("fallback lost RTL paragraph ordering")
	}
	if x(strings.Index(label, "م")) <= x(strings.Index(label, "ا")) {
		t.Fatal("fallback lost Arabic run ordering")
	}
}

func TestFallbackShaperPreservesContextAcrossFontRuns(t *testing.T) {
	f := fallbackTestCache(t)
	data, err := os.Open("../../../pkg/fluidui/testdata/fonts/NotoSansArabic.ttf")
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()
	second, err := text.NewGoTextFaceSourceAt(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	first := &text.GoTextFace{Source: f.fallback.explicit[0], Size: 24}
	other := &text.GoTextFace{Source: second, Size: 24}
	face, err := text.NewFallbackFace(first, func(cluster []rune) *text.GoTextFace {
		if cluster[0] == 'ح' {
			return other
		}
		return first
	})
	if err != nil {
		t.Fatal(err)
	}
	const label = "مرحبا"
	got := text.AppendLazyGlyphs(nil, label, face, nil)
	want := text.AppendLazyGlyphs(nil, label, first, nil)
	// Arabic joining forms need the surrounding paragraph. Cross-font GPOS
	// kerning cannot span this artificial face boundary, so advances may differ.
	if len(got) != len(want) {
		t.Fatalf("joining changed glyph count: %d != %d", len(got), len(want))
	}
	for i, g := range got {
		if g.GID != want[i].GID || g.StartIndexInBytes != want[i].StartIndexInBytes || g.EndIndexInBytes != want[i].EndIndexInBytes || g.OriginY != want[i].OriginY {
			t.Fatalf("font split lost Arabic context at glyph %d: %+v != %+v", i, g, want[i])
		}
	}
	isolated := text.AppendLazyGlyphs(nil, "ح", other, nil)
	for _, g := range got {
		if g.StartIndexInBytes == strings.Index(label, "ح") && g.GID == isolated[0].GID {
			t.Fatal("fallback shaped the Arabic letter in isolation")
		}
	}
}

func TestFallbackConfigurationErrorsAndCacheReuse(t *testing.T) {
	for _, file := range []FontFile{{Path: filepath.Join(t.TempDir(), "missing.ttf")}, {Path: "../assets/Inter.ttf", Index: -1}, {Path: "../assets/Inter.ttf", Index: 1}} {
		_, err := newFontCacheWithOptions(Options{FontFile: "../assets/Inter.ttf", FallbackFonts: []FontFile{file}})
		if err == nil || !strings.Contains(err.Error(), "fallback font") {
			t.Fatalf("invalid explicit fallback %+v: %v", file, err)
		}
	}
	f := fallbackTestCache(t)
	face := f.textFace(14, 14, 400)
	for range 2 {
		text.Measure("مرحبا 日本語", face, 20)
	}
	counts := []int{len(f.fallback.files), len(f.fallback.chosen), len(f.faces), len(f.fallbackFaces)}
	for range 10 {
		if f.textFace(14, 14, 400) != face {
			t.Fatal("fallback face was not cached")
		}
		text.Measure("مرحبا 日本語", face, 20)
	}
	if got := []int{len(f.fallback.files), len(f.fallback.chosen), len(f.faces), len(f.fallbackFaces)}; !reflect.DeepEqual(got, counts) {
		t.Fatalf("unchanged text expanded caches: %v -> %v", counts, got)
	}
	if f.fallback.system != nil {
		t.Fatal("explicit configuration unexpectedly discovered system fonts")
	}
}

func TestFallbackCachesFontLoadFailures(t *testing.T) {
	f := fallbackTestCache(t)
	location := fontscan.Location{File: filepath.Join(t.TempDir(), "removed-font.ttf")}
	b := &Backend{text: f}
	if f.fallback.systemSource(location) != nil || b.FontFallbackError() == nil {
		t.Fatal("missing system font must report a nonfatal load error")
	}
	firstError := b.FontFallbackError()
	if f.fallback.systemSource(location) != nil || b.FontFallbackError() != firstError {
		t.Fatal("repeated layout retried a failed font or accumulated duplicate errors")
	}
	face := f.textFace(14, 14, 400)
	for _, label := range []string{"Wails", "مرحبا", "日本語"} {
		for _, g := range text.AppendLazyGlyphs(nil, label, face, nil) {
			if g.GID == 0 {
				t.Fatalf("optional system font failure broke explicit font %q", label)
			}
		}
	}
}

func TestFallbackMeasurementsMatchBrowser(t *testing.T) {
	data, err := os.ReadFile("../../../pkg/fluidui/testdata/font-fallback.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Label       string
		Size, Width float64
		Weight      int
		Direction   fluidui.Direction
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	f := fallbackTestCache(t)
	for _, tc := range cases {
		f.direction = tc.Direction
		face := f.textFace(tc.Size, tc.Size, tc.Weight)
		width, _ := text.Measure(tc.Label, face, 0)
		// go-text quantises each glyph's advance/positioning at 1/64px;
		// Chromium retains finer advances before quantising layout. Allow one
		// unit per glyph plus the final layout unit, not a percentage of width.
		// This checks font selection/shaping, not exact browser raster fidelity.
		glyphs := text.AppendLazyGlyphs(nil, tc.Label, face, nil)
		tolerance := float64(len(glyphs)+1) / 64
		if math.Abs(width-tc.Width) > tolerance {
			t.Errorf("%q %gpx %s: width %g, browser %g", tc.Label, tc.Size, tc.Direction, width, tc.Width)
		}
		t.Logf("%q %gpx %s: native=%g browser=%g delta=%g", tc.Label, tc.Size, tc.Direction, width, tc.Width, width-tc.Width)
	}
}

func TestInstalledSystemFontFallback(t *testing.T) {
	if os.Getenv("FLUIDUI_SYSTEM_FONT_TESTS") != "1" {
		t.Skip("set FLUIDUI_SYSTEM_FONT_TESTS=1 to verify installed fonts")
	}
	f, err := newFontCacheWithOptions(Options{FontFile: "../assets/Inter.ttf", SystemFonts: true})
	if err != nil {
		t.Fatal(err)
	}
	defer f.close()
	for _, label := range []string{"مرحبا", "日本語", "क्ष", "👩🏽‍💻", "🇦🇺", "1️⃣", "❤️", "⌚", "☕"} {
		t.Run(label, func(t *testing.T) {
			face := f.textFace(20, 20, 400)
			glyphs := text.AppendLazyGlyphs(nil, label, face, nil)
			if len(glyphs) == 0 {
				t.Fatal("no glyphs")
			}
			for _, g := range glyphs {
				if g.GID == 0 && !g.ImageBounds.Empty() {
					t.Fatalf("system fonts did not cover %q", label)
				}
			}
			cluster := []rune(label)
			source := f.fallback.resolve(cluster, f.source, "", 400)
			if source == f.source {
				t.Fatalf("missing system fallback for %q", label)
			}
			t.Logf("%q -> %s; %d glyphs", label, source.Metadata().Family, len(glyphs))
			if emojiCluster(cluster) {
				if supported, colored := sourceSupports(source, cluster); !supported || !colored {
					t.Fatal("installed emoji fallback is not a supported colour font")
				}
				// HarfBuzz can retain an invisible variation selector as a
				// zero-advance space (Apple Color Emoji). It must belong to
				// the same cluster and must not add ink or change spacing.
				painted := 0
				for _, g := range glyphs {
					if g.StartIndexInBytes != 0 || g.EndIndexInBytes != len(label) {
						t.Fatalf("emoji split at byte range %d..%d", g.StartIndexInBytes, g.EndIndexInBytes)
					}
					if !g.ImageBounds.Empty() {
						painted++
					} else if g.AdvanceX != 0 || g.AdvanceY != 0 {
						t.Fatal("invisible emoji glyph changed spacing")
					}
				}
				if painted != 1 {
					t.Fatalf("emoji cluster painted %d glyphs", painted)
				}
			}
		})
	}
	if err := (&Backend{text: f}).FontFallbackError(); err != nil {
		t.Fatal(err)
	}
}

func TestFallbackEmojiPresentation(t *testing.T) {
	for _, label := range []string{"⌚", "☕", "👩🏽‍💻", "🇦🇺", "1️⃣", "1⃣", "❤️", "🏳️"} {
		if !emojiCluster([]rune(label)) {
			t.Errorf("%q should prefer emoji presentation", label)
		}
	}
	for _, label := range []string{"", "A", "A️", "1", "❤", "🏳", "⌚︎", "☕︎"} {
		if emojiCluster([]rune(label)) {
			t.Errorf("%q should prefer text presentation", label)
		}
	}
}

type overriddenFontCmap struct {
	font.Cmap
	character rune
	glyph     font.GID
}

func (c overriddenFontCmap) Lookup(ch rune) (font.GID, bool) {
	if ch == c.character {
		return c.glyph, true
	}
	return c.Cmap.Lookup(ch)
}
