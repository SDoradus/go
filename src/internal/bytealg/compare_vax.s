// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "go_asm.h"
#include "textflag.h"

TEXT ·Compare(SB),NOSPLIT,$0-28
	MOVL	a_base+0(FP), R1
	MOVL	b_base+12(FP), R3
	MOVL	a_len+4(FP), R4
	MOVL	b_len+16(FP), R5
	CALL	cmpbody<>(SB)
	MOVL	R0, ret+24(FP)
	RET

TEXT runtime·cmpstring(SB),NOSPLIT,$0-20
	MOVL	a_base+0(FP), R1
	MOVL	a_len+4(FP), R4
	MOVL	b_base+8(FP), R3
	MOVL	b_len+12(FP), R5
	CALL	cmpbody<>(SB)
	MOVL	R0, ret+16(FP)
	RET

// R4 bytes at (R1) and R5 bytes at (R3). The result is in R0.
TEXT cmpbody<>(SB),NOSPLIT,$0-0
	MOVL	R4, R6	// the shorter length
	CMPL	R4, R5
	BLEQU	2(PC)
	MOVL	R5, R6
	CMPL	R1, R3
	BEQL	lengths
	// The length of CMPC3 is a word. It leaves the ends of both blocks
	// in R1 and R3 and does not touch R4 to R6.
	CMPL	R6, $0xffff
	BGTRU	long
last:
	CMPC3	R6, (R1), (R3)
	BNEQ	differ
lengths:
	CMPL	R4, R5
	BEQL	same
differ:
	BLSSU	less
	MOVL	$1, R0
	RET
less:
	MOVL	$-1, R0
	RET
same:
	CLRL	R0
	RET
long:
	CMPC3	$0xffff, (R1), (R3)
	BNEQ	differ
	SUBL2	$0xffff, R6
	CMPL	R6, $0xffff
	BGTRU	long
	JMP	last
