// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package vax

import "cmd/internal/obj"

// An instruction is its opcode and the kinds of its operands, in order.
type instruction struct {
	opcode uint16 // if it has two bytes, the first one is the low one
	args   []argKind
}

// An argKind says what an instruction does with an operand (its access) and
// how large that is (its size in bytes).
type argKind uint8

const (
	accRead argKind = iota << 4
	accModify
	accWrite
	accAddr   // the address of the operand is used
	accField  // the base of a bit field: a register or an address
	accBranch // a displacement in the instruction

	isFloat argKind = 0x80 // F_floating or G_floating

	accMask  = 0x70
	sizeMask = 0x0f
)

func (k argKind) access() argKind { return k & accMask }
func (k argKind) size() int       { return int(k & sizeMask) }

const (
	rb = accRead | 1
	rw = accRead | 2
	rf = accRead | 4 | isFloat
	rl = accRead | 4
	rg = accRead | 8 | isFloat
	rq = accRead | 8
	mb = accModify | 1
	mw = accModify | 2
	mf = accModify | 4 | isFloat
	ml = accModify | 4
	mg = accModify | 8 | isFloat
	wb = accWrite | 1
	ww = accWrite | 2
	wf = accWrite | 4 | isFloat
	wl = accWrite | 4
	wg = accWrite | 8 | isFloat
	wq = accWrite | 8
	ab = accAddr | 1
	aw = accAddr | 2
	al = accAddr | 4
	aq = accAddr | 8
	vb = accField | 1
	bb = accBranch | 1
	bw = accBranch | 2
)

