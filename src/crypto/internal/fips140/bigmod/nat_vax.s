// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !purego

#include "textflag.h"

// EMUL multiplies signed numbers. For unsigned ones, the high half of the
// product needs y added if x has its top bit set, and x if y has. This is done
// with masks, since the numbers may be secret.
//
// R0 = z, R1 = x, R2 = y, R3 = carry, R8 = 0 if y has its top bit set, else -1
#define MULADD(i) \
	MOVL	(4*i)(R1), R6; \
	EMUL	R6, R2, $0, R4; \
	MCOML	R6, R7; \
	ASHL	$-31, R7, R7; \
	BICL3	R7, R2, R7; \
	ADDL2	R7, R5; \
	BICL2	R8, R6; \
	ADDL2	R6, R5; \
	ADDL2	R3, R4; \
	ADWC	$0, R5; \
	ADDL2	R4, (4*i)(R0); \
	ADWC	$0, R5; \
	MOVL	R5, R3

#define FUNC(words) \
	MOVQ	z+0(FP), R0; \
	MOVL	y+8(FP), R2; \
	CLRL	R3; \
	MCOML	R2, R8; \
	ASHL	$-31, R8, R8; \
	MOVL	$(words/8), R10; \
loop: \
	MULADD(0); \
	MULADD(1); \
	MULADD(2); \
	MULADD(3); \
	MULADD(4); \
	MULADD(5); \
	MULADD(6); \
	MULADD(7); \
	ADDL2	$32, R0; \
	ADDL2	$32, R1; \
	SUBL2	$1, R10; \
	BGTR	loop; \
	MOVL	R3, c+12(FP); \
	RET

// func addMulVVW1024(z, x *uint, y uint) (c uint)
TEXT ·addMulVVW1024(SB),NOSPLIT,$0-16
	FUNC(32)

// func addMulVVW1536(z, x *uint, y uint) (c uint)
TEXT ·addMulVVW1536(SB),NOSPLIT,$0-16
	FUNC(48)

// func addMulVVW2048(z, x *uint, y uint) (c uint)
TEXT ·addMulVVW2048(SB),NOSPLIT,$0-16
	FUNC(64)
