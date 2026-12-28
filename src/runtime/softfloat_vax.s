// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// IEEE arithmetic with the VAX's own floating point instructions.
//
// The VAX has no IEEE formats, but G_floating has the fields of a float64 and
// F_floating those of a float32. Only the 16-bit words are in the opposite
// order, and the exponent field of the same value is larger by 2. So these
// functions turn their operands into VAX numbers, let the processor compute, and
// turn the result back. Everything out of the ordinary goes to the functions in
// softfloat64.go, which find the operands where they are: on the stack.
// That is:
//
//   - Infinities, NaNs, and results near the ends of the range. The VAX has no
//     codes for them, and an overflow would be a fault.
//   - Subnormal operands, unless the other operand of an addition is so large
//     that they do not matter. (Read as a VAX number, a zero or a subnormal
//     number is one of 2**-1023 to 2**-1022, never a reserved operand.)
//
// The VAX rounds to nearest, and a tie away from zero. IEEE rounds a tie to
// even. Both give the same if the last bit of the VAX's result is 0. If it is 1
// and it was a tie, the right result is the one without that bit. How to
// recognize a tie depends on the operation.

// A float64 in LO, HI becomes a G_floating number in the same registers.
#define TOG(lo, hi, tmp) \
	ROTL	$16, hi, tmp; \
	ROTL	$16, lo, hi; \
	ADDL3	$0x20, tmp, lo

// A G_floating number in G0, G1 becomes a float64 in LO, HI, which are not
// these registers. G0 changes.
#define FROMG(g0, g1, lo, hi) \
	SUBL2	$0x20, g0; \
	ROTL	$16, g1, lo; \
	ROTL	$16, g0, hi

#define TOF(r) \
	ROTL	$16, r, r; \
	ADDL2	$0x100, r

#define FROMF(f, r) \
	SUBL2	$0x100, f; \
	ROTL	$16, f, r

// func fadd64(x, y uint64) uint64
TEXT ·fadd64(SB),NOSPLIT|NOFRAME,$0-24
	MOVQ	x+0(FP), R0
	MOVQ	y+8(FP), R2
	ADDL3	R1, R1, R4	// without the sign
	ADDL3	R3, R3, R5
	CMPL	R4, R5
	BGEQU	ordered
	MOVQ	x+0(FP), R2	// The larger one comes first.
	MOVQ	y+8(FP), R0
	MOVL	R5, R4
ordered:
	CMPL	R4, $(0x7fd<<21)
	BGEQU	slow
	TOG(R0, R1, R4)
	TOG(R2, R3, R5)
	ADDG3	R0, R2, R4
	BITW	$0x7c00, R4
	BEQL	small	// The exponent field is less than 64.
	BBS	$16, R5, odd
done:
	FROMG(R4, R5, ret_lo+16(FP), ret_hi+20(FP))
	RET
odd:
	// The sum s is off by y - (s - x), which the processor computes
	// without another error. After a tie that is half of the last bit's
	// value, with the sign that s has not.
	SUBG2	R4, R0
	ADDG2	R0, R2
	BEQL	done
	BICL3	$0xffff000f, R4, R0
	ADDW2	$(0x8000-(53<<4)), R0
	CMPL	R0, R2	// The error is not larger, so the rest of it is 0.
	BNEQ	done
	BICL2	$0x10000, R5
	JMP	done
small:
	XORL3	$0x8000, R0, R4
	CMPL	R4, R2
	BNEQ	slow
	CMPL	R1, R3
	BNEQ	slow
	CLRQ	ret+16(FP)	// x + -x
	RET
slow:
	JMP	·fadd64soft(SB)

// func fmul64(x, y uint64) uint64
TEXT ·fmul64(SB),NOSPLIT|NOFRAME,$0-24
	MOVQ	x+0(FP), R0
	MOVQ	y+8(FP), R2
	// Exponent fields from 0x1f0 to 0x5ef.
	ADDL3	$((0x400-0x1f0)<<20), R1, R4
	BBC	$30, R4, slow
	ADDL3	$((0x400-0x1f0)<<20), R3, R5
	BBC	$30, R5, slow
	TOG(R0, R1, R4)
	TOG(R2, R3, R5)
	MULG3	R0, R2, R4
	BITW	$0x7c00, R4
	BEQL	slow
	BBS	$16, R5, odd
