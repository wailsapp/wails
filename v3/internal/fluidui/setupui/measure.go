package setupui

import (
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	fx "golang.org/x/image/math/fixed"

	fonts "github.com/wailsapp/wails/v3/internal/fluidui/assets"
)

// inter is the toolkit's text face, read to size buttons before the first frame:
// a web button is as wide as its label and its padding, and a toolkit button's
// width otherwise comes from its skin.
var inter = sync.OnceValue(func() *sfnt.Font {
	data, err := fonts.Fonts.ReadFile("Inter.ttf")
	if err != nil {
		return nil
	}
	f, err := sfnt.Parse(data)
	if err != nil {
		return nil
	}
	return f
})

// textWidth is how wide s is in Inter at size, and a weight's extra width: a
// medium label is about 2% wider than a regular one.
func textWidth(s string, size float64, weight int) float64 {
	f := inter()
	if f == nil {
		return float64(len(s)) * size * 0.55
	}
	var buf sfnt.Buffer
	ppem := fx.Int26_6(size * 64)
	width := fx.Int26_6(0)
	previous := sfnt.GlyphIndex(0)
	for i, r := range s {
		glyph, err := f.GlyphIndex(&buf, r)
		if err != nil {
			continue
		}
		if i > 0 {
			if kern, err := f.Kern(&buf, previous, glyph, ppem, font.HintingNone); err == nil {
				width += kern
			}
		}
		advance, err := f.GlyphAdvance(&buf, glyph, ppem, font.HintingNone)
		if err == nil {
			width += advance
		}
		previous = glyph
	}
	w := float64(width) / 64
	if weight >= 500 {
		w *= 1 + 0.02*float64(weight-400)/100
	}
	return w
}
