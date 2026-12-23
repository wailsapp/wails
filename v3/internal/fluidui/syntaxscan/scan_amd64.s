//go:build !purego

#include "textflag.h"

// Scan only complete 16-byte blocks; a scalar tail handles short strings and
// page boundaries without speculative overreads. No AVX or CPU probe required.
TEXT ·indexAnySIMD(SB), NOSPLIT, $0-32
	MOVQ s_base+0(FP), SI
	MOVQ s_len+8(FP), CX
	MOVBLZX a+16(FP), R8
	MOVBLZX b+17(FP), R9
	MOVBLZX c+18(FP), R10
	XORQ AX, AX
	CMPQ CX, $16
	JL tail
	MOVL R8, DX
	IMULL $0x01010101, DX
	MOVD DX, X0
	PSHUFD $0, X0, X0
	MOVL R9, DX
	IMULL $0x01010101, DX
	MOVD DX, X1
	PSHUFD $0, X1, X1
	MOVL R10, DX
	IMULL $0x01010101, DX
	MOVD DX, X2
	PSHUFD $0, X2, X2
loop:
	MOVOU (SI)(AX*1), X3
	MOVOU X3, X4
	MOVOU X3, X5
	PCMPEQB X0, X3
	PCMPEQB X1, X4
	PCMPEQB X2, X5
	POR X4, X3
	POR X5, X3
	PMOVMSKB X3, DX
	TESTL DX, DX
	JNZ found
	ADDQ $16, AX
	SUBQ $16, CX
	CMPQ CX, $16
	JGE loop
tail:
	TESTQ CX, CX
	JZ done
	MOVBLZX (SI)(AX*1), DX
	CMPB DX, R8
	JE done
	CMPB DX, R9
	JE done
	CMPB DX, R10
	JE done
	INCQ AX
	DECQ CX
	JMP tail
found:
	BSFL DX, DX
	ADDQ DX, AX
done:
	MOVQ AX, ret+24(FP)
	RET