done:
	FROMG(R4, R5, ret_lo+16(FP), ret_hi+20(FP))
	RET
odd:
	// The exact product of the fractions has 105 or 106 bits, and as many
	// zeros at its end as both factors together. It is a tie if 51 or 52
	// of the bits that are cut off are zero. For that, one factor has at
	// least 26 zeros.
	BITL	$0x3ffffff, x_lo+0(FP)
	BEQL	count
	BITL	$0x3ffffff, y_lo+8(FP)
	BNEQ	done
count:
	FFS	$0, $32, x_lo+0(FP), R6
	BEQL	fhigh
f2:
	FFS	$0, $32, y_lo+8(FP), R7
	BEQL	ghigh
g2:
	// The product has 105 bits if its exponent is the sum of the other
	// two, and 106 if it is one more.
	ADDL2	R7, R6
	EXTZV	$20, $11, x_hi+4(FP), R0
	EXTZV	$20, $11, y_hi+12(FP), R1
	ADDL2	R0, R6
	ADDL2	R1, R6
	EXTZV	$4, $11, R4, R0
	SUBL2	R0, R6
	CMPL	R6, $(51+1023-2)
	BNEQ	done
	BICL2	$0x10000, R5
	JMP	done
fhigh:
	BISL3	$0x100000, x_hi+4(FP), R6
	FFS	$0, $32, R6, R6
	ADDL2	$32, R6
	JMP	f2
ghigh:
	BISL3	$0x100000, y_hi+12(FP), R7
	FFS	$0, $32, R7, R7
	ADDL2	$32, R7
	JMP	g2
slow:
	JMP	·fmul64soft(SB)

// func fdiv64(x, y uint64) uint64
// A quotient is never a tie.
TEXT ·fdiv64(SB),NOSPLIT|NOFRAME,$0-24
	MOVQ	x+0(FP), R0
	MOVQ	y+8(FP), R2
	// Exponent fields from 0x1c0 to 0x5bf and from 0x240 to 0x63f, so that
	// the quotient is not too large.
	ADDL3	$((0x400-0x1c0)<<20), R1, R4
	BBC	$30, R4, slow
	ADDL3	$((0x400-0x240)<<20), R3, R5
	BBC	$30, R5, slow
	TOG(R0, R1, R4)
	TOG(R2, R3, R5)
	DIVG3	R2, R0, R4
	BITW	$0x7c00, R4
	BEQL	slow
	FROMG(R4, R5, ret_lo+16(FP), ret_hi+20(FP))
	RET
slow:
	JMP	·fdiv64soft(SB)

// func fadd32(x, y uint32) uint32
TEXT ·fadd32(SB),NOSPLIT|NOFRAME,$0-12
	MOVQ	x+0(FP), R0	// and y
	ADDL3	R0, R0, R2
	ADDL3	R1, R1, R3
	CMPL	R2, R3
	BGEQU	ordered
	MOVL	x+0(FP), R1
	MOVL	y+4(FP), R0
	MOVL	R3, R2
ordered:
	CMPL	R2, $(0xfd<<24)
	BGEQU	slow
	TOF(R0)
	TOF(R1)
	ADDF3	R0, R1, R2
	BITW	$0x7000, R2
	BEQL	small	// The exponent field is less than 32.
	BBS	$16, R2, odd
done:
	FROMF(R2, ret+8(FP))
	RET
odd:	// as in fadd64
	SUBF2	R2, R0
	ADDF2	R0, R1
	BEQL	done
	BICL3	$0xffff007f, R2, R0
	ADDW2	$(0x8000-(24<<7)), R0
	CMPL	R0, R1
	BNEQ	done
	BICL2	$0x10000, R2
	JMP	done
small:
	XORL3	$0x8000, R0, R2
	CMPL	R2, R1
	BNEQ	slow
	CLRL	ret+8(FP)
	RET
slow:
	JMP	·fadd32soft(SB)

