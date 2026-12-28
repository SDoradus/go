// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

.file "gcc_vax.S"

/*
 * void crosscall1(void (*fn)(void), void (*setg_gcc)(void *g), void *g)
 *
 * Calling into the gc tool chain, where all registers are caller save.
 * Called with DEC's calling convention. The entry mask saves r2 to r11. Go also
 * uses fp and ap, and ret needs fp.
 */
.text
.globl crosscall1
.type crosscall1, @function
crosscall1:
	.word	0x0ffc
	pushl	%fp
	movl	4(%ap), %r6
	movl	12(%ap), %r0	/* g */
	jsb	*8(%ap)		/* setg_gcc, keeps all but r9 and r11 */
	jsb	(%r6)		/* fn */
	movl	(%sp)+, %fp
	ret
.size crosscall1, .-crosscall1

/*
 * One word of each thread for g. GCC has no thread-local variables for the VAX,
 * except through a function that may allocate memory. But the linker and the C
 * library know thread-local sections, and in the program itself (not in a
 * library) such a word has the same distance from the thread pointer in all
 * threads.
 */
.section .tbss, "awT", @nobits
.balign 4
.type _cgo_tls_g, @object
.size _cgo_tls_g, 4
_cgo_tls_g:
	.zero	4

/* Where the linker put it, in the image that each thread gets a copy of */
.data
.balign 4
.globl _cgo_tls_g_addr
.hidden _cgo_tls_g_addr
.type _cgo_tls_g_addr, @object
.size _cgo_tls_g_addr, 4
_cgo_tls_g_addr:
	.long	_cgo_tls_g

.section .note.GNU-stack, "", @progbits
