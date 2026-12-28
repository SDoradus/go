// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package vax

import (
	"cmd/compile/internal/base"
	"cmd/compile/internal/ir"
	"cmd/compile/internal/logopt"
	"cmd/compile/internal/ssa"
	"cmd/compile/internal/ssagen"
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/obj/vax"
	"internal/abi"
)

// moveChunk is the size of one MOVC3 or MOVC5 when several are needed: a
// multiple of the largest alignment below 65536.
const moveChunk = 65536 - 512

// loadByType returns the load instruction of the given type. Small values
// are extended, with an instruction that leaves the C bit alone.
func loadByType(t *types.Type) obj.As {
	switch t.Size() {
	case 1:
		return vax.AMOVZBL
	case 2:
		return vax.AMOVZWL
	case 4:
		return vax.AMOVL
	}
	panic("bad load type")
}

// storeByType returns the store instruction of the given type.
func storeByType(t *types.Type) obj.As {
	switch t.Size() {
	case 1:
		return vax.AMOVB
	case 2:
		return vax.AMOVW
	case 4:
		return vax.AMOVL
	}
	panic("bad store type")
}

func constAddr(c int64) obj.Addr          { return obj.Addr{Type: obj.TYPE_CONST, Offset: c} }
func regAddr(r int16) obj.Addr            { return obj.Addr{Type: obj.TYPE_REG, Reg: r} }
func memAddr(r int16, off int64) obj.Addr { return obj.Addr{Type: obj.TYPE_MEM, Reg: r, Offset: off} }

// ins appends an instruction with its operands in DEC's order.
func ins(s *ssagen.State, as obj.As, args ...obj.Addr) *obj.Prog {
	p := s.Prog(as)
	n := len(args) - 1
	if n > 0 {
		p.From = args[0]
	}
	if n > 1 {
		p.AddRestSourceArgs(args[1:n])
	}
	p.To = args[n]
	return p
}

// branch appends a branch forward to a place that land sets.
func branch(s *ssagen.State, as obj.As) *obj.Prog {
	p := s.Prog(as)
	p.To.Type = obj.TYPE_BRANCH
	return p
}

func land(s *ssagen.State, branches ...*obj.Prog) {
	nop := s.Prog(obj.ANOP)
	for _, p := range branches {
		p.To.SetTarget(nop)
	}
}

// indexed returns the operand arg0 + arg1 times scale + the offset and
// symbol of v.
func indexed(v *ssa.Value, scale int16) obj.Addr {
	a := memAddr(v.Args[0].Reg(), 0)
	a.Index = v.Args[1].Reg()
	a.Scale = scale
	ssagen.AddAux(&a, v)
	return a
}

// setBool sets dst to 1 if cond is true for x compared with y by cmp, else
// to 0. It takes the condition codes from the PSL or the C bit and does not
// branch, because crypto/internal/constanttime relies on that. Only x&y > 0
// and x&y <= 0, signed, need a branch.
func setBool(s *ssagen.State, cond int64, cmp obj.As, x, y obj.Addr, dst int16) {
	d := regAddr(dst)
	branch1 := ssa.VAXCondBranch(cond)
	switch branch1 {
	case vax.ABGTRU, vax.ABLEQU:
		// x > y is y < x
		x, y = y, x
	}
	switch branch1 {
	case vax.ABCS, vax.ABGTRU:
		ins(s, vax.ACLRL, d)
		ins(s, cmp, x, y)
		ins(s, vax.AADWC, constAddr(0), d)
	case vax.ABCC, vax.ABLEQU:
		ins(s, vax.AMOVL, constAddr(1), d)
		ins(s, cmp, x, y)
		ins(s, vax.ASBWC, constAddr(0), d)
	case vax.ABEQL, vax.ABNEQ, vax.ABLSS, vax.ABGEQ:
		compare(s, cmp, x, y)
		bit := pslZ
		if branch1 == vax.ABLSS || branch1 == vax.ABGEQ {
			bit = pslN
		}
		pslBit(s, bit, branch1 == vax.ABNEQ || branch1 == vax.ABGEQ, d)
	default:
		if cmp != vax.ABITL {
			// x > y is y < x
			ins(s, cmp, y, x)
			pslBit(s, pslN, branch1 == vax.ABLEQ, d)
			break
		}
		ins(s, vax.ACLRL, d)
		compare(s, cmp, x, y)
		p := branch(s, ssa.VAXCondBranch(ssa.VAXCondNot(cond)))
		ins(s, vax.AINCL, d)
		land(s, p)
	}
}

