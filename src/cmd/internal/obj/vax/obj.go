// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package vax is the assembler for the VAX.
//
// Go calls functions with JSB, which pushes the return address, and returns
// with RSB. Frames are as on the 386: a function subtracts the size of its
// frame from SP, and its arguments are above the return address.
package vax

import (
	"cmd/internal/obj"
	"cmd/internal/src"
	"cmd/internal/sys"
	"internal/abi"
	"log"
	"math/bits"
)

func progedit(ctxt *obj.Link, p *obj.Prog, newprog obj.ProgAlloc) {
	switch p.As {
	case obj.ACALL, obj.AJMP, obj.ARET:
		if p.To.Type == obj.TYPE_MEM && (p.To.Name == obj.NAME_EXTERN || p.To.Name == obj.NAME_STATIC) && p.To.Sym != nil {
			p.To.Type = obj.TYPE_BRANCH
		}
	case AMOVL:
		// An address is not a constant if it needs a register.
		if p.From.Type == obj.TYPE_ADDR {
			p.As = AMOVAB
			p.From.Type = obj.TYPE_MEM
		}
	case APUSHL:
		if p.From.Type == obj.TYPE_ADDR {
			p.As = APUSHAB
			p.From.Type = obj.TYPE_MEM
		}
	}
}

func preprocess(ctxt *obj.Link, cursym *obj.LSym, newprog obj.ProgAlloc) {
	if cursym.Func().Text == nil || cursym.Func().Text.Link == nil {
		return
	}

	p := cursym.Func().Text
	framesize := int32(p.To.Offset)
	if framesize < 0 {
		framesize = 0
	}
	if framesize%4 != 0 {
		ctxt.Diag("unaligned stack size %d", framesize)
	}
	p.From.Sym.Set(obj.AttrNoFrame, true)

	textarg := p.To.Val.(int32)
	cursym.Func().Args = textarg
	cursym.Func().Locals = framesize

	if !p.From.Sym.NoSplit() {
		p = stacksplit(ctxt, cursym, p, newprog, framesize)
	}
	if framesize != 0 {
		p = obj.Appendp(p, newprog)
		p.As = ASUBL2
		p.From.Type = obj.TYPE_CONST
		p.From.Offset = int64(framesize)
		p.To.Type = obj.TYPE_REG
		p.To.Reg = REG_SP
		p.Spadj = framesize
		p.Pos = p.Pos.WithXlogue(src.PosPrologueEnd)
	}
	prologueEnd := p

	inPrologue := true
	deltasp := int32(0)
	var list [6]*obj.Addr
	for p = cursym.Func().Text; p != nil; p = p.Link {
		// Names in the frame become offsets from SP. The processor evaluates
		// an operand before it pushes, so that is SP before the instruction.
		for _, a := range operands(p, list[:0]) {
			switch a.Name {
			case obj.NAME_AUTO:
				a.Offset += int64(deltasp)
				a.Reg = REG_SP
			case obj.NAME_PARAM:
				a.Offset += int64(deltasp) + 4
				a.Reg = REG_SP
			}
		}

		if inPrologue && p.Spadj != 0 {
			deltasp += p.Spadj
		}
		if p == prologueEnd {
			inPrologue = false
			continue
		}
		if inPrologue {
			continue
		}

		if p.As != obj.ARET {
			adj, known := spadj(p)
			if !known {
				spwrite(ctxt, cursym, p)
				continue
			}
			if p.Spadj == 0 {
				p.Spadj = adj
			}
			deltasp += adj
			continue
		}

		if framesize != deltasp {
			ctxt.Diag("%s: unbalanced PUSH/POP", cursym)
		}
		if framesize != 0 {
			to := p.To
			p.To = obj.Addr{}
			p.As = AADDL2
			p.From.Type = obj.TYPE_CONST
			p.From.Offset = int64(framesize)
			p.To.Type = obj.TYPE_REG
			p.To.Reg = REG_SP
			p.Spadj = -framesize
			p = obj.Appendp(p, newprog)
			p.As = obj.ARET
			p.To = to
			// What follows comes from a branch with the frame in place.
			p.Spadj = framesize
		}
		if p.To.Sym != nil || p.To.Type == obj.TYPE_REG {
			p.As = obj.AJMP // a tail call
		}
	}
	if !ctxt.IsAsm {
		pairMoves(cursym)
	}
}

