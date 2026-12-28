// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build vax && linux && gc

#include "textflag.h"

//
// System calls for VAX, Linux
//

// Just jump to package syscall's implementation for all these functions.
// The runtime may know about them.

TEXT ·Syscall(SB),NOSPLIT,$0-28
	JMP	syscall·Syscall(SB)

TEXT ·Syscall6(SB),NOSPLIT,$0-40
	JMP	syscall·Syscall6(SB)

TEXT ·SyscallNoError(SB),NOSPLIT,$0-24
	CALL	runtime·entersyscall(SB)
	MOVQ	trap+0(FP), R0	// and a1
	MOVQ	a2+8(FP), R2	// and a3
	CLRQ	R4
	CLRL	R6
	CHMK	$0
	MOVL	R0, r1+16(FP)
	CLRL	r2+20(FP)
	CALL	runtime·exitsyscall(SB)
	RET

TEXT ·RawSyscall(SB),NOSPLIT,$0-28
	JMP	syscall·RawSyscall(SB)

TEXT ·RawSyscall6(SB),NOSPLIT,$0-40
	JMP	syscall·RawSyscall6(SB)

TEXT ·RawSyscallNoError(SB),NOSPLIT,$0-24
	MOVQ	trap+0(FP), R0	// and a1
	MOVQ	a2+8(FP), R2	// and a3
	CLRQ	R4
	CLRL	R6
	CHMK	$0
	MOVL	R0, r1+16(FP)
	CLRL	r2+20(FP)
	RET

TEXT ·seek(SB),NOSPLIT,$0-28
	JMP	syscall·seek(SB)