// Condition codes in the processor status longword
const (
	pslZ = int64(2)
	pslN = int64(3)
)

// pslBit sets d to a condition code, or to its opposite if not is true.
func pslBit(s *ssagen.State, bit int64, not bool, d obj.Addr) {
	ins(s, vax.AMOVPSL, d)
	ins(s, vax.AEXTZV, constAddr(bit), constAddr(1), d, d)
	if not {
		ins(s, vax.AXORL2, constAddr(1), d)
	}
}

// compare appends a CMPL, CMPW, CMPB or BITL.
func compare(s *ssagen.State, cmp obj.As, x, y obj.Addr) {
	if y.Type == obj.TYPE_CONST && y.Offset == 0 {
		// The same condition codes, and shorter
		switch cmp {
		case vax.ACMPL:
			ins(s, vax.ATSTL, x)
			return
		case vax.ACMPW:
			ins(s, vax.ATSTW, x)
			return
		case vax.ACMPB:
			ins(s, vax.ATSTB, x)
			return
		}
	}
	ins(s, cmp, x, y)
}

// moveQ appends the instructions that move or clear size bytes with
// quadwords and what remains.
func moveQ(size int64, f func(as obj.As, off int64)) {
	off := int64(0)
	for ; size-off >= 8; off += 8 {
		f(vax.AMOVQ, off)
	}
	if size-off >= 4 {
		f(vax.AMOVL, off)
		off += 4
	}
	if size-off >= 2 {
		f(vax.AMOVW, off)
		off += 2
	}
	if size-off >= 1 {
		f(vax.AMOVB, off)
	}
}

