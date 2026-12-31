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
// amd64: the double travels as its bit pattern in the next call word; the
// runtime mirrors the first four words into XMM0-3 (asm_windows_amd64.s),
// which is where the Windows x64 ABI makes the callee read it.
//
//go:uintptrescapes
func Call(fn uintptr, v float64, args ...uintptr) uintptr {
	hr, _, _ := syscall.SyscallN(fn, append(args, uintptr(math.Float64bits(v)))...)
	return hr
}

// CallFloats invokes fn with words in C order, where the words at the
// indexes in floatAt hold the bit patterns of by-value doubles. On amd64 the
// runtime mirrors the first four words into XMM0-3 and later ones go on the
// stack, which is exactly where the Windows x64 ABI reads a double in that
// position, so the words are passed unchanged.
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