// optab is indexed by the opcode of the assembler & obj.AMask.
var optab = [ALAST & obj.AMask]instruction{
	ABNEQ & obj.AMask:   {0x12, []argKind{bb}},
	ABEQL & obj.AMask:   {0x13, []argKind{bb}},
	ABGTR & obj.AMask:   {0x14, []argKind{bb}},
	ABLEQ & obj.AMask:   {0x15, []argKind{bb}},
	ABGEQ & obj.AMask:   {0x18, []argKind{bb}},
	ABLSS & obj.AMask:   {0x19, []argKind{bb}},
	ABGTRU & obj.AMask:  {0x1a, []argKind{bb}},
	ABLEQU & obj.AMask:  {0x1b, []argKind{bb}},
	ABVC & obj.AMask:    {0x1c, []argKind{bb}},
	ABVS & obj.AMask:    {0x1d, []argKind{bb}},
	ABCC & obj.AMask:    {0x1e, []argKind{bb}},
	ABCS & obj.AMask:    {0x1f, []argKind{bb}},
	ABLBS & obj.AMask:   {0xe8, []argKind{rl, bb}},
	ABLBC & obj.AMask:   {0xe9, []argKind{rl, bb}},
	ABBS & obj.AMask:    {0xe0, []argKind{rl, vb, bb}},
	ABBC & obj.AMask:    {0xe1, []argKind{rl, vb, bb}},
	ABBSS & obj.AMask:   {0xe2, []argKind{rl, vb, bb}},
	ABBCS & obj.AMask:   {0xe3, []argKind{rl, vb, bb}},
	ABBSC & obj.AMask:   {0xe4, []argKind{rl, vb, bb}},
	ABBCC & obj.AMask:   {0xe5, []argKind{rl, vb, bb}},
	ABBSSI & obj.AMask:  {0xe6, []argKind{rl, vb, bb}},
	ABBCCI & obj.AMask:  {0xe7, []argKind{rl, vb, bb}},
	AAOBLSS & obj.AMask: {0xf2, []argKind{rl, ml, bb}},
	AAOBLEQ & obj.AMask: {0xf3, []argKind{rl, ml, bb}},
	ASOBGEQ & obj.AMask: {0xf4, []argKind{ml, bb}},
	ASOBGTR & obj.AMask: {0xf5, []argKind{ml, bb}},
	AACBB & obj.AMask:   {0x9d, []argKind{rb, rb, mb, bw}},
	AACBW & obj.AMask:   {0x3d, []argKind{rw, rw, mw, bw}},
	AACBL & obj.AMask:   {0xf1, []argKind{rl, rl, ml, bw}},
	AADDB2 & obj.AMask:  {0x80, []argKind{rb, mb}},
	AADDB3 & obj.AMask:  {0x81, []argKind{rb, rb, wb}},
	ASUBB2 & obj.AMask:  {0x82, []argKind{rb, mb}},
	ASUBB3 & obj.AMask:  {0x83, []argKind{rb, rb, wb}},
	AMULB2 & obj.AMask:  {0x84, []argKind{rb, mb}},
	AMULB3 & obj.AMask:  {0x85, []argKind{rb, rb, wb}},
	ADIVB2 & obj.AMask:  {0x86, []argKind{rb, mb}},
	ADIVB3 & obj.AMask:  {0x87, []argKind{rb, rb, wb}},
	ABISB2 & obj.AMask:  {0x88, []argKind{rb, mb}},
	ABISB3 & obj.AMask:  {0x89, []argKind{rb, rb, wb}},
	ABICB2 & obj.AMask:  {0x8a, []argKind{rb, mb}},
	ABICB3 & obj.AMask:  {0x8b, []argKind{rb, rb, wb}},
	AXORB2 & obj.AMask:  {0x8c, []argKind{rb, mb}},
	AXORB3 & obj.AMask:  {0x8d, []argKind{rb, rb, wb}},
	AMNEGB & obj.AMask:  {0x8e, []argKind{rb, wb}},
	ACASEB & obj.AMask:  {0x8f, []argKind{rb, rb, rb}},
	AMOVB & obj.AMask:   {0x90, []argKind{rb, wb}},
	ACMPB & obj.AMask:   {0x91, []argKind{rb, rb}},
	AMCOMB & obj.AMask:  {0x92, []argKind{rb, wb}},
	ABITB & obj.AMask:   {0x93, []argKind{rb, rb}},
	ACLRB & obj.AMask:   {0x94, []argKind{wb}},
	ATSTB & obj.AMask:   {0x95, []argKind{rb}},
	AINCB & obj.AMask:   {0x96, []argKind{mb}},
	ADECB & obj.AMask:   {0x97, []argKind{mb}},
	AADDW2 & obj.AMask:  {0xa0, []argKind{rw, mw}},
	AADDW3 & obj.AMask:  {0xa1, []argKind{rw, rw, ww}},
	ASUBW2 & obj.AMask:  {0xa2, []argKind{rw, mw}},
	ASUBW3 & obj.AMask:  {0xa3, []argKind{rw, rw, ww}},
	AMULW2 & obj.AMask:  {0xa4, []argKind{rw, mw}},
	AMULW3 & obj.AMask:  {0xa5, []argKind{rw, rw, ww}},
	ADIVW2 & obj.AMask:  {0xa6, []argKind{rw, mw}},
	ADIVW3 & obj.AMask:  {0xa7, []argKind{rw, rw, ww}},
	ABISW2 & obj.AMask:  {0xa8, []argKind{rw, mw}},
	ABISW3 & obj.AMask:  {0xa9, []argKind{rw, rw, ww}},
	ABICW2 & obj.AMask:  {0xaa, []argKind{rw, mw}},
	ABICW3 & obj.AMask:  {0xab, []argKind{rw, rw, ww}},
	AXORW2 & obj.AMask:  {0xac, []argKind{rw, mw}},
	AXORW3 & obj.AMask:  {0xad, []argKind{rw, rw, ww}},
	AMNEGW & obj.AMask:  {0xae, []argKind{rw, ww}},
	ACASEW & obj.AMask:  {0xaf, []argKind{rw, rw, rw}},
	AMOVW & obj.AMask:   {0xb0, []argKind{rw, ww}},
	ACMPW & obj.AMask:   {0xb1, []argKind{rw, rw}},
	AMCOMW & obj.AMask:  {0xb2, []argKind{rw, ww}},
	ABITW & obj.AMask:   {0xb3, []argKind{rw, rw}},
	ACLRW & obj.AMask:   {0xb4, []argKind{ww}},
	ATSTW & obj.AMask:   {0xb5, []argKind{rw}},
	AINCW & obj.AMask:   {0xb6, []argKind{mw}},
	ADECW & obj.AMask:   {0xb7, []argKind{mw}},
	AADDL2 & obj.AMask:  {0xc0, []argKind{rl, ml}},
	AADDL3 & obj.AMask:  {0xc1, []argKind{rl, rl, wl}},
	ASUBL2 & obj.AMask:  {0xc2, []argKind{rl, ml}},
	ASUBL3 & obj.AMask:  {0xc3, []argKind{rl, rl, wl}},
	AMULL2 & obj.AMask:  {0xc4, []argKind{rl, ml}},
	AMULL3 & obj.AMask:  {0xc5, []argKind{rl, rl, wl}},
	ADIVL2 & obj.AMask:  {0xc6, []argKind{rl, ml}},
	ADIVL3 & obj.AMask:  {0xc7, []argKind{rl, rl, wl}},
	ABISL2 & obj.AMask:  {0xc8, []argKind{rl, ml}},
	ABISL3 & obj.AMask:  {0xc9, []argKind{rl, rl, wl}},
	ABICL2 & obj.AMask:  {0xca, []argKind{rl, ml}},
	ABICL3 & obj.AMask:  {0xcb, []argKind{rl, rl, wl}},
	AXORL2 & obj.AMask:  {0xcc, []argKind{rl, ml}},
	AXORL3 & obj.AMask:  {0xcd, []argKind{rl, rl, wl}},
	AMNEGL & obj.AMask:  {0xce, []argKind{rl, wl}},
	ACASEL & obj.AMask:  {0xcf, []argKind{rl, rl, rl}},
	AMOVL & obj.AMask:   {0xd0, []argKind{rl, wl}},
	ACMPL & obj.AMask:   {0xd1, []argKind{rl, rl}},
	AMCOML & obj.AMask:  {0xd2, []argKind{rl, wl}},
	ABITL & obj.AMask:   {0xd3, []argKind{rl, rl}},
	ACLRL & obj.AMask:   {0xd4, []argKind{wl}},
	ATSTL & obj.AMask:   {0xd5, []argKind{rl}},
	AINCL & obj.AMask:   {0xd6, []argKind{ml}},
	ADECL & obj.AMask:   {0xd7, []argKind{ml}},
	AMOVQ & obj.AMask:   {0x7d, []argKind{rq, wq}},
	ACLRQ & obj.AMask:   {0x7c, []argKind{wq}},
	AADWC & obj.AMask:   {0xd8, []argKind{rl, ml}},
	ASBWC & obj.AMask:   {0xd9, []argKind{rl, ml}},
	AADAWI & obj.AMask:  {0x58, []argKind{rw, mw}},
	AASHL & obj.AMask:   {0x78, []argKind{rb, rl, wl}},
	AASHQ & obj.AMask:   {0x79, []argKind{rb, rq, wq}},
	AROTL & obj.AMask:   {0x9c, []argKind{rb, rl, wl}},
	AEMUL & obj.AMask:   {0x7a, []argKind{rl, rl, rl, wq}},
	AEDIV & obj.AMask:   {0x7b, []argKind{rl, rq, wl, wl}},
	ACVTBL & obj.AMask:  {0x98, []argKind{rb, wl}},
	ACVTBW & obj.AMask:  {0x99, []argKind{rb, ww}},
	ACVTWL & obj.AMask:  {0x32, []argKind{rw, wl}},
	ACVTWB & obj.AMask:  {0x33, []argKind{rw, wb}},
	ACVTLB & obj.AMask:  {0xf6, []argKind{rl, wb}},
	ACVTLW & obj.AMask:  {0xf7, []argKind{rl, ww}},
	AMOVZBL & obj.AMask: {0x9a, []argKind{rb, wl}},
	AMOVZBW & obj.AMask: {0x9b, []argKind{rb, ww}},
	AMOVZWL & obj.AMask: {0x3c, []argKind{rw, wl}},
	AMOVAB & obj.AMask:  {0x9e, []argKind{ab, wl}},
	APUSHAB & obj.AMask: {0x9f, []argKind{ab}},
	AMOVAW & obj.AMask:  {0x3e, []argKind{aw, wl}},
	APUSHAW & obj.AMask: {0x3f, []argKind{aw}},
	AMOVAL & obj.AMask:  {0xde, []argKind{al, wl}},
	APUSHAL & obj.AMask: {0xdf, []argKind{al}},
	AMOVAQ & obj.AMask:  {0x7e, []argKind{aq, wl}},
	APUSHAQ & obj.AMask: {0x7f, []argKind{aq}},
	APUSHL & obj.AMask:  {0xdd, []argKind{rl}},
	APUSHR & obj.AMask:  {0xbb, []argKind{rw}},
	APOPR & obj.AMask:   {0xba, []argKind{rw}},
	AEXTV & obj.AMask:   {0xee, []argKind{rl, rb, vb, wl}},
	AEXTZV & obj.AMask:  {0xef, []argKind{rl, rb, vb, wl}},
	AINSV & obj.AMask:   {0xf0, []argKind{rl, rl, rb, vb}},
	ACMPV & obj.AMask:   {0xec, []argKind{rl, rb, vb, rl}},
	ACMPZV & obj.AMask:  {0xed, []argKind{rl, rb, vb, rl}},
	AFFS & obj.AMask:    {0xea, []argKind{rl, rb, vb, wl}},
	AFFC & obj.AMask:    {0xeb, []argKind{rl, rb, vb, wl}},
	AMOVC3 & obj.AMask:  {0x28, []argKind{rw, ab, ab}},
	AMOVC5 & obj.AMask:  {0x2c, []argKind{rw, ab, rb, rw, ab}},
	ACMPC3 & obj.AMask:  {0x29, []argKind{rw, ab, ab}},
	ACMPC5 & obj.AMask:  {0x2d, []argKind{rw, ab, rb, rw, ab}},
	ALOCC & obj.AMask:   {0x3a, []argKind{rb, rw, ab}},
	ASKPC & obj.AMask:   {0x3b, []argKind{rb, rw, ab}},
	ASCANC & obj.AMask:  {0x2a, []argKind{rw, ab, ab, rb}},
	ASPANC & obj.AMask:  {0x2b, []argKind{rw, ab, ab, rb}},
	AINDEX & obj.AMask:  {0x0a, []argKind{rl, rl, rl, rl, rl, wl}},
	AINSQUE & obj.AMask: {0x0e, []argKind{ab, ab}},
	AREMQUE & obj.AMask: {0x0f, []argKind{ab, wl}},
	AMOVPSL & obj.AMask: {0xdc, []argKind{wl}},
	ABISPSW & obj.AMask: {0xb8, []argKind{rw}},
	ABICPSW & obj.AMask: {0xb9, []argKind{rw}},
	ACALLG & obj.AMask:  {0xfa, []argKind{ab, ab}},
	ACALLS & obj.AMask:  {0xfb, []argKind{rl, ab}},
	ACHMK & obj.AMask:   {0xbc, []argKind{rw}},
	APROBER & obj.AMask: {0x0c, []argKind{rb, rw, ab}},
	APROBEW & obj.AMask: {0x0d, []argKind{rb, rw, ab}},
	AADDF2 & obj.AMask:  {0x40, []argKind{rf, mf}},
	AADDF3 & obj.AMask:  {0x41, []argKind{rf, rf, wf}},
	ASUBF2 & obj.AMask:  {0x42, []argKind{rf, mf}},
	ASUBF3 & obj.AMask:  {0x43, []argKind{rf, rf, wf}},
	AMULF2 & obj.AMask:  {0x44, []argKind{rf, mf}},
	AMULF3 & obj.AMask:  {0x45, []argKind{rf, rf, wf}},
	ADIVF2 & obj.AMask:  {0x46, []argKind{rf, mf}},
	ADIVF3 & obj.AMask:  {0x47, []argKind{rf, rf, wf}},
	ACVTFB & obj.AMask:  {0x48, []argKind{rf, wb}},
	ACVTFW & obj.AMask:  {0x49, []argKind{rf, ww}},
	ACVTFL & obj.AMask:  {0x4a, []argKind{rf, wl}},
	ACVTRFL & obj.AMask: {0x4b, []argKind{rf, wl}},
	ACVTBF & obj.AMask:  {0x4c, []argKind{rb, wf}},
	ACVTWF & obj.AMask:  {0x4d, []argKind{rw, wf}},
	ACVTLF & obj.AMask:  {0x4e, []argKind{rl, wf}},
	AMOVF & obj.AMask:   {0x50, []argKind{rf, wf}},
	ACMPF & obj.AMask:   {0x51, []argKind{rf, rf}},
	AMNEGF & obj.AMask:  {0x52, []argKind{rf, wf}},
	ATSTF & obj.AMask:   {0x53, []argKind{rf}},
	AADDG2 & obj.AMask:  {0x40fd, []argKind{rg, mg}},
	AADDG3 & obj.AMask:  {0x41fd, []argKind{rg, rg, wg}},
	ASUBG2 & obj.AMask:  {0x42fd, []argKind{rg, mg}},
	ASUBG3 & obj.AMask:  {0x43fd, []argKind{rg, rg, wg}},
	AMULG2 & obj.AMask:  {0x44fd, []argKind{rg, mg}},
	AMULG3 & obj.AMask:  {0x45fd, []argKind{rg, rg, wg}},
	ADIVG2 & obj.AMask:  {0x46fd, []argKind{rg, mg}},
	ADIVG3 & obj.AMask:  {0x47fd, []argKind{rg, rg, wg}},
	ACVTGB & obj.AMask:  {0x48fd, []argKind{rg, wb}},
	ACVTGW & obj.AMask:  {0x49fd, []argKind{rg, ww}},
	ACVTGL & obj.AMask:  {0x4afd, []argKind{rg, wl}},
	ACVTRGL & obj.AMask: {0x4bfd, []argKind{rg, wl}},
	ACVTBG & obj.AMask:  {0x4cfd, []argKind{rb, wg}},
	ACVTWG & obj.AMask:  {0x4dfd, []argKind{rw, wg}},
	ACVTLG & obj.AMask:  {0x4efd, []argKind{rl, wg}},
	AMOVG & obj.AMask:   {0x50fd, []argKind{rg, wg}},
	ACMPG & obj.AMask:   {0x51fd, []argKind{rg, rg}},
	AMNEGG & obj.AMask:  {0x52fd, []argKind{rg, wg}},
	ATSTG & obj.AMask:   {0x53fd, []argKind{rg}},
	ACVTGF & obj.AMask:  {0x33fd, []argKind{rg, wf}},
	ACVTFG & obj.AMask:  {0x99fd, []argKind{rf, wg}},
	ABPT & obj.AMask:    {0x03, nil},
	AHALT & obj.AMask:   {0x00, nil},
	ANOOP & obj.AMask:   {0x01, nil},
	AREI & obj.AMask:    {0x02, nil},
	ARETP & obj.AMask:   {0x04, nil},
	APOPL & obj.AMask:   {0xd0, []argKind{wl}},
	APUSHQ & obj.AMask:  {0x7d, []argKind{rq}},
	APOPQ & obj.AMask:   {0x7d, []argKind{wq}},
}
