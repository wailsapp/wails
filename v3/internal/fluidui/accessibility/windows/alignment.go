package windows

import "unsafe"

// Win64 requires a 16-byte-aligned temporary for by-value aggregates passed
// indirectly. Go only promises 8-byte alignment for a VARIANT's fields.
// The caller keeps the backing slice alive until the native call returns.
func alignedMemory(size int) ([]byte, unsafe.Pointer) {
	backing := make([]byte, size+15)
	base := unsafe.Pointer(&backing[0])
	offset := -uintptr(base) & 15
	return backing, unsafe.Add(base, offset)
}