// pairMoves makes one MOVQ of two MOVL in a row that move two longwords next to
// each other between memory and two registers next to each other. The operands
// have their final registers and offsets here.
func pairMoves(cursym *obj.LSym) {
	target := make(map[*obj.Prog]bool)
	for p := cursym.Func().Text; p != nil; p = p.Link {
		if p.To.Type == obj.TYPE_BRANCH && p.To.Target() != nil {
			target[p.To.Target()] = true
		}
	}
	for _, jt := range cursym.Func().JumpTables {
		for _, p := range jt.Targets {
			target[p] = true
		}
	}
	// The address of such an instruction stands for the call of an inlined
	// function, so it must not become empty.
	for _, m := range cursym.Func().InlMarks {
		target[m.Prog()] = true
	}

	// next reports whether b is the longword after a.
	next := func(a, b *obj.Addr) bool {
		if a.Type != b.Type || a.Index != 0 || b.Index != 0 {
			return false
		}
		switch a.Type {
		case obj.TYPE_REG:
			return REG_R0 <= a.Reg && b.Reg == a.Reg+1 && b.Reg <= REG_R13
		case obj.TYPE_MEM:
			if a.Reg != b.Reg || b.Offset != a.Offset+4 {
				return false
			}
			frame := func(a *obj.Addr) bool {
				return a.Sym == nil || a.Name == obj.NAME_AUTO || a.Name == obj.NAME_PARAM
			}
			return frame(a) && frame(b) || a.Sym == b.Sym && a.Name == b.Name
		}
		return false
	}
	for p := cursym.Func().Text; p != nil; p = p.Link {
		q := p.Link
		if q == nil || p.As != AMOVL || q.As != AMOVL || target[q] {
			continue
		}
		load := p.From.Type == obj.TYPE_MEM && p.To.Type == obj.TYPE_REG
		store := p.From.Type == obj.TYPE_REG && p.To.Type == obj.TYPE_MEM
		if !load && !store {
			continue
		}
		if load && p.To.Reg == q.From.Reg {
			continue // the second address needs the first result
		}
		switch {
		case next(&p.From, &q.From) && next(&p.To, &q.To):
		case next(&q.From, &p.From) && next(&q.To, &p.To):
			p.From, p.To = q.From, q.To
		default:
			continue
		}
		p.As = AMOVQ
		// The debug information may refer to q, so it stays, without code.
		q.As = obj.ANOP
		q.From, q.To = obj.Addr{}, obj.Addr{}
	}
}

// spadj returns by how much p lowers SP, and false if that is not known.
func spadj(p *obj.Prog) (int32, bool) {
	switch p.As {
	case APUSHL, APUSHAB, APUSHAW, APUSHAL, APUSHAQ:
		return 4, true
	case APUSHQ:
		return 8, true
	case APOPL:
		if p.From.Type == obj.TYPE_REG && p.From.Reg == REG_SP || p.To.Type == obj.TYPE_REG && p.To.Reg == REG_SP {
			return 0, false
		}
		return -4, true
	case APOPQ:
		return -8, true
	case APUSHR, APOPR:
		if p.From.Type != obj.TYPE_CONST || p.From.Offset&(1<<14) != 0 {
			return 0, false
		}
		n := int32(4 * bits.OnesCount16(uint16(p.From.Offset&0x7fff)))
		if p.As == APOPR {
			n = -n
		}
		return n, true
	case ACALLS:
		// RET removes the arguments.
		if p.From.Type != obj.TYPE_CONST {
			return 0, false
		}
		return -4 * int32(p.From.Offset), true
	case AADDL2, ASUBL2:
		if p.To.Type == obj.TYPE_REG && p.To.Reg == REG_SP && p.From.Type == obj.TYPE_CONST {
			if p.As == AADDL2 {
				return -int32(p.From.Offset), true
			}
			return int32(p.From.Offset), true
		}
	case ACMPL, ATSTL, ABITL, obj.ACALL, obj.AJMP:
		return 0, true
	}
	return 0, p.To.Type != obj.TYPE_REG || p.To.Reg != REG_SP
}

// spwrite marks a function that sets SP in a way that is not known here.
func spwrite(ctxt *obj.Link, cursym *obj.LSym, p *obj.Prog) {
	f := cursym.Func()
	if f.FuncFlag&abi.FuncFlagSPWrite != 0 {
		return
	}
	f.FuncFlag |= abi.FuncFlagSPWrite
	if ctxt.Debugvlog || !ctxt.IsAsm {
		ctxt.Logf("auto-SPWRITE: %s %v\n", cursym.Name, p)
		if !ctxt.IsAsm {
			ctxt.Diag("invalid auto-SPWRITE in non-assembly")
			ctxt.DiagFlush()
			log.Fatalf("bad SPWRITE")
		}
	}
}

