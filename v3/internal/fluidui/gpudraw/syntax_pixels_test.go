//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

func TestSyntaxColorsPreserveGlyphGeometry(t *testing.T) {
	for _, scale := range []float64{1, 1.5, 2} {
		b, err := New(int(500*scale), int(80*scale), scale, "../assets/Inter.ttf")
		if err != nil {
			t.Fatal(err)
		}
		for _, family := range []fluidui.FontFamily{fluidui.SansFont, fluidui.MonospaceFont} {
			b.WithFontFamily(family, func() {
				for _, direction := range []fluidui.Direction{fluidui.LeftToRight, fluidui.RightToLeft} {
					b.WithTextDirection(direction, func() {
						const label = "office café = 12 + \"hello\""
						box := fluidui.Rect{X: 10.25, Y: 10, W: 460, H: 40}
						white := fluidui.RGB(0xffffff)
						b.Clear(color.NRGBA{})
						b.Text(box, label, 16, 400, white, false, 0)
						plain := textImagePixels(b.Image())
						b.ResetStats()
						b.Clear(color.NRGBA{})
						b.TextSpans(box, label, 16, 400, white, []fluidui.TextSpan{{Start: 0, End: 2, Color: fluidui.RGB(0xff0000)}, {Start: 2, End: len(label), Color: fluidui.RGB(0x00ff00)}})
						colored := textImagePixels(b.Image())
						if bytes.Equal(plain, colored) {
							t.Fatal("colours did not reach GPU glyphs")
						}
						for i := 3; i < len(plain); i += 4 {
							if plain[i] != colored[i] {
								t.Fatalf("glyph coverage moved at %d", i)
							}
						}
						if b.Stats().TextureUploads != 0 {
							t.Fatal("recolouring uploaded new glyph textures")
						}
					})
				}
			})
		}
		b.Close()
	}
}
