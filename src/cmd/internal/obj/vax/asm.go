// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package vax

import (
	"cmd/internal/obj"
	"cmd/internal/objabi"
	"encoding/binary"
	"math/bits"
)

// Addressing modes: the upper half of the first byte of an operand. The
// lower half is a register.
const (
	modeIndex     = 0x40
	modeReg       = 0x50
	modeDeferred  = 0x60 // (Rn)
	modeAutoDec   = 0x70 // -(Rn)
	modeAutoInc   = 0x80 // (Rn)+
	modeImmediate = 0x8f // (PC)+
	modeAbsolute  = 0x9f // @(PC)+
	modeByteDisp  = 0xa0 // the displacements plus 0x10 are deferred
	modeWordDisp  = 0xc0
	modeLongDisp  = 0xe0
	modeIndirect  = 0x10
)

// The reach of a branch, in Prog.Back.
const (
	reachByte = iota
	reachWord
	reachLong
)

// An assembler holds the code of one function. The code is made once, with
// branches left out, and put together when their sizes are known.
type assembler struct {
	ctxt *obj.Link
	sym  *obj.LSym
	p    *obj.Prog
	buf  []byte
	rels []obj.Reloc // Off is the offset in buf
}

func (a *assembler) put1(v int64) { a.buf = append(a.buf, byte(v)) }
func (a *assembler) put2(v int64) { a.buf = binary.LittleEndian.AppendUint16(a.buf, uint16(v)) }
func (a *assembler) put4(v int64) { a.buf = binary.LittleEndian.AppendUint32(a.buf, uint32(v)) }

func (a *assembler) put(v int64, size int) {
	switch size {
	case 1:
		a.put1(v)
	case 2:
		a.put2(v)
	case 4:
		a.put4(v)
	case 8:
		a.put4(v)
		a.put4(v >> 32)
	}
}

func (a *assembler) reloc(typ objabi.RelocType, s *obj.LSym, add int64) {
	a.rels = append(a.rels, obj.Reloc{Type: typ, Off: int32(len(a.buf)), Siz: 4, Sym: s, Add: add})
	a.put4(0)
}

// regno returns the number of a register of the processor.
func (a *assembler) regno(r int16) int64 {
	if r < REG_R0 || r > REG_PC {
		a.ctxt.Diag("bad register %v in %v", obj.Rconv(int(r)), a.p)
		return 0
	}
	return int64(r - REG_R0)
}

func fits8(v int64) bool  { return int64(int8(v)) == v }
func fits16(v int64) bool { return int64(int16(v)) == v }

// isLiteral reports whether v fits into the first byte of an operand.
func isLiteral(v int64) bool { return 0 <= v && v < 64 }

// constant returns the value of a constant for an operand of this size.
// Constants may be written with and without a sign.
func (a *assembler) constant(v int64, size int) int64 {
	n := uint(size) * 8
	if n < 64 {
		if v < -1<<(n-1) || v >= 1<<n {
			a.ctxt.Diag("constant %d does not fit into %d bits: %v", v, n, a.p)
		}
		v &= 1<<n - 1
	}
	return v
}

// operand appends the bytes of one operand.
func (a *assembler) operand(o *obj.Addr, kind argKind) {
	acc, size := kind.access(), kind.size()
	switch o.Type {
	case obj.TYPE_CONST:
		if acc != accRead || kind&isFloat != 0 {
			break
		}
		v := a.constant(o.Offset, size)
		if isLiteral(v) {
			a.put1(v)
			return
		}
		a.put1(modeImmediate)
		a.put(v, size)
		return

	case obj.TYPE_ADDR:
		if acc != accRead || kind != rl || o.Sym == nil || o.Reg != 0 || o.Index != 0 {
			break
		}
		a.put1(modeImmediate)
		a.reloc(objabi.R_ADDR, o.Sym, o.Offset)
		return

	case obj.TYPE_REG:
		if acc == accAddr {
			break
		}
		if size == 8 && o.Reg >= REG_R13 {
			break
		}
		a.put1(modeReg | a.regno(o.Reg))
		return

	case obj.TYPE_MEM, obj.TYPE_INDIR:
		if o.Index != 0 {
			if int(o.Scale) != size || o.Index >= REG_SP {
				break
			}
			a.put1(modeIndex | a.regno(o.Index))
		}
		a.memory(o)
		return
	}
	a.ctxt.Diag("operand %v is not possible in %v", obj.Dconv(a.p, o), a.p)
}

