// SPDX-License-Identifier: Unlicense OR BSD-3-Clause

package font

import (
	"sync"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype/tables"
)

// glyfTable owns either an eagerly decoded glyf table or, for file-backed
// non-variable fonts, the loca offsets needed to decode glyphs on demand.
type glyfTable struct {
	numGlyphs int
	glyphs    tables.Glyf

	// Lazy source, used when glyphs is nil.
	readAt     func(p []byte, off int64) (int, error)
	glyfOffset int64
	glyfLength uint32
	loca       []uint32
	mu         sync.RWMutex
	cache      map[tables.GlyphID]tables.Glyph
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
	if start > end || end > g.glyfLength || g.readAt == nil {
		return tables.Glyph{}
	}
	buf := make([]byte, end-start)
	if n, err := g.readAt(buf, g.glyfOffset+int64(start)); err != nil || n != len(buf) {
		return tables.Glyph{}
	}
	glyph, _, err := tables.ParseGlyph(buf)
	if err != nil {
		return tables.Glyph{}
	}
	return glyph
}
