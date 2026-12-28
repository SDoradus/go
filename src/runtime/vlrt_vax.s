// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// Runtime routines to help with 64-bit operations. EMUL and EDIV are signed.

// func _mul64by32(lo64 *uint64, a uint64, b uint32) (hi32 uint32)
TEXT runtime·_mul64by32(SB),NOSPLIT,$0-20
	MOVL	b+12(FP), R4
	MOVL	a_lo+4(FP), R5
	EMUL	R4, R5, $0, R0
	// (a+2^32)*b = a*b + b*2^32
	TSTL	R5
	BGEQ	2(PC)
	ADDL2	R4, R1
	TSTL	R4
	BGEQ	2(PC)
	ADDL2	R5, R1
	MOVL	a_hi+8(FP), R5
	EMUL	R4, R5, R1, R2
	// EMUL extends the sign of its third operand.
	TSTL	R1
	BGEQ	2(PC)
	INCL	R3
	TSTL	R5
	BGEQ	2(PC)
	ADDL2	R4, R3
	TSTL	R4
	BGEQ	2(PC)
	ADDL2	R5, R3
	MOVL	R2, R1
	MOVQ	R0, *lo64+0(FP)
	MOVL	R3, hi32+16(FP)
	RET

// func _div64by32(a uint64, b uint32, r *uint32) (q uint32)
// The high half of a is less than b.
TEXT runtime·_div64by32(SB),NOSPLIT,$0-20
	MOVQ	a+0(FP), R0
	MOVL	b+8(FP), R4
	BLSS	big
	EDIV	R4, R0, R6, R2
	BVC	done

	// The quotient has 32 bits. Divide a/2 first.
	ASHQ	$-1, R0, R2
	EDIV	R4, R2, R6, R7
	ADDL2	R6, R6
	EXTZV	$0, $1, R0, R0
	MOVAW	(R0)(R7*2), R2
	CMPL	R2, R4
	BLSSU	done
	SUBL2	R4, R2
	INCL	R6
done:
	MOVL	R6, q+16(FP)
	MOVL	R2, *r+12(FP)
	RET

big:
	// b has 32 bits. Half of the quotient is about a/4 divided by b/2.
	ASHQ	$-2, R0, R2
	BICL2	$0xc0000000, R3
	EXTZV	$1, $31, R4, R5
	EDIV	R5, R2, R6, R7
	BVC	2(PC)
	MOVL	$0x7fffffff, R6
	// The remainder is a - 2*(half*b).
	EMUL	R6, R4, $0, R2
	ADDL2	R6, R3
	ASHQ	$1, R2, R2
	ADDL2	R6, R6
	SUBL2	R2, R0
	SBWC	R3, R1
	// The quotient is wrong by a few.
	BGEQ	high
low:
	DECL	R6
	ADDL2	R4, R0
	ADWC	$0, R1
	BLSS	low
high:
	BNEQ	again
	CMPL	R0, R4
	BLSSU	exact
again:
	INCL	R6
	SUBL2	R4, R0
	SBWC	$0, R1
	JMP	high
exact:
	MOVL	R6, q+16(FP)
	MOVL	R0, *r+12(FP)
	RET