// func fmul32(x, y uint32) uint32
TEXT ·fmul32(SB),NOSPLIT|NOFRAME,$0-12
	MOVQ	x+0(FP), R0	// and y
	// Exponent fields from 0x3c to 0xbb.
	ADDL3	$((0x80-0x3c)<<23), R0, R2
	BBC	$30, R2, slow
	ADDL3	$((0x80-0x3c)<<23), R1, R3
	BBC	$30, R3, slow
	TOF(R0)
	TOF(R1)
	MULF3	R0, R1, R2
	BITW	$0x7000, R2
	BEQL	slow
	BBS	$16, R2, odd
done:
	FROMF(R2, ret+8(FP))
	RET
odd:
	// The exact product has 47 or 48 bits, see fmul64. For a tie, 22 or 23
	// zeros are at its end.
	BITL	$0x7ff, x+0(FP)
	BEQL	count
	BITL	$0x7ff, y+4(FP)
	BNEQ	done
count:
	BISL3	$0x800000, x+0(FP), R3
	FFS	$0, $24, R3, R6
	BISL3	$0x800000, y+4(FP), R3
	FFS	$0, $24, R3, R7
	ADDL2	R7, R6
	EXTZV	$7, $8, R0, R3	// These exponents are larger by 2.
	ADDL2	R3, R6
	EXTZV	$7, $8, R1, R3
	ADDL2	R3, R6
	EXTZV	$7, $8, R2, R3
	SUBL2	R3, R6
	CMPL	R6, $(22+127+2)
	BNEQ	done
	BICL2	$0x10000, R2
	JMP	done
slow:
	JMP	·fmul32soft(SB)

// func fdiv32(x, y uint32) uint32
TEXT ·fdiv32(SB),NOSPLIT|NOFRAME,$0-12
	MOVQ	x+0(FP), R0	// and y
	// Exponent fields from 0x30 to 0xaf and from 0x50 to 0xcf.
	ADDL3	$((0x80-0x30)<<23), R0, R2
	BBC	$30, R2, slow
	ADDL3	$((0x80-0x50)<<23), R1, R3
	BBC	$30, R3, slow
	TOF(R0)
	TOF(R1)
	DIVF3	R1, R0, R2
	BITW	$0x7000, R2
	BEQL	slow
	FROMF(R2, ret+8(FP))
	RET
slow:
	JMP	·fdiv32soft(SB)

// Comparisons need no floating point: numbers with the same sign are in the
// order of their codes, or in the opposite one if they are negative.

// NANCHECK64 jumps to label no if the number at LO, HI is a NaN.
#define NANCHECK64(lo, hi, tmp, no) \
	BICL3	$0x80000000, hi, tmp; \
	CMPL	tmp, $0x7ff00000; \
	BLSS	5(PC); \
	BGTR	3(PC); \
	TSTL	lo; \
	BEQL	2(PC); \
	JMP	no

// func feq64(x, y uint64) bool
TEXT ·feq64(SB),NOSPLIT|NOFRAME,$0-17
	MOVQ	x+0(FP), R0
	MOVQ	y+8(FP), R2
	CMPL	R1, R3
	BNEQ	differ
	CMPL	R0, R2
	BNEQ	no	// Numbers whose high halves are the same, or NaNs
	NANCHECK64(R0, R1, R4, no)
yes:
	MOVB	$1, ret+16(FP)
	RET
differ:
	BISL2	R2, R0
	BNEQ	no
	BISL2	R3, R1
	BICL2	$0x80000000, R1
	BEQL	yes	// 0 and -0
no:
	CLRB	ret+16(FP)
	RET

// ORDER64 compares the numbers in R0, R1 and R2, R3, which are not NaNs.
#define ORDER64 \
	TSTL	R1; \
	BLSS	xnegative; \
	CMPL	R1, R3; \
	BLSS	less; \
	BGTR	high; \
	CMPL	R0, R2; \
	BLSSU	less; \
	BEQL	equal; \
	JMP	greater; \
xnegative: \
	TSTL	R3; \
	BGEQ	opposite; \
	CMPL	R3, R1; \
	BLSS	less; \
	BGTR	greater; \
	CMPL	R2, R0; \
	BLSSU	less; \
	BEQL	equal; \
	JMP	greater; \
high: \
	TSTL	R3; \
	BGEQ	greater; \
