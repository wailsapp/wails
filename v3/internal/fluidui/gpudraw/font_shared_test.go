package gpudraw

import (
	"bytes"
	"io"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/fontscan"
)

func fontSharedFixture(t *testing.T, path string) (*fontFallback, *font.Face) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := font.ParseTTF(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	fm := fontscan.NewFontMap(log.New(io.Discard, "", 0))
	fm.AddFace(candidate, fontscan.Location{File: path}, candidate.Font.Describe())
	return fontSharedFallback(fm), candidate
}

func fontSharedFallback(fm *fontscan.FontMap) *fontFallback {
	return &fontFallback{
		system: fm, files: make(map[FontFile]*text.GoTextFaceSource),
		chosen: make(map[clusterFontKey]*text.GoTextFaceSource),
	}
}

func fontSharedPreferred(t *testing.T, f *fontFallback, label string, weight int) *text.GoTextFaceSource {
	t.Helper()
	source, _ := f.preferredSystemSource([]rune(label), "", weight, false)
	if source == nil || f.err != nil {
		t.Fatalf("shared font selection failed: source=%v err=%v", source != nil, f.err)
	}
	return source
}

func TestFontSharedPreferredRetainsFontAndIsolatesMutableFaces(t *testing.T) {
	f, candidate := fontSharedFixture(t, "../assets/Inter.ttf")
	candidate.SetVariations([]font.Variation{{Tag: font.Tag(0x77676874), Value: 650}, {Tag: font.Tag(0x6f70737a), Value: 25}})
	candidate.SetPpem(31, 43)
	wantCoords := append([]font.VarCoord(nil), candidate.Coords()...)
	first := fontSharedPreferred(t, f, "Wails", 400)
	second := fontSharedPreferred(t, fontSharedFallback(f.system), "Wails", 700)
	firstFace, secondFace := first.UnsafeInternal().(*font.Face), second.UnsafeInternal().(*font.Face)
	if firstFace.Font != candidate.Font || secondFace.Font != candidate.Font {
		t.Fatal("preferred fallback reparsed FontMap's already-loaded immutable font")
	}
	if first == second || firstFace == secondFace || firstFace == candidate || secondFace == candidate {
		t.Fatal("independent sources shared a mutable face or source cache")
	}
	if got := fontSharedPreferred(t, f, "AV", 700); got != first {
		t.Fatal("repeated selection did not reuse this fallback's source cache")
	}
	if x, y := candidate.Ppem(); x != 31 || y != 43 || !reflect.DeepEqual(candidate.Coords(), wantCoords) {
		t.Fatal("source initialisation or support checks mutated FontMap's face")
	}
}

func TestFontSharedVariationsMatchIndependentLegacySource(t *testing.T) {
	f, candidate := fontSharedFixture(t, "../assets/Inter.ttf")
	candidate.SetVariations([]font.Variation{{Tag: font.Tag(0x77676874), Value: 900}})
	candidate.SetPpem(71, 89)
	wantCoords := append([]font.VarCoord(nil), candidate.Coords()...)
	sources := []*text.GoTextFaceSource{
		fontSharedPreferred(t, f, "AV", 400),
		fontSharedPreferred(t, fontSharedFallback(f.system), "AV", 700),
	}
	resource, err := os.Open("../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	reference, err := loadFontSource(resource, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(reference.AppendVariationAxes(nil)) == 0 {
		t.Fatal("variable-font fixture no longer has variation axes")
	}
	for _, source := range sources {
		if source.Metadata() != reference.Metadata() || !reflect.DeepEqual(source.AppendVariationAxes(nil), reference.AppendVariationAxes(nil)) {
			t.Fatal("shared font lost metadata or variation axes")
		}
	}
	const label = "AV Wails e\u0301"
	widths := make(map[float32]float64)
	for _, weight := range []float32{200, 900, 400, 700, 200} {
		for i, source := range sources {
			size := []float64{14.5, 31.25}[i]
			actual := fontSharedFace(source, size, weight)
			expected := fontSharedFace(reference, size, weight)
			widths[weight] = assertFontSharedLayout(t, label, actual, expected)
		}
	}
	if widths[200] == widths[900] {
		t.Fatal("test did not exercise visibly different variable weights")
	}
	if x, y := candidate.Ppem(); x != 71 || y != 89 || !reflect.DeepEqual(candidate.Coords(), wantCoords) {
		t.Fatal("shaping shared font mutated FontMap's independent face state")
	}
}

func assertFontSharedLayout(t *testing.T, label string, actual, expected *text.GoTextFace) float64 {
	t.Helper()
	if actual.Metrics() != expected.Metrics() {
		t.Fatal("shared font inherited FontMap face's variation metrics")
	}
	compareGlyphLayout(t, text.AppendLazyGlyphs(nil, label, actual, nil), text.AppendLazyGlyphs(nil, label, expected, nil))
	gotWidth, gotHeight := text.Measure(label, actual, 0)
	wantWidth, wantHeight := text.Measure(label, expected, 0)
	if gotWidth != wantWidth || gotHeight != wantHeight {
		t.Fatalf("interleaved sources changed layout: (%g,%g) != (%g,%g)", gotWidth, gotHeight, wantWidth, wantHeight)
	}
	return gotWidth
}

func TestFontSharedVariationAxesCopy(t *testing.T) {
	_, candidate := fontSharedFixture(t, "../assets/Inter.ttf")
	axes := candidate.Font.AppendVariationAxes(nil)
	if len(axes) == 0 {
		t.Fatal("variable-font fixture no longer has variation axes")
	}
	prefixed := candidate.Font.AppendVariationAxes(append(axes[:0:0], axes[0]))
	if len(prefixed) != len(axes)+1 || prefixed[0] != axes[0] || !reflect.DeepEqual(prefixed[1:], axes) {
		t.Fatal("parsed-font variation accessor lost append prefix or axis order")
	}
	prefixed[1].Minimum--
	if !reflect.DeepEqual(candidate.Font.AppendVariationAxes(nil), axes) {
		t.Fatal("mutating returned axis records changed the immutable font")
	}
}

