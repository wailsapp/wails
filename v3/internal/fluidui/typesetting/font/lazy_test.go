package font

import (
	"bytes"
	"os"
	"reflect"
	"testing"

	ot "github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype/tables"
	tu "github.com/wailsapp/wails/v3/internal/fluidui/typesetting/testutils"
)

// Glyphs parsed one at a time are the glyphs of the whole table, parsed at once.
func TestLazyTablesMatchWholeTables(t *testing.T) {
	for _, name := range []string{"Inter.ttf", "Manrope.ttf", "IoskeleyMonoTerm-Regular.ttf"} {
		data, err := os.ReadFile("../../assets/" + name)
		tu.AssertNoErr(t, err)
		ld, err := ot.NewLoader(bytes.NewReader(data))
		tu.AssertNoErr(t, err)
		ft, err := NewFont(ld)
		tu.AssertNoErr(t, err)
		raw, _ := ld.RawTable(ot.MustNewTag("glyf"))
		locaRaw, _ := ld.RawTable(ot.MustNewTag("loca"))
		loca, err := tables.ParseLoca(locaRaw, ft.nGlyphs, ft.head.IndexToLocFormat == 1)
		tu.AssertNoErr(t, err)
		glyf, err := tables.ParseGlyf(raw, loca)
		tu.AssertNoErr(t, err)
		tu.Assert(t, len(glyf) == ft.glyf.Len() && len(glyf) > 0)
		for gid := range glyf {
			got, err := ft.glyf.Glyph(gID(gid))
			tu.AssertNoErr(t, err)
			tu.Assert(t, reflect.DeepEqual(glyf[gid], got))
		}
		if raw, err = ld.RawTable(ot.MustNewTag("gvar")); err != nil {
			continue
		}
		gvar, _, err := tables.ParseGvar(raw)
		tu.AssertNoErr(t, err)
		tu.Assert(t, len(gvar.GlyphVariationDatas) == ft.gvar.table.Len() && ft.gvar.table.Len() == len(glyf))
		for gid := range glyf {
			got, err := ft.gvar.table.Glyph(gID(gid))
			tu.AssertNoErr(t, err)
			tu.Assert(t, reflect.DeepEqual(gvar.GlyphVariationDatas[gid], got))
		}
	}
}

// A font read in place gives what one read through a file does.
func TestMemoryResourceMatchesReader(t *testing.T) {
	data, err := os.ReadFile("../../assets/Inter.ttf")
	tu.AssertNoErr(t, err)
	copied, err := ot.NewLoader(bytes.NewReader(data))
	tu.AssertNoErr(t, err)
	shared, err := ot.NewLoader(ot.NewMemoryResource(data))
	tu.AssertNoErr(t, err)
	for _, tag := range copied.Tables() {
		want, err := copied.RawTable(tag)
		tu.AssertNoErr(t, err)
		got, err := shared.RawTable(tag)
		tu.AssertNoErr(t, err)
		tu.Assert(t, bytes.Equal(want, got) && cap(got) == len(got))
	}
}

func TestLazyTablesSurviveBadOffsets(t *testing.T) {
	glyf := tables.NewLazyGlyf(make([]byte, 8), []uint32{0, 4, 2, 4000})
	for gid := range 5 {
		glyph, err := glyf.Glyph(gID(gid))
		tu.Assert(t, glyph.Data == nil && (err != nil) == (gid < 3)) // the last two are missing
	}
	tu.Assert(t, tables.LazyGlyf{}.Len() == 0)
	_, err := tables.ParseLazyGvar(make([]byte, 12))
	tu.Assert(t, err != nil)
}

// Variations name points of an outline that a malformed glyph does not have.
func TestVariationsOfPointsThatAreNotThere(t *testing.T) {
	// One tuple of one point, with an X and a Y delta of a byte each.
	variation := func(point byte, shared bool) ([]byte, []tupleVariation) {
		points, deltas := []byte{1, 0, point}, []byte{0, 5, 0, 7}
		size, index := byte(len(deltas)), byte(0)
		if !shared {
			size, index = size+byte(len(points)), 0x20 // PRIVATE_POINT_NUMBERS
		}
		header, _, err := tables.ParseTupleVariationHeader([]byte{0, size, index, 0}, 1)
		tu.AssertNoErr(t, err)
		return append(points, deltas...), []tupleVariation{{TupleVariationHeader: header}}
	}
	for _, shared := range []bool{true, false} {
		data, out := variation(phantomCount-1, shared)
		tu.AssertNoErr(t, parseGlyphVariationSerializedData(data, shared, phantomCount, false, out))
		tu.Assert(t, reflect.DeepEqual(out[0].pointNumbers, []uint16{phantomCount - 1}) && reflect.DeepEqual(out[0].deltas, []int16{5, 7}))
		data, out = variation(phantomCount, shared)
		tu.Assert(t, parseGlyphVariationSerializedData(data, shared, phantomCount, false, out) != nil)
	}
}

func TestMalformedGlyphDoesNotVary(t *testing.T) {
	data, err := os.ReadFile("../../assets/Inter.ttf")
	tu.AssertNoErr(t, err)
	ld, err := ot.NewLoader(bytes.NewReader(data))
	tu.AssertNoErr(t, err)
	ft, err := NewFont(ld)
	tu.AssertNoErr(t, err)
	face := NewFace(ft)
	face.SetVariations([]Variation{{Tag: ot.MustNewTag("wght"), Value: 700}})
	gid, ok := face.NominalGlyph('g')
	tu.Assert(t, ok && face.isVar())
	tu.Assert(t, len(face.getPointsForGlyph(gID(gid))) > phantomCount)
	// Four bytes are too few for the header of a glyph.
	loca := make([]uint32, ft.glyf.Len()+1)
	for i := int(gid) + 1; i < len(loca); i++ {
		loca[i] = 4
	}
	ft.glyf = tables.NewLazyGlyf(make([]byte, 4), loca)
	face = NewFace(ft)
	face.SetVariations([]Variation{{Tag: ot.MustNewTag("wght"), Value: 700}})
	tu.Assert(t, len(face.getPointsForGlyph(gID(gid))) == phantomCount)
	tu.Assert(t, len(face.parsedGlyph(gID(gid)).variations) == 0)
}
