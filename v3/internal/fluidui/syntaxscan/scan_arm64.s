//go:build !purego

#include "textflag.h"

// NEON compares three delimiters against each complete 16-byte block. A matching
// lane has eight set bits; RBIT/CLZ finds its byte index in little-endian order.
// Partial blocks use byte loads, including at inaccessible page boundaries.
TEXT ·indexAnySIMD(SB), NOSPLIT, $0-32
	MOVD s_base+0(FP), R0
	MOVD s_len+8(FP), R1
	MOVBU a+16(FP), R2
	MOVBU b+17(FP), R3
	MOVBU c+18(FP), R4
	MOVD $0, R5
	CMP $16, R1
	BLT tail
	VMOV R2, V0.B16
	VMOV R3, V1.B16
	VMOV R4, V2.B16
loop:
	VLD1 (R0), [V3.B16]
	VCMEQ V0.B16, V3.B16, V4.B16
	VCMEQ V1.B16, V3.B16, V5.B16
	VCMEQ V2.B16, V3.B16, V6.B16
	VORR V5.B16, V4.B16, V4.B16
	VORR V6.B16, V4.B16, V4.B16
	VMOV V4.D[0], R6
	CBNZ R6, found
	VMOV V4.D[1], R6
	CBNZ R6, high
	ADD $16, R0
	ADD $16, R5
	SUB $16, R1
	CMP $16, R1
	BGE loop
tail:
	CBZ R1, done
	MOVBU (R0), R6
	CMP R2, R6
	BEQ done
	CMP R3, R6
	BEQ done
	CMP R4, R6
	BEQ done
	ADD $1, R0
	ADD $1, R5
	SUB $1, R1
	B tail
high:
	ADD $8, R5
found:
	RBIT R6, R7
	CLZ R7, R7
	LSR $3, R7, R7
	ADD R7, R5
done:
	MOVD R5, ret+24(FP)
	RET
