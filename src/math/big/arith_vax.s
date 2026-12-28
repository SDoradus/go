// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !math_big_pure_go

#include "textflag.h"

// Moves and loop instructions (AOBLSS, SOBGTR) do not touch the carry.

// func addVV(z, x, y []Word) (c Word)
TEXT ·addVV(SB),NOSPLIT,$0-40
	MOVL	z_base+0(FP), R3
	MOVL	x_base+12(FP), R1
	MOVL	y_base+24(FP), R2
	CLRL	R5
	MOVL	z_len+4(FP), R4
	TSTL	R4	// clears the carry
	BEQL	done
loop:
	MOVL	(R1)(R5*4), R0
	ADWC	(R2)(R5*4), R0
	MOVL	R0, (R3)(R5*4)
	AOBLSS	R4, R5, loop
done:
	MOVL	$0, R0
	ADWC	$0, R0
	MOVL	R0, c+36(FP)
	RET

// func subVV(z, x, y []Word) (c Word)
TEXT ·subVV(SB),NOSPLIT,$0-40
	MOVL	z_base+0(FP), R3
	MOVL	x_base+12(FP), R1
	MOVL	y_base+24(FP), R2
	CLRL	R5
	MOVL	z_len+4(FP), R4
	TSTL	R4	// clears the borrow
	BEQL	done
loop:
	MOVL	(R1)(R5*4), R0
	SBWC	(R2)(R5*4), R0
	MOVL	R0, (R3)(R5*4)
	AOBLSS	R4, R5, loop
done:
	MOVL	$0, R0
	ADWC	$0, R0
	MOVL	R0, c+36(FP)
	RET

// func lshVU(z, x []Word, s uint) (c Word)
TEXT ·lshVU(SB),NOSPLIT,$0-32
	MOVL	z_len+4(FP), R4
	BEQL	empty
	MOVL	z_base+0(FP), R2
	MOVL	x_base+12(FP), R3
	MOVL	s+24(FP), R5
	MOVAL	(R2)(R4*4), R2	// the ends
	MOVAL	(R3)(R4*4), R3
	MOVL	-4(R3), R0
	CLRL	R1
	ASHQ	R5, R0, R0
	MOVL	R1, c+28(FP)
	JMP	next
loop:
	// The high half of two words.
	ASHQ	R5, -8(R3), R0
	SUBL2	$4, R3
	SUBL2	$4, R2
	MOVL	R1, (R2)
next:
	SOBGTR	R4, loop
	ASHL	R5, -4(R3), -4(R2)
	RET
empty:
	CLRL	c+28(FP)
	RET

// func rshVU(z, x []Word, s uint) (c Word)
TEXT ·rshVU(SB),NOSPLIT,$0-32
	MOVL	z_len+4(FP), R4
	BEQL	empty
	MOVL	z_base+0(FP), R2
	MOVL	x_base+12(FP), R3
	MOVL	s+24(FP), R5
	SUBL3	R5, $32, R6
	MNEGL	R5, R7
	ASHL	R6, (R3), c+28(FP)
	JMP	next
loop:
	// The low half of two words.
	ASHQ	R7, (R3), R0
	ADDL2	$4, R3
	MOVL	R0, (R2)
	ADDL2	$4, R2
next:
	SOBGTR	R4, loop
	EXTZV	R5, R6, (R3), R0
	MOVL	R0, (R2)
	RET
empty:
	CLRL	c+28(FP)
	RET

// EMUL is signed: (x+2^32)*m = x*m + m*2^32.

// func mulAddVWW(z, x []Word, m, a Word) (c Word)
TEXT ·mulAddVWW(SB),NOSPLIT,$0-36
	MOVL	z_base+0(FP), R1
	MOVL	x_base+12(FP), R4
	MOVL	m+24(FP), R6
	MOVL	a+28(FP), R7
	CLRL	R5
	MOVL	z_len+4(FP), R8
	BEQL	done
loop:
	MOVL	(R4)(R5*4), R0
	EMUL	R0, R6, $0, R2
	TSTL	R0
	BGEQ	2(PC)
	ADDL2	R6, R3
	TSTL	R6
	BGEQ	2(PC)
	ADDL2	R0, R3
	ADDL2	R7, R2
	ADWC	$0, R3
	MOVL	R2, (R1)(R5*4)
	MOVL	R3, R7
	AOBLSS	R8, R5, loop
done:
	MOVL	R7, c+32(FP)
	RET

// func addMulVVWW(z, x, y []Word, m, a Word) (c Word)
TEXT ·addMulVVWW(SB),NOSPLIT,$0-48
	MOVL	z_base+0(FP), R1
	MOVL	x_base+12(FP), R9
	MOVL	y_base+24(FP), R4
	MOVL	m+36(FP), R6
	MOVL	a+40(FP), R7
	CLRL	R5
	MOVL	z_len+4(FP), R8
	BEQL	done
loop:
	MOVL	(R4)(R5*4), R0
	EMUL	R0, R6, $0, R2
	TSTL	R0
	BGEQ	2(PC)
	ADDL2	R6, R3
	TSTL	R6
	BGEQ	2(PC)
	ADDL2	R0, R3
	ADDL2	(R9)(R5*4), R2
	ADWC	$0, R3
	ADDL2	R7, R2
	ADWC	$0, R3
	MOVL	R2, (R1)(R5*4)
	MOVL	R3, R7
	AOBLSS	R8, R5, loop
done:
	MOVL	R7, c+44(FP)
	RET