// stacksplit appends the check for enough stack to p and returns its last
// instruction. The call of morestack is at the end of the function.
func stacksplit(ctxt *obj.Link, cursym *obj.LSym, p *obj.Prog, newprog obj.ProgAlloc, framesize int32) *obj.Prog {
	appendp := func(as obj.As) {
		p = obj.Appendp(p, newprog)
		p.As = as
	}
	needctxt := cursym.Func().Text.From.Sym.NeedCtxt()

	if ctxt.Flag_maymorestack != "" {
		p = cursym.Func().SpillRegisterArgs(p, newprog)
		if needctxt {
			appendp(APUSHL)
			p.From.Type = obj.TYPE_REG
			p.From.Reg = REGCTXT
			p.Spadj = 4
		}
		appendp(obj.ACALL)
		p.To.Type = obj.TYPE_BRANCH
		p.To.Name = obj.NAME_EXTERN
		p.To.Sym = ctxt.LookupABI(ctxt.Flag_maymorestack, cursym.ABI())
		if needctxt {
			appendp(APOPL)
			p.To.Type = obj.TYPE_REG
			p.To.Reg = REGCTXT
			p.Spadj = -4
		}
		p = cursym.Func().UnspillRegisterArgs(p, newprog)
	}

	// morestack returns to here.
	startPred := p

	guard := obj.Addr{Type: obj.TYPE_MEM, Reg: REGG, Offset: 2 * int64(ctxt.Arch.PtrSize)} // g.stackguard0
	if cursym.CFunc() {
		guard.Offset = 3 * int64(ctxt.Arch.PtrSize) // g.stackguard1
	}

	var underflow *obj.Prog
	reg := int16(REG_SP)
	// The check and the call of morestack cannot be preempted: when resumed,
	// morestack would double the stack without need. See issue #35470.
	unsafeStart := func() { p = ctxt.StartUnsafePoint(p, newprog) }
	if framesize > abi.StackSmall {
		reg = REGTMP
		if framesize > abi.StackBig {
			// SP-framesize may wrap around, and the comparison would
			// succeed. SP is more than StackBig, so only here.
			//	SUBL3	$(framesize-StackSmall), SP, tmp
			//	BCS	morestack
			unsafeStart()
			appendp(ASUBL3)
			p.From.Type = obj.TYPE_CONST
			p.From.Offset = int64(framesize) - abi.StackSmall
			p.AddRestSourceReg(REG_SP)
		} else {
			//	MOVAB	-(framesize-StackSmall)(SP), tmp
			appendp(AMOVAB)
			p.From.Type = obj.TYPE_MEM
			p.From.Reg = REG_SP
			p.From.Offset = -(int64(framesize) - abi.StackSmall)
		}
		p.To.Type = obj.TYPE_REG
		p.To.Reg = REGTMP
		if framesize > abi.StackBig {
			appendp(ABCS)
			p.To.Type = obj.TYPE_BRANCH
			underflow = p
		}
	}
	//	CMPL	SP or tmp, stackguard
	//	BLEQU	morestack
	appendp(ACMPL)
	p.From.Type = obj.TYPE_REG
	p.From.Reg = reg
	p.To = guard
	if framesize <= abi.StackBig {
		unsafeStart()
	}
	appendp(ABLEQU)
	p.To.Type = obj.TYPE_BRANCH
	check := p
	end := ctxt.EndUnsafePoint(check, newprog, -1)

	last := cursym.Func().Text
	for last.Link != nil {
		last = last.Link
	}

	// This is at the end of the function, but it belongs to the prologue.
	p = last
	appendp(obj.ANOP)
	p.Spadj = -framesize
	pcdata := ctxt.EmitEntryStackMap(cursym, p, newprog)
	spill := ctxt.StartUnsafePoint(pcdata, newprog)
	p = cursym.Func().SpillRegisterArgs(spill, newprog)

	appendp(obj.ACALL)
	p.Pos = cursym.Func().Text.Pos
	p.To.Type = obj.TYPE_BRANCH
	p.To.Name = obj.NAME_EXTERN
	morestack := "runtime.morestack"
	switch {
	case cursym.CFunc():
		morestack = "runtime.morestackc"
	case !needctxt:
		morestack = "runtime.morestack_noctxt"
	}
	p.To.Sym = ctxt.Lookup(morestack)

	p = ctxt.EndUnsafePoint(p, newprog, -1)
	p = cursym.Func().UnspillRegisterArgs(p, newprog)

	appendp(obj.AJMP)
	p.To.Type = obj.TYPE_BRANCH
	p.To.SetTarget(startPred.Link)
	p.Spadj = framesize

	check.To.SetTarget(spill)
	if underflow != nil {
		underflow.To.SetTarget(spill)
	}
	return end
}

// unaryDst has the instructions whose only operand is changed.
var unaryDst = map[obj.As]bool{
	ACLRB: true, ACLRW: true, ACLRL: true, ACLRQ: true,
	AINCB: true, AINCW: true, AINCL: true,
	ADECB: true, ADECW: true, ADECL: true,
	APOPL: true, APOPQ: true,
	AMOVPSL: true,
}

func initArch(ctxt *obj.Link) {}

var LinkVAX = obj.LinkArch{
	Arch:           sys.ArchVAX,
	Init:           initArch,
	Preprocess:     preprocess,
	Assemble:       assemble,
	Progedit:       progedit,
	UnaryDst:       unaryDst,
	DWARFRegisters: VAXDWARFRegisters,
}
