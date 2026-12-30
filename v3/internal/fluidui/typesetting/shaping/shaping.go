// SPDX-License-Identifier: Unlicense OR BSD-3-Clause

package shaping

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/di"
	ft "github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/harfbuzz"
	ucd "github.com/wailsapp/wails/v3/internal/fluidui/typesetting/internal/unicodedata"
)

// HarfbuzzShaper implements the Shaper interface using harfbuzz.
// Reusing this shaper type across multiple shaping operations is
// faster and more memory-efficient than creating a new shaper
// for each operation.
type HarfbuzzShaper struct {
	buf *harfbuzz.Buffer

	fonts fontLRU

	features []harfbuzz.Feature
}

// SetFontCacheSize adjusts the size of the font cache within the shaper.
// It is safe to adjust the size after using the shaper, though shrinking
// it may result in many evictions on the next shaping.
func (h *HarfbuzzShaper) SetFontCacheSize(size int) {
	h.fonts.maxSizeOffset = size - defaultFontCacheSize
}

var _ Shaper = (*HarfbuzzShaper)(nil)

// Shaper describes the signature of a font shaping operation.
type Shaper interface {
	// Shape takes an Input and shapes it into the Output.
	Shape(Input) Output
}

// clamp ensures val is in the inclusive range [low,high].
func clamp(val, low, high int) int {
	if val < low {
		return low
	}
	if val > high {
		return high
	}
	return val
}

// Shape turns an input into an output.
// [skipExtents] may be provided to avoid computing glyph extents,
// which is not required for line wrapping, and sometimes expensive.
func (t *HarfbuzzShaper) shape(input Input, skipExtents, precise bool) Output {
	// Prepare to shape the text.
	if t.buf == nil {
		t.buf = harfbuzz.NewBuffer()
	} else {
		t.buf.Clear()
	}

	runes, start, end := input.Text, input.RunStart, input.RunEnd
	if end < start {
		// Try to guess what the caller actually wanted.
		end, start = start, end
	}
	start = clamp(start, 0, len(runes))
	end = clamp(end, 0, len(runes))
	t.buf.AddRunes(runes, start, end-start)

	// handle vertical sideways text
	isSideways := false
	if input.Direction.IsSideways() {
		// temporarily switch to horizontal
		input.Direction = input.Direction.SwitchAxis()
		isSideways = true
	}

	t.buf.Props.Direction = input.Direction.Harfbuzz()
	t.buf.Props.Language = input.Language
	t.buf.Props.Script = input.Script

	// reuse font when possible
	font, ok := t.fonts.Get(input.Face.Font)
	if !ok { // create a new font and cache it
		font = harfbuzz.NewFont(input.Face)
		t.fonts.Put(input.Face.Font, font)
	}
	// adjust the user provided fields
	shift := uint(0)
	if precise {
		shift = precisePositionShift(input.Size)
	}
	font.RoundGlyphAdvances = precise
	font.XScale = int32(int64(input.Size) << shift)
	font.YScale = font.XScale

	if L := len(input.FontFeatures); cap(t.features) < L {
		t.features = make([]harfbuzz.Feature, L)
	} else {
		t.features = t.features[0:L]
	}
	for i, f := range input.FontFeatures {
		t.features[i] = harfbuzz.Feature{
			Tag:   f.Tag,
			Value: f.Value,
			Start: harfbuzz.FeatureGlobalStart,
			End:   harfbuzz.FeatureGlobalEnd,
		}
	}

	// Actually use harfbuzz to shape the text.
	t.buf.Shape(font, t.features)

	// Convert the shaped text into an Output.
	isVertical := input.Direction.IsVertical()
	glyphs := make([]Glyph, len(t.buf.Info))
	positions := positionAccumulator{shift: shift}
	for i := range glyphs {
		g := t.buf.Info[i].Glyph
		glyphs[i] = Glyph{
			ClusterIndex: t.buf.Info[i].Cluster,
			GlyphID:      g,
			Mask:         t.buf.Info[i].Mask,
		}

		positions.apply(&glyphs[i], t.buf.Pos[i], isVertical)

		if skipExtents {
			continue
		}
		extents, _ := font.GlyphExtents(g)
		// If the glyph isn't in the font, the following ops leave
		// the glyph having zero size. There
		// isn't really anything we can do to recover from such an error.
		glyphs[i].Width = roundedPosition(int64(extents.Width), shift)
		glyphs[i].Height = roundedPosition(int64(extents.Height), shift)
		glyphs[i].XBearing = roundedPosition(int64(extents.XBearing), shift)
		glyphs[i].YBearing = roundedPosition(int64(extents.YBearing), shift)
	}
	countClusters(glyphs, input.RunEnd, input.Direction.Progression())
	out := Output{
		Glyphs:    glyphs,
		Direction: input.Direction,
		Face:      input.Face,
		Size:      input.Size,
	}
	out.Runes.Offset = input.RunStart
	out.Runes.Count = input.RunEnd - input.RunStart

	if isSideways {
		// set the Direction to the correct value.
		// this is required here so that the following call to ExtentsForDirection
		// returns the vertical data.
		out.sideways()
	}

	fontExtents := font.ExtentsForDirection(out.Direction.Harfbuzz())
	out.LineBounds = Bounds{
		Ascent:  roundedPosition(int64(fontExtents.Ascender), shift),
		Descent: roundedPosition(int64(fontExtents.Descender), shift),
		Gap:     roundedPosition(int64(fontExtents.LineGap), shift),
	}
	out.RecalculateAll()

	replaceNotSupportedSpaces(input.Text, out.Glyphs)

	return out
}

