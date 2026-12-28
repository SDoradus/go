// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// See memmove Go doc for important implementation constraints.
//
// MOVC3 copies longwords if both addresses are aligned the same way, and
// copies overlapping blocks correctly. Its length is a word. It writes R0 to R5.

// func memmove(to, from unsafe.Pointer, n uintptr)
TEXT runtime·memmove(SB),NOSPLIT,$0-12
	CMPL	n+8(FP), $0xffff
	BGTRU	long
	MOVC3	n+8(FP), *from+4(FP), *to+0(FP)
	RET

long:
	MOVL	n+8(FP), R6
	MOVL	from+4(FP), R1
	MOVL	to+0(FP), R3
	SUBL3	R1, R3, R0
	CMPL	R0, R6
	BLSSU	backward
forward:
	// R1 and R3 are at the ends of the blocks after MOVC3.
	MOVC3	$0xfffc, (R1), (R3)
	SUBL2	$0xfffc, R6
	CMPL	R6, $0xfffc
	BGTRU	forward
	MOVC3	R6, (R1), (R3)
	RET

backward:
	// from < to < from+n
	MOVL	R1, R7
	MOVL	R3, R8
backward1:
	SUBL2	$0xfffc, R6
	MOVC3	$0xfffc, (R7)(R6*1), (R8)(R6*1)
	CMPL	R6, $0xfffc
	BGTRU	backward1
	MOVC3	R6, (R7), (R8)
	RET
