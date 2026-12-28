// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !purego

#include "textflag.h"

// An Element has five limbs of 51 bits, up to 2**52. That suits processors that
// multiply 64 bits. EMUL makes a signed product of 64 bits from 32, so these
// functions split each limb into its lower 26 bits and the rest, which also has
// 26 bits at most. The ten new limbs f0 to f9 stand for f0 + 2**26*f1 +
// 2**51*f2 + 2**77*f3 and so on: the exponents are those of a radix of 2**25.5,
// rounded up, and a product of two odd limbs counts twice.
//
// Column k of the product adds f[i]*g[j] with i+j = k, and 19*f[i]*g[j] with
// i+j = k+10, since 2**255 = 19. The largest factors are 2**28 and 19*2**26, and
// a column has less than 2**62. So nothing is ever negative, and R2 and R3 hold
// the sum with the carry of the column before. No branch depends on the numbers.

// ADDMUL adds x*y to R2, R3.
#define ADDMUL(x, y) \
	EMUL	x, y, $0, R0; \
	ADDL2	R0, R2; \
	ADWC	R1, R3

// CARRY moves the lowest n bits of R2, R3 to x and shifts the others down.
#define CARRY(n, x) \
	BICL3	$(-1<<n), R2, x; \
	ASHQ	$(-n), R2, R2

// SPLIT takes the limb at i(p) apart.
#define SPLIT(i, p, even, odd) \
	MOVQ	(8*i)(p), R0; \
	BICL3	$(-1<<26), R0, even; \
	ASHQ	$-26, R0, R0; \
	MOVL	R0, odd

// JOIN makes a limb of an even and an odd one. The odd one can have a bit more.
#define JOIN(even, odd, i, p) \
	MOVL	odd, R0; \
	CLRL	R1; \
	ASHQ	$26, R0, R0; \
	BISL2	even, R0; \
	MOVQ	R0, (8*i)(p)

