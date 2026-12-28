package shaping

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/harfbuzz"
	"golang.org/x/image/math/fixed"
)

// ShapePrecise preserves fractional pen positions while shaping, then rounds
// cumulative positions to the output's 26.6 grid. It uses rounded font-unit
// advances, as browser rasterizers do, without changing variations or PPEM.
func (t *HarfbuzzShaper) ShapePrecise(input Input) Output {
	return t.shape(input, false, true)
}

func precisePositionShift(size fixed.Int26_6) uint {
	magnitude := int64(size)
	if magnitude < 0 {
		magnitude = -magnitude
	}
	// Use 16.16 pixel positions at UI sizes. Leave headroom for HarfBuzz's
	// scale arithmetic and reduce precision for unusually large fonts.
	shift := uint(10)
	for shift > 0 && magnitude > (1<<24)>>shift {
		shift--
	}
	return shift
}

func roundedPosition(value int64, shift uint) fixed.Int26_6 {
	if shift == 0 {
		return fixed.Int26_6(value)
	}
	return fixed.Int26_6((value + 1<<(shift-1)) >> shift)
}

type positionAccumulator struct {
	x, y  int64
	shift uint
}

func (p *positionAccumulator) apply(g *Glyph, pos harfbuzz.GlyphPosition, vertical bool) {
	x, y := roundedPosition(p.x, p.shift), roundedPosition(p.y, p.shift)
	g.XOffset = roundedPosition(p.x+int64(pos.XOffset), p.shift) - x
	g.YOffset = roundedPosition(p.y+int64(pos.YOffset), p.shift) - y
	p.x += int64(pos.XAdvance)
	p.y += int64(pos.YAdvance)
	if vertical {
		g.YAdvance = roundedPosition(p.y, p.shift) - y
		g.Advance = g.YAdvance
	} else {
		g.XAdvance = roundedPosition(p.x, p.shift) - x
		g.Advance = g.XAdvance
	}
}
