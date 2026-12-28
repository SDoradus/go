// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

//
// System calls for VAX, Linux
//

#define SYS_LLSEEK	62

// func rawVforkSyscall(trap, a1, a2, a3 uintptr) (r1, err uintptr)
TEXT ·rawVforkSyscall(SB),NOSPLIT|NOFRAME,$0-24
	MOVQ	trap+0(FP), R0	// and a1
	MOVQ	a2+8(FP), R2	// and a3
	CLRQ	R4
	CLRL	R6
	POPL	R7	// the child overwrites the return address
	CHMK	$0
	PUSHL	R7
	CMPL	R0, $-4095
	BGEQU	bad
	MOVL	R0, r1+16(FP)
	CLRL	err+20(FP)
	RET
bad:
	MOVL	$-1, r1+16(FP)
	MNEGL	R0, err+20(FP)
	RET

// func rawSyscallNoError(trap, a1, a2, a3 uintptr) (r1, r2 uintptr)
TEXT ·rawSyscallNoError(SB),NOSPLIT,$0-24
	MOVQ	trap+0(FP), R0	// and a1
	MOVQ	a2+8(FP), R2	// and a3
	CHMK	$0
	MOVL	R0, r1+16(FP)
	CLRL	r2+20(FP)
	RET

// func seek(fd int, offset int64, whence int) (newoffset int64, err Errno)
// Implemented in assembly to avoid allocation when
// taking the address of the return value newoffset.
TEXT ·seek(SB),NOSPLIT,$0-28
	CALL	runtime·entersyscall(SB)
	MOVL	$SYS_LLSEEK, R0
	MOVL	fd+0(FP), R1
	MOVL	offset_hi+8(FP), R2
	MOVL	offset_lo+4(FP), R3
	MOVAB	newoffset_lo+16(FP), R4	// result pointer
	MOVL	whence+12(FP), R5
	CHMK	$0
	CMPL	R0, $-4095
	BGEQU	bad
	CLRL	err+24(FP)
	CALL	runtime·exitsyscall(SB)
	RET
bad:
	MOVL	$-1, newoffset_lo+16(FP)
	MOVL	$-1, newoffset_hi+20(FP)
	MNEGL	R0, err+24(FP)
	CALL	runtime·exitsyscall(SB)
	RET