opposite: \
	BISL3	R0, R2, R4; \
	BNEQ	nonzero; \
	BISL3	R1, R3, R4; \
	BICL2	$0x80000000, R4; \
	BEQL	equal; \
nonzero: \
	TSTL	R1; \
	BLSS	less

// func fgt64(x, y uint64) bool
TEXT ·fgt64(SB),NOSPLIT|NOFRAME,$0-17
	MOVQ	x+0(FP), R0
	MOVQ	y+8(FP), R2
	NANCHECK64(R0, R1, R4, less)
	NANCHECK64(R2, R3, R4, less)
	ORDER64
greater:
	MOVB	$1, ret+16(FP)
	RET
equal:
less:
	CLRB	ret+16(FP)
	RET

// func fge64(x, y uint64) bool
TEXT ·fge64(SB),NOSPLIT|NOFRAME,$0-17
	MOVQ	x+0(FP), R0
	MOVQ	y+8(FP), R2
	NANCHECK64(R0, R1, R4, less)
	NANCHECK64(R2, R3, R4, less)
	ORDER64
greater:
equal:
	MOVB	$1, ret+16(FP)
	RET
less:
	CLRB	ret+16(FP)
	RET

#define NANCHECK32(x, tmp, no) \
	BICL3	$0x80000000, x, tmp; \
	CMPL	tmp, $0x7f800000; \
	BGTR	no

// func feq32(x, y uint32) bool
TEXT ·feq32(SB),NOSPLIT|NOFRAME,$0-9
	MOVQ	x+0(FP), R0	// and y
	CMPL	R0, R1
	BNEQ	differ
	NANCHECK32(R0, R2, no)
yes:
	MOVB	$1, ret+8(FP)
	RET
differ:
	BISL2	R1, R0
	BICL2	$0x80000000, R0
	BEQL	yes	// 0 and -0
no:
	CLRB	ret+8(FP)
	RET

// ORDER32 compares the numbers in R0 and R1, which are not NaNs.
#define ORDER32 \
	TSTL	R0; \
	BLSS	xnegative; \
	CMPL	R0, R1; \
	BLSS	less; \
	BEQL	equal; \
	TSTL	R1; \
	BGEQ	greater; \
	JMP	opposite; \
xnegative: \
	TSTL	R1; \
	BGEQ	opposite; \
	CMPL	R1, R0; \
	BLSS	less; \
	BEQL	equal; \
	JMP	greater; \
opposite: \
	BISL3	R0, R1, R2; \
	BICL2	$0x80000000, R2; \
	BEQL	equal; \
	TSTL	R0; \
	BLSS	less

// func fgt32(x, y uint32) bool
TEXT ·fgt32(SB),NOSPLIT|NOFRAME,$0-9
	MOVQ	x+0(FP), R0	// and y
	NANCHECK32(R0, R2, less)
	NANCHECK32(R1, R2, less)
	ORDER32
greater:
	MOVB	$1, ret+8(FP)
	RET
equal:
less:
	CLRB	ret+8(FP)
	RET

// func fge32(x, y uint32) bool
TEXT ·fge32(SB),NOSPLIT|NOFRAME,$0-9
	MOVQ	x+0(FP), R0	// and y
	NANCHECK32(R0, R2, less)
	NANCHECK32(R1, R2, less)
	ORDER32
greater:
equal:
	MOVB	$1, ret+8(FP)
	RET
less:
	CLRB	ret+8(FP)
	RET

// func f32to64(x uint32) uint64
TEXT ·f32to64(SB),NOSPLIT|NOFRAME,$0-12
	MOVL	x+0(FP), R0
	BICL3	$0x807fffff, R0, R1	// the exponent field
	BEQL	zero
	CMPL	R1, $0x7f800000
	BEQL	slow
	ASHL	$-3, R0, R1	// with copies of the sign in the new bits
	BICL2	$0x70000000, R1
	ADDL3	$((1023-127)<<20), R1, ret_hi+8(FP)
	ASHL	$29, R0, ret_lo+4(FP)
	RET
zero:
	BITL	$0x7fffff, R0
	BNEQ	slow
	CLRL	ret_lo+4(FP)
	MOVL	R0, ret_hi+8(FP)
	RET
slow:
	JMP	·f32to64soft(SB)