// func feMul(out, a, b *Element)
TEXT ·feMul(SB),NOSPLIT,$200-12
	MOVL	a+4(FP), R6
	MOVL	b+8(FP), R7
	SPLIT(0, R6, 0(SP), 4(SP))
	SPLIT(1, R6, 8(SP), 12(SP))
	SPLIT(2, R6, 16(SP), 20(SP))
	SPLIT(3, R6, 24(SP), 28(SP))
	SPLIT(4, R6, 32(SP), 36(SP))
	SPLIT(0, R7, 40(SP), 44(SP))
	SPLIT(1, R7, 48(SP), 52(SP))
	SPLIT(2, R7, 56(SP), 60(SP))
	SPLIT(3, R7, 64(SP), 68(SP))
	SPLIT(4, R7, 72(SP), 76(SP))
	// 19 times b, and twice the odd limbs of a
	MULL3	$19, 44(SP), 84(SP)
	MULL3	$19, 48(SP), 88(SP)
	MULL3	$19, 52(SP), 92(SP)
	MULL3	$19, 56(SP), 96(SP)
	MULL3	$19, 60(SP), 100(SP)
	MULL3	$19, 64(SP), 104(SP)
	MULL3	$19, 68(SP), 108(SP)
	MULL3	$19, 72(SP), 112(SP)
	MULL3	$19, 76(SP), 116(SP)
	ADDL3	4(SP), 4(SP), 124(SP)
	ADDL3	12(SP), 12(SP), 132(SP)
	ADDL3	20(SP), 20(SP), 140(SP)
	ADDL3	28(SP), 28(SP), 148(SP)
	ADDL3	36(SP), 36(SP), 156(SP)
	CLRQ	R2
	// column 0
	ADDMUL(0(SP), 40(SP))
	ADDMUL(124(SP), 116(SP))
	ADDMUL(8(SP), 112(SP))
	ADDMUL(132(SP), 108(SP))
	ADDMUL(16(SP), 104(SP))
	ADDMUL(140(SP), 100(SP))
	ADDMUL(24(SP), 96(SP))
	ADDMUL(148(SP), 92(SP))
	ADDMUL(32(SP), 88(SP))
	ADDMUL(156(SP), 84(SP))
	CARRY(26, 160(SP))
	// column 1
	ADDMUL(0(SP), 44(SP))
	ADDMUL(4(SP), 40(SP))
	ADDMUL(8(SP), 116(SP))
	ADDMUL(12(SP), 112(SP))
	ADDMUL(16(SP), 108(SP))
	ADDMUL(20(SP), 104(SP))
	ADDMUL(24(SP), 100(SP))
	ADDMUL(28(SP), 96(SP))
	ADDMUL(32(SP), 92(SP))
	ADDMUL(36(SP), 88(SP))
	CARRY(25, 164(SP))
	// column 2
	ADDMUL(0(SP), 48(SP))
	ADDMUL(124(SP), 44(SP))
	ADDMUL(8(SP), 40(SP))
	ADDMUL(132(SP), 116(SP))
	ADDMUL(16(SP), 112(SP))
	ADDMUL(140(SP), 108(SP))
	ADDMUL(24(SP), 104(SP))
	ADDMUL(148(SP), 100(SP))
	ADDMUL(32(SP), 96(SP))
	ADDMUL(156(SP), 92(SP))
	CARRY(26, 168(SP))
	// column 3
	ADDMUL(0(SP), 52(SP))
	ADDMUL(4(SP), 48(SP))
	ADDMUL(8(SP), 44(SP))
	ADDMUL(12(SP), 40(SP))
	ADDMUL(16(SP), 116(SP))
	ADDMUL(20(SP), 112(SP))
	ADDMUL(24(SP), 108(SP))
	ADDMUL(28(SP), 104(SP))
	ADDMUL(32(SP), 100(SP))
	ADDMUL(36(SP), 96(SP))
	CARRY(25, 172(SP))
	// column 4
	ADDMUL(0(SP), 56(SP))
	ADDMUL(124(SP), 52(SP))
	ADDMUL(8(SP), 48(SP))
	ADDMUL(132(SP), 44(SP))
	ADDMUL(16(SP), 40(SP))
	ADDMUL(140(SP), 116(SP))
	ADDMUL(24(SP), 112(SP))
	ADDMUL(148(SP), 108(SP))
	ADDMUL(32(SP), 104(SP))
	ADDMUL(156(SP), 100(SP))
	CARRY(26, 176(SP))
	// column 5
	ADDMUL(0(SP), 60(SP))
	ADDMUL(4(SP), 56(SP))
	ADDMUL(8(SP), 52(SP))
	ADDMUL(12(SP), 48(SP))
	ADDMUL(16(SP), 44(SP))
	ADDMUL(20(SP), 40(SP))
	ADDMUL(24(SP), 116(SP))
	ADDMUL(28(SP), 112(SP))
	ADDMUL(32(SP), 108(SP))
	ADDMUL(36(SP), 104(SP))
	CARRY(25, 180(SP))
	// column 6
	ADDMUL(0(SP), 64(SP))
	ADDMUL(124(SP), 60(SP))
	ADDMUL(8(SP), 56(SP))
	ADDMUL(132(SP), 52(SP))
	ADDMUL(16(SP), 48(SP))
	ADDMUL(140(SP), 44(SP))
	ADDMUL(24(SP), 40(SP))
	ADDMUL(148(SP), 116(SP))
	ADDMUL(32(SP), 112(SP))
	ADDMUL(156(SP), 108(SP))
	CARRY(26, 184(SP))
	// column 7
	ADDMUL(0(SP), 68(SP))
	ADDMUL(4(SP), 64(SP))
	ADDMUL(8(SP), 60(SP))
	ADDMUL(12(SP), 56(SP))
	ADDMUL(16(SP), 52(SP))
	ADDMUL(20(SP), 48(SP))
	ADDMUL(24(SP), 44(SP))
	ADDMUL(28(SP), 40(SP))
	ADDMUL(32(SP), 116(SP))
	ADDMUL(36(SP), 112(SP))
	CARRY(25, 188(SP))
	// column 8
	ADDMUL(0(SP), 72(SP))
	ADDMUL(124(SP), 68(SP))
	ADDMUL(8(SP), 64(SP))
	ADDMUL(132(SP), 60(SP))
	ADDMUL(16(SP), 56(SP))
	ADDMUL(140(SP), 52(SP))
	ADDMUL(24(SP), 48(SP))
	ADDMUL(148(SP), 44(SP))
	ADDMUL(32(SP), 40(SP))
	ADDMUL(156(SP), 116(SP))
	CARRY(26, 192(SP))
	// column 9
	ADDMUL(0(SP), 76(SP))
	ADDMUL(4(SP), 72(SP))
	ADDMUL(8(SP), 68(SP))
	ADDMUL(12(SP), 64(SP))
	ADDMUL(16(SP), 60(SP))
	ADDMUL(20(SP), 56(SP))
	ADDMUL(24(SP), 52(SP))
	ADDMUL(28(SP), 48(SP))
	ADDMUL(32(SP), 44(SP))
	ADDMUL(36(SP), 40(SP))
	CARRY(25, 196(SP))
	// What is left is less than 2**37. 19 times that belongs to the first
	// column, and the carry from there to the second.
	ASHQ	$1, R2, R0
	ASHQ	$4, R2, R4
	ADDL2	R0, R2
	ADWC	R1, R3
	ADDL2	R4, R2
	ADWC	R5, R3
	ADDL2	160(SP), R2
	ADWC	$0, R3
	CARRY(26, 160(SP))
	ADDL2	R2, 164(SP)
	MOVL	out+0(FP), R6
	JOIN(160(SP), 164(SP), 0, R6)
	JOIN(168(SP), 172(SP), 1, R6)
	JOIN(176(SP), 180(SP), 2, R6)
	JOIN(184(SP), 188(SP), 3, R6)
	JOIN(192(SP), 196(SP), 4, R6)
	RET