func (a *assembler) memory(o *obj.Addr) {
	var indirect int64
	if o.Type == obj.TYPE_INDIR {
		indirect = modeIndirect
	}
	if o.Sym != nil && (o.Name == obj.NAME_EXTERN || o.Name == obj.NAME_STATIC) {
		if o.Reg != 0 && o.Reg != REG_PC {
			a.ctxt.Diag("a symbol cannot have a base register: %v", a.p)
		}
		a.put1(modeLongDisp | indirect | 0xf)
		a.reloc(objabi.R_PCREL, o.Sym, o.Offset)
		return
	}
	if o.Reg == 0 {
		if indirect != 0 {
			a.ctxt.Diag("there is no indirect absolute mode: %v", a.p)
		}
		if int64(int32(o.Offset)) != o.Offset && int64(uint32(o.Offset)) != o.Offset {
			a.ctxt.Diag("address is too large: %v", a.p)
		}
		a.put1(modeAbsolute)
		a.put4(o.Offset)
		return
	}
	r := a.regno(o.Reg)
	switch v := o.Offset; {
	case v == 0 && indirect == 0:
		a.put1(modeDeferred | r)
	case fits8(v):
		a.put1(modeByteDisp | indirect | r)
		a.put1(v)
	case fits16(v):
		a.put1(modeWordDisp | indirect | r)
		a.put2(v)
	default:
		if int64(int32(v)) != v {
			a.ctxt.Diag("offset is too large: %v", a.p)
		}
		a.put1(modeLongDisp | indirect | r)
		a.put4(v)
	}
}

// operands returns the operands of p in the order of the instruction.
func operands(p *obj.Prog, list []*obj.Addr) []*obj.Addr {
	if p.From.Type != obj.TYPE_NONE {
		list = append(list, &p.From)
	}
	for i := range p.RestArgs {
		list = append(list, &p.RestArgs[i].Addr)
	}
	if p.To.Type != obj.TYPE_NONE {
		list = append(list, &p.To)
	}
	return list
}

func sameOperand(x, y *obj.Addr) bool {
	return x.Type == obj.TYPE_REG && y.Type == obj.TYPE_REG && x.Reg == y.Reg
}

// twoOperand returns the form with two operands of an instruction with
// three, and whether its sources can change places.
func twoOperand(as obj.As) (two obj.As, commutes bool) {
	switch as {
	case AADDB3, AADDW3, AADDL3, AMULB3, AMULW3, AMULL3, ABISB3, ABISW3, ABISL3, AXORB3, AXORW3, AXORL3:
		return as - 1, true
	case ASUBB3, ASUBW3, ASUBL3, ADIVB3, ADIVW3, ADIVL3, ABICB3, ABICW3, ABICL3:
		return as - 1, false
	}
	return 0, false
}

// moveConst appends the shortest instruction that sets a longword to v. All
// of them leave the C bit alone, because the compiler makes constants again
// where it needs them, also between ADDL2 and ADWC.
func (a *assembler) moveConst(v int64, to *obj.Addr) {
	u := uint32(a.constant(v, 4))
	switch {
	case u == 0:
		a.emit(ACLRL, to)
		return
	case isLiteral(int64(u)):
	case isLiteral(int64(^u)):
		a.emit(AMCOML, constAddr(int64(^u)), to)
		return
	case u < 1<<8:
		a.emit(AMOVZBL, constAddr(int64(u)), to)
		return
	default:
		for n := 1; n < 32; n++ {
			if lit := int64(bits.RotateLeft32(u, -n)); isLiteral(lit) {
				a.emit(AROTL, constAddr(int64(n)), constAddr(lit), to)
				return
			}
		}
		if u < 1<<16 {
			a.emit(AMOVZWL, constAddr(int64(u)), to)
			return
		}
	}
	a.emit(AMOVL, constAddr(int64(u)), to)
}

