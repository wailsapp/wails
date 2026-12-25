package font

import (
	"os"
	"testing"

	ot "github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype"
)

func variableFace(t testing.TB) *Face {
	t.Helper()
	src, err := os.Open("../../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { src.Close() })
	face, err := ParseTTF(src)
	if err != nil {
		t.Fatal(err)
	}
	return face
}

func TestVariationExtents(t *testing.T) {
	face := variableFace(t)
	glyph, _ := face.NominalGlyph('G')
	var prev GlyphExtents
	for i, weight := range []float32{400, 700, 400, 600, 700, 900, 400, 500, 600, 400} {
		face.SetVariations([]Variation{{Tag: ot.MustNewTag("wght"), Value: weight}})
		got, ok := face.GlyphExtents(glyph)
		want, rawOK := face.glyphExtentsRaw(glyph)
		if !ok || !rawOK || got != want || i == 1 && prev == got {
			t.Fatalf("weight %g: got %+v, want %+v, previous %+v", weight, got, want, prev)
		}
		prev = got
	}
}

func BenchmarkAlternatingExtents(b *testing.B) {
	face := variableFace(b)
	var glyphs []GID
	for _, r := range "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789" {
		g, _ := face.NominalGlyph(r)
		glyphs = append(glyphs, g)
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, w := range []float32{400, 600, 700} {
			face.SetVariations([]Variation{{Tag: ot.MustNewTag("wght"), Value: w}})
			for _, gid := range glyphs {
				face.GlyphExtents(gid)
			}
		}
	}
}

func TestExtentCacheState(t *testing.T) {
	f := variableFace(t)
	coords := []VarCoord{10}
	f.SetCoords(coords)
	ext := GlyphExtents{Width: 41}
	f.extentsCache.set(1, ext)
	coords[0] = 11
	f.SetCoords(coords)
	if _, ok := f.extentsCache.get(1); ok {
		t.Fatal("reused a different variation")
	}
	f.SetCoords([]VarCoord{10})
	if v, ok := f.extentsCache.get(1); !ok || v != ext {
		t.Fatal("lost previous variation")
	}
	f.SetCoords(nil)
	f.SetPpem(16, 16)
	f.SetCoords([]VarCoord{10})
	if _, ok := f.extentsCache.get(1); ok {
		t.Fatal("reused metrics across bitmap sizes")
	}
}

func TestExtentCacheLargeScript(t *testing.T) {
	f := &Face{extentsCache: newExtentsCache(65535)}
	for i := range 20 {
		f.extentsCache.set(GID(i*extentsPage), GlyphExtents{Width: 2})
	}
	f.SetCoords([]VarCoord{10})
	for _, item := range f.recentExtents {
		if item.cache != nil {
			t.Fatal("kept a large script in the spare cache")
		}
	}
	if _, ok := f.extentsCache.get(0); ok {
		t.Fatal("previous variation remains active")
	}
}
