// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// See memclrNoHeapPointers Go doc for important implementation constraints.
//
// MOVC5 writes longwords as soon as the address is aligned. Its length is a
// word. It writes R0 to R5.

// func memclrNoHeapPointers(ptr unsafe.Pointer, n uintptr)
TEXT runtime·memclrNoHeapPointers(SB),NOSPLIT,$0-8
	CMPL	n+4(FP), $0xffff
	BGTRU	long
	MOVC5	$0, (SP), $0, n+4(FP), *ptr+0(FP)
	RET

long:
	MOVL	n+4(FP), R6
	MOVL	ptr+0(FP), R3
loop:
	// R3 is at the end of the block after MOVC5.
	MOVC5	$0, (SP), $0, $0xfffc, (R3)
	SUBL2	$0xfffc, R6
	CMPL	R6, $0xfffc
	BGTRU	loop
	MOVC5	$0, (SP), $0, R6, (R3)
	RET
