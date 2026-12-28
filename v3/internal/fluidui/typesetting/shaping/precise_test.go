package shaping

import (
	"bytes"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/di"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/language"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/math/fixed"
)

func TestPreciseLongRunAndShaperReuse(t *testing.T) {
	face, err := font.ParseTTF(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	const count = 128
	runes := []rune(strings.Repeat("i", count))
	for _, size := range []float64{11, 14.5, 32, 256, 1024, 4096} {
		input := Input{Text: runes, RunEnd: len(runes), Direction: di.DirectionLTR, Face: face, Size: fixed.Int26_6(size * 64), Script: language.Latin}
		var shaper HarfbuzzShaper
		before := shaper.Shape(input)
		got := shaper.ShapePrecise(input)
		gid, _ := face.NominalGlyph('i')
		want := float64(face.HorizontalAdvance(gid)) * size / float64(face.Upem()) * count
		if math.Abs(float64(got.Advance)/64-want) > 1./64 {
			t.Errorf("%gpx: accumulated width=%g want=%g", size, float64(got.Advance)/64, want)
		}
		if got.Size != input.Size || got.Face != face || got.Runes != before.Runes {
			t.Fatal("precise shaping changed run metadata")
		}
		if !reflect.DeepEqual(shaper.Shape(input), before) {
			t.Fatal("precise shaping leaked state into ordinary shaping")
		}
	}
}

func TestPreciseDirectionsAndClusters(t *testing.T) {
	face, err := font.ParseTTF(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	sideways := di.DirectionTTB
	sideways.SetSideways(true)
	for _, direction := range []di.Direction{di.DirectionLTR, di.DirectionRTL, di.DirectionTTB, di.DirectionBTT, sideways} {
		runes := []rune("AV e\u0301 ffi")
		input := Input{Text: runes, RunEnd: len(runes), Direction: direction, Face: face, Size: fixed.I(14), Script: language.Latin}
		var shaper HarfbuzzShaper
		before, after := shaper.Shape(input), shaper.ShapePrecise(input)
		if before.Direction != after.Direction || len(before.Glyphs) != len(after.Glyphs) {
			t.Fatal("precise shaping changed direction or glyph selection")
		}
		for i, glyph := range after.Glyphs {
			prior := before.Glyphs[i]
			if glyph.GlyphID != prior.GlyphID || glyph.ClusterIndex != prior.ClusterIndex || glyph.RuneCount != prior.RuneCount || glyph.GlyphCount != prior.GlyphCount || glyph.Mask != prior.Mask {
				t.Fatalf("direction %v: glyph %d changed its cluster", direction, i)
			}
			if math.Abs(float64(glyph.Advance-prior.Advance)) > 2 || math.Abs(float64(glyph.XOffset-prior.XOffset)) > 2 || math.Abs(float64(glyph.YOffset-prior.YOffset)) > 2 {
				t.Fatalf("direction %v: glyph %d geometry changed beyond rounding", direction, i)
			}
		}
	}
}
