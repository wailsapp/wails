//go:build windows

package doublecall

import (
	"math"
	"syscall"
)

// Call invokes HRESULT fn(args..., double v) and returns the HRESULT. args
// are the integer words that precede the double in the C signature — the
// interface pointer, plus a by-value aggregate laid out by the caller.
//
// 386: stdcall pushes the double as two words, low half first.
//
//go:uintptrescapes
func Call(fn uintptr, v float64, args ...uintptr) uintptr {
	bits := math.Float64bits(v)
	hr, _, _ := syscall.SyscallN(fn, append(args, uintptr(uint32(bits)), uintptr(uint32(bits>>32)))...)
	return hr
}

// CallFloats invokes fn with words in C order, where by-value doubles have
// already been laid out as two stack words each (low half first) starting
// at the indexes in floatAt. stdcall needs nothing else.
//
// floatAt must be in increasing order. CallFloats cannot keep Go memory
// referenced from words alive or in place: the caller must pin it for the
// duration of the call (the generated bindings' comArgs does).
//
//go:uintptrescapes
func CallFloats(fn uintptr, words []uintptr, floatAt []int) uintptr {
	hr, _, _ := syscall.SyscallN(fn, words...)
	return hr
}
