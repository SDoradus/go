// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "go_asm.h"
#include "textflag.h"

// The kernel keeps the thread pointer of the running thread at this address.
// Programs can only read it.
#define THREAD_POINTER	0x80001ff0

// g is in R11. C code may use that register, so programs with cgo also have g
// in memory of the thread, for signal handlers and for calls from C to Go.
// runtime.tls_g is the distance of that word from the thread pointer. It is the
// same in all threads. x_cgo_inittls finds it.

// save_g saves g. Only for programs with cgo. Writes R9 only.
TEXT runtime·save_g(SB),NOSPLIT,$0-0
	MOVL	$THREAD_POINTER, R9
	ADDL3	runtime·tls_g(SB), (R9), R9
	MOVL	g, (R9)
	RET

// load_g loads g, which is 0 in a thread that Go does not know.
// Only for programs with cgo. Writes g and R9.
TEXT runtime·load_g(SB),NOSPLIT,$0-0
	MOVL	$THREAD_POINTER, R9
	ADDL3	runtime·tls_g(SB), (R9), R9
	MOVL	(R9), g
	RET

GLOBL runtime·tls_g+0(SB), NOPTR, $4