func constAddr(v int64) *obj.Addr { return &obj.Addr{Type: obj.TYPE_CONST, Offset: v} }

// opcode appends the opcode of an instruction.
func (a *assembler) opcode(in *instruction) {
	a.put1(int64(in.opcode & 0xff))
	if in.opcode > 0xff {
		a.put1(int64(in.opcode >> 8))
	}
}

// emit appends an instruction as the table has it.
func (a *assembler) emit(as obj.As, args ...*obj.Addr) {
	in := &optab[as&obj.AMask]
	if len(args) != len(in.args) {
		a.ctxt.Diag("%d operands, not %d, for %v", len(args), len(in.args), a.p)
		return
	}
	a.opcode(in)
	for i, o := range args {
		if in.args[i].access() == accBranch {
			break // layout does the rest
		}
		a.operand(o, in.args[i])
	}
}

// instruction appends the code of p, but not the displacement of a branch.
func (a *assembler) instruction(p *obj.Prog) {
	a.p = p
	var list [6]*obj.Addr
	args := operands(p, list[:0])
	switch p.As {
	case obj.ATEXT, obj.AFUNCDATA, obj.APCDATA, obj.ANOP, obj.APCALIGN, obj.APCALIGNMAX:
		return
	case obj.AUNDEF:
		a.opcode(&optab[AHALT&obj.AMask])
		return
	case obj.ARET:
		a.put1(opRSB)
		return
	case obj.ACALL, obj.AJMP:
		a.jump(p)
		return
	case ABYTE, AWORD, ALONG:
		if len(args) != 1 || args[0].Type != obj.TYPE_CONST && args[0].Type != obj.TYPE_ADDR {
			a.ctxt.Diag("a constant is needed: %v", p)
			return
		}
		switch {
		case args[0].Type == obj.TYPE_CONST:
			size := 1 << (p.As - ABYTE)
			a.put(a.constant(args[0].Offset, size), size)
		case p.As == ALONG && args[0].Sym != nil:
			a.reloc(objabi.R_ADDR, args[0].Sym, args[0].Offset)
		default:
			a.ctxt.Diag("an address needs LONG: %v", p)
		}
		return
	case APOPL, APOPQ, APUSHQ:
		if len(args) != 1 {
			a.ctxt.Diag("one operand is needed: %v", p)
			return
		}
		in := &optab[p.As&obj.AMask]
		a.opcode(in)
		if p.As == APUSHQ {
			a.operand(args[0], in.args[0])
			a.put1(modeAutoDec | 0xe)
		} else {
			a.put1(modeAutoInc | 0xe)
			a.operand(args[0], in.args[0])
		}
		return
	case AMOVL:
		if len(args) == 2 && args[0].Type == obj.TYPE_CONST {
			a.moveConst(args[0].Offset, args[1])
			return
		}
	case AMOVB, AMOVW:
		if len(args) == 2 && args[0].Type == obj.TYPE_CONST && args[0].Offset == 0 {
			a.emit(p.As-AMOVB+ACLRB, args[1])
			return
		}
	}
	if p.As <= obj.A_ARCHSPECIFIC || int(p.As&obj.AMask) >= len(optab) || p.As&^obj.AMask != obj.ABaseVAX {
		a.ctxt.Diag("unknown instruction %v", p)
		return
	}
	if two, commutes := twoOperand(p.As); two != 0 && len(args) == 3 {
		if sameOperand(args[1], args[2]) {
			a.emit(two, args[0], args[2])
			return
		}
		if commutes && sameOperand(args[0], args[2]) {
			a.emit(two, args[1], args[2])
			return
		}
	}
	a.emit(p.As, args...)
}

const (
	opRSB  = 0x05
	opJSB  = 0x16
	opJMP  = 0x17
	opBRB  = 0x11
	opBSBW = 0x30
	opBRW  = 0x31
)

