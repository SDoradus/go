// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// func Syscall6(num, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, errno uintptr)
//
// The number is in R0, the arguments are in R1 to R6. The result or a
// negative errno is in R0.
TEXT ·Syscall6(SB),NOSPLIT,$0-40
	MOVQ	num+0(FP), R0	// and a1
	MOVQ	a2+8(FP), R2	// and a3
	MOVQ	a4+16(FP), R4	// and a5
	MOVL	a6+24(FP), R6
	CHMK	$0
	CLRL	r2+32(FP)
	CMPL	R0, $-4095
	BGEQU	bad
	MOVL	R0, r1+28(FP)
	CLRL	errno+36(FP)
	RET
bad:
	MOVL	$-1, r1+28(FP)
	MNEGL	R0, errno+36(FP)
	RET
