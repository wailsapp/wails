package font

import (
	"os"
	"reflect"
	"testing"

	ot "github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype/tables"
)

func openFontLoaders(t *testing.T, path string) (*os.File, []*ot.Loader) {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	loaders, err := ot.NewLoaders(file)
	if err != nil {
		file.Close()
		t.Fatalf("loaders %s: %v", path, err)
	}
	return file, loaders
}

func TestLazyGlyfMatchesEager(t *testing.T) {
	const path = "testdata/Roboto-Regular.ttf"
	file, loaders := openFontLoaders(t, path)
	eager, err := NewFont(loaders[0])
	file.Close()
	if err != nil {
		t.Fatal(err)
	}

	file, loaders = openFontLoaders(t, path)
	lazy, err := NewFontLazy(loaders[0])
	file.Close()
	if err != nil {
		t.Fatal(err)
	}
	if lazy.glyf.glyphs != nil || len(lazy.glyf.cache) != 0 || len(lazy.glyf.data) == 0 {
		t.Fatalf("lazy font parsed glyphs eagerly: cache=%d data=%d", len(lazy.glyf.cache), len(lazy.glyf.data))
	}
	if lazy.glyf.len() != eager.glyf.len() {
		t.Fatalf("glyph count mismatch: lazy %d, eager %d", lazy.glyf.len(), eager.glyf.len())
	}

	for gid := 0; gid < eager.glyf.len(); gid++ {
		want := eager.glyf.glyphs[gid]
		got := lazy.glyf.glyph(tables.GlyphID(gid))
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("glyph %d mismatch:\nlazy:  %+v\neager: %+v", gid, got, want)
		}
	}

	// The decoded glyphs stay cached instead of being parsed again.
	if got, want := len(lazy.glyf.cache), eager.glyf.len(); got != want {
		t.Fatalf("lazy glyph cache size = %d, want %d", got, want)
	}
}

func TestLazyGlyfMalformedGlyphReturnsEmpty(t *testing.T) {
	lazy := &Font{glyf: &glyfTable{
		numGlyphs: 2,
		data:      []byte{0, 1, 2},
		loca:      []uint32{0, 1, 100},
	}}
	if got := lazy.glyf.glyph(0); !reflect.DeepEqual(got, tables.Glyph{}) {
		t.Fatalf("expected zero glyph on malformed data, got %+v", got)
	}
	if got := lazy.glyf.glyph(1); !reflect.DeepEqual(got, tables.Glyph{}) {
		t.Fatalf("expected zero glyph out of range, got %+v", got)
	}
}
