// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "go_asm.h"
#include "textflag.h"

// The length of CMPC3 is a word. It leaves the ends of both blocks in R1
// and R3 and does not touch R4.

// memequal(a, b unsafe.Pointer, size uintptr) bool
TEXT runtime·memequal(SB),NOSPLIT,$0-13
	MOVL	a+0(FP), R1
	MOVL	b+4(FP), R3
	CMPL	R1, R3
	BEQL	eq
	MOVL	size+8(FP), R4
	CMPL	R4, $0xffff
	BGTRU	long
last:
	CMPC3	R4, (R1), (R3)
	BNEQ	ne
eq:
	MOVB	$1, ret+12(FP)
	RET
ne:
	CLRB	ret+12(FP)
	RET
long:
	CMPC3	$0xffff, (R1), (R3)
	BNEQ	ne
	SUBL2	$0xffff, R4
	CMPL	R4, $0xffff
	BGTRU	long
	JMP	last

// memequal_varlen(a, b unsafe.Pointer) bool
TEXT runtime·memequal_varlen(SB),NOSPLIT,$0-9
	MOVL	a+0(FP), R1
	MOVL	b+4(FP), R3
	CMPL	R1, R3
	BEQL	eq
	MOVL	4(R10), R4	// compiler stores size at offset 4 in the closure
	CMPL	R4, $0xffff
	BGTRU	long
last:
	CMPC3	R4, (R1), (R3)
	BNEQ	ne
eq:
	MOVB	$1, ret+8(FP)
	RET
ne:
	CLRB	ret+8(FP)
	RET
long:
	CMPC3	$0xffff, (R1), (R3)
	BNEQ	ne
	SUBL2	$0xffff, R4
	CMPL	R4, $0xffff
	BGTRU	long
	JMP	last
