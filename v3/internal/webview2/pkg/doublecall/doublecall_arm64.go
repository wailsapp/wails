//go:build windows

package doublecall

import (
	"math"
	"unsafe"
)

// doubleCall is the argument block of the trampoline in doublecall_arm64.s;
// go_asm.h hands the assembly its field offsets.
type doubleCall struct {
	fn             uintptr
	a1, a2, a3, a4 uintptr
	v              float64
	hr             uintptr
}

// callDoubleABI0 is the ABI0 entry point of the trampoline, exported by
// doublecall_arm64.s the way purego exports its own.
var callDoubleABI0 uintptr

//go:linkname runtime_cgocall runtime.cgocall
func runtime_cgocall(fn uintptr, arg unsafe.Pointer) int32

// Call invokes HRESULT fn(args..., double v) and returns the HRESULT. args
// are the integer words that precede the double in the C signature — the
// interface pointer, plus a by-value aggregate laid out by the caller; at
// most four fit the trampoline.
//
// arm64: the Windows ARM64 ABI passes the double in d0, which
// syscall.SyscallN cannot load (golang.org/issue/62583: asmstdcall fills
// r0-r7 only). The call goes through runtime.cgocall instead — the same
// system-stack switch SyscallN itself uses — into a trampoline that loads
// args into r0-r3 and v into d0. The HRESULT comes back in w0 and the upper
// half of x0 is unspecified, hence the truncation.
//
//go:uintptrescapes
func Call(fn uintptr, v float64, args ...uintptr) uintptr {
	if len(args) > 4 {
		panic("doublecall: at most four integer words may precede the double")
	}
	var words [4]uintptr
	copy(words[:], args)
	call := doubleCall{fn: fn, a1: words[0], a2: words[1], a3: words[2], a4: words[3], v: v}
	runtime_cgocall(callDoubleABI0, unsafe.Pointer(&call))
	return uintptr(uint32(call.hr))
}

// mixedCall is the argument block of callMixed in doublecall_arm64.s.
type mixedCall struct {
	fn uintptr
	a  [8]uintptr
	f  [4]float64
	hr uintptr
}

// callMixedABI0 is the ABI0 entry point of callMixed.
var callMixedABI0 uintptr

// CallFloats invokes fn with words in C order, where the words at the
// indexes in floatAt hold the bit patterns of by-value doubles. The Windows
// ARM64 ABI numbers integer and floating-point argument registers
// independently, so the integer words go to x0-x7 in order and the doubles
// to d0-d3 in order, whatever their interleaving in the C signature.
//
// floatAt must be in increasing order. CallFloats cannot keep Go memory
// referenced from words alive or in place: the caller must pin it for the
// duration of the call (the generated bindings' comArgs does).
//
//go:uintptrescapes
func CallFloats(fn uintptr, words []uintptr, floatAt []int) uintptr {
	call := mixedCall{fn: fn}
	ints, floats := 0, 0
	for index, word := range words {
		if floats < len(floatAt) && floatAt[floats] == index {
			if floats == len(call.f) {
				panic("doublecall: at most four double arguments are supported")
			}
			call.f[floats] = math.Float64frombits(uint64(word))
			floats++
			continue
		}
		if ints == len(call.a) {
			panic("doublecall: at most eight integer words are supported")
		}
		call.a[ints] = word
		ints++
	}
	runtime_cgocall(callMixedABI0, unsafe.Pointer(&call))
	return uintptr(uint32(call.hr))
}
