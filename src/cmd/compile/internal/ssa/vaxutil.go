// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/internal/obj"
	"cmd/internal/obj/vax"
)

// Conditions of the VAX, the AuxInt of a BR block and of the SET ops.
// The opposite of a condition is the same number with the lowest bit changed.
const (
	vaxEQ = iota
	vaxNE
	vaxLT
	vaxGE
	vaxGT
	vaxLE
	vaxULT
	vaxUGE
	vaxUGT
	vaxULE
)

var vaxCondBranch = [...]obj.As{
	vaxEQ:  vax.ABEQL,
	vaxNE:  vax.ABNEQ,
	vaxLT:  vax.ABLSS,
	vaxGE:  vax.ABGEQ,
	vaxGT:  vax.ABGTR,
	vaxLE:  vax.ABLEQ,
	vaxULT: vax.ABCS,
	vaxUGE: vax.ABCC,
	vaxUGT: vax.ABGTRU,
	vaxULE: vax.ABLEQU,
}

// VAXCondBranch returns the instruction that branches if cond is true.
func VAXCondBranch(cond int64) obj.As { return vaxCondBranch[cond] }

// VAXCondNot returns the condition that is true if cond is false.
func VAXCondNot(cond int64) int64 { return cond ^ 1 }

// VAXCondConst returns the two parts of the AuxInt of a SETLconst and the like.
func VAXCondConst(aux int64) (cond int64, c int32) { return vaxCondOf(aux), vaxConstOf(aux) }

// vaxCC combines a condition and a constant to the AuxInt of a SETLconst.
func vaxCC(cond int64, c int32) int64 { return cond<<32 | int64(uint32(c)) }

func vaxCondOf(aux int64) int64  { return aux >> 32 }
func vaxConstOf(aux int64) int32 { return int32(aux) }

// vaxCondSigned reports whether cond does not depend on the C bit.
func vaxCondSigned(cond int64) bool { return cond < vaxULT }

// vaxCondSwap returns the condition for the comparison with its operands
// exchanged.
func vaxCondSwap(cond int64) int64 {
	switch cond {
	case vaxLT:
		return vaxGT
	case vaxGE:
		return vaxLE
	case vaxGT:
		return vaxLT
	case vaxLE:
		return vaxGE
	case vaxULT:
		return vaxUGT
	case vaxUGE:
		return vaxULE
	case vaxUGT:
		return vaxULT
	case vaxULE:
		return vaxUGE
	}
	return cond
}

// vaxCondTrue reports whether cond is true for x compared with y.
func vaxCondTrue(cond int64, x, y int32) bool {
	switch cond {
	case vaxEQ:
		return x == y
	case vaxNE:
		return x != y
	case vaxLT:
		return x < y
	case vaxGE:
		return x >= y
	case vaxGT:
		return x > y
	case vaxLE:
		return x <= y
	case vaxULT:
		return uint32(x) < uint32(y)
	case vaxUGE:
		return uint32(x) >= uint32(y)
	case vaxUGT:
		return uint32(x) > uint32(y)
	case vaxULE:
		return uint32(x) <= uint32(y)
	}
	panic("bad VAX condition")
}

// vaxField returns the AuxInt of an EXTZV or EXTV of size bits from bit pos.
func vaxField(pos, size int32) int32 { return size<<5 | pos }

// VAXField returns position and size of the field of an EXTZV or EXTV.
func VAXField(aux int64) (pos, size int64) { return aux & 31, aux >> 5 }

// vaxMoveQMax is the largest size for which Move and Zero are a sequence of
// MOVQ or CLRQ. MOVC3 and MOVC5 are shorter but slow to start, and they need
// six registers.
const vaxMoveQMax = 40

// vaxMoveCMax is the largest size of one MOVC3 or MOVC5.
const vaxMoveCMax = 65535