// func f64to32(x uint64) uint32
TEXT ·f64to32(SB),NOSPLIT|NOFRAME,$0-12
	MOVQ	x+0(FP), R0
	BICL3	$0x800fffff, R1, R2	// the exponent field
	SUBL2	$((1023-126)<<20), R2
	CMPL	R2, $(254<<20)
	BGEQU	small
	ASHQ	$3, R0, R2	// the result in R3, what is cut off in R2
	ADDL2	$0x40000000, R3	// 1023-127 less, modulo 512
	CMPL	R2, $0x80000000
	BLSSU	down
	BGTRU	up
	BLBC	R3, down	// a tie
up:
	INCL	R3	// may become infinity, as it should
down:
	BICL2	$0x7fffffff, R1
	BISL3	R1, R3, ret+8(FP)
	RET
small:
	ADDL3	R1, R1, R2
	BNEQ	slow
	MOVL	R1, ret+8(FP)	// Zero, or so small that it becomes zero.
	RET
slow:
	JMP	·f64to32soft(SB)

// func fint32to64(x int32) uint64
TEXT ·fint32to64(SB),NOSPLIT|NOFRAME,$0-12
	CVTLG	x+0(FP), R0
	BEQL	zero
	FROMG(R0, R1, ret_lo+4(FP), ret_hi+8(FP))
	RET
zero:
	CLRQ	ret+4(FP)
	RET

// ROUNDF turns the G_floating number in R0, R1, which is not 0, into a float32
// in RET. The 29 bits that are cut off tell whether it is a tie.
#define ROUNDF(ret) \
	CVTGF	R0, R2; \
	BBC	$16, R2, 5(PC); \
	BICL3	$0xe000, R1, R3; \
	CMPL	R3, $0x1000; \
	BNEQ	2(PC); \
	BICL2	$0x10000, R2; \
	FROMF(R2, ret)

// func fint32to32(x int32) uint32
TEXT ·fint32to32(SB),NOSPLIT|NOFRAME,$0-8
	CVTLG	x+0(FP), R0
	BEQL	zero
	ROUNDF(ret+4(FP))
	RET
zero:
	CLRL	ret+4(FP)
	RET

// UINTG makes the uint32 X into a G_floating number in R4, R5.
// 0x4210 is 2**32.
#define UINTG(x) \
	CVTLG	x, R4; \
	BGEQ	3(PC); \
	MOVQ	$0x4210, R6; \
	ADDG2	R6, R4

// func fint64to64(x int64) uint64
TEXT ·fint64to64(SB),NOSPLIT|NOFRAME,$0-16
	CVTLG	x_hi+4(FP), R2
	BEQL	low
	ADDW2	$(32<<4), R2	// the high half, times 2**32
	UINTG(x_lo+0(FP))
	ADDG3	R2, R4, R0
	BBS	$16, R1, odd
done:
	FROMG(R0, R1, ret_lo+8(FP), ret_hi+12(FP))
	RET
odd:	// as in fadd64
	SUBG2	R0, R2
	ADDG2	R2, R4
	BEQL	done
	BICL3	$0xffff000f, R0, R2
	ADDW2	$(0x8000-(53<<4)), R2
	CMPL	R2, R4
	BNEQ	done
	BICL2	$0x10000, R1
	JMP	done
low:
	UINTG(x_lo+0(FP))
	TSTG	R4
	BEQL	zero
	FROMG(R4, R5, ret_lo+8(FP), ret_hi+12(FP))
	RET
zero:
	CLRQ	ret+8(FP)
	RET

// func fint64to32(x int64) uint32
TEXT ·fint64to32(SB),NOSPLIT|NOFRAME,$0-12
	// Up to 53 bits a G_floating number has all of them, and rounding it to
	// a float32 is the only rounding.
	ADDL3	$0x200000, x_hi+4(FP), R0
	CMPL	R0, $0x400000
	BGEQU	slow
	CVTLG	x_hi+4(FP), R2
	BEQL	2(PC)
	ADDW2	$(32<<4), R2
	UINTG(x_lo+0(FP))
	ADDG3	R2, R4, R0
	BEQL	zero
	ROUNDF(ret+8(FP))
	RET
zero:
	CLRL	ret+8(FP)
	RET
