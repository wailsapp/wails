package tables

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// The outlines of a font, and how they vary, are most of what it takes in memory once
// parsed, several times what they take in the file. An interface draws a few dozen
// glyphs, so these keep the table as it is in the file and parse a glyph when it is asked
// for. What is drawn or measured from one is cached further up.

// LazyGlyf is a 'glyf' table whose glyphs are parsed as they are used.
type LazyGlyf struct {
	src     []byte
	offsets []uint32 // with length numGlyphs + 1
}

// NewLazyGlyf wraps a 'glyf' table. locaOffsets is returned by [ParseLoca].
func NewLazyGlyf(src []byte, locaOffsets []uint32) LazyGlyf {
	return LazyGlyf{src: src, offsets: locaOffsets}
}

// Len returns the number of glyphs, which is zero for a font with no such table.
func (g LazyGlyf) Len() int { return max(0, len(g.offsets)-1) }

// Glyph parses one glyph. One that is missing, empty or malformed has no outline, and
// only the malformed one is an error.
func (g LazyGlyf) Glyph(gid GlyphID) (Glyph, error) {
	if int(gid) >= g.Len() {
		return Glyph{}, nil
	}
	start, end := g.offsets[gid], g.offsets[gid+1]
	if start == end {
		return Glyph{}, nil
	}
	if start > end || uint64(end) > uint64(len(g.src)) {
		return Glyph{}, fmt.Errorf("invalid 'glyf' table: glyph %d is outside it", gid)
	}
	glyph, _, err := ParseGlyph(g.src[start:end])
	if err != nil {
		return Glyph{}, err
	}
	return glyph, nil
}

// LazyGvar is a 'gvar' table whose glyph variations are parsed as they are used.
type LazyGvar struct {
	SharedTuples SharedTuples
	src          []byte
	offsets      []uint32 // from the start of src, with length glyphCount + 1
	axisCount    int
}

// ParseLazyGvar reads the header of a 'gvar' table and what its glyphs share.
func ParseLazyGvar(src []byte) (LazyGvar, error) {
	const header = 20
	if len(src) < header {
		return LazyGvar{}, fmt.Errorf("reading Gvar: EOF: expected length: %d, got %d", header, len(src))
	}
	out := LazyGvar{src: src, axisCount: int(binary.BigEndian.Uint16(src[4:]))}
	sharedCount, glyphCount := int(binary.BigEndian.Uint16(src[6:])), int(binary.BigEndian.Uint16(src[12:]))
	if offset := uint64(binary.BigEndian.Uint32(src[8:])); offset != 0 {
		if uint64(len(src)) < offset {
			return LazyGvar{}, errors.New("reading Gvar: EOF: shared tuples")
		}
		var err error
		if out.SharedTuples, _, err = ParseSharedTuples(src[offset:], sharedCount, out.axisCount); err != nil {
			return LazyGvar{}, fmt.Errorf("reading Gvar: %s", err)
		}
	}
	offsets, err := ParseLoca(src[header:], glyphCount, binary.BigEndian.Uint16(src[14:])&1 != 0)
	if err != nil {
		return LazyGvar{}, fmt.Errorf("reading Gvar: %s", err)
	}
	data := binary.BigEndian.Uint32(src[16:])
	for i := range offsets {
		if offsets[i] > ^uint32(0)-data {
			return LazyGvar{}, errors.New("reading Gvar: invalid offset")
		}
		offsets[i] += data
	}
	out.offsets = offsets
	return out, nil
}

// Len returns the number of glyphs, which is zero for a font with no such table.
func (g LazyGvar) Len() int { return max(0, len(g.offsets)-1) }

// Glyph parses the variations of one glyph. One with none has the zero value.
func (g LazyGvar) Glyph(gid GlyphID) (GlyphVariationData, error) {
	if int(gid) >= g.Len() {
		return GlyphVariationData{}, nil
	}
	start, end := g.offsets[gid], g.offsets[gid+1]
	if start == end {
		return GlyphVariationData{}, nil
	}
	if start > end || uint64(end) > uint64(len(g.src)) {
		return GlyphVariationData{}, fmt.Errorf("invalid offsets %d, %d", start, end)
	}
	data, _, err := ParseGlyphVariationData(g.src[start:end], g.axisCount)
	return data, err
}
