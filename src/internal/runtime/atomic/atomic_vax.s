// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// The kernel's compare and exchange, a subroutine in a page that all programs
// have. If a signal comes or another thread gets the processor in the middle
// of it, it starts again.
//	R0 address, R1 old value, R2 new value
// returns the value that was there in R0. R1 and R2 stay, R3 and the condition
// codes change.
#define CMPXCHG	CALL	0x80001000

// bool Cas(uint32 *val, uint32 old, uint32 new)
// Atomically:
//	if(*val == old){
//		*val = new;
//		return 1;
//	} else
//		return 0;
TEXT ·Cas(SB),NOSPLIT,$0-13
	MOVL	ptr+0(FP), R0
	MOVL	old+4(FP), R1
	MOVL	new+8(FP), R2
	CMPXCHG
	CMPL	R0, R1
	BNEQ	no
	MOVB	$1, ret+12(FP)
	RET
no:
	CLRB	ret+12(FP)
	RET

// uint32 Xadd(uint32 volatile *val, int32 delta)
// Atomically:
//	*val += delta;
//	return *val;
TEXT ·Xadd(SB),NOSPLIT,$0-12
	MOVL	ptr+0(FP), R4
again:
	MOVL	R4, R0
	MOVL	(R4), R1
	ADDL3	delta+4(FP), R1, R2
	CMPXCHG
	CMPL	R0, R1
	BNEQ	again
	MOVL	R2, ret+8(FP)
	RET

TEXT ·Xchg(SB),NOSPLIT,$0-12
	MOVL	ptr+0(FP), R4
	MOVL	new+4(FP), R2
again:
	MOVL	R4, R0
	MOVL	(R4), R1
	CMPXCHG
	CMPL	R0, R1
	BNEQ	again
	MOVL	R1, ret+8(FP)
	RET

// Xchg8 exchanges the longword around the byte.
TEXT ·Xchg8(SB),NOSPLIT,$0-9
	MOVL	ptr+0(FP), R4
	BICL3	$~3, R4, R5	// position of the byte
	BICL2	$3, R4
	MULL2	$8, R5
again:
	MOVL	R4, R0
	MOVL	(R4), R1
	MOVL	R1, R2
	INSV	new+4(FP), R5, $8, R2
	CMPXCHG
	CMPL	R0, R1
	BNEQ	again
	EXTZV	R5, $8, R1, R1
	MOVB	R1, ret+8(FP)
	RET

// One instruction is atomic on a single processor.

TEXT ·Store(SB),NOSPLIT,$0-8
	MOVL	val+4(FP), *ptr+0(FP)
	RET

TEXT ·Store8(SB),NOSPLIT,$0-5
	MOVB	val+4(FP), *ptr+0(FP)
	RET

// void	Or8(byte volatile*, byte);
TEXT ·Or8(SB),NOSPLIT,$0-5
	BISB2	val+4(FP), *ptr+0(FP)
	RET

// void	And8(byte volatile*, byte);
TEXT ·And8(SB),NOSPLIT,$0-5
	MCOMB	val+4(FP), R0
	BICB2	R0, *ptr+0(FP)
	RET

// func Or(addr *uint32, v uint32)
TEXT ·Or(SB),NOSPLIT,$0-8
	BISL2	val+4(FP), *ptr+0(FP)
	RET

// func And(addr *uint32, v uint32)
TEXT ·And(SB),NOSPLIT,$0-8
	MCOML	val+4(FP), R0
	BICL2	R0, *ptr+0(FP)
	RET

// func Or32(addr *uint32, v uint32) old uint32
TEXT ·Or32(SB),NOSPLIT,$0-12
	MOVL	ptr+0(FP), R4
again:
	MOVL	R4, R0
	MOVL	(R4), R1
	BISL3	val+4(FP), R1, R2
	CMPXCHG
	CMPL	R0, R1
	BNEQ	again
	MOVL	R1, ret+8(FP)
	RET

// func And32(addr *uint32, v uint32) old uint32
TEXT ·And32(SB),NOSPLIT,$0-12
	MOVL	ptr+0(FP), R4
	MCOML	val+4(FP), R5
again:
	MOVL	R4, R0
	MOVL	(R4), R1
	BICL3	R5, R1, R2
	CMPXCHG
	CMPL	R0, R1
	BNEQ	again
	MOVL	R1, ret+8(FP)
	RET

// Operations on 64 bits. CHECK gets the address and fails before there is a
// lock if it is not usable.
#define CHECK	\
	MOVL	ptr+0(FP), R1;	\
	BITL	$7, R1;	\
	BNEQ	unaligned;	\
	TSTL	(R1)

// The other thread needs the processor to get to its UNLOCK.
#define LOCK	\
	BBSS	$0, ·lock(SB), 2(PC);	\
	JMP	4(PC);	\
	MOVL	$124, R0;	/* sched_yield */ \
	CHMK	$0;	\
	JMP	-4(PC)

#define UNLOCK	\
	CLRB	·lock(SB)

#define UNALIGNED	\
unaligned:	\
	CALL	·panicUnaligned(SB);	\
	RET