func ssaGenValue(s *ssagen.State, v *ssa.Value) {
	switch v.Op {
	case ssa.OpVAXADDL, ssa.OpVAXMULL, ssa.OpVAXORL, ssa.OpVAXXORL, ssa.OpVAXBICL,
		ssa.OpVAXSUBL, ssa.OpVAXDIVL:
		// The first operand is what is subtracted, divided by, or cleared.
		ins(s, v.Op.Asm(), regAddr(v.Args[1].Reg()), regAddr(v.Args[0].Reg()), regAddr(v.Reg()))
	case ssa.OpVAXMULLconst, ssa.OpVAXORLconst, ssa.OpVAXXORLconst:
		ins(s, v.Op.Asm(), constAddr(v.AuxInt), regAddr(v.Args[0].Reg()), regAddr(v.Reg()))
	case ssa.OpVAXADDLcarry, ssa.OpVAXSUBLcarry:
		ins(s, v.Op.Asm(), regAddr(v.Args[1].Reg()), regAddr(v.Args[0].Reg()), regAddr(v.Reg0()))
	case ssa.OpVAXADDLconstcarry, ssa.OpVAXSUBLconstcarry:
		ins(s, v.Op.Asm(), constAddr(v.AuxInt), regAddr(v.Args[0].Reg()), regAddr(v.Reg0()))
	case ssa.OpVAXADWC, ssa.OpVAXSBWC:
		ins(s, v.Op.Asm(), regAddr(v.Args[1].Reg()), regAddr(v.Reg()))
	case ssa.OpVAXADWCcarry:
		ins(s, v.Op.Asm(), regAddr(v.Args[1].Reg()), regAddr(v.Reg0()))
	case ssa.OpVAXADWCconst, ssa.OpVAXSBWCconst:
		ins(s, v.Op.Asm(), constAddr(v.AuxInt), regAddr(v.Reg()))
	case ssa.OpVAXRSBLconst:
		ins(s, vax.ASUBL3, regAddr(v.Args[0].Reg()), constAddr(v.AuxInt), regAddr(v.Reg()))
	case ssa.OpVAXADDLconst:
		x, r, c := v.Args[0].Reg(), v.Reg(), v.AuxInt
		switch {
		case x == r && c == 1:
			ins(s, vax.AINCL, regAddr(r))
		case x == r && c == -1:
			ins(s, vax.ADECL, regAddr(r))
		case x == r && 0 <= c && c < 64:
			ins(s, vax.AADDL2, constAddr(c), regAddr(r))
		case x == r && -64 < c && c < 0:
			ins(s, vax.ASUBL2, constAddr(-c), regAddr(r))
		default:
			ins(s, vax.AMOVAB, memAddr(x, c), regAddr(r))
		}

	case ssa.OpVAXNEGL, ssa.OpVAXNOTL,
		ssa.OpVAXMOVBLSX, ssa.OpVAXMOVBLZX, ssa.OpVAXMOVWLSX, ssa.OpVAXMOVWLZX:
		ins(s, v.Op.Asm(), regAddr(v.Args[0].Reg()), regAddr(v.Reg()))

	case ssa.OpVAXMODL:
		x, y, r := regAddr(v.Args[0].Reg()), regAddr(v.Args[1].Reg()), regAddr(v.Reg())
		ins(s, vax.ADIVL3, y, x, r)
		ins(s, vax.AMULL2, y, r)
		ins(s, vax.ASUBL3, r, x, r)

	case ssa.OpVAXDIVMODLU:
		// The dividend is in R0. EDIV divides 64 bits, but its divisor has a
		// sign. If the quotient does not fit it is the low half of the
		// dividend and the remainder is 0, and that is right for the only
		// such divisor, 1.
		y, quo, rem := regAddr(v.Args[1].Reg()), regAddr(vax.REG_R0), regAddr(vax.REG_R1)
		ins(s, vax.ATSTL, y)
		large := branch(s, vax.ABLSS)
		ins(s, vax.ACLRL, rem)
		ins(s, vax.AEDIV, y, quo, quo, rem)
		done := branch(s, obj.AJMP)
		// The quotient is 0 or 1.
		land(s, large)
		ins(s, vax.AMOVL, quo, rem)
		ins(s, vax.ACLRL, quo)
		ins(s, vax.ACMPL, rem, y)
		less := branch(s, vax.ABCS)
		ins(s, vax.ASUBL2, y, rem)
		ins(s, vax.AINCL, quo)
		land(s, done, less)

	case ssa.OpVAXEMUL:
		ins(s, vax.AEMUL, regAddr(v.Args[0].Reg()), regAddr(v.Args[1].Reg()), constAddr(0), regAddr(vax.REG_R0))
	case ssa.OpVAXEMULU:
		// EMUL takes x with its highest bit set for x - 1<<32, so y is
		// missing in the high half. No branches: math/bits promises a
		// time that does not depend on the operands.
		x, y, hi := regAddr(v.Args[0].Reg()), regAddr(v.Args[1].Reg()), regAddr(vax.REG_R1)
		ins(s, vax.AEMUL, x, y, constAddr(0), regAddr(vax.REG_R0))
		tmp := regAddr(v.RegTmp())
		for _, a := range [2][2]obj.Addr{{x, y}, {y, x}} {
			ins(s, vax.AMCOML, a[0], tmp)
			ins(s, vax.AASHL, constAddr(-31), tmp, tmp) // 0 if a[0] is negative, else -1
			ins(s, vax.ABICL3, tmp, a[1], tmp)
			ins(s, vax.AADDL2, tmp, hi)
		}

	case ssa.OpVAXANDL:
		x, y, r := regAddr(v.Args[0].Reg()), regAddr(v.Args[1].Reg()), regAddr(v.Reg())
		if x.Reg == y.Reg {
			ins(s, vax.AMOVL, x, r)
			break
		}
		if y.Reg == r.Reg {
			x, y = y, x
		}
		ins(s, vax.AMCOML, x, r)
		ins(s, vax.ABICL3, r, y, r)
	case ssa.OpVAXANDLconst:
		ins(s, vax.ABICL3, constAddr(int64(^int32(v.AuxInt))), regAddr(v.Args[0].Reg()), regAddr(v.Reg()))

	case ssa.OpVAXSLLL, ssa.OpVAXROTL:
		ins(s, v.Op.Asm(), regAddr(v.Args[1].Reg()), regAddr(v.Args[0].Reg()), regAddr(v.Reg()))
	case ssa.OpVAXROTLconst:
		ins(s, vax.AROTL, constAddr(v.AuxInt), regAddr(v.Args[0].Reg()), regAddr(v.Reg()))
	case ssa.OpVAXSLLLconst:
		x, r := regAddr(v.Args[0].Reg()), regAddr(v.Reg())
		if v.AuxInt == 1 {
			ins(s, vax.AADDL3, x, x, r)
			break
		}
		ins(s, vax.AASHL, constAddr(v.AuxInt), x, r)
	case ssa.OpVAXSRALconst:
		ins(s, vax.AASHL, constAddr(-v.AuxInt), regAddr(v.Args[0].Reg()), regAddr(v.Reg()))
	case ssa.OpVAXSRLLconst:
		ins(s, vax.AEXTZV, constAddr(v.AuxInt), constAddr(32-v.AuxInt), regAddr(v.Args[0].Reg()), regAddr(v.Reg()))
	case ssa.OpVAXEXTZV, ssa.OpVAXEXTV:
		pos, size := ssa.VAXField(v.AuxInt)
		ins(s, v.Op.Asm(), constAddr(pos), constAddr(size), regAddr(v.Args[0].Reg()), regAddr(v.Reg()))
	case ssa.OpVAXSRLL:
		x, y, r := regAddr(v.Args[0].Reg()), regAddr(v.Args[1].Reg()), regAddr(v.Reg())
		ins(s, vax.ASUBL3, y, constAddr(32), r)
		ins(s, vax.AEXTZV, y, r, x, r)
	case ssa.OpVAXSRAL:
		x, y, r := regAddr(v.Args[0].Reg()), regAddr(v.Args[1].Reg()), regAddr(v.Reg())
		ins(s, vax.AMNEGL, y, r)
		ins(s, vax.AASHL, r, x, r)
	case ssa.OpVAXLoweredSLLL:
		x, y, r := regAddr(v.Args[0].Reg()), regAddr(v.Args[1].Reg()), regAddr(v.Reg())
		ins(s, vax.ACLRL, r)
		ins(s, vax.ACMPL, y, constAddr(31))
		p := branch(s, vax.ABGTRU)
		ins(s, vax.AASHL, y, x, r)
		land(s, p)
	case ssa.OpVAXLoweredSRLL:
		x, y, r := regAddr(v.Args[0].Reg()), regAddr(v.Args[1].Reg()), regAddr(v.Reg())
		ins(s, vax.ASUBL3, y, constAddr(32), r)
		p := branch(s, vax.ABLEQU) // if y >= 32
		ins(s, vax.AEXTZV, y, r, x, r)
		done := branch(s, obj.AJMP)
		land(s, p)
		ins(s, vax.ACLRL, r)
		land(s, done)
	case ssa.OpVAXLoweredSRAL:
		x, y, r := regAddr(v.Args[0].Reg()), regAddr(v.Args[1].Reg()), regAddr(v.Reg())
		ins(s, vax.AMNEGL, y, r)
		ins(s, vax.ACMPL, y, constAddr(31))
		p := branch(s, vax.ABLEQU)
		ins(s, vax.AMNEGL, constAddr(31), r)
		land(s, p)
		ins(s, vax.AASHL, r, x, r)

	case ssa.OpVAXFFSL:
		ins(s, vax.AFFS, constAddr(0), constAddr(32), regAddr(v.Args[0].Reg()), regAddr(v.Reg()))
	case ssa.OpVAXLoweredZeromask:
		r := regAddr(v.Reg())
		ins(s, vax.ACLRL, r)
		ins(s, vax.ACMPL, constAddr(0), regAddr(v.Args[0].Reg())) // C if not 0
		ins(s, vax.ASBWC, constAddr(0), r)

	case ssa.OpVAXSETL, ssa.OpVAXSETW, ssa.OpVAXSETB, ssa.OpVAXSETBITL:
		setBool(s, v.AuxInt, v.Op.Asm(), regAddr(v.Args[0].Reg()), regAddr(v.Args[1].Reg()), v.Reg())
	case ssa.OpVAXSETLconst, ssa.OpVAXSETWconst, ssa.OpVAXSETBconst, ssa.OpVAXSETBITLconst:
		cond, c := ssa.VAXCondConst(v.AuxInt)
		setBool(s, cond, v.Op.Asm(), regAddr(v.Args[0].Reg()), constAddr(int64(c)), v.Reg())

	case ssa.OpVAXCMPL, ssa.OpVAXCMPW, ssa.OpVAXCMPB, ssa.OpVAXBITL:
		compare(s, v.Op.Asm(), regAddr(v.Args[0].Reg()), regAddr(v.Args[1].Reg()))
	case ssa.OpVAXCMPLconst, ssa.OpVAXCMPWconst, ssa.OpVAXCMPBconst:
		compare(s, v.Op.Asm(), regAddr(v.Args[0].Reg()), constAddr(v.AuxInt))
	case ssa.OpVAXBITLconst:
		ins(s, vax.ABITL, constAddr(v.AuxInt), regAddr(v.Args[0].Reg()))

	case ssa.OpVAXMOVLconst:
		ins(s, vax.AMOVL, constAddr(v.AuxInt), regAddr(v.Reg()))
	case ssa.OpVAXMOVAB:
		a := memAddr(v.Args[0].Reg(), 0)
		ssagen.AddAux(&a, v)
		ins(s, vax.AMOVAB, a, regAddr(v.Reg()))
	case ssa.OpVAXMOVABidx:
		ins(s, vax.AMOVAB, indexed(v, 1), regAddr(v.Reg()))
	case ssa.OpVAXMOVAWidx:
		ins(s, vax.AMOVAW, indexed(v, 2), regAddr(v.Reg()))
	case ssa.OpVAXMOVALidx:
		ins(s, vax.AMOVAL, indexed(v, 4), regAddr(v.Reg()))
	case ssa.OpVAXMOVAQidx:
		ins(s, vax.AMOVAQ, indexed(v, 8), regAddr(v.Reg()))

	case ssa.OpVAXMOVBload, ssa.OpVAXMOVBLSXload, ssa.OpVAXMOVWload, ssa.OpVAXMOVWLSXload, ssa.OpVAXMOVLload:
		a := memAddr(v.Args[0].Reg(), 0)
		ssagen.AddAux(&a, v)
		ins(s, v.Op.Asm(), a, regAddr(v.Reg()))
	case ssa.OpVAXMOVBloadidx:
		ins(s, v.Op.Asm(), indexed(v, 1), regAddr(v.Reg()))
	case ssa.OpVAXMOVWloadidx:
		ins(s, v.Op.Asm(), indexed(v, 2), regAddr(v.Reg()))
	case ssa.OpVAXMOVLloadidx:
		ins(s, v.Op.Asm(), indexed(v, 4), regAddr(v.Reg()))

	case ssa.OpVAXMOVBstore, ssa.OpVAXMOVWstore, ssa.OpVAXMOVLstore:
		a := memAddr(v.Args[0].Reg(), 0)
		ssagen.AddAux(&a, v)
		ins(s, v.Op.Asm(), regAddr(v.Args[1].Reg()), a)
	case ssa.OpVAXMOVBstoreidx:
		ins(s, v.Op.Asm(), regAddr(v.Args[2].Reg()), indexed(v, 1))
	case ssa.OpVAXMOVWstoreidx:
		ins(s, v.Op.Asm(), regAddr(v.Args[2].Reg()), indexed(v, 2))
	case ssa.OpVAXMOVLstoreidx:
		ins(s, v.Op.Asm(), regAddr(v.Args[2].Reg()), indexed(v, 4))
	case ssa.OpVAXMOVBstoreconst, ssa.OpVAXMOVWstoreconst, ssa.OpVAXMOVLstoreconst:
		sc := v.AuxValAndOff()
		a := memAddr(v.Args[0].Reg(), 0)
		ssagen.AddAux2(&a, v, sc.Off64())
		ins(s, v.Op.Asm(), constAddr(sc.Val64()), a)

	case ssa.OpVAXZeroQ:
		clear := map[obj.As]obj.As{vax.AMOVQ: vax.ACLRQ, vax.AMOVL: vax.ACLRL, vax.AMOVW: vax.ACLRW, vax.AMOVB: vax.ACLRB}
		moveQ(v.AuxInt, func(as obj.As, off int64) {
			ins(s, clear[as], memAddr(v.Args[0].Reg(), off))
		})
	case ssa.OpVAXMoveQ:
		moveQ(v.AuxInt, func(as obj.As, off int64) {
			ins(s, as, memAddr(v.Args[1].Reg(), off), memAddr(v.Args[0].Reg(), off))
		})
	case ssa.OpVAXZeroC:
		movc5(s, v.AuxInt, v.Args[0].Reg())
	case ssa.OpVAXMoveC:
		ins(s, vax.AMOVC3, constAddr(v.AuxInt), memAddr(v.Args[1].Reg(), 0), memAddr(v.Args[0].Reg(), 0))
	case ssa.OpVAXZeroLoop, ssa.OpVAXMoveLoop:
		// The string instructions leave the addresses after the strings in
		// R1 (source) and R3 (destination).
		do := func(n int64, first bool) {
			src, dst := int16(vax.REG_R1), int16(vax.REG_R3)
			if first {
				dst = v.Args[0].Reg()
			}
			if v.Op == ssa.OpVAXZeroLoop {
				movc5(s, n, dst)
				return
			}
			if first {
				src = v.Args[1].Reg()
			}
			ins(s, vax.AMOVC3, constAddr(n), memAddr(src, 0), memAddr(dst, 0))
		}
		count, rest := v.AuxInt/moveChunk, v.AuxInt%moveChunk
		do(moveChunk, true)
		if count > 1 {
			ins(s, vax.AMOVL, constAddr(count-1), regAddr(vax.REG_R6))
			loop := s.Prog(obj.ANOP)
			do(moveChunk, false)
			p := s.Prog(vax.ASOBGTR)
			p.From = regAddr(vax.REG_R6)
			p.To.Type = obj.TYPE_BRANCH
			p.To.SetTarget(loop)
		}
		if rest != 0 {
			do(rest, false)
		}

	case ssa.OpCopy:
		if v.Type.IsMemory() {
			return
		}
		if x, y := v.Args[0].Reg(), v.Reg(); x != y {
			ins(s, vax.AMOVL, regAddr(x), regAddr(y))
		}
	case ssa.OpLoadReg:
		if v.Type.IsFlags() {
			v.Fatalf("load flags not implemented: %v", v.LongString())
			return
		}
		p := s.Prog(loadByType(v.Type))
		ssagen.AddrAuto(&p.From, v.Args[0])
		p.To = regAddr(v.Reg())
	case ssa.OpStoreReg:
		if v.Type.IsFlags() {
			v.Fatalf("store flags not implemented: %v", v.LongString())
			return
		}
		p := s.Prog(storeByType(v.Type))
		p.From = regAddr(v.Args[0].Reg())
		ssagen.AddrAuto(&p.To, v)

	case ssa.OpVAXLoweredGetClosurePtr:
		ssagen.CheckLoweredGetClosurePtr(v)
	case ssa.OpVAXLoweredGetCallerPC:
		a := obj.Addr{Type: obj.TYPE_MEM, Name: obj.NAME_PARAM, Offset: -4} // below the first parameter
		ins(s, vax.AMOVL, a, regAddr(v.Reg()))
	case ssa.OpVAXLoweredGetCallerSP:
		// The SP of the caller is the address of the first parameter.
		a := obj.Addr{Type: obj.TYPE_MEM, Name: obj.NAME_PARAM}
		ins(s, vax.AMOVAB, a, regAddr(v.Reg()))

	case ssa.OpVAXLoweredWB:
		p := s.Prog(obj.ACALL)
		p.To.Type = obj.TYPE_MEM
		p.To.Name = obj.NAME_EXTERN
		// AuxInt encodes how many buffer entries we need.
		p.To.Sym = ir.Syms.GCWriteBarrier[v.AuxInt-1]

	case ssa.OpVAXLoweredPanicBoundsRR, ssa.OpVAXLoweredPanicBoundsRC, ssa.OpVAXLoweredPanicBoundsCR, ssa.OpVAXLoweredPanicBoundsCC,
		ssa.OpVAXLoweredPanicExtendRR, ssa.OpVAXLoweredPanicExtendRC:
		panicBounds(s, v)

	case ssa.OpVAXCALLstatic, ssa.OpVAXCALLclosure, ssa.OpVAXCALLinter:
		s.Call(v)
	case ssa.OpVAXCALLtail, ssa.OpVAXCALLtailinter:
		s.TailCall(v)

	case ssa.OpVAXLoweredNilCheck:
		// This faults if the pointer is nil.
		a := memAddr(v.Args[0].Reg(), 0)
		ssagen.AddAux(&a, v)
		ins(s, vax.ATSTB, a)
		if logopt.Enabled() {
			logopt.LogOpt(v.Pos, "nilcheck", "genssa", v.Block.Func.Name)
		}
		if base.Debug.Nil != 0 && v.Pos.Line() > 1 { // v.Pos.Line()==1 in generated wrappers
			base.WarnfAt(v.Pos, "generated nil check")
		}

	case ssa.OpClobber:
		a := memAddr(vax.REGSP, 0)
		ssagen.AddAux(&a, v)
		ins(s, vax.AMOVL, constAddr(0xdeaddead), a)
	case ssa.OpClobberReg:
		ins(s, vax.AMOVL, constAddr(0xdeaddead), regAddr(v.Reg()))
	default:
		v.Fatalf("genValue not implemented: %s", v.LongString())
	}
}

