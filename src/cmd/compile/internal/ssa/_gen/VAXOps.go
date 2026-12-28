// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import "strings"

// Notes:
//  - Integers are in the low part of a register. The upper part is junk.
//  - A bool is 0 or 1 in the low byte.
//  - Floating point is done in software, so there are no registers for it.
//  - Nearly every instruction sets the condition codes, also a move. N, Z and
//    V therefore last only until the next instruction, and the register
//    allocator may put a move anywhere. So
//     - comparisons that make a bool are one op with the instructions that
//       use the condition (SETL and so on),
//     - other comparisons are the last value of their block and used only by
//       its branch, see flagalloc.
//    Moves, also of constants and addresses, leave C alone. A carry can
//    therefore go from one value to another (ADDLcarry, ADWC). What changes C
//    has clobberFlags.
//  - AuxInt of a comparison is its condition, see ../vaxutil.go.

// Suffixes: L (longword) is 32 bits, W (word) 16 and B (byte) 8.

var regNamesVAX = []string{
	"R0",
	"R1",
	"R2",
	"R3",
	"R4",
	"R5",
	"R6",
	"R7",
	"R8",
	"R9",
	"R10",
	"g", // R11
	"R12",
	"R13",
	"SP",

	// If you add registers, update asyncPreempt in runtime.

	// pseudo-registers
	"SB",
}