// func Load64(ptr *uint64) uint64
TEXT ·Load64(SB),NOSPLIT,$0-12
	MOVL	ptr+0(FP), R1
	BITL	$7, R1
	BNEQ	unaligned
	MOVQ	(R1), ret+4(FP)
	RET
	UNALIGNED

// func Store64(ptr *uint64, val uint64)
TEXT ·Store64(SB),NOSPLIT,$0-12
	CHECK
	LOCK
	MOVQ	val+4(FP), (R1)
	UNLOCK
	RET
	UNALIGNED

// func Cas64(ptr *uint64, old, new uint64) bool
TEXT ·Cas64(SB),NOSPLIT,$0-21
	CHECK
	LOCK
	CMPL	(R1), old_lo+4(FP)
	BNEQ	no
	CMPL	4(R1), old_hi+8(FP)
	BNEQ	no
	MOVQ	new+12(FP), (R1)
	UNLOCK
	MOVB	$1, ret+20(FP)
	RET
no:
	UNLOCK
	CLRB	ret+20(FP)
	RET
	UNALIGNED

// func Xadd64(ptr *uint64, delta int64) uint64
TEXT ·Xadd64(SB),NOSPLIT,$0-20
	CHECK
	LOCK
	MOVQ	(R1), R2
	ADDL2	delta_lo+4(FP), R2
	ADWC	delta_hi+8(FP), R3
	MOVQ	R2, (R1)
	UNLOCK
	MOVQ	R2, ret+12(FP)
	RET
	UNALIGNED

// func Xchg64(ptr *uint64, new uint64) uint64
TEXT ·Xchg64(SB),NOSPLIT,$0-20
	CHECK
	LOCK
	MOVQ	(R1), R2
	MOVQ	new+4(FP), (R1)
	UNLOCK
	MOVQ	R2, ret+12(FP)
	RET
	UNALIGNED

// func Or64(ptr *uint64, val uint64) uint64
TEXT ·Or64(SB),NOSPLIT,$0-20
	CHECK
	LOCK
	MOVQ	(R1), R2
	BISL3	val_lo+4(FP), R2, R4
	BISL3	val_hi+8(FP), R3, R5
	MOVQ	R4, (R1)
	UNLOCK
	MOVQ	R2, ret+12(FP)
	RET
	UNALIGNED

// func And64(ptr *uint64, val uint64) uint64
TEXT ·And64(SB),NOSPLIT,$0-20
	CHECK
	LOCK
	MOVQ	(R1), R2
	MCOML	val_lo+4(FP), R4
	MCOML	val_hi+8(FP), R5
	BICL3	R4, R2, R4
	BICL3	R5, R3, R5
	MOVQ	R4, (R1)
	UNLOCK
	MOVQ	R2, ret+12(FP)
	RET
	UNALIGNED

TEXT ·Casint32(SB),NOSPLIT,$0-13
	JMP	·Cas(SB)

TEXT ·Casint64(SB),NOSPLIT,$0-21
	JMP	·Cas64(SB)

TEXT ·Casuintptr(SB),NOSPLIT,$0-13
	JMP	·Cas(SB)

TEXT ·CasRel(SB),NOSPLIT,$0-13
	JMP	·Cas(SB)

TEXT ·Casp1(SB),NOSPLIT,$0-13
	JMP	·Cas(SB)

TEXT ·Loaduintptr(SB),NOSPLIT,$0-8
	JMP	·Load(SB)

TEXT ·Loaduint(SB),NOSPLIT,$0-8
	JMP	·Load(SB)

TEXT ·Loadint32(SB),NOSPLIT,$0-8
	JMP	·Load(SB)

TEXT ·Loadint64(SB),NOSPLIT,$0-12
	JMP	·Load64(SB)

TEXT ·Storeint32(SB),NOSPLIT,$0-8
	JMP	·Store(SB)

TEXT ·Storeint64(SB),NOSPLIT,$0-12
	JMP	·Store64(SB)

TEXT ·Storeuintptr(SB),NOSPLIT,$0-8
	JMP	·Store(SB)

TEXT ·StorepNoWB(SB),NOSPLIT,$0-8
	JMP	·Store(SB)

TEXT ·StoreRel(SB),NOSPLIT,$0-8
	JMP	·Store(SB)

TEXT ·StoreReluintptr(SB),NOSPLIT,$0-8
	JMP	·Store(SB)

TEXT ·Xadduintptr(SB),NOSPLIT,$0-12
	JMP	·Xadd(SB)

TEXT ·Xaddint32(SB),NOSPLIT,$0-12
	JMP	·Xadd(SB)

TEXT ·Xaddint64(SB),NOSPLIT,$0-20
	JMP	·Xadd64(SB)

TEXT ·Xchgint32(SB),NOSPLIT,$0-12
	JMP	·Xchg(SB)

TEXT ·Xchgint64(SB),NOSPLIT,$0-20
	JMP	·Xchg64(SB)

TEXT ·Xchguintptr(SB),NOSPLIT,$0-12
	JMP	·Xchg(SB)

TEXT ·Anduintptr(SB),NOSPLIT,$0-12
	JMP	·And32(SB)

TEXT ·Oruintptr(SB),NOSPLIT,$0-12
	JMP	·Or32(SB)
