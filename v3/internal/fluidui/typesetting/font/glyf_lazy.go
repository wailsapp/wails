// SPDX-License-Identifier: Unlicense OR BSD-3-Clause

package font

import (
	"sync"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype/tables"
)

// glyfTable owns either an eagerly decoded glyf table or, for non-variable
// fonts, an immutable snapshot of the raw glyf table plus the loca offsets
// needed to decode glyphs on demand.
type glyfTable struct {
	numGlyphs int
	glyphs    tables.Glyf

	// Lazy source, used when glyphs is nil. data is an owned, immutable
	// snapshot of the glyf table, independent of the original font resource.
	data  []byte
	loca  []uint32
	mu    sync.RWMutex
	cache map[tables.GlyphID]tables.Glyph
}

func (g *glyfTable) len() int {
	if g == nil {
		return 0
	}
	return g.numGlyphs
}

// glyph returns the decoded glyph, or a zero Glyph if the glyph is missing,
// empty, out of range or malformed.
func (g *glyfTable) glyph(gid tables.GlyphID) tables.Glyph {
	if g == nil || int(gid) >= g.numGlyphs {
		return tables.Glyph{}
	}
	if g.glyphs != nil {
		return g.glyphs[gid]
	}
	g.mu.RLock()
	cached, ok := g.cache[gid]
	g.mu.RUnlock()
	if ok {
		return cached
	}
	decoded := g.decode(gid)
	g.mu.Lock()
	if g.cache == nil {
		g.cache = make(map[tables.GlyphID]tables.Glyph)
	}
	g.cache[gid] = decoded
	g.mu.Unlock()
	return decoded
}

func (g *glyfTable) decode(gid tables.GlyphID) tables.Glyph {
	start, end := g.loca[gid], g.loca[gid+1]
	if start == end {
		return tables.Glyph{}
	}
	if start > end || end > uint32(len(g.data)) {
		return tables.Glyph{}
	}
	glyph, _, err := tables.ParseGlyph(g.data[start:end])
	if err != nil {
		return tables.Glyph{}
	}
	return glyph
}
