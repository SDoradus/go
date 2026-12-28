// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

TEXT _rt0_vax_linux(SB),NOSPLIT|NOFRAME,$0
	// The stack contains argc, argv as argc string pointers followed by
	// a NULL, envv as a sequence of string pointers followed by a NULL,
	// and auxv.
	MOVL	0(SP), R0	// argc
	MOVAB	4(SP), R1	// argv
	JMP	runtime·rt0_go(SB)

// The C library calls this with CALLS when it has linked the program.
TEXT main(SB),NOSPLIT|NOFRAME,$0
	WORD	$0	// entry mask
	MOVL	4(R12), R0	// argc
	MOVL	8(R12), R1	// argv
	JMP	runtime·rt0_go(SB)
