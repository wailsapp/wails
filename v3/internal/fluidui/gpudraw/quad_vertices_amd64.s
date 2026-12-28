//go:build !purego

#include "textflag.h"

// ebiten.Vertex is twelve consecutive float32 fields (48 bytes).
// TestQuadVertexLayout guards that external layout, including every field.
#define PACK(IN, OUT) \
	MOVUPD IN(SI), X0; \
	CVTPD2PS X0, X0; \
	MOVUPD IN(DX), X1; \
	CVTPD2PS X1, X1; \
	UNPCKLPD X1, X0; \
	MOVUPS X0, OUT(DI); \
	MOVUPS X2, OUT+16(DI); \
	MOVUPS X3, OUT+32(DI)

TEXT ·writeQuadVertices(SB), NOSPLIT, $0-40
	MOVQ out+0(FP), DI
	MOVQ destination+8(FP), SI
	MOVQ source+16(FP), DX
	MOVQ rgba+24(FP), AX
	MOVUPS (AX), X2
	MOVQ custom+32(FP), AX
	MOVUPD (AX), X3
	CVTPD2PS X3, X3
	MOVUPD 16(AX), X4
	CVTPD2PS X4, X4
	UNPCKLPD X4, X3
	PACK(0, 0)
	PACK(16, 48)
	PACK(32, 96)
	PACK(48, 144)
	RET

// Custom is [0, local source X, local source Y, 0]. CVTPD2PS clears
// the upper lanes; shifting one float inserts both required zero fields.
#define LOCAL(IN) \
	MOVUPD IN(DX), X3; \
	SUBPD X5, X3; \
	CVTPD2PS X3, X3; \
	PSLLDQ $4, X3

TEXT ·writeFilteredQuadVertices(SB), NOSPLIT, $0-40
	MOVQ out+0(FP), DI
	MOVQ destination+8(FP), SI
	MOVQ source+16(FP), DX
	MOVQ rgba+24(FP), AX
	MOVUPS (AX), X2
	MOVQ origin+32(FP), AX
	MOVUPD (AX), X5
	LOCAL(0)
	PACK(0, 0)
	LOCAL(16)
	PACK(16, 48)
	LOCAL(32)
	PACK(32, 96)
	LOCAL(48)
	PACK(48, 144)
	RET