// movc5 clears n bytes at the address in register dst.
func movc5(s *ssagen.State, n int64, dst int16) {
	ins(s, vax.AMOVC5, constAddr(0), memAddr(vax.REGSP, 0), constAddr(0), constAddr(n), memAddr(dst, 0))
}

// panicBounds calls runtime.panicBounds or panicExtend, with a description
// in the PCDATA of where the two values are.
func panicBounds(s *ssagen.State, v *ssa.Value) {
	code, signed := ssa.BoundsKind(v.AuxInt).Code()
	xIsReg, yIsReg, extend := false, false, false
	xVal, yVal := 0, 0

	regOf := func(a *ssa.Value) int { return int(a.Reg() - vax.REG_R0) }
	// free returns a register among the first that is not in used.
	free := func(used ...int) int {
		r := 0
		for i := 0; i < len(used); i++ {
			if used[i] == r {
				r++
				i = -1
			}
		}
		return r
	}
	load := func(c int64, r int) int {
		ins(s, vax.AMOVL, constAddr(int64(int32(c))), regAddr(vax.REG_R0+int16(r)))
		return r
	}
	constX := func(c int64, used ...int) {
		switch {
		case c >= 0 && c <= abi.BoundsMaxConst:
			xVal = int(c)
		case signed && int64(int32(c)) == c || !signed && int64(uint32(c)) == c:
			xIsReg = true
			xVal = load(c, free(used...))
		default:
			xIsReg, extend = true, true
			hi := load(c>>32, free(used...))
			lo := load(c, free(append(used, hi)...))
			xVal = hi<<2 + lo // encode 2 register numbers
		}
	}
	constY := func(c int64, used ...int) {
		if c >= 0 && c <= abi.BoundsMaxConst {
			yVal = int(c)
			return
		}
		yIsReg = true
		yVal = load(c, free(used...))
	}

	switch v.Op {
	case ssa.OpVAXLoweredPanicBoundsRR:
		xIsReg, yIsReg = true, true
		xVal, yVal = regOf(v.Args[0]), regOf(v.Args[1])
	case ssa.OpVAXLoweredPanicExtendRR:
		extend, xIsReg, yIsReg = true, true, true
		xVal, yVal = regOf(v.Args[0])<<2+regOf(v.Args[1]), regOf(v.Args[2])
	case ssa.OpVAXLoweredPanicBoundsRC:
		xIsReg = true
		xVal = regOf(v.Args[0])
		constY(v.Aux.(ssa.PanicBoundsC).C, xVal)
	case ssa.OpVAXLoweredPanicExtendRC:
		extend, xIsReg = true, true
		hi, lo := regOf(v.Args[0]), regOf(v.Args[1])
		xVal = hi<<2 + lo
		constY(v.Aux.(ssa.PanicBoundsC).C, hi, lo)
	case ssa.OpVAXLoweredPanicBoundsCR:
		yIsReg = true
		yVal = regOf(v.Args[0])
		constX(v.Aux.(ssa.PanicBoundsC).C, yVal)
	case ssa.OpVAXLoweredPanicBoundsCC:
		constY(v.Aux.(ssa.PanicBoundsCC).Cy, 0, 1)
		constX(v.Aux.(ssa.PanicBoundsCC).Cx, 2)
	}
	c := abi.BoundsEncode(code, signed, xIsReg, yIsReg, xVal, yVal)

	p := s.Prog(obj.APCDATA)
	p.From.SetConst(abi.PCDATA_PanicBounds)
	p.To.SetConst(int64(c))
	p = s.Prog(obj.ACALL)
	p.To.Type = obj.TYPE_MEM
	p.To.Name = obj.NAME_EXTERN
	if extend {
		p.To.Sym = ir.Syms.PanicExtend
	} else {
		p.To.Sym = ir.Syms.PanicBounds
	}
}