// jump appends CALL and JMP, except those to a place in the function.
func (a *assembler) jump(p *obj.Prog) {
	if p.To.Target() != nil {
		return
	}
	op := int64(opJMP)
	if p.As == obj.ACALL {
		op = opJSB
		if o := p.To; o.Sym == nil || o.Type == obj.TYPE_INDIR || o.Name != obj.NAME_EXTERN && o.Name != obj.NAME_STATIC {
			// Tell the linker, which counts the stack that nosplit functions use.
			a.rels = append(a.rels, obj.Reloc{Type: objabi.R_CALLIND, Off: int32(len(a.buf))})
		}
	}
	a.put1(op)
	switch o := p.To; o.Type {
	case obj.TYPE_REG:
		// The target is the address in the register.
		a.put1(modeDeferred | a.regno(o.Reg))
	case obj.TYPE_BRANCH, obj.TYPE_MEM:
		if o.Sym != nil && (o.Name == obj.NAME_EXTERN || o.Name == obj.NAME_STATIC) {
			a.put1(modeLongDisp | 0xf)
			a.reloc(objabi.R_CALL, o.Sym, o.Offset)
			return
		}
		o.Type = obj.TYPE_MEM
		a.operand(&o, ab)
	case obj.TYPE_INDIR:
		a.operand(&o, ab)
	default:
		a.ctxt.Diag("bad target: %v", p)
	}
}

// branchSize returns the length of what follows the operands of a branch to
// a place in the function, the opcode of a JMP or CALL included.
func branchSize(p *obj.Prog) int64 {
	switch p.As {
	case obj.AJMP: // BRB, BRW, JMP
		return [...]int64{2, 3, 6}[p.Back]
	case obj.ACALL: // BSBW, JSB
		return [...]int64{3, 3, 6}[p.Back]
	case AACBB, AACBW, AACBL:
		return [...]int64{2, 2, 2 + 2 + 6}[p.Back]
	}
	if _, ok := inverse(p.As); ok {
		// around a BRW or a JMP
		return [...]int64{1, 1 + 3, 1 + 6}[p.Back]
	}
	// to a BRW or a JMP that a BRB goes around
	return [...]int64{1, 1 + 2 + 3, 1 + 2 + 6}[p.Back]
}

// inverse returns the opcode of the branch that is taken when this is not.
func inverse(as obj.As) (byte, bool) {
	op := byte(optab[as&obj.AMask].opcode)
	switch {
	case ABNEQ <= as && as <= ABCS, as == ABLBS, as == ABLBC, as == ABBS, as == ABBC:
		return op ^ 1, true
	}
	return 0, false
}

func isLocalBranch(p *obj.Prog) bool {
	return p.To.Type == obj.TYPE_BRANCH && p.To.Target() != nil
}

// branch appends the end of a branch, of which everything else is in code.
// start is where the instruction begins, and pc where its end is.
func branch(code []byte, p *obj.Prog, start int, pc int64) []byte {
	disp := p.To.Target().Pc - pc
	far := func(code []byte) []byte {
		if p.Back == reachWord {
			return binary.LittleEndian.AppendUint16(append(code, opBRW), uint16(disp))
		}
		return binary.LittleEndian.AppendUint32(append(code, opJMP, modeLongDisp|0xf), uint32(disp))
	}
	switch p.As {
	case obj.AJMP:
		if p.Back == reachByte {
			return append(code, opBRB, byte(disp))
		}
		return far(code)
	case obj.ACALL:
		if p.Back == reachLong {
			return binary.LittleEndian.AppendUint32(append(code, opJSB, modeLongDisp|0xf), uint32(disp))
		}
		return binary.LittleEndian.AppendUint16(append(code, opBSBW), uint16(disp))
	case AACBB, AACBW, AACBL:
		if p.Back == reachLong {
			return far(append(code, 2, 0, opBRB, 6))
		}
		return binary.LittleEndian.AppendUint16(code, uint16(disp))
	}
	if p.Back == reachByte {
		return append(code, byte(disp))
	}
	size := byte(3)
	if p.Back == reachLong {
		size = 6
	}
	if op, ok := inverse(p.As); ok {
		code[start] = op
		return far(append(code, size))
	}
	return far(append(code, 2, opBRB, size))
}

