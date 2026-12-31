// Package glyphmask produces small hinted glyph masks for GPU texture caches.
// It does not shape text, compose labels, or render UI surfaces.
package glyphmask

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"
)

// ErrUnavailable indicates that the optional FreeType library was not found.
var ErrUnavailable = errors.New("FreeType library unavailable")

type vector struct{ x, y cLong }
type generic struct{ data, finalizer unsafe.Pointer }
type bitmap struct {
	rows, width       uint32
	pitch             int32
	buffer            unsafe.Pointer
	grays             uint16
	mode, paletteMode uint8
	palette           unsafe.Pointer
}
type slot struct {
	library, face, next unsafe.Pointer
	index               uint32
	generic             generic
	metrics             [8]cLong
	hAdvance, vAdvance  cLong
	advance             vector
	format              uint32
	bitmap              bitmap
	left, top           int32
}
type faceRecord struct {
	count, index, flags, styleFlags, glyphs cLong
	family, style                           unsafe.Pointer
	sizeCount                               int32
	sizes                                   unsafe.Pointer
	charmapCount                            int32
	charmaps                                unsafe.Pointer
	generic                                 generic
	bbox                                    [4]cLong
	em                                      uint16
	metrics                                 [7]int16
	glyph                                   *slot
}
type axis struct {
	name                           unsafe.Pointer
	minimum, defaultValue, maximum cLong
	tag                            cULong
	nameID                         uint32
}
type variations struct {
	count, designs, styles uint32
	axes                   *axis
	namedStyles            unsafe.Pointer
}

type api struct {
	init           func(*uintptr) int32
	done           func(uintptr) int32
	newFace        func(uintptr, *byte, cLong, cLong, **faceRecord) int32
	doneFace       func(*faceRecord) int32
	getVariations  func(*faceRecord, **variations) int32
	doneVariations func(uintptr, *variations) int32
	setVariations  func(*faceRecord, uint32, *cLong) int32
	setSize        func(*faceRecord, cLong, cLong, uint32, uint32) int32
	setTransform   func(*faceRecord, unsafe.Pointer, *vector)
	load           func(*faceRecord, uint32, int32) int32
	render         func(*slot, uint32) int32
}

var loadAPI = sync.OnceValues(func() (*api, error) {
	handle, err := openLibrary()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	a := &api{}
	bindings := []struct {
		name   string
		target any
	}{
		{"FT_Init_FreeType", &a.init}, {"FT_Done_FreeType", &a.done},
		{"FT_New_Memory_Face", &a.newFace}, {"FT_Done_Face", &a.doneFace},
		{"FT_Get_MM_Var", &a.getVariations}, {"FT_Done_MM_Var", &a.doneVariations},
		{"FT_Set_Var_Design_Coordinates", &a.setVariations}, {"FT_Set_Char_Size", &a.setSize},
		{"FT_Set_Transform", &a.setTransform}, {"FT_Load_Glyph", &a.load}, {"FT_Render_Glyph", &a.render},
	}
	for _, binding := range bindings {
		symbol, err := librarySymbol(handle, binding.name)
		if err != nil {
			closeLibrary(handle)
			return nil, fmt.Errorf("FreeType %s: %w", binding.name, err)
		}
		registerFunc(binding.target, symbol)
	}
	// Successful function bindings retain the library for the process lifetime.
	return a, nil
})

func check(operation string, code int32) error {
	if code == 0 {
		return nil
	}
	return fmt.Errorf("FreeType %s: error 0x%x", operation, code)
}
