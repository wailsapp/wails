package gpudraw

import (
	"image"
	"math"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func testFontCache(t *testing.T) *fontCache {
	t.Helper()
	cache, err := newFontCache(filepath.Join("..", "assets", "Inter.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	return cache
}

// These tests only parse and shape fonts. They never initialize a renderer,
// realize a glyph image, or read pixels from a GPU surface.
func TestBundledDefaultFontMatchesExplicitInter(t *testing.T) {
	bundled, err := newFontCache("")
	if err != nil {
		t.Fatal(err)
	}
	defer bundled.close()
	explicit := testFontCache(t)
	defer explicit.close()
	for _, label := range []string{"FluidUI + ASMR", "AV Wails", "Find your flow."} {
		a, b := text.Measure(label, bundled.face(16, 16, 500), 0)
		c, d := text.Measure(label, explicit.face(16, 16, 500), 0)
		if a != c || b != d {
			t.Fatal("bundled font changed metrics")
		}
	}
}

func TestMeasureKeepsLogicalMetricsAcrossDeviceScales(t *testing.T) {
	cache := testFontCache(t)
	one := &Backend{text: cache, scale: 1}
	two := &Backend{text: cache, scale: 2}
	w1, h1 := one.Measure("Wails in motion", 14, 600)
	w2, h2 := two.Measure("Wails in motion", 14, 600)
	if w1 <= 0 || h1 <= 0 || w1 != w2 || h1 != h2 {
		t.Fatalf("logical metrics differ: (%g, %g), (%g, %g)", w1, h1, w2, h2)
	}
	if len(cache.seen) != 0 {
		t.Fatal("measuring text created glyph textures")
	}
	width, height := one.Measure("", 14, 600)
	if width != 0 || height != h1 {
		t.Fatalf("empty label must retain the font line height: %g, %g", width, height)
	}
}

func TestFontCacheSeparatesWeightAndOpticalSize(t *testing.T) {
	cache := testFontCache(t)
	regular := cache.face(28, 14, 400)
	if regular != cache.face(28, 14, 400) {
		t.Fatal("repeated face parameters did not reuse the face")
	}
	bold := cache.face(28, 14, 700)
	display := cache.face(28, 28, 400)
	if regular == bold || regular == display {
		t.Fatal("weight and optical size must have separate immutable faces")
	}
	regularWidth, _ := text.Measure("Wails in motion", regular, 0)
	boldWidth, _ := text.Measure("Wails in motion", bold, 0)
	if regularWidth == boldWidth {
		t.Fatal("variable font weight did not affect shaping")
	}
}

func TestGPUTextShapingPreservesKerning(t *testing.T) {
	cache := testFontCache(t)
	face := cache.face(30, 30, 400)
	pair, _ := text.Measure("AV", face, 0)
	a, _ := text.Measure("A", face, 0)
	v, _ := text.Measure("V", face, 0)
	if pair >= a+v {
		t.Fatalf("expected Inter's AV kerning, got pair %g versus separate %g", pair, a+v)
	}
}

func TestInterKerningIncludesLaterCoverageRanges(t *testing.T) {
	cache := testFontCache(t)
	face := cache.face(32, 32, 500)
	// Native HarfBuzz/Skia measurements of the bundled Inter asset. These
	// lower-case pairs appear after an earlier GPOS coverage range saturates
	// one digest mask. The pinned unpatched Go shaper incorrectly skips them.
	for _, tc := range []struct {
		label string
		width float64
	}{
		{"yo", 34.126251},
		{"ow", 42.141556},
		{"w.", 29.703125},
		{"Find your flow.", 204.111557},
	} {
		width, _ := text.Measure(tc.label, face, 0)
		if math.Abs(width-tc.width) > 1.0/64 {
			t.Fatalf("%q lost font kerning: advance %g, reference %g", tc.label, width, tc.width)
		}
	}
	// Verify actual shaped glyph advances too, so a measurement-only
	// correction cannot leave the displayed label at its old wider spacing.
	glyphs := text.AppendLazyGlyphs(nil, "w.", face, nil)
	if len(glyphs) != 2 || glyphs[0].GID == glyphs[1].GID {
		t.Fatalf("unexpected Inter pair shaping: %+v", glyphs)
	}
	if advance := glyphs[0].AdvanceX + glyphs[1].AdvanceX; advance != 29.703125 {
		t.Fatalf("displayed glyph positions omitted the kerning pair: advance %g", advance)
	}
}

func TestTextOriginSnapsLogicalBaselineBeforeScaling(t *testing.T) {
	bounds := fluidui.Rect{X: 10, Y: 7, W: 101, H: 21}
	x, y := textOrigin(bounds, 40.005, 13.25, 3.5, 1, true)
	if x != 40.484375 {
		t.Fatalf("centered text lost the reference's 1/64 pixel rounding: %g", x)
	}
	if baseline := y + 13; baseline != 22 {
		t.Fatalf("baseline not snapped in logical pixels: %g", baseline)
	}
	x, _ = textOrigin(bounds, 40.005, 13.25, 3.5, 1, false)
	if x != bounds.X {
		t.Fatalf("left aligned text moved: %g", x)
	}
}

func TestInterGlyphImagesRetainSnappedBaselines(t *testing.T) {
	cache := testFontCache(t)
	// Expected origins/baselines use this asset's Inter font metrics, rather
	// than duplicating the placement formula. The 32px case has an integral
	// ascent; smaller UI sizes expose fractional-ascent filtering regressions.
	cases := []struct {
		size, scale, originPixels, baselinePixels float64
	}{
		{10, 1, 14, 23}, {10, 2, 27, 46},
		{12, 1, 12, 23}, {12, 2, 23, 46},
		{14, 1, 11, 24}, {14, 2, 21, 48},
		{32, 1, -1, 30}, {32, 2, -2, 60},
	}
	for _, tc := range cases {
		face := cache.face(tc.size*tc.scale, tc.size, 400)
		metrics := face.Metrics()
		glyphs := text.AppendLazyGlyphs(nil, "Hg", face, nil)
		if len(glyphs) != 2 {
			t.Fatalf("Inter test label shaped to %d glyphs", len(glyphs))
		}
		_, y := textOrigin(fluidui.Rect{X: 10, Y: 7, W: 100, H: 24}, 0, metrics.HAscent, metrics.HDescent, tc.scale, false)
		if got := y * tc.scale; got != tc.originPixels {
			t.Fatalf("%gpx at %gx: image origin %gpx, want %gpx", tc.size, tc.scale, got, tc.originPixels)
		}
		for _, glyph := range glyphs {
			if glyph.ImageBounds.Empty() {
				t.Fatal("Inter test glyph has no drawable bounds")
			}
			top := y*tc.scale + float64(glyph.ImageBounds.Min.Y)
			if top != math.Trunc(top) {
				t.Fatalf("%gpx at %gx: glyph bitmap falls between device pixels at %g", tc.size, tc.scale, top)
			}
			// LazyGlyph's real origin is quantized by the rasterizer before
			// producing ImageBounds, independently of our placement helper.
			if baseline := y*tc.scale + math.Trunc(glyph.OriginY); baseline != tc.baselinePixels {
				t.Fatalf("%gpx at %gx: composed baseline %gpx, want %gpx", tc.size, tc.scale, baseline, tc.baselinePixels)
			}
		}
	}
	if len(cache.seen) != 0 || len(cache.pages) != 0 {
		t.Fatal("baseline regression test unexpectedly allocated GPU glyph textures")
	}
}

func TestTrackingKeepsClustersTogetherAndResetsForNewLines(t *testing.T) {
	glyphs := []text.LazyGlyph{
		{StartIndexInBytes: 0, EndIndexInBytes: 3, OriginY: 14, OriginX: 0, AdvanceX: 9},
		{StartIndexInBytes: 0, EndIndexInBytes: 3, OriginY: 14, OriginX: 9, AdvanceX: 0},
		{StartIndexInBytes: 3, EndIndexInBytes: 4, OriginY: 14, OriginX: 9, AdvanceX: 8},
		{StartIndexInBytes: 5, EndIndexInBytes: 6, OriginY: 32, OriginX: 0, AdvanceX: 10},
	}
	var offsets []float64
	width := trackingOffsets(glyphs, 2, func(_ int, offset float64) { offsets = append(offsets, offset) })
	if !reflect.DeepEqual(offsets, []float64{0, 0, 2, 0}) || width != 21 {
		t.Fatalf("tracking split a cluster or leaked across lines: offsets %v, width %g", offsets, width)
	}
}

func TestMeasureRejectsInvalidFontSizes(t *testing.T) {
	b := &Backend{text: testFontCache(t), scale: 1}
	for _, size := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		w, h := b.Measure("Wails", size, 400)
		if w != 0 || h != 0 {
			t.Fatalf("invalid size %g returned %g, %g", size, w, h)
		}
	}
}

func TestGlyphAtlasShelfPacksPaddedNonOverlappingGlyphs(t *testing.T) {
	var shelf glyphShelf
	var regions []image.Rectangle
	for i := 0; i < 300; i++ {
		width, height := 11+i%35, 17+i%27
		region, ok := shelf.reserve(width, height)
		if !ok {
			t.Fatal("small glyph set did not fit in the atlas")
		}
		if region.Dx() != width || region.Dy() != height || !region.In(image.Rect(1, 1, glyphAtlasSize-1, glyphAtlasSize-1)) {
			t.Fatalf("glyph region lost its size or transparent padding: %v", region)
		}
		for _, other := range regions {
			if region.Inset(-1).Overlaps(other.Inset(-1)) {
				t.Fatalf("padded glyphs overlap: %v, %v", region, other)
			}
		}
		regions = append(regions, region)
	}
}

func TestGlyphAtlasShelfRejectsOverflowWithoutMovingCursor(t *testing.T) {
	var shelf glyphShelf
	region, ok := shelf.reserve(glyphAtlasSize-2, glyphAtlasSize-2)
	if !ok || region != image.Rect(1, 1, glyphAtlasSize-1, glyphAtlasSize-1) {
		t.Fatalf("full-page glyph does not fit: %v, %v", region, ok)
	}
	before := shelf
	if _, ok := shelf.reserve(1, 1); ok || shelf != before {
		t.Fatal("full atlas accepted another glyph or moved its cursor")
	}
	for _, size := range []int{-1, 0, glyphAtlasSize} {
		if _, ok := shelf.reserve(size, 1); ok || shelf != before {
			t.Fatalf("invalid glyph width %d changed the shelf", size)
		}
	}
}
