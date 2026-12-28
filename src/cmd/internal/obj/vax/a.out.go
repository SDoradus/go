// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package vax

import "cmd/internal/obj"

//go:generate go run ../stringer.go -i $GOFILE -o anames.go -p vax

// The sixteen registers of the processor. R12 is the argument pointer and
// R13 the frame pointer of the procedure calls CALLS and CALLG. Go does not
// use those, so both are ordinary registers here.
const (
	REG_R0 = obj.RBaseVAX + iota
	REG_R1
	REG_R2
	REG_R3
	REG_R4
	REG_R5
	REG_R6
	REG_R7
	REG_R8
	REG_R9
	REG_R10
	REG_R11
	REG_R12
	REG_R13
	REG_SP
	REG_PC

	REG_LAST = REG_PC

	// MOVC3, MOVC5 and the other string instructions change R0 to R5, so
	// registers with a fixed meaning are above them.
	REGTMP  = REG_R9  // free at the entry of a function
	REGCTXT = REG_R10 // context of a closure
	REGG    = REG_R11 // g
	REGSP   = REG_SP
)

// VAXDWARFRegisters maps registers to their DWARF numbers.
var VAXDWARFRegisters = map[int16]int16{
	REG_R0:  0,
	REG_R1:  1,
	REG_R2:  2,
	REG_R3:  3,
	REG_R4:  4,
	REG_R5:  5,
	REG_R6:  6,
	REG_R7:  7,
	REG_R8:  8,
	REG_R9:  9,
	REG_R10: 10,
	REG_R11: 11,
	REG_R12: 12,
	REG_R13: 13,
	REG_SP:  14,
	REG_PC:  15,
}

// The instructions, by DEC's names, with these exceptions: JSB, BSBB and
// BSBW are CALL, JMP, BRB and BRW are JMP, and RSB is RET. RETP is DEC's
// RET, the return from a procedure that was called with CALLS or CALLG.
const (
	ABNEQ = obj.ABaseVAX + obj.A_ARCHSPECIFIC + iota
	ABEQL
	ABGTR
	ABLEQ
	ABGEQ
	ABLSS
	ABGTRU
	ABLEQU
	ABVC
	ABVS
	ABCC
	ABCS
	ABLBS
	ABLBC
	ABBS
	ABBC
	ABBSS
	ABBCS
	ABBSC
	ABBCC
	ABBSSI
	ABBCCI
	AAOBLSS
	AAOBLEQ
	ASOBGEQ
	ASOBGTR
	AACBB
	AACBW
	AACBL
	AADDB2
	AADDB3
	ASUBB2
	ASUBB3
	AMULB2
	AMULB3
	ADIVB2
	ADIVB3
	ABISB2
	ABISB3
	ABICB2
	ABICB3
	AXORB2
	AXORB3
	AMNEGB
	ACASEB
	AMOVB
	ACMPB
	AMCOMB
	ABITB
	ACLRB
	ATSTB
	AINCB
	ADECB
	AADDW2
	AADDW3
	ASUBW2
	ASUBW3
	AMULW2
	AMULW3
	ADIVW2
	ADIVW3
	ABISW2
	ABISW3
	ABICW2
	ABICW3
	AXORW2
	AXORW3
	AMNEGW
	ACASEW
	AMOVW
	ACMPW
	AMCOMW
	ABITW
	ACLRW
	ATSTW
	AINCW
	ADECW
	AADDL2
	AADDL3
	ASUBL2
	ASUBL3
	AMULL2
	AMULL3
	ADIVL2
	ADIVL3
	ABISL2
	ABISL3
	ABICL2
	ABICL3
	AXORL2
	AXORL3
	AMNEGL
	ACASEL
	AMOVL
	ACMPL
	AMCOML
	ABITL
	ACLRL
	ATSTL
	AINCL
	ADECL
	AMOVQ
	ACLRQ
	AADWC
	ASBWC
	AADAWI
	AASHL
	AASHQ
	AROTL
	AEMUL
	AEDIV
	ACVTBL
	ACVTBW
	ACVTWL
	ACVTWB
	ACVTLB
	ACVTLW
	AMOVZBL
	AMOVZBW
	AMOVZWL
	AMOVAB
	APUSHAB
	AMOVAW
	APUSHAW
	AMOVAL
	APUSHAL
	AMOVAQ
	APUSHAQ
	APUSHL
	APUSHR
	APOPR
	AEXTV
	AEXTZV
	AINSV
	ACMPV
	ACMPZV
	AFFS
	AFFC
	AMOVC3
	AMOVC5
	ACMPC3
	ACMPC5
	ALOCC
	ASKPC
	ASCANC
	ASPANC
	AINDEX
	AINSQUE
	AREMQUE
	AMOVPSL
	ABISPSW
	ABICPSW
	ACALLG
	ACALLS
	ACHMK
	APROBER
	APROBEW
	AADDF2
	AADDF3
	ASUBF2
	ASUBF3
	AMULF2
	AMULF3
	ADIVF2
	ADIVF3
	ACVTFB
	ACVTFW
	ACVTFL
	ACVTRFL
	ACVTBF
	ACVTWF
	ACVTLF
	AMOVF
	ACMPF
	AMNEGF
	ATSTF
	AADDG2
	AADDG3
	ASUBG2
	ASUBG3
	AMULG2
	AMULG3
	ADIVG2
	ADIVG3
	ACVTGB
	ACVTGW
	ACVTGL
	ACVTRGL
	ACVTBG
	ACVTWG
	ACVTLG
	AMOVG
	ACMPG
	AMNEGG
	ATSTG
	ACVTGF
	ACVTFG
	ABPT
	AHALT
	ANOOP // NOP; the name NOP belongs to obj.ANOP
	AREI
	ARETP  // DEC's RET
	APOPL  // MOVL (SP)+, x
	APUSHQ // MOVQ x, -(SP)
	APOPQ  // MOVQ (SP)+, x
	ABYTE  // one byte of data
	AWORD  // two bytes of data
	ALONG  // four bytes of data
	ALAST
)