func fontSharedFace(source *text.GoTextFaceSource, size float64, weight float32) *text.GoTextFace {
	face := &text.GoTextFace{Source: source, Size: size}
	face.SetVariation(text.Tag(0x77676874), weight)
	face.SetVariation(text.Tag(0x6f70737a), 14.5)
	return face
}

func TestFontSharedFallbackSurvivesParentLayerClose(t *testing.T) {
	b, err := New(100, 80, 1.25, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	fallback, candidate := fontSharedFixture(t, "../../../pkg/fluidui/testdata/fonts/NotoSansArabic.ttf")
	b.text.fallback = fallback
	layer, err := b.NewLayer(80, 60)
	if err != nil {
		t.Fatal(err)
	}
	child := layer.(*Backend)
	t.Cleanup(child.Close)
	const label = "AV مرحبا AV"
	wantWidth, wantHeight := b.Measure(label, 14.5, 400)
	source := fallback.resolve([]rune("مرحبا"), b.text.source, "", 400)
	if source.UnsafeInternal().(*font.Face).Font != candidate.Font {
		t.Fatal("layer fallback did not share the FontMap's parsed font")
	}
	cache := b.text
	b.Close()
	if width, height := child.Measure(label, 14.5, 400); width != wantWidth || height != wantHeight {
		t.Fatal("closing parent invalidated child's shared fallback font")
	}
	child.Close()
	if cache.source != nil || cache.fallback != nil || len(cache.faces) != 0 || len(cache.fallbackFaces) != 0 {
		t.Fatal("last layer retained source and fallback caches")
	}
	if gid, ok := candidate.NominalGlyph('م'); !ok || gid == 0 {
		t.Fatal("closing renderer caches invalidated the independent FontMap font")
	}
}

func TestFontSharedPreferredKeepsExistingSourceCache(t *testing.T) {
	const path = "../assets/Inter.ttf"
	f, candidate := fontSharedFixture(t, path)
	resource, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	existing, err := loadFontSource(resource, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.files[FontFile{Path: path}] = existing
	if got := f.sourceForSystemFace(candidate); got != existing {
		t.Fatal("preferred font replaced an already loaded explicit or file source")
	}
	if len(f.files) != 1 {
		t.Fatal("preferred selection added a duplicate source cache entry")
	}
}

func TestFontSharedLoadedFontDoesNotReopenOrigin(t *testing.T) {
	data, err := os.ReadFile("../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "font.ttf")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	f, candidate := fontSharedFixture(t, path)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	source := fontSharedPreferred(t, f, "Wails", 400)
	if source.UnsafeInternal().(*font.Face).Font != candidate.Font {
		t.Fatal("already loaded font was replaced after its file disappeared")
	}
	if len(source.AppendVariationAxes(nil)) == 0 {
		t.Fatal("parsed font lost its variation axes without the original file")
	}
}

func TestFontSharedUnknownOriginUsesCompactIndexFallback(t *testing.T) {
	const path = "../../../pkg/fluidui/testdata/fonts/NotoSansArabic.ttf"
	const label = "مرحبا"
	f, candidate := fontSharedFixture(t, path)
	unknownMap := fontscan.NewFontMap(log.New(io.Discard, "", 0))
	unknownMap.AddFace(candidate, fontscan.Location{}, candidate.Font.Describe())
	f.system = unknownMap
	for _, face := range []*font.Face{nil, {}, candidate} {
		if f.sourceForSystemFace(face) != nil {
			t.Fatal("invalid or unknown-origin face created a cached source")
		}
	}
	if len(f.files) != 0 || f.err != nil {
		t.Fatal("unknown origin aliased an empty cache key or produced a load error")
	}
	if got, _ := f.preferredSystemSource([]rune(label), "", 400, false); got != nil {
		t.Fatal("unknown FontMap origin was accepted by preferred selection")
	}
	var runes fontscan.RuneSet
	for _, ch := range label {
		runes.Add(ch)
	}
	f.footprints = []fontscan.Footprint{{Location: fontscan.Location{File: path}, Runes: runes}}
	source := f.chooseSystem([]rune(label), "", 400, false)
	if source == nil || f.err != nil {
		t.Fatalf("unknown preferred origin blocked compact-index fallback: %v", f.err)
	}
	if supported, _ := sourceSupports(source, []rune(label)); !supported {
		t.Fatal("compact-index fallback lost the supported Arabic cluster")
	}
	if len(f.files) != 1 || f.files[FontFile{Path: path}] != source {
		t.Fatal("compact-index fallback did not cache its known file origin")
	}
	if _, exists := f.files[FontFile{}]; exists {
		t.Fatal("unknown origin leaked an empty source-cache key")
	}
}

func TestFontSharedPreferredRegistersHintedCoverage(t *testing.T) {
	hinted := hintedTestCache(t)
	fallback, candidate := fontSharedFixture(t, "../assets/Inter.ttf")
	fallback.hinted = hinted.hinted
	source := fallback.sourceForSystemFace(candidate)
	if source == nil || hinted.hinted.sources[source] == nil {
		t.Fatalf("shared system font lost hinted coverage: %v", fallback.err)
	}
	if source.UnsafeInternal().(*font.Face).Font != candidate.Font {
		t.Fatal("hinting discarded the shared parsed font")
	}
}