slow:
	JMP	·fint64to32soft(SB)

// func fuint64to64(x uint64) uint64
TEXT ·fuint64to64(SB),NOSPLIT|NOFRAME,$0-16
	TSTL	x_hi+4(FP)
	BLSS	slow
	JMP	·fint64to64(SB)
slow:
	JMP	·fuint64to64soft(SB)

// func fuint64to32(x uint64) uint32
TEXT ·fuint64to32(SB),NOSPLIT|NOFRAME,$0-12
	TSTL	x_hi+4(FP)
	BLSS	slow
	JMP	·fint64to32(SB)
slow:
	JMP	·fuint64to32soft(SB)

// The conversions to integers do what fits; what Go code gets for other
// numbers is up to the functions in softfloat64.go.

// func f64toint32(x uint64) int32
TEXT ·f64toint32(SB),NOSPLIT|NOFRAME,$0-12
	MOVQ	x+0(FP), R0
	ADDL3	R1, R1, R2
	CMPL	R2, $((1023+31)<<21)
	BGEQU	slow
	TOG(R0, R1, R2)
	CVTGL	R0, ret+8(FP)
	RET
slow:
	JMP	·f64toint32soft(SB)

// func f32toint32(x uint32) int32
TEXT ·f32toint32(SB),NOSPLIT|NOFRAME,$0-8
	MOVL	x+0(FP), R0
	ADDL3	R0, R0, R1
	CMPL	R1, $((127+31)<<24)
	BGEQU	slow
	TOF(R0)
	CVTFL	R0, ret+4(FP)
	RET
slow:
	JMP	·f32toint32soft(SB)

// func f64toint64(x uint64) int64
TEXT ·f64toint64(SB),NOSPLIT|NOFRAME,$0-16
	MOVQ	x+0(FP), R0
	EXTZV	$20, $11, R1, R4
	SUBL2	$(1023+52), R4	// how far to shift the fraction
	CMPL	R4, $11
	BGEQ	slow
	CMPL	R4, $-53
	BLSS	zero
	MOVL	R0, R2
	BICL3	$0xfff00000, R1, R3
	BISL2	$0x100000, R3
	ASHQ	R4, R2, R2
	TSTL	R1
	BGEQ	positive
	MNEGL	R3, R3
	MNEGL	R2, R2
	SBWC	$0, R3
positive:
	MOVQ	R2, ret+8(FP)
	RET
zero:
	CLRQ	ret+8(FP)
	RET
slow:
	JMP	·f64toint64soft(SB)

// func f32toint64(x uint32) int64
TEXT ·f32toint64(SB),NOSPLIT|NOFRAME,$0-12
	MOVL	x+0(FP), R0
	EXTZV	$23, $8, R0, R4
	SUBL2	$(127+23), R4
	CMPL	R4, $40
	BGEQ	slow
	CMPL	R4, $-24
	BLSS	zero
	BICL3	$0xff800000, R0, R2
	BISL2	$0x800000, R2
	CLRL	R3
	ASHQ	R4, R2, R2
	TSTL	R0
	BGEQ	positive
	MNEGL	R3, R3
	MNEGL	R2, R2
	SBWC	$0, R3
positive:
	MOVQ	R2, ret+4(FP)
	RET
zero:
	CLRQ	ret+4(FP)
	RET
slow:
	JMP	·f32toint64soft(SB)

// func f64touint64(x uint64) uint64
TEXT ·f64touint64(SB),NOSPLIT|NOFRAME,$0-16
	// The same as for int64 if it is less than 1<<63 and not a NaN.
	CMPL	x_hi+4(FP), $0x43e00000
	BGEQ	slow
	CMPL	x_hi+4(FP), $0xfff00000
	BGEQU	slow
	JMP	·f64toint64(SB)
slow:
	JMP	·f64touint64soft(SB)

// func f32touint64(x uint32) uint64
TEXT ·f32touint64(SB),NOSPLIT|NOFRAME,$0-12
	CMPL	x+0(FP), $0x5f000000
	BGEQ	slow
	CMPL	x+0(FP), $0xff800000
	BGEQU	slow
	JMP	·f32toint64(SB)
slow:
	JMP	·f32touint64soft(SB)
