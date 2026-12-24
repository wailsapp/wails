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
			tu.Assert(t, reflect.DeepEqual(glyf[gid], ft.glyf.Glyph(gID(gid))))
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
		tu.Assert(t, glyf.Glyph(gID(gid)).Data == nil)
	}
	tu.Assert(t, tables.LazyGlyf{}.Len() == 0)
	_, err := tables.ParseLazyGvar(make([]byte, 12))
	tu.Assert(t, err != nil)
}
