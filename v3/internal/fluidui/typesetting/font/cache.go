package font

import "github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype/tables"

// parsedGlyph is a glyph of a 'glyf' table as it is drawn from: its outline, and how the
// outline varies in a variable font.
type parsedGlyph struct {
	glyph      tables.Glyph
	variations []tupleVariation
	varied     bool // variations has been read, and may still be empty
}

// parsedGlyphs keeps the glyphs a face has used. Every change of weight or size measures
// them again, and parsing them is half the work of that. An alphabet with its digits and
// punctuation is about a hundred.
type parsedGlyphs map[gID]*parsedGlyph

// parsedGlyphsLimit bounds the cache for a script of thousands of glyphs.
const parsedGlyphsLimit = 512

// parsedGlyph parses a glyph, or returns it as it was parsed before.
func (f *Face) parsedGlyph(gid gID) *parsedGlyph {
	if parsed, ok := f.parsedGlyphs[gid]; ok {
		return parsed
	}
	if f.parsedGlyphs == nil {
		f.parsedGlyphs = make(parsedGlyphs)
	} else if len(f.parsedGlyphs) >= parsedGlyphsLimit {
		clear(f.parsedGlyphs)
	}
	parsed := &parsedGlyph{glyph: f.glyf.Glyph(gid)}
	f.parsedGlyphs[gid] = parsed
	return parsed
}

// variationsOf returns how a glyph varies. pointCount includes the phantom points, and is
// the same each time. A glyph whose variations are malformed does not vary.
func (f *Face) variationsOf(gid gID, parsed *parsedGlyph, pointCount int) []tupleVariation {
	if !parsed.varied {
		parsed.variations, _ = f.gvar.glyphVariations(gid, pointCount)
		parsed.varied = true
	}
	return parsed.variations
}

type glyphExtents struct {
	valid   bool
	extents GlyphExtents
}

// extentsCache holds the extents of the glyphs that have been measured, in pages, since
// a face can have 65535 glyphs and a text uses a few of them.
type extentsCache []*[extentsPage]glyphExtents

const extentsPage = 128

func newExtentsCache(glyphs int) extentsCache {
	return make(extentsCache, (glyphs+extentsPage-1)/extentsPage)
}

func (ec extentsCache) get(gid GID) (GlyphExtents, bool) {
	page := int(gid / extentsPage)
	if page >= len(ec) || ec[page] == nil {
		return GlyphExtents{}, false
	}
	ge := ec[page][gid%extentsPage]
	return ge.extents, ge.valid
}

func (ec extentsCache) set(gid GID, extents GlyphExtents) {
	page := int(gid / extentsPage)
	if page >= len(ec) {
		return
	}
	if ec[page] == nil {
		ec[page] = new([extentsPage]glyphExtents)
	}
	ec[page][gid%extentsPage] = glyphExtents{valid: true, extents: extents}
}

func (ec extentsCache) reset() {
	for _, page := range ec {
		if page != nil {
			*page = [extentsPage]glyphExtents{}
		}
	}
}

func (f *Face) GlyphExtents(glyph GID) (GlyphExtents, bool) {
	if e, ok := f.extentsCache.get(glyph); ok {
		return e, ok
	}
	e, ok := f.glyphExtentsRaw(glyph)
	if ok {
		f.extentsCache.set(glyph, e)
	}
	return e, ok
}
