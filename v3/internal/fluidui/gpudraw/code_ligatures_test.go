package gpudraw

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Code shows its characters as they are: the code font draws one glyph per
// character, never a ligature for "->", "---" and the like.
func TestCodeFontDrawsNoLigatures(t *testing.T) {
	f, err := newFontCacheWithOptions(Options{FontData: assets.Manrope})
	if err != nil {
		t.Fatal(err)
	}
	defer f.close()
	f.family = fluidui.MonospaceFont
	for _, weight := range []int{400, 600} {
		face := f.face(14, 14, weight)
		for _, s := range []string{"---", "->", "-->", "<=", "!=", "==", "=>", "|---|---|", "www", "<!--"} {
			// Iosevka joins characters by swapping each for a variant, so
			// the count stays the same: each glyph must be the character's
			// own.
			nominal := face.Source.UnsafeInternal().(*font.Face)
			glyphs := text.AppendLazyGlyphs(nil, s, face, nil)
			if len(glyphs) != len(s) {
				t.Errorf("weight %d: %q is drawn as %d glyphs, not %d", weight, s, len(glyphs), len(s))
				continue
			}
			for i, g := range glyphs {
				want, _ := nominal.NominalGlyph(rune(s[i]))
				if g.GID != uint32(want) {
					t.Errorf("weight %d: %q draws %q as a joined variant (glyph %d, not %d)", weight, s, s[i], g.GID, want)
				}
			}
		}
	}
}
