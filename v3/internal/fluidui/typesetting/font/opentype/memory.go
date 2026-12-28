package opentype

import "bytes"

// MemoryResource is a font already in memory: embedded in the program, or a mapped file.
type MemoryResource struct {
	*bytes.Reader
	data []byte
}

// NewMemoryResource reads a font from data without copying it: the tables of a font
// loaded from it are parts of data, which must stay as it is for as long as the font is
// used. A font embedded in the program then costs nothing beyond the program's own file.
func NewMemoryResource(data []byte) MemoryResource {
	return MemoryResource{bytes.NewReader(data), data}
}

// Section is a part of the font, not copied. ok is false where it is not all there.
func (m MemoryResource) Section(offset, length uint32) (section []byte, ok bool) {
	start, end := uint64(offset), uint64(offset)+uint64(length)
	if end > uint64(len(m.data)) {
		return nil, false
	}
	return m.data[start:end:end], true
}