// func feSquare(out, a *Element)
TEXT ·feSquare(SB),NOSPLIT,$200-8
	MOVL	a+4(FP), R6
	SPLIT(0, R6, 0(SP), 4(SP))
	SPLIT(1, R6, 8(SP), 12(SP))
	SPLIT(2, R6, 16(SP), 20(SP))
	SPLIT(3, R6, 24(SP), 28(SP))
	SPLIT(4, R6, 32(SP), 36(SP))
	// 19 times, twice, and four times the limbs
	MULL3	$19, 20(SP), 60(SP)
	MULL3	$19, 24(SP), 64(SP)
	MULL3	$19, 28(SP), 68(SP)
	MULL3	$19, 32(SP), 72(SP)
	MULL3	$19, 36(SP), 76(SP)
	ADDL3	0(SP), 0(SP), 80(SP)
	ADDL3	4(SP), 4(SP), 84(SP)
	ADDL3	8(SP), 8(SP), 88(SP)
	ADDL3	12(SP), 12(SP), 92(SP)
	ADDL3	16(SP), 16(SP), 96(SP)
	ADDL3	20(SP), 20(SP), 100(SP)
	ADDL3	24(SP), 24(SP), 104(SP)
	ADDL3	28(SP), 28(SP), 108(SP)
	ADDL3	32(SP), 32(SP), 112(SP)
	ADDL3	36(SP), 36(SP), 116(SP)
	ASHL	$2, 4(SP), 124(SP)
	ASHL	$2, 12(SP), 132(SP)
	ASHL	$2, 20(SP), 140(SP)
	ASHL	$2, 28(SP), 148(SP)
	ASHL	$2, 36(SP), 156(SP)
	CLRQ	R2
	// column 0
	ADDMUL(0(SP), 0(SP))
	ADDMUL(124(SP), 76(SP))
	ADDMUL(88(SP), 72(SP))
	ADDMUL(132(SP), 68(SP))
	ADDMUL(96(SP), 64(SP))
	ADDMUL(100(SP), 60(SP))
	CARRY(26, 160(SP))
	// column 1
	ADDMUL(80(SP), 4(SP))
	ADDMUL(88(SP), 76(SP))
	ADDMUL(92(SP), 72(SP))
	ADDMUL(96(SP), 68(SP))
	ADDMUL(100(SP), 64(SP))
	CARRY(25, 164(SP))
	// column 2
	ADDMUL(80(SP), 8(SP))
	ADDMUL(84(SP), 4(SP))
	ADDMUL(132(SP), 76(SP))
	ADDMUL(96(SP), 72(SP))
	ADDMUL(140(SP), 68(SP))
	ADDMUL(24(SP), 64(SP))
	CARRY(26, 168(SP))
	// column 3
	ADDMUL(80(SP), 12(SP))
	ADDMUL(84(SP), 8(SP))
	ADDMUL(96(SP), 76(SP))
	ADDMUL(100(SP), 72(SP))
	ADDMUL(104(SP), 68(SP))
	CARRY(25, 172(SP))
	// column 4
	ADDMUL(80(SP), 16(SP))
	ADDMUL(124(SP), 12(SP))
	ADDMUL(8(SP), 8(SP))
	ADDMUL(140(SP), 76(SP))
	ADDMUL(104(SP), 72(SP))
	ADDMUL(108(SP), 68(SP))
	CARRY(26, 176(SP))
	// column 5
	ADDMUL(80(SP), 20(SP))
	ADDMUL(84(SP), 16(SP))
	ADDMUL(88(SP), 12(SP))
	ADDMUL(104(SP), 76(SP))
	ADDMUL(108(SP), 72(SP))
	CARRY(25, 180(SP))
	// column 6
	ADDMUL(80(SP), 24(SP))
	ADDMUL(124(SP), 20(SP))
	ADDMUL(88(SP), 16(SP))
	ADDMUL(92(SP), 12(SP))
	ADDMUL(148(SP), 76(SP))
	ADDMUL(32(SP), 72(SP))
	CARRY(26, 184(SP))
	// column 7
	ADDMUL(80(SP), 28(SP))
	ADDMUL(84(SP), 24(SP))
	ADDMUL(88(SP), 20(SP))
	ADDMUL(92(SP), 16(SP))
	ADDMUL(112(SP), 76(SP))
	CARRY(25, 188(SP))
	// column 8
	ADDMUL(80(SP), 32(SP))
	ADDMUL(124(SP), 28(SP))
	ADDMUL(88(SP), 24(SP))
	ADDMUL(132(SP), 20(SP))
	ADDMUL(16(SP), 16(SP))
	ADDMUL(116(SP), 76(SP))
	CARRY(26, 192(SP))
	// column 9
	ADDMUL(80(SP), 36(SP))
	ADDMUL(84(SP), 32(SP))
	ADDMUL(88(SP), 28(SP))
	ADDMUL(92(SP), 24(SP))
	ADDMUL(96(SP), 20(SP))
	CARRY(25, 196(SP))
	// What is left is less than 2**37. 19 times that belongs to the first
	// column, and the carry from there to the second.
	ASHQ	$1, R2, R0
	ASHQ	$4, R2, R4
	ADDL2	R0, R2
	ADWC	R1, R3
	ADDL2	R4, R2
	ADWC	R5, R3
	ADDL2	160(SP), R2
	ADWC	$0, R3
	CARRY(26, 160(SP))
	ADDL2	R2, 164(SP)
	MOVL	out+0(FP), R6
	JOIN(160(SP), 164(SP), 0, R6)
	JOIN(168(SP), 172(SP), 1, R6)
	JOIN(176(SP), 180(SP), 2, R6)
	JOIN(184(SP), 188(SP), 3, R6)
	JOIN(192(SP), 196(SP), 4, R6)
	RET