func ssaGenBlock(s *ssagen.State, b, next *ssa.Block) {
	switch b.Kind {
	case ssa.BlockPlain, ssa.BlockDefer:
		if b.Succs[0].Block() != next {
			s.Br(obj.AJMP, b.Succs[0].Block())
		}
	case ssa.BlockExit, ssa.BlockRetJmp:
	case ssa.BlockRet:
		s.Prog(obj.ARET)

	case ssa.BlockVAXBR, ssa.BlockVAXBLBS:
		var asm, invasm obj.As
		var from obj.Addr
		if b.Kind == ssa.BlockVAXBR {
			// Any instruction after the comparison would change the
			// condition codes.
			if b.Values[len(b.Values)-1] != b.Controls[0] {
				b.Fatalf("%s is not the last value: %s", b.Controls[0], b.LongString())
			}
			asm, invasm = ssa.VAXCondBranch(b.AuxInt), ssa.VAXCondBranch(ssa.VAXCondNot(b.AuxInt))
		} else {
			asm, invasm = vax.ABLBS, vax.ABLBC
			from = regAddr(b.Controls[0].Reg())
		}
		switch next {
		case b.Succs[0].Block():
			s.Br(invasm, b.Succs[1].Block()).From = from
		case b.Succs[1].Block():
			s.Br(asm, b.Succs[0].Block()).From = from
		default:
			if b.Likely != ssa.BranchUnlikely {
				s.Br(asm, b.Succs[0].Block()).From = from
				s.Br(obj.AJMP, b.Succs[1].Block())
			} else {
				s.Br(invasm, b.Succs[1].Block()).From = from
				s.Br(obj.AJMP, b.Succs[0].Block())
			}
		}
	default:
		b.Fatalf("branch not implemented: %s", b.LongString())
	}
}
