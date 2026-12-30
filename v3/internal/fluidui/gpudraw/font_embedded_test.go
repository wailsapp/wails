package gpudraw

import (
	"bytes"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
)

func TestEmbeddedManropeCanBePrimaryFontWithoutAPath(t *testing.T) {
	font, err := newFontCacheWithOptions(Options{FontData: assets.Manrope})
	if err != nil {
		t.Fatal(err)
	}
	font.close()

	data, err := primaryFontDataWithEmbedded("missing-font.ttf", assets.Manrope)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, assets.Manrope) {
		t.Fatal("embedded font data was not selected")
	}
}