// assemble makes the code of a function.
func assemble(ctxt *obj.Link, sym *obj.LSym, newprog obj.ProgAlloc) {
	f := sym.Func()
	if f.Text == nil || f.Text.Link == nil || sym.P != nil {
		return
	}
	a := &assembler{ctxt: ctxt, sym: sym}
	var branches []*obj.Prog
	errors := ctxt.Errors

	// The code without branches. Prog.Pc is the offset in it for now, and
	// Prog.Pool is not used by this architecture.
	count, align := 0, false
	for p := f.Text; p != nil; p = p.Link {
		count++
		if p.To.Type == obj.TYPE_BRANCH && p.To.Target() == nil && p.To.Sym == nil {
			p.To.SetTarget(p)
		}
	}
	starts := make([]int32, 0, count+1)
	for p := f.Text; p != nil; p = p.Link {
		starts = append(starts, int32(len(a.buf)))
		a.instruction(p)
		p.Back = reachByte
		if isLocalBranch(p) {
			branches = append(branches, p)
		}
		align = align || p.As == obj.APCALIGN || p.As == obj.APCALIGNMAX
	}
	starts = append(starts, int32(len(a.buf)))
	if ctxt.Errors > errors {
		return
	}

	// Places, until every branch reaches its target. Branches only grow.
	for again := true; again; {
		again = false
		pc, i := int64(0), 0
		for p := f.Text; p != nil; p = p.Link {
			p.Pc = pc
			if p.As == obj.APCALIGN || p.As == obj.APCALIGNMAX {
				pc += int64(obj.AlignmentPaddingLength(int32(pc), p, ctxt))
			}
			pc += int64(starts[i+1] - starts[i])
			if isLocalBranch(p) {
				pc += branchSize(p)
			}
			i++
		}
		for _, p := range branches {
			disp := p.To.Target().Pc - endPc(p, pc)
			reach := uint8(reachLong)
			switch p.As {
			case AACBB, AACBW, AACBL, obj.ACALL:
				if fits16(disp) {
					reach = reachByte
				}
			default:
				if fits8(disp) {
					reach = reachByte
				} else if fits16(disp) {
					reach = reachWord
				}
			}
			if reach > p.Back {
				p.Back = reach
				again = true
			}
		}
	}

	// All together
	code := make([]byte, 0, len(a.buf)+3*len(branches))
	rels, i := a.rels, 0
	for p := f.Text; p != nil; p = p.Link {
		if int64(len(code)) != p.Pc {
			ctxt.Diag("phase error at %v: %d, expected %d", p, len(code), p.Pc)
			return
		}
		if align && (p.As == obj.APCALIGN || p.As == obj.APCALIGNMAX) {
			for n := obj.AlignmentPadding(int32(p.Pc), p, ctxt, sym); n > 0; n-- {
				code = append(code, byte(optab[ANOOP&obj.AMask].opcode))
			}
		}
		from, to := starts[i], starts[i+1]
		for len(rels) > 0 && rels[0].Off < to {
			r := rels[0]
			r.Off += int32(len(code)) - from
			sym.AddRel(ctxt, r)
			rels = rels[1:]
		}
		code = append(code, a.buf[from:to]...)
		if isLocalBranch(p) {
			code = branch(code, p, int(p.Pc), p.Pc+int64(to-from)+branchSize(p))
		}
		p.Isize = uint8(int64(len(code)) - p.Pc)
		i++
	}
	sym.Grow(int64(len(code)))
	copy(sym.P, code)
	sym.Size = int64(len(code))
}

// endPc returns the address after p, from which its displacement counts.
func endPc(p *obj.Prog, end int64) int64 {
	if p.Link != nil {
		return p.Link.Pc
	}
	return end
}