// Shape turns an input into an output.
func (t *HarfbuzzShaper) Shape(input Input) Output { return t.shape(input, false, false) }

// ShapeNoExtents is the same as [Shape], but do not query glyph extents,
// making if more efficient when only advance is required.
func (t *HarfbuzzShaper) ShapeNoExtents(input Input) Output { return t.shape(input, true, false) }

// countClusters tallies the number of runes and glyphs in each cluster
// and updates the relevant fields on the provided glyph slice.
func countClusters(glyphs []Glyph, textLen int, dir di.Progression) {
	currentCluster := -1
	runesInCluster := 0
	glyphsInCluster := 0
	previousCluster := textLen
	for i := range glyphs {
		g := glyphs[i].ClusterIndex
		if g != currentCluster {
			// If we're processing a new cluster, count the runes and glyphs
			// that compose it.
			runesInCluster = 0
			glyphsInCluster = 1
			currentCluster = g
			nextCluster := -1
		glyphCountLoop:
			for k := i + 1; k < len(glyphs); k++ {
				if glyphs[k].ClusterIndex == g {
					glyphsInCluster++
				} else {
					nextCluster = glyphs[k].ClusterIndex
					break glyphCountLoop
				}
			}
			if nextCluster == -1 {
				nextCluster = textLen
			}
			switch dir {
			case di.FromTopLeft:
				runesInCluster = nextCluster - currentCluster
			case di.TowardTopLeft:
				runesInCluster = previousCluster - currentCluster
			}
			previousCluster = g
		}
		glyphs[i].GlyphCount = glyphsInCluster
		glyphs[i].RuneCount = runesInCluster
	}
}

// special handling of non supported white space :
// our face selection process assumes all fonts contains the ASCII space,
// but it turns out to be sometimes incorrect, for instance for the
// NotoSansSymbols-Regular-Subsetted.ttf (found on Android)
func replaceNotSupportedSpaces(text []rune, glyphs []Glyph) {
	for i, g := range glyphs {
		const NotFound ft.GID = 0 // this is the default value used by Harfbuzz
		if !(g.GlyphID == NotFound && g.GlyphsCount() == 1 && g.RunesCount() == 1) {
			continue
		}
		// only replace glyph corresponding to a space
		if r := text[g.TextIndex()]; ucd.LookupGeneralCategory(r) == ucd.Zs {
			glyphs[i].GlyphID = ft.EmptyGlyph
			glyphs[i].Width, glyphs[i].Height = 0, 0
		}
	}
}
