#include "textflag.h"

// Windows x64 COM: RCX=this, XMM1=x, XMM2=y, R9=out. The Go syscall
// callback expects uintptr arguments in RCX, RDX, R8, R9. Preserve every
// nonvolatile register and tail-call without changing the native stack.
TEXT ·pointThunk(SB), NOSPLIT|NOFRAME, $0
	MOVQ X1, DX
	MOVQ X2, R8
	MOVQ ·pointCallback(SB), AX
	JMP AX

TEXT ·pointThunkAddress(SB), NOSPLIT, $0-8
	LEAQ ·pointThunk(SB), AX
	MOVQ AX, ret+0(FP)
	RET

TEXT ·rangeSetThunk(SB), NOSPLIT|NOFRAME, $0
 MOVQ X1, DX
 MOVQ ·rangeSetCallback(SB), AX
 JMP AX
TEXT ·rangeSetThunkAddress(SB), NOSPLIT, $0-8
 LEAQ ·rangeSetThunk(SB), AX
 MOVQ AX, ret+0(FP)
 RET

// SetScrollPercent has two floating-point arguments in XMM1 and XMM2.
TEXT ·scrollSetThunk(SB), NOSPLIT|NOFRAME, $0
 MOVQ X1, DX
 MOVQ X2, R8
 MOVQ ·scrollSetCallback(SB), AX
 JMP AX
TEXT ·scrollSetThunkAddress(SB), NOSPLIT, $0-8
 LEAQ ·scrollSetThunk(SB), AX
 MOVQ AX, ret+0(FP)
 RET