func init() {
	num := map[string]int{}
	for i, name := range regNamesVAX {
		num[name] = i
	}
	buildReg := func(s string) regMask {
		m := regMask{}
		for _, r := range strings.Split(s, " ") {
			n, ok := num[r]
			if !ok {
				panic("register " + r + " not found")
			}
			m = m.addReg(uint(n))
		}
		return m
	}

	var (
		gp         = buildReg("R0 R1 R2 R3 R4 R5 R6 R7 R8 R9 R10 R12 R13")
		gpg        = gp.union(buildReg("g"))
		gpspg      = gpg.union(buildReg("SP"))
		gpspsbg    = gpspg.union(buildReg("SB"))
		r0         = buildReg("R0")
		r1         = buildReg("R1")
		callerSave = gpg // runtime.setg (and anything calling it) may clobber g

		// changed by MOVC3 and MOVC5
		stringRegs = buildReg("R0 R1 R2 R3 R4 R5")
		notPair    = gp.minus(r0.union(r1))
		none       = regMask{}
		gponly     = []regMask{gp}
	)

	var (
		gp01    = regInfo{outputs: gponly}
		gp11    = regInfo{inputs: []regMask{gpg}, outputs: gponly}
		gp11sp  = regInfo{inputs: []regMask{gpspg}, outputs: gponly}
		gp11sb  = regInfo{inputs: []regMask{gpspsbg}, outputs: gponly}
		gp21    = regInfo{inputs: []regMask{gpg, gpg}, outputs: gponly}
		gp21sp  = regInfo{inputs: []regMask{gpspg, gpg}, outputs: gponly}
		gp21idx = regInfo{inputs: []regMask{gpspsbg, gpg}, outputs: gponly}

		gp11carry      = regInfo{inputs: gponly, outputs: []regMask{gp, none}}
		gp21carry      = regInfo{inputs: []regMask{gp, gp}, outputs: []regMask{gp, none}}
		gp1carry1      = regInfo{inputs: gponly, outputs: gponly}
		gp2carry1      = regInfo{inputs: []regMask{gp, gp}, outputs: gponly}
		gp2carry1carry = regInfo{inputs: []regMask{gp, gp}, outputs: []regMask{gp, none}}

		gp2flags = regInfo{inputs: []regMask{gpspg, gpspg}}
		gp1flags = regInfo{inputs: []regMask{gpspg}}

		gpload       = regInfo{inputs: []regMask{gpspsbg, none}, outputs: gponly}
		gploadidx    = regInfo{inputs: []regMask{gpspsbg, gpg, none}, outputs: gponly}
		gpstore      = regInfo{inputs: []regMask{gpspsbg, gpspg, none}}
		gpstoreidx   = regInfo{inputs: []regMask{gpspsbg, gpg, gpspg, none}}
		gpstoreconst = regInfo{inputs: []regMask{gpspsbg, none}}

		// a quadword as the result: the low half in R0, the high one in R1
		gp2pair = regInfo{inputs: []regMask{notPair, notPair}, outputs: []regMask{r1, r0}}
		gpdivu  = regInfo{inputs: []regMask{r0, notPair}, outputs: []regMask{r0, r1}}
	)

	ops := []opData{
		// arithmetic
		{name: "ADDL", argLength: 2, reg: gp21sp, asm: "ADDL3", commutative: true, clobberFlags: true, earlyOk: true}, // arg0 + arg1
		{name: "ADDLconst", argLength: 1, reg: gp11sp, aux: "Int32", clobberFlags: true, earlyOk: true},               // arg0 + auxint
		{name: "SUBL", argLength: 2, reg: gp21, asm: "SUBL3", clobberFlags: true, earlyOk: true},                      // arg0 - arg1
		{name: "RSBLconst", argLength: 1, reg: gp11, asm: "SUBL3", aux: "Int32", clobberFlags: true, earlyOk: true},   // auxint - arg0
		{name: "MULL", argLength: 2, reg: gp21, asm: "MULL3", commutative: true, clobberFlags: true, earlyOk: true},   // arg0 * arg1
		{name: "MULLconst", argLength: 1, reg: gp11, asm: "MULL3", aux: "Int32", clobberFlags: true, earlyOk: true},   // arg0 * auxint
		{name: "NEGL", argLength: 1, reg: gp11, asm: "MNEGL", clobberFlags: true, earlyOk: true},                      // -arg0

		// 64 bits in two halves. ADWC and SBWC have two operands.
		{name: "ADDLcarry", argLength: 2, reg: gp21carry, typ: "(UInt32,Flags)", asm: "ADDL3", commutative: true, clobberFlags: true, earlyOk: true},                         // arg0 + arg1, returns <sum,carry>
		{name: "ADDLconstcarry", argLength: 1, reg: gp11carry, typ: "(UInt32,Flags)", asm: "ADDL3", aux: "Int32", clobberFlags: true, earlyOk: true},                         // arg0 + auxint, returns <sum,carry>
		{name: "ADWC", argLength: 3, reg: gp2carry1, asm: "ADWC", commutative: true, resultInArg0: true, clobberFlags: true, earlyOk: true},                                  // arg0 + arg1 + carry(arg2)
		{name: "ADWCconst", argLength: 2, reg: gp1carry1, asm: "ADWC", aux: "Int32", resultInArg0: true, clobberFlags: true, earlyOk: true},                                  // arg0 + auxint + carry(arg1)
		{name: "ADWCcarry", argLength: 3, reg: gp2carry1carry, typ: "(UInt32,Flags)", asm: "ADWC", commutative: true, resultInArg0: true, clobberFlags: true, earlyOk: true}, // arg0 + arg1 + carry(arg2), returns <sum,carry>
		{name: "SUBLcarry", argLength: 2, reg: gp21carry, typ: "(UInt32,Flags)", asm: "SUBL3", clobberFlags: true, earlyOk: true},                                            // arg0 - arg1, returns <difference,borrow>
		{name: "SUBLconstcarry", argLength: 1, reg: gp11carry, typ: "(UInt32,Flags)", asm: "SUBL3", aux: "Int32", clobberFlags: true, earlyOk: true},                         // arg0 - auxint, returns <difference,borrow>
		{name: "SBWC", argLength: 3, reg: gp2carry1, asm: "SBWC", resultInArg0: true, clobberFlags: true, earlyOk: true},                                                     // arg0 - arg1 - borrow(arg2)
		{name: "SBWCconst", argLength: 2, reg: gp1carry1, asm: "SBWC", aux: "Int32", resultInArg0: true, clobberFlags: true, earlyOk: true},                                  // arg0 - auxint - borrow(arg1)
		{name: "EMUL", argLength: 2, reg: gp2pair, typ: "(Int32,UInt32)", asm: "EMUL", commutative: true, clobberFlags: true, earlyOk: true},                                 // arg0 * arg1, signed, returns <high,low>
		{name: "EMULU", argLength: 2, reg: gp2pair, typ: "(UInt32,UInt32)", asm: "EMUL", commutative: true, clobberFlags: true, earlyOk: true},                               // arg0 * arg1, unsigned, returns <high,low>

		// The most negative number divided by -1 is itself, with remainder 0.
		{name: "DIVL", argLength: 2, reg: gp21, asm: "DIVL3", clobberFlags: true},                              // arg0 / arg1, signed
		{name: "MODL", argLength: 2, reg: gp21, resultNotInArgs: true, clobberFlags: true},                     // arg0 % arg1, signed
		{name: "DIVMODLU", argLength: 2, reg: gpdivu, typ: "(UInt32,UInt32)", asm: "EDIV", clobberFlags: true}, // arg0 / arg1 and arg0 % arg1, unsigned

		// logic. There is no AND, only BIC, which clears the bits of its mask.
		{name: "ANDL", argLength: 2, reg: gp21, asm: "BICL3", commutative: true, earlyOk: true}, // arg0 & arg1
		{name: "ANDLconst", argLength: 1, reg: gp11, asm: "BICL3", aux: "Int32", earlyOk: true}, // arg0 & auxint
		{name: "BICL", argLength: 2, reg: gp21, asm: "BICL3", earlyOk: true},                    // arg0 &^ arg1
		{name: "ORL", argLength: 2, reg: gp21, asm: "BISL3", commutative: true, earlyOk: true},  // arg0 | arg1
		{name: "ORLconst", argLength: 1, reg: gp11, asm: "BISL3", aux: "Int32", earlyOk: true},  // arg0 | auxint
		{name: "XORL", argLength: 2, reg: gp21, asm: "XORL3", commutative: true, earlyOk: true}, // arg0 ^ arg1
		{name: "XORLconst", argLength: 1, reg: gp11, asm: "XORL3", aux: "Int32", earlyOk: true}, // arg0 ^ auxint
		{name: "NOTL", argLength: 1, reg: gp11, asm: "MCOML", earlyOk: true},                    // ^arg0

		// Shifts by 0 to 31, and with any count as Go defines them (Lowered).
		{name: "SLLL", argLength: 2, reg: gp21, asm: "ASHL", clobberFlags: true, earlyOk: true},                         // arg0 << arg1
		{name: "SLLLconst", argLength: 1, reg: gp11, asm: "ASHL", aux: "Int32", clobberFlags: true, earlyOk: true},      // arg0 << auxint
		{name: "SRLL", argLength: 2, reg: gp21, asm: "EXTZV", resultNotInArgs: true, clobberFlags: true, earlyOk: true}, // arg0 >> arg1, unsigned
		{name: "SRLLconst", argLength: 1, reg: gp11, asm: "EXTZV", aux: "Int32", earlyOk: true},                         // arg0 >> auxint, unsigned
		{name: "SRAL", argLength: 2, reg: gp21, asm: "ASHL", resultNotInArgs: true, clobberFlags: true, earlyOk: true},  // arg0 >> arg1, signed
		{name: "SRALconst", argLength: 1, reg: gp11, asm: "ASHL", aux: "Int32", clobberFlags: true, earlyOk: true},      // arg0 >> auxint, signed
		{name: "LoweredSLLL", argLength: 2, reg: gp21, resultNotInArgs: true, clobberFlags: true, earlyOk: true},        // arg0 << arg1
		{name: "LoweredSRLL", argLength: 2, reg: gp21, resultNotInArgs: true, clobberFlags: true, earlyOk: true},        // arg0 >> arg1, unsigned
		{name: "LoweredSRAL", argLength: 2, reg: gp21, resultNotInArgs: true, clobberFlags: true, earlyOk: true},        // arg0 >> arg1, signed
		{name: "ROTL", argLength: 2, reg: gp21, asm: "ROTL", earlyOk: true},                                             // arg0 rotated left by arg1
		{name: "ROTLconst", argLength: 1, reg: gp11, asm: "ROTL", aux: "Int32", earlyOk: true},                          // arg0 rotated left by auxint
		// Bits auxint&31 and up of arg0, auxint>>5 of them (1 to 32), as a number,
		// see vaxField.
		{name: "EXTZV", argLength: 1, reg: gp11, asm: "EXTZV", aux: "Int32", earlyOk: true},
		{name: "EXTV", argLength: 1, reg: gp11, asm: "EXTV", aux: "Int32", earlyOk: true},                            // the same with sign
		{name: "LoweredZeromask", argLength: 1, reg: gp11, resultNotInArgs: true, clobberFlags: true, earlyOk: true}, // 0 if arg0 is 0, else -1
		{name: "FFSL", argLength: 1, reg: gp11, asm: "FFS", clobberFlags: true, earlyOk: true},                       // number of zeros below the lowest bit of arg0, 32 if it is 0

		// Comparisons that make a bool. AuxInt is the condition. That of the
		// const forms has the constant in the low half, see vaxCC.
		{name: "SETL", argLength: 2, reg: gp21, typ: "Bool", asm: "CMPL", aux: "Int64", resultNotInArgs: true, clobberFlags: true, earlyOk: true},
		{name: "SETW", argLength: 2, reg: gp21, typ: "Bool", asm: "CMPW", aux: "Int64", resultNotInArgs: true, clobberFlags: true, earlyOk: true},
		{name: "SETB", argLength: 2, reg: gp21, typ: "Bool", asm: "CMPB", aux: "Int64", resultNotInArgs: true, clobberFlags: true, earlyOk: true},
		{name: "SETBITL", argLength: 2, reg: gp21, typ: "Bool", asm: "BITL", aux: "Int64", commutative: true, resultNotInArgs: true, clobberFlags: true, earlyOk: true},
		{name: "SETLconst", argLength: 1, reg: gp11, typ: "Bool", asm: "CMPL", aux: "Int64", resultNotInArgs: true, clobberFlags: true, earlyOk: true},
		{name: "SETWconst", argLength: 1, reg: gp11, typ: "Bool", asm: "CMPW", aux: "Int64", resultNotInArgs: true, clobberFlags: true, earlyOk: true},
		{name: "SETBconst", argLength: 1, reg: gp11, typ: "Bool", asm: "CMPB", aux: "Int64", resultNotInArgs: true, clobberFlags: true, earlyOk: true},
		{name: "SETBITLconst", argLength: 1, reg: gp11, typ: "Bool", asm: "BITL", aux: "Int64", resultNotInArgs: true, clobberFlags: true, earlyOk: true},

		// Comparisons for the branch at the end of a block
		{name: "CMPL", argLength: 2, reg: gp2flags, asm: "CMPL", typ: "Flags"},                    // arg0 compared with arg1
		{name: "CMPW", argLength: 2, reg: gp2flags, asm: "CMPW", typ: "Flags"},                    // arg0 compared with arg1
		{name: "CMPB", argLength: 2, reg: gp2flags, asm: "CMPB", typ: "Flags"},                    // arg0 compared with arg1
		{name: "BITL", argLength: 2, reg: gp2flags, asm: "BITL", commutative: true, typ: "Flags"}, // arg0 & arg1 compared with 0
		{name: "CMPLconst", argLength: 1, reg: gp1flags, asm: "CMPL", typ: "Flags", aux: "Int32"}, // arg0 compared with auxint
		{name: "CMPWconst", argLength: 1, reg: gp1flags, asm: "CMPW", typ: "Flags", aux: "Int32"}, // arg0 compared with auxint
		{name: "CMPBconst", argLength: 1, reg: gp1flags, asm: "CMPB", typ: "Flags", aux: "Int32"}, // arg0 compared with auxint
		{name: "BITLconst", argLength: 1, reg: gp1flags, asm: "BITL", typ: "Flags", aux: "Int32"}, // arg0 & auxint compared with 0

		// extensions. The signed ones clear C.
		{name: "MOVBLSX", argLength: 1, reg: gp11, asm: "CVTBL", clobberFlags: true, earlyOk: true}, // int8 to int32
		{name: "MOVBLZX", argLength: 1, reg: gp11, asm: "MOVZBL", earlyOk: true},                    // uint8 to uint32
		{name: "MOVWLSX", argLength: 1, reg: gp11, asm: "CVTWL", clobberFlags: true, earlyOk: true}, // int16 to int32
		{name: "MOVWLZX", argLength: 1, reg: gp11, asm: "MOVZWL", earlyOk: true},                    // uint16 to uint32

		// constants and addresses
		{name: "MOVLconst", reg: gp01, asm: "MOVL", typ: "UInt32", aux: "Int32", rematerializeable: true, earlyOk: true},
		{name: "MOVAB", argLength: 1, reg: gp11sb, asm: "MOVAB", aux: "SymOff", rematerializeable: true, symEffect: "Addr", earlyOk: true}, // arg0 + auxint + aux
		{name: "MOVABidx", argLength: 2, reg: gp21idx, asm: "MOVAB", aux: "SymOff", symEffect: "Addr", earlyOk: true},                      // arg0 + arg1 + auxint + aux
		{name: "MOVAWidx", argLength: 2, reg: gp21idx, asm: "MOVAW", aux: "SymOff", symEffect: "Addr", earlyOk: true},                      // arg0 + 2*arg1 + auxint + aux
		{name: "MOVALidx", argLength: 2, reg: gp21idx, asm: "MOVAL", aux: "SymOff", symEffect: "Addr", earlyOk: true},                      // arg0 + 4*arg1 + auxint + aux
		{name: "MOVAQidx", argLength: 2, reg: gp21idx, asm: "MOVAQ", aux: "SymOff", symEffect: "Addr", earlyOk: true},                      // arg0 + 8*arg1 + auxint + aux

		// loads from arg0 + auxint + aux. arg1=mem.
		{name: "MOVBload", argLength: 2, reg: gpload, asm: "MOVZBL", aux: "SymOff", typ: "UInt8", faultOnNilArg0: true, symEffect: "Read", addrSinkArg0: true},
		{name: "MOVBLSXload", argLength: 2, reg: gpload, asm: "CVTBL", aux: "SymOff", typ: "Int32", clobberFlags: true, faultOnNilArg0: true, symEffect: "Read", addrSinkArg0: true},
		{name: "MOVWload", argLength: 2, reg: gpload, asm: "MOVZWL", aux: "SymOff", typ: "UInt16", faultOnNilArg0: true, symEffect: "Read", addrSinkArg0: true},
		{name: "MOVWLSXload", argLength: 2, reg: gpload, asm: "CVTWL", aux: "SymOff", typ: "Int32", clobberFlags: true, faultOnNilArg0: true, symEffect: "Read", addrSinkArg0: true},
		{name: "MOVLload", argLength: 2, reg: gpload, asm: "MOVL", aux: "SymOff", typ: "UInt32", faultOnNilArg0: true, symEffect: "Read", addrSinkArg0: true},
		// loads from arg0 + arg1 times the size + auxint + aux. arg2=mem.
		{name: "MOVBloadidx", argLength: 3, reg: gploadidx, asm: "MOVZBL", aux: "SymOff", typ: "UInt8", symEffect: "Read", addrSinkArg0: true},
		{name: "MOVWloadidx", argLength: 3, reg: gploadidx, asm: "MOVZWL", aux: "SymOff", typ: "UInt16", symEffect: "Read", addrSinkArg0: true},
		{name: "MOVLloadidx", argLength: 3, reg: gploadidx, asm: "MOVL", aux: "SymOff", typ: "UInt32", symEffect: "Read", addrSinkArg0: true},

		// stores of arg1 to arg0 + auxint + aux. arg2=mem.
		{name: "MOVBstore", argLength: 3, reg: gpstore, asm: "MOVB", aux: "SymOff", typ: "Mem", faultOnNilArg0: true, symEffect: "Write", addrSinkArg0: true},
		{name: "MOVWstore", argLength: 3, reg: gpstore, asm: "MOVW", aux: "SymOff", typ: "Mem", faultOnNilArg0: true, symEffect: "Write", addrSinkArg0: true},
		{name: "MOVLstore", argLength: 3, reg: gpstore, asm: "MOVL", aux: "SymOff", typ: "Mem", faultOnNilArg0: true, symEffect: "Write", addrSinkArg0: true},
		// stores of arg2 to arg0 + arg1 times the size + auxint + aux. arg3=mem.
		{name: "MOVBstoreidx", argLength: 4, reg: gpstoreidx, asm: "MOVB", aux: "SymOff", typ: "Mem", symEffect: "Write", addrSinkArg0: true},
		{name: "MOVWstoreidx", argLength: 4, reg: gpstoreidx, asm: "MOVW", aux: "SymOff", typ: "Mem", symEffect: "Write", addrSinkArg0: true},
		{name: "MOVLstoreidx", argLength: 4, reg: gpstoreidx, asm: "MOVL", aux: "SymOff", typ: "Mem", symEffect: "Write", addrSinkArg0: true},
		// stores of ValAndOff(AuxInt).Val() to arg0 + ValAndOff(AuxInt).Off() + aux. arg1=mem.
		{name: "MOVBstoreconst", argLength: 2, reg: gpstoreconst, asm: "MOVB", aux: "SymValAndOff", typ: "Mem", faultOnNilArg0: true, symEffect: "Write", addrSinkArg0: true},
		{name: "MOVWstoreconst", argLength: 2, reg: gpstoreconst, asm: "MOVW", aux: "SymValAndOff", typ: "Mem", faultOnNilArg0: true, symEffect: "Write", addrSinkArg0: true},
		{name: "MOVLstoreconst", argLength: 2, reg: gpstoreconst, asm: "MOVL", aux: "SymValAndOff", typ: "Mem", faultOnNilArg0: true, symEffect: "Write", addrSinkArg0: true},

		// Zero auxint bytes at arg0, or move them from arg1 to arg0; mem is the
		// last argument. A few CLRQ or MOVQ from memory to memory for small
		// sizes, MOVC5 or MOVC3 for others, in a loop above 65535 bytes.
		// These may copy backwards, so a nil arg1 need not fault near address 0.
		{name: "ZeroQ", argLength: 2, reg: regInfo{inputs: []regMask{gpspg}}, aux: "Int64", typ: "Mem", faultOnNilArg0: true},
		{name: "MoveQ", argLength: 3, reg: regInfo{inputs: []regMask{gpspg, gpspg}}, aux: "Int64", typ: "Mem", faultOnNilArg0: true, faultOnNilArg1: true},
		{name: "ZeroC", argLength: 2, reg: regInfo{inputs: []regMask{gp}, clobbers: stringRegs}, aux: "Int64", typ: "Mem", clobberFlags: true, faultOnNilArg0: true},
		{name: "MoveC", argLength: 3, reg: regInfo{inputs: []regMask{gp, gp}, clobbers: stringRegs}, aux: "Int64", typ: "Mem", clobberFlags: true, faultOnNilArg0: true},
		{name: "ZeroLoop", argLength: 2, reg: regInfo{inputs: []regMask{gp}, clobbers: stringRegs.union(buildReg("R6"))}, aux: "Int64", typ: "Mem", clobberFlags: true, faultOnNilArg0: true},
		{name: "MoveLoop", argLength: 3, reg: regInfo{inputs: []regMask{gp, gp}, clobbers: stringRegs.union(buildReg("R6"))}, aux: "Int64", typ: "Mem", clobberFlags: true, faultOnNilArg0: true},

		// calls
		{name: "CALLstatic", argLength: 1, reg: regInfo{clobbers: callerSave}, aux: "CallOff", clobberFlags: true, call: true},                                                 // call static function aux.(*obj.LSym).  arg0=mem, auxint=argsize, returns mem
		{name: "CALLtail", argLength: 1, reg: regInfo{clobbers: callerSave}, aux: "CallOff", clobberFlags: true, call: true, tailCall: true},                                   // tail call static function aux.(*obj.LSym).  arg0=mem, auxint=argsize, returns mem
		{name: "CALLtailinter", argLength: 2, reg: regInfo{inputs: []regMask{gp}, clobbers: callerSave}, aux: "CallOff", clobberFlags: true, call: true, tailCall: true},       // tail call fn by pointer.  arg0=codeptr, arg1=mem, auxint=argsize, returns mem
		{name: "CALLclosure", argLength: 3, reg: regInfo{inputs: []regMask{gpg, buildReg("R10"), none}, clobbers: callerSave}, aux: "CallOff", clobberFlags: true, call: true}, // call function via closure.  arg0=codeptr, arg1=closure, arg2=mem, auxint=argsize, returns mem
		{name: "CALLinter", argLength: 2, reg: regInfo{inputs: []regMask{gp}, clobbers: callerSave}, aux: "CallOff", clobberFlags: true, call: true},                           // call fn by pointer.  arg0=codeptr, arg1=mem, auxint=argsize, returns mem

		// pseudo-ops
		{name: "LoweredNilCheck", argLength: 2, reg: regInfo{inputs: []regMask{gpspg}}, clobberFlags: true, nilCheck: true, faultOnNilArg0: true}, // panic if arg0 is nil.  arg1=mem.
		// Scheduler ensures LoweredGetClosurePtr occurs only in entry block,
		// and sorts it to the very beginning of the block to prevent other
		// use of R10 (the closure pointer)
		{name: "LoweredGetClosurePtr", reg: regInfo{outputs: []regMask{buildReg("R10")}}, zeroWidth: true},
		{name: "LoweredGetCallerPC", reg: gp01, rematerializeable: true},               // the return address of the current function
		{name: "LoweredGetCallerSP", argLength: 1, reg: gp01, rematerializeable: true}, // the SP of the caller of the current function. arg0=mem.

		// LoweredWB invokes runtime.gcWriteBarrier. arg0=mem, auxint=# of buffer entries needed
		// It saves all registers but R9, where it returns a pointer to the buffer.
		{name: "LoweredWB", argLength: 1, reg: regInfo{clobbers: callerSave.minus(gpg), outputs: []regMask{buildReg("R9")}}, clobberFlags: true, aux: "Int64"},

		// Two values that caused a bounds check to fail, in registers (R) or
		// constants (C). See genericOps.go for the code in AuxInt.
		{name: "LoweredPanicBoundsRR", argLength: 3, aux: "Int64", reg: regInfo{inputs: []regMask{gp, gp}}, typ: "Mem", call: true},    // arg0=x, arg1=y, arg2=mem, returns memory.
		{name: "LoweredPanicBoundsRC", argLength: 2, aux: "PanicBoundsC", reg: regInfo{inputs: []regMask{gp}}, typ: "Mem", call: true}, // arg0=x, arg1=mem, returns memory.
		{name: "LoweredPanicBoundsCR", argLength: 2, aux: "PanicBoundsC", reg: regInfo{inputs: []regMask{gp}}, typ: "Mem", call: true}, // arg0=y, arg1=mem, returns memory.
		{name: "LoweredPanicBoundsCC", argLength: 1, aux: "PanicBoundsCC", reg: regInfo{}, typ: "Mem", call: true},                     // arg0=mem, returns memory.
		// The same for a value x of 64 bits
		{name: "LoweredPanicExtendRR", argLength: 4, aux: "Int64", reg: regInfo{inputs: []regMask{buildReg("R0 R1 R2 R3"), buildReg("R0 R1 R2 R3"), gp}}, typ: "Mem", call: true},    // arg0=x_hi, arg1=x_lo, arg2=y, arg3=mem, returns memory.
		{name: "LoweredPanicExtendRC", argLength: 3, aux: "PanicBoundsC", reg: regInfo{inputs: []regMask{buildReg("R0 R1 R2 R3"), buildReg("R0 R1 R2 R3")}}, typ: "Mem", call: true}, // arg0=x_hi, arg1=x_lo, arg2=mem, returns memory.
	}

	blocks := []blockData{
		{name: "BR", controls: 1, aux: "Int64"}, // the condition AuxInt is true for the flags
		{name: "BLBS", controls: 1},             // bit 0 is set
	}

	archs = append(archs, arch{
		name:            "VAX",
		pkg:             "cmd/internal/obj/vax",
		genfile:         "../../vax/ssa.go",
		ops:             ops,
		blocks:          blocks,
		regnames:        regNamesVAX,
		gpregmask:       gp,
		framepointerreg: -1, // not used
		linkreg:         -1, // not used
	})
}
