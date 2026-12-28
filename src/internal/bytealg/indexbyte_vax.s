// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "go_asm.h"
#include "textflag.h"

TEXT ·IndexByte(SB),NOSPLIT,$0-20
	MOVL	b_base+0(FP), R1
	MOVL	b_len+4(FP), R2
	MOVB	c+12(FP), R3
	CALL	indexbytebody<>(SB)
	BEQL	notfound
	SUBL3	b_base+0(FP), R1, ret+16(FP)
	RET
notfound:
	MOVL	$-1, ret+16(FP)
	RET

TEXT ·IndexByteString(SB),NOSPLIT,$0-16
	MOVL	s_base+0(FP), R1
	MOVL	s_len+4(FP), R2
	MOVB	c+8(FP), R3
	CALL	indexbytebody<>(SB)
	BEQL	notfound
	SUBL3	s_base+0(FP), R1, ret+12(FP)
	RET
notfound:
	MOVL	$-1, ret+12(FP)
	RET

// Look for the byte R3 in R2 bytes at (R1). If it is there, its address is in
// R1 and Z is clear.
TEXT indexbytebody<>(SB),NOSPLIT,$0-0
	// The length of LOCC is a word. It leaves the end in R1.
	CMPL	R2, $0xffff
	BGTRU	long
last:
	LOCC	R3, R2, (R1)
	RET
long:
	LOCC	R3, $0xffff, (R1)
	BNEQ	found
	SUBL2	$0xffff, R2
	CMPL	R2, $0xffff
	BGTRU	long
	JMP	last
found:
	RET
