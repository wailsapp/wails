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
	defer file.Close()
	reads := 0
	lazy, err := NewFontLazy(loaders[0], func(p []byte, off int64) (int, error) {
		reads++
		return file.ReadAt(p, off)
	})
	if err != nil {
		t.Fatal(err)
	}
	if lazy.glyf.glyphs != nil || len(lazy.glyf.cache) != 0 || reads != 0 {
		t.Fatalf("lazy font parsed glyphs eagerly: reads=%d cache=%d", reads, len(lazy.glyf.cache))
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

	// Repeated lookups must hit the cache instead of re-reading the file.
	before := reads
	_ = lazy.glyf.glyph(5)
	if reads != before {
		t.Fatalf("cached glyph re-read from file: reads %d -> %d", before, reads)
	}
	if len(lazy.glyf.cache) == 0 {
		t.Fatal("lazy glyph cache is empty")
	}
}

func TestLazyGlyfReadErrorReturnsEmptyGlyph(t *testing.T) {
	const path = "testdata/Roboto-Regular.ttf"
	file, loaders := openFontLoaders(t, path)
	defer file.Close()
	lazy, err := NewFontLazy(loaders[0], func([]byte, int64) (int, error) {
		return 0, os.ErrClosed
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := lazy.glyf.glyph(1); !reflect.DeepEqual(got, tables.Glyph{}) {
		t.Fatalf("expected zero glyph on read error, got %+v", got)
	}
}
