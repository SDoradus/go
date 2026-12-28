// Code generated from _gen/VAX.rules using 'go generate'; DO NOT EDIT.

package ssa

import "cmd/compile/internal/types"

func rewriteValueVAX(v *Value) bool {
	switch v.Op {
	case OpAdd16:
		v.Op = OpVAXADDL
		return true
	case OpAdd32:
		v.Op = OpVAXADDL
		return true
	case OpAdd32carry:
		v.Op = OpVAXADDLcarry
		return true
	case OpAdd32carrywithcarry:
		v.Op = OpVAXADWCcarry
		return true
	case OpAdd32withcarry:
		v.Op = OpVAXADWC
		return true
	case OpAdd8:
		v.Op = OpVAXADDL
		return true
	case OpAddPtr:
		v.Op = OpVAXADDL
		return true
	case OpAddr:
		return rewriteValueVAX_OpAddr(v)
	case OpAnd16:
		v.Op = OpVAXANDL
		return true
	case OpAnd32:
		v.Op = OpVAXANDL
		return true
	case OpAnd8:
		v.Op = OpVAXANDL
		return true
	case OpAndB:
		v.Op = OpVAXANDL
		return true
	case OpAvg32u:
		return rewriteValueVAX_OpAvg32u(v)
	case OpBswap16:
		return rewriteValueVAX_OpBswap16(v)
	case OpBswap32:
		return rewriteValueVAX_OpBswap32(v)
	case OpClosureCall:
		v.Op = OpVAXCALLclosure
		return true
	case OpCom16:
		v.Op = OpVAXNOTL
		return true
	case OpCom32:
		v.Op = OpVAXNOTL
		return true
	case OpCom8:
		v.Op = OpVAXNOTL
		return true
	case OpConst16:
		return rewriteValueVAX_OpConst16(v)
	case OpConst32:
		v.Op = OpVAXMOVLconst
		return true
	case OpConst8:
		return rewriteValueVAX_OpConst8(v)
	case OpConstBool:
		return rewriteValueVAX_OpConstBool(v)
	case OpConstNil:
		return rewriteValueVAX_OpConstNil(v)
	case OpCtz16:
		return rewriteValueVAX_OpCtz16(v)
	case OpCtz16NonZero:
		v.Op = OpVAXFFSL
		return true
	case OpCtz32:
		v.Op = OpVAXFFSL
		return true
	case OpCtz32NonZero:
		v.Op = OpVAXFFSL
		return true
	case OpCtz8:
		return rewriteValueVAX_OpCtz8(v)
	case OpCtz8NonZero:
		v.Op = OpVAXFFSL
		return true
	case OpCvtBoolToUint8:
		v.Op = OpCopy
		return true
	case OpDiv16:
		return rewriteValueVAX_OpDiv16(v)
	case OpDiv16u:
		return rewriteValueVAX_OpDiv16u(v)
	case OpDiv32:
		return rewriteValueVAX_OpDiv32(v)
	case OpDiv32u:
		return rewriteValueVAX_OpDiv32u(v)
	case OpDiv8:
		return rewriteValueVAX_OpDiv8(v)
	case OpDiv8u:
		return rewriteValueVAX_OpDiv8u(v)
	case OpEq16:
		return rewriteValueVAX_OpEq16(v)
	case OpEq32:
		return rewriteValueVAX_OpEq32(v)
	case OpEq8:
		return rewriteValueVAX_OpEq8(v)
	case OpEqB:
		return rewriteValueVAX_OpEqB(v)
	case OpEqPtr:
		return rewriteValueVAX_OpEqPtr(v)
	case OpGetCallerPC:
		v.Op = OpVAXLoweredGetCallerPC
		return true
	case OpGetCallerSP:
		v.Op = OpVAXLoweredGetCallerSP
		return true
	case OpGetClosurePtr:
		v.Op = OpVAXLoweredGetClosurePtr
		return true
	case OpHmul32:
		return rewriteValueVAX_OpHmul32(v)
	case OpHmul32u:
		return rewriteValueVAX_OpHmul32u(v)
	case OpInterCall:
		v.Op = OpVAXCALLinter
		return true
	case OpIsInBounds:
		return rewriteValueVAX_OpIsInBounds(v)
	case OpIsNonNil:
		return rewriteValueVAX_OpIsNonNil(v)
	case OpIsSliceInBounds:
		return rewriteValueVAX_OpIsSliceInBounds(v)
	case OpLeq16:
		return rewriteValueVAX_OpLeq16(v)
	case OpLeq16U:
		return rewriteValueVAX_OpLeq16U(v)
	case OpLeq32:
		return rewriteValueVAX_OpLeq32(v)
	case OpLeq32U:
		return rewriteValueVAX_OpLeq32U(v)
	case OpLeq8:
		return rewriteValueVAX_OpLeq8(v)
	case OpLeq8U:
		return rewriteValueVAX_OpLeq8U(v)
	case OpLess16:
		return rewriteValueVAX_OpLess16(v)
	case OpLess16U:
		return rewriteValueVAX_OpLess16U(v)
	case OpLess32:
		return rewriteValueVAX_OpLess32(v)
	case OpLess32U:
		return rewriteValueVAX_OpLess32U(v)
	case OpLess8:
		return rewriteValueVAX_OpLess8(v)
	case OpLess8U:
		return rewriteValueVAX_OpLess8U(v)
	case OpLoad:
		return rewriteValueVAX_OpLoad(v)
	case OpLocalAddr:
		return rewriteValueVAX_OpLocalAddr(v)
	case OpLsh16x16:
		return rewriteValueVAX_OpLsh16x16(v)
	case OpLsh16x32:
		return rewriteValueVAX_OpLsh16x32(v)
	case OpLsh16x64:
		return rewriteValueVAX_OpLsh16x64(v)
	case OpLsh16x8:
		return rewriteValueVAX_OpLsh16x8(v)
	case OpLsh32x16:
		return rewriteValueVAX_OpLsh32x16(v)
	case OpLsh32x32:
		return rewriteValueVAX_OpLsh32x32(v)
	case OpLsh32x64:
		return rewriteValueVAX_OpLsh32x64(v)
	case OpLsh32x8:
		return rewriteValueVAX_OpLsh32x8(v)
	case OpLsh8x16:
		return rewriteValueVAX_OpLsh8x16(v)
	case OpLsh8x32:
		return rewriteValueVAX_OpLsh8x32(v)
	case OpLsh8x64:
		return rewriteValueVAX_OpLsh8x64(v)
	case OpLsh8x8:
		return rewriteValueVAX_OpLsh8x8(v)
	case OpMod16:
		return rewriteValueVAX_OpMod16(v)
	case OpMod16u:
		return rewriteValueVAX_OpMod16u(v)
	case OpMod32:
		return rewriteValueVAX_OpMod32(v)
	case OpMod32u:
		return rewriteValueVAX_OpMod32u(v)
	case OpMod8:
		return rewriteValueVAX_OpMod8(v)
	case OpMod8u:
		return rewriteValueVAX_OpMod8u(v)
	case OpMove:
		return rewriteValueVAX_OpMove(v)
	case OpMul16:
		v.Op = OpVAXMULL
		return true
	case OpMul32:
		v.Op = OpVAXMULL
		return true
	case OpMul32uhilo:
		v.Op = OpVAXEMULU
		return true
	case OpMul8:
		v.Op = OpVAXMULL
		return true
	case OpNeg16:
		v.Op = OpVAXNEGL
		return true
	case OpNeg32:
		v.Op = OpVAXNEGL
		return true
	case OpNeg8:
		v.Op = OpVAXNEGL
		return true
	case OpNeq16:
		return rewriteValueVAX_OpNeq16(v)
	case OpNeq32:
		return rewriteValueVAX_OpNeq32(v)
	case OpNeq8:
		return rewriteValueVAX_OpNeq8(v)
	case OpNeqB:
		v.Op = OpVAXXORL
		return true
	case OpNeqPtr:
		return rewriteValueVAX_OpNeqPtr(v)
	case OpNilCheck:
		v.Op = OpVAXLoweredNilCheck
		return true
	case OpNot:
		return rewriteValueVAX_OpNot(v)
	case OpOffPtr:
		return rewriteValueVAX_OpOffPtr(v)
	case OpOr16:
		v.Op = OpVAXORL
		return true
	case OpOr32:
		v.Op = OpVAXORL
		return true
	case OpOr8:
		v.Op = OpVAXORL
		return true
	case OpOrB:
		v.Op = OpVAXORL
		return true
	case OpPanicBounds:
		v.Op = OpVAXLoweredPanicBoundsRR
		return true
	case OpPanicExtend:
		v.Op = OpVAXLoweredPanicExtendRR
		return true
	case OpRotateLeft16:
		return rewriteValueVAX_OpRotateLeft16(v)
	case OpRotateLeft32:
		v.Op = OpVAXROTL
		return true
	case OpRotateLeft8:
		return rewriteValueVAX_OpRotateLeft8(v)
	case OpRsh16Ux16:
		return rewriteValueVAX_OpRsh16Ux16(v)
	case OpRsh16Ux32:
		return rewriteValueVAX_OpRsh16Ux32(v)
	case OpRsh16Ux64:
		return rewriteValueVAX_OpRsh16Ux64(v)
	case OpRsh16Ux8:
		return rewriteValueVAX_OpRsh16Ux8(v)
	case OpRsh16x16:
		return rewriteValueVAX_OpRsh16x16(v)
	case OpRsh16x32:
		return rewriteValueVAX_OpRsh16x32(v)
	case OpRsh16x64:
		return rewriteValueVAX_OpRsh16x64(v)
	case OpRsh16x8:
		return rewriteValueVAX_OpRsh16x8(v)
	case OpRsh32Ux16:
		return rewriteValueVAX_OpRsh32Ux16(v)
	case OpRsh32Ux32:
		return rewriteValueVAX_OpRsh32Ux32(v)
	case OpRsh32Ux64:
		return rewriteValueVAX_OpRsh32Ux64(v)
	case OpRsh32Ux8:
		return rewriteValueVAX_OpRsh32Ux8(v)
	case OpRsh32x16:
		return rewriteValueVAX_OpRsh32x16(v)
	case OpRsh32x32:
		return rewriteValueVAX_OpRsh32x32(v)
	case OpRsh32x64:
		return rewriteValueVAX_OpRsh32x64(v)
	case OpRsh32x8:
		return rewriteValueVAX_OpRsh32x8(v)
	case OpRsh8Ux16:
		return rewriteValueVAX_OpRsh8Ux16(v)
	case OpRsh8Ux32:
		return rewriteValueVAX_OpRsh8Ux32(v)
	case OpRsh8Ux64:
		return rewriteValueVAX_OpRsh8Ux64(v)
	case OpRsh8Ux8:
		return rewriteValueVAX_OpRsh8Ux8(v)
	case OpRsh8x16:
		return rewriteValueVAX_OpRsh8x16(v)
	case OpRsh8x32:
		return rewriteValueVAX_OpRsh8x32(v)
	case OpRsh8x64:
		return rewriteValueVAX_OpRsh8x64(v)
	case OpRsh8x8:
		return rewriteValueVAX_OpRsh8x8(v)
	case OpSelect0:
		return rewriteValueVAX_OpSelect0(v)
	case OpSelect1:
		return rewriteValueVAX_OpSelect1(v)
	case OpSignExt16to32:
		v.Op = OpVAXMOVWLSX
		return true
	case OpSignExt8to16:
		v.Op = OpVAXMOVBLSX
		return true
	case OpSignExt8to32:
		v.Op = OpVAXMOVBLSX
		return true
	case OpSignmask:
		return rewriteValueVAX_OpSignmask(v)
	case OpSlicemask:
		return rewriteValueVAX_OpSlicemask(v)
	case OpStaticCall:
		v.Op = OpVAXCALLstatic
		return true
	case OpStore:
		return rewriteValueVAX_OpStore(v)
	case OpSub16:
		v.Op = OpVAXSUBL
		return true
	case OpSub32:
		v.Op = OpVAXSUBL
		return true
	case OpSub32carry:
		v.Op = OpVAXSUBLcarry
		return true
	case OpSub32withcarry:
		v.Op = OpVAXSBWC
		return true
	case OpSub8:
		v.Op = OpVAXSUBL
		return true
	case OpSubPtr:
		v.Op = OpVAXSUBL
		return true
	case OpTailCall:
		v.Op = OpVAXCALLtail
		return true
	case OpTailCallInter:
		v.Op = OpVAXCALLtailinter
		return true
	case OpTrunc16to8:
		v.Op = OpCopy
		return true
	case OpTrunc32to16:
		v.Op = OpCopy
		return true
	case OpTrunc32to8:
		v.Op = OpCopy
		return true
	case OpVAXADDL:
		return rewriteValueVAX_OpVAXADDL(v)
	case OpVAXADDLcarry:
		return rewriteValueVAX_OpVAXADDLcarry(v)
	case OpVAXADDLconst:
		return rewriteValueVAX_OpVAXADDLconst(v)
	case OpVAXADWC:
		return rewriteValueVAX_OpVAXADWC(v)
	case OpVAXANDL:
		return rewriteValueVAX_OpVAXANDL(v)
	case OpVAXANDLconst:
		return rewriteValueVAX_OpVAXANDLconst(v)
	case OpVAXBICL:
		return rewriteValueVAX_OpVAXBICL(v)
	case OpVAXBITL:
		return rewriteValueVAX_OpVAXBITL(v)
	case OpVAXCMPB:
		return rewriteValueVAX_OpVAXCMPB(v)
	case OpVAXCMPL:
		return rewriteValueVAX_OpVAXCMPL(v)
	case OpVAXCMPW:
		return rewriteValueVAX_OpVAXCMPW(v)
	case OpVAXDIVL:
		return rewriteValueVAX_OpVAXDIVL(v)
	case OpVAXEXTV:
		return rewriteValueVAX_OpVAXEXTV(v)
	case OpVAXEXTZV:
		return rewriteValueVAX_OpVAXEXTZV(v)
	case OpVAXFFSL:
		return rewriteValueVAX_OpVAXFFSL(v)
	case OpVAXLoweredPanicBoundsRC:
		return rewriteValueVAX_OpVAXLoweredPanicBoundsRC(v)
	case OpVAXLoweredPanicBoundsRR:
		return rewriteValueVAX_OpVAXLoweredPanicBoundsRR(v)
	case OpVAXLoweredPanicExtendRC:
		return rewriteValueVAX_OpVAXLoweredPanicExtendRC(v)
	case OpVAXLoweredPanicExtendRR:
		return rewriteValueVAX_OpVAXLoweredPanicExtendRR(v)
	case OpVAXLoweredSLLL:
		return rewriteValueVAX_OpVAXLoweredSLLL(v)
	case OpVAXLoweredSRAL:
		return rewriteValueVAX_OpVAXLoweredSRAL(v)
	case OpVAXLoweredSRLL:
		return rewriteValueVAX_OpVAXLoweredSRLL(v)
	case OpVAXLoweredZeromask:
		return rewriteValueVAX_OpVAXLoweredZeromask(v)
	case OpVAXMODL:
		return rewriteValueVAX_OpVAXMODL(v)
	case OpVAXMOVAB:
		return rewriteValueVAX_OpVAXMOVAB(v)
	case OpVAXMOVABidx:
		return rewriteValueVAX_OpVAXMOVABidx(v)
	case OpVAXMOVALidx:
		return rewriteValueVAX_OpVAXMOVALidx(v)
	case OpVAXMOVAQidx:
		return rewriteValueVAX_OpVAXMOVAQidx(v)
	case OpVAXMOVAWidx:
		return rewriteValueVAX_OpVAXMOVAWidx(v)
	case OpVAXMOVBLSX:
		return rewriteValueVAX_OpVAXMOVBLSX(v)
	case OpVAXMOVBLSXload:
		return rewriteValueVAX_OpVAXMOVBLSXload(v)
	case OpVAXMOVBLZX:
		return rewriteValueVAX_OpVAXMOVBLZX(v)
	case OpVAXMOVBload:
		return rewriteValueVAX_OpVAXMOVBload(v)
	case OpVAXMOVBstore:
		return rewriteValueVAX_OpVAXMOVBstore(v)
	case OpVAXMOVBstoreconst:
		return rewriteValueVAX_OpVAXMOVBstoreconst(v)
	case OpVAXMOVBstoreidx:
		return rewriteValueVAX_OpVAXMOVBstoreidx(v)
	case OpVAXMOVLload:
		return rewriteValueVAX_OpVAXMOVLload(v)
	case OpVAXMOVLstore:
		return rewriteValueVAX_OpVAXMOVLstore(v)
	case OpVAXMOVLstoreconst:
		return rewriteValueVAX_OpVAXMOVLstoreconst(v)
	case OpVAXMOVWLSX:
		return rewriteValueVAX_OpVAXMOVWLSX(v)
	case OpVAXMOVWLSXload:
		return rewriteValueVAX_OpVAXMOVWLSXload(v)
	case OpVAXMOVWLZX:
		return rewriteValueVAX_OpVAXMOVWLZX(v)
	case OpVAXMOVWload:
		return rewriteValueVAX_OpVAXMOVWload(v)
	case OpVAXMOVWstore:
		return rewriteValueVAX_OpVAXMOVWstore(v)
	case OpVAXMOVWstoreconst:
		return rewriteValueVAX_OpVAXMOVWstoreconst(v)
	case OpVAXMOVWstoreidx:
		return rewriteValueVAX_OpVAXMOVWstoreidx(v)
	case OpVAXMULL:
		return rewriteValueVAX_OpVAXMULL(v)
	case OpVAXMULLconst:
		return rewriteValueVAX_OpVAXMULLconst(v)
	case OpVAXNEGL:
		return rewriteValueVAX_OpVAXNEGL(v)
	case OpVAXNOTL:
		return rewriteValueVAX_OpVAXNOTL(v)
	case OpVAXORL:
		return rewriteValueVAX_OpVAXORL(v)
	case OpVAXORLconst:
		return rewriteValueVAX_OpVAXORLconst(v)
	case OpVAXROTL:
		return rewriteValueVAX_OpVAXROTL(v)
	case OpVAXROTLconst:
		return rewriteValueVAX_OpVAXROTLconst(v)
	case OpVAXRSBLconst:
		return rewriteValueVAX_OpVAXRSBLconst(v)
	case OpVAXSBWC:
		return rewriteValueVAX_OpVAXSBWC(v)
	case OpVAXSETB:
		return rewriteValueVAX_OpVAXSETB(v)
	case OpVAXSETBITL:
		return rewriteValueVAX_OpVAXSETBITL(v)
	case OpVAXSETBITLconst:
		return rewriteValueVAX_OpVAXSETBITLconst(v)
	case OpVAXSETBconst:
		return rewriteValueVAX_OpVAXSETBconst(v)
	case OpVAXSETL:
		return rewriteValueVAX_OpVAXSETL(v)
	case OpVAXSETLconst:
		return rewriteValueVAX_OpVAXSETLconst(v)
	case OpVAXSETW:
		return rewriteValueVAX_OpVAXSETW(v)
	case OpVAXSETWconst:
		return rewriteValueVAX_OpVAXSETWconst(v)
	case OpVAXSLLL:
		return rewriteValueVAX_OpVAXSLLL(v)
	case OpVAXSLLLconst:
		return rewriteValueVAX_OpVAXSLLLconst(v)
	case OpVAXSRAL:
		return rewriteValueVAX_OpVAXSRAL(v)
	case OpVAXSRALconst:
		return rewriteValueVAX_OpVAXSRALconst(v)
	case OpVAXSRLL:
		return rewriteValueVAX_OpVAXSRLL(v)
	case OpVAXSRLLconst:
		return rewriteValueVAX_OpVAXSRLLconst(v)
	case OpVAXSUBL:
		return rewriteValueVAX_OpVAXSUBL(v)
	case OpVAXSUBLcarry:
		return rewriteValueVAX_OpVAXSUBLcarry(v)
	case OpVAXXORL:
		return rewriteValueVAX_OpVAXXORL(v)
	case OpVAXXORLconst:
		return rewriteValueVAX_OpVAXXORLconst(v)
	case OpWB:
		v.Op = OpVAXLoweredWB
		return true
	case OpXor16:
		v.Op = OpVAXXORL
		return true
	case OpXor32:
		v.Op = OpVAXXORL
		return true
	case OpXor8:
		v.Op = OpVAXXORL
		return true
	case OpZero:
		return rewriteValueVAX_OpZero(v)
	case OpZeroExt16to32:
		v.Op = OpVAXMOVWLZX
		return true
	case OpZeroExt8to16:
		v.Op = OpVAXMOVBLZX
		return true
	case OpZeroExt8to32:
		v.Op = OpVAXMOVBLZX
		return true
	case OpZeromask:
		v.Op = OpVAXLoweredZeromask
		return true
	}
	return false
}
func rewriteValueVAX_OpAddr(v *Value) bool {
	v_0 := v.Args[0]
	// match: (Addr {sym} base)
	// result: (MOVAB {sym} base)
	for {
		sym := auxToSym(v.Aux)
		base := v_0
		v.reset(OpVAXMOVAB)
		v.Aux = symToAux(sym)
		v.AddArg(base)
		return true
	}
}
func rewriteValueVAX_OpAvg32u(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	// match: (Avg32u <t> x y)
	// result: (ADDL (SRLLconst <t> (SUBL <t> x y) [1]) y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		v.reset(OpVAXADDL)
		v0 := b.NewValue0(v.Pos, OpVAXSRLLconst, t)
		v0.AuxInt = int32ToAuxInt(1)
		v1 := b.NewValue0(v.Pos, OpVAXSUBL, t)
		v1.AddArg2(x, y)
		v0.AddArg(v1)
		v.AddArg2(v0, y)
		return true
	}
}
func rewriteValueVAX_OpBswap16(v *Value) bool {
	v_0 := v.Args[0]
	b := v.Block
	// match: (Bswap16 <t> x)
	// result: (ORL (SLLLconst <t> [8] x) (EXTZV <t> [vaxField(8, 8)] x))
	for {
		t := v.Type
		x := v_0
		v.reset(OpVAXORL)
		v0 := b.NewValue0(v.Pos, OpVAXSLLLconst, t)
		v0.AuxInt = int32ToAuxInt(8)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpVAXEXTZV, t)
		v1.AuxInt = int32ToAuxInt(vaxField(8, 8))
		v1.AddArg(x)
		v.AddArg2(v0, v1)
		return true
	}
}
func rewriteValueVAX_OpBswap32(v *Value) bool {
	v_0 := v.Args[0]
	b := v.Block
	// match: (Bswap32 <t> x)
	// result: (ORL (ANDLconst <t> [0x00ff00ff] (ROTLconst <t> [8] x)) (ANDLconst <t> [-0x00ff0100] (ROTLconst <t> [24] x)))
	for {
		t := v.Type
		x := v_0
		v.reset(OpVAXORL)
		v0 := b.NewValue0(v.Pos, OpVAXANDLconst, t)
		v0.AuxInt = int32ToAuxInt(0x00ff00ff)
		v1 := b.NewValue0(v.Pos, OpVAXROTLconst, t)
		v1.AuxInt = int32ToAuxInt(8)
		v1.AddArg(x)
		v0.AddArg(v1)
		v2 := b.NewValue0(v.Pos, OpVAXANDLconst, t)
		v2.AuxInt = int32ToAuxInt(-0x00ff0100)
		v3 := b.NewValue0(v.Pos, OpVAXROTLconst, t)
		v3.AuxInt = int32ToAuxInt(24)
		v3.AddArg(x)
		v2.AddArg(v3)
		v.AddArg2(v0, v2)
		return true
	}
}
func rewriteValueVAX_OpConst16(v *Value) bool {
	// match: (Const16 [c])
	// result: (MOVLconst [int32(c)])
	for {
		c := auxIntToInt16(v.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(int32(c))
		return true
	}
}
func rewriteValueVAX_OpConst8(v *Value) bool {
	// match: (Const8 [c])
	// result: (MOVLconst [int32(c)])
	for {
		c := auxIntToInt8(v.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(int32(c))
		return true
	}
}
func rewriteValueVAX_OpConstBool(v *Value) bool {
	// match: (ConstBool [c])
	// result: (MOVLconst [b2i32(c)])
	for {
		c := auxIntToBool(v.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(b2i32(c))
		return true
	}
}
func rewriteValueVAX_OpConstNil(v *Value) bool {
	// match: (ConstNil)
	// result: (MOVLconst [0])
	for {
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
}
func rewriteValueVAX_OpCtz16(v *Value) bool {
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Ctz16 x)
	// result: (FFSL (ORLconst <typ.UInt32> [1<<16] x))
	for {
		x := v_0
		v.reset(OpVAXFFSL)
		v0 := b.NewValue0(v.Pos, OpVAXORLconst, typ.UInt32)
		v0.AuxInt = int32ToAuxInt(1 << 16)
		v0.AddArg(x)
		v.AddArg(v0)
		return true
	}
}
func rewriteValueVAX_OpCtz8(v *Value) bool {
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Ctz8 x)
	// result: (FFSL (ORLconst <typ.UInt32> [1<<8] x))
	for {
		x := v_0
		v.reset(OpVAXFFSL)
		v0 := b.NewValue0(v.Pos, OpVAXORLconst, typ.UInt32)
		v0.AuxInt = int32ToAuxInt(1 << 8)
		v0.AddArg(x)
		v.AddArg(v0)
		return true
	}
}
func rewriteValueVAX_OpDiv16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Div16 x y)
	// result: (DIVL (SignExt16to32 x) (SignExt16to32 y))
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXDIVL)
		v0 := b.NewValue0(v.Pos, OpSignExt16to32, typ.Int32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpSignExt16to32, typ.Int32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
}
func rewriteValueVAX_OpDiv16u(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Div16u x y)
	// result: (DIVL (ZeroExt16to32 x) (ZeroExt16to32 y))
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXDIVL)
		v0 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
}
func rewriteValueVAX_OpDiv32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Div32 x y)
	// result: (DIVL x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXDIVL)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpDiv32u(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Div32u x y)
	// result: (Select0 (DIVMODLU x y))
	for {
		x := v_0
		y := v_1
		v.reset(OpSelect0)
		v0 := b.NewValue0(v.Pos, OpVAXDIVMODLU, types.NewTuple(typ.UInt32, typ.UInt32))
		v0.AddArg2(x, y)
		v.AddArg(v0)
		return true
	}
}
func rewriteValueVAX_OpDiv8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Div8 x y)
	// result: (DIVL (SignExt8to32 x) (SignExt8to32 y))
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXDIVL)
		v0 := b.NewValue0(v.Pos, OpSignExt8to32, typ.Int32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpSignExt8to32, typ.Int32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
}
func rewriteValueVAX_OpDiv8u(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Div8u x y)
	// result: (DIVL (ZeroExt8to32 x) (ZeroExt8to32 y))
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXDIVL)
		v0 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
}
func rewriteValueVAX_OpEq16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Eq16 x y)
	// result: (SETW [vaxEQ] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETW)
		v.AuxInt = int64ToAuxInt(vaxEQ)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpEq32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Eq32 x y)
	// result: (SETL [vaxEQ] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETL)
		v.AuxInt = int64ToAuxInt(vaxEQ)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpEq8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Eq8 x y)
	// result: (SETB [vaxEQ] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETB)
		v.AuxInt = int64ToAuxInt(vaxEQ)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpEqB(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (EqB x y)
	// result: (XORLconst [1] (XORL <typ.Bool> x y))
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXXORLconst)
		v.AuxInt = int32ToAuxInt(1)
		v0 := b.NewValue0(v.Pos, OpVAXXORL, typ.Bool)
		v0.AddArg2(x, y)
		v.AddArg(v0)
		return true
	}
}
func rewriteValueVAX_OpEqPtr(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (EqPtr x y)
	// result: (SETL [vaxEQ] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETL)
		v.AuxInt = int64ToAuxInt(vaxEQ)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpHmul32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Hmul32 x y)
	// result: (Select0 (EMUL x y))
	for {
		x := v_0
		y := v_1
		v.reset(OpSelect0)
		v0 := b.NewValue0(v.Pos, OpVAXEMUL, types.NewTuple(typ.Int32, typ.UInt32))
		v0.AddArg2(x, y)
		v.AddArg(v0)
		return true
	}
}
func rewriteValueVAX_OpHmul32u(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Hmul32u x y)
	// result: (Select0 (EMULU x y))
	for {
		x := v_0
		y := v_1
		v.reset(OpSelect0)
		v0 := b.NewValue0(v.Pos, OpVAXEMULU, types.NewTuple(typ.UInt32, typ.UInt32))
		v0.AddArg2(x, y)
		v.AddArg(v0)
		return true
	}
}
func rewriteValueVAX_OpIsInBounds(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (IsInBounds idx len)
	// result: (SETL [vaxULT] idx len)
	for {
		idx := v_0
		len := v_1
		v.reset(OpVAXSETL)
		v.AuxInt = int64ToAuxInt(vaxULT)
		v.AddArg2(idx, len)
		return true
	}
}
func rewriteValueVAX_OpIsNonNil(v *Value) bool {
	v_0 := v.Args[0]
	// match: (IsNonNil p)
	// result: (SETLconst [vaxCC(vaxNE, 0)] p)
	for {
		p := v_0
		v.reset(OpVAXSETLconst)
		v.AuxInt = int64ToAuxInt(vaxCC(vaxNE, 0))
		v.AddArg(p)
		return true
	}
}
func rewriteValueVAX_OpIsSliceInBounds(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (IsSliceInBounds idx len)
	// result: (SETL [vaxULE] idx len)
	for {
		idx := v_0
		len := v_1
		v.reset(OpVAXSETL)
		v.AuxInt = int64ToAuxInt(vaxULE)
		v.AddArg2(idx, len)
		return true
	}
}
func rewriteValueVAX_OpLeq16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Leq16 x y)
	// result: (SETW [vaxLE] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETW)
		v.AuxInt = int64ToAuxInt(vaxLE)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpLeq16U(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Leq16U x y)
	// result: (SETW [vaxULE] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETW)
		v.AuxInt = int64ToAuxInt(vaxULE)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpLeq32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Leq32 x y)
	// result: (SETL [vaxLE] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETL)
		v.AuxInt = int64ToAuxInt(vaxLE)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpLeq32U(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Leq32U x y)
	// result: (SETL [vaxULE] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETL)
		v.AuxInt = int64ToAuxInt(vaxULE)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpLeq8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Leq8 x y)
	// result: (SETB [vaxLE] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETB)
		v.AuxInt = int64ToAuxInt(vaxLE)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpLeq8U(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Leq8U x y)
	// result: (SETB [vaxULE] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETB)
		v.AuxInt = int64ToAuxInt(vaxULE)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpLess16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Less16 x y)
	// result: (SETW [vaxLT] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETW)
		v.AuxInt = int64ToAuxInt(vaxLT)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpLess16U(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Less16U x y)
	// result: (SETW [vaxULT] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETW)
		v.AuxInt = int64ToAuxInt(vaxULT)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpLess32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Less32 x y)
	// result: (SETL [vaxLT] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETL)
		v.AuxInt = int64ToAuxInt(vaxLT)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpLess32U(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Less32U x y)
	// result: (SETL [vaxULT] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETL)
		v.AuxInt = int64ToAuxInt(vaxULT)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpLess8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Less8 x y)
	// result: (SETB [vaxLT] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETB)
		v.AuxInt = int64ToAuxInt(vaxLT)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpLess8U(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Less8U x y)
	// result: (SETB [vaxULT] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETB)
		v.AuxInt = int64ToAuxInt(vaxULT)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpLoad(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Load <t> ptr mem)
	// cond: (is32BitInt(t) || isPtr(t))
	// result: (MOVLload ptr mem)
	for {
		t := v.Type
		ptr := v_0
		mem := v_1
		if !(is32BitInt(t) || isPtr(t)) {
			break
		}
		v.reset(OpVAXMOVLload)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (Load <t> ptr mem)
	// cond: is16BitInt(t)
	// result: (MOVWload ptr mem)
	for {
		t := v.Type
		ptr := v_0
		mem := v_1
		if !(is16BitInt(t)) {
			break
		}
		v.reset(OpVAXMOVWload)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (Load <t> ptr mem)
	// cond: (t.IsBoolean() || is8BitInt(t))
	// result: (MOVBload ptr mem)
	for {
		t := v.Type
		ptr := v_0
		mem := v_1
		if !(t.IsBoolean() || is8BitInt(t)) {
			break
		}
		v.reset(OpVAXMOVBload)
		v.AddArg2(ptr, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpLocalAddr(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (LocalAddr <t> {sym} base mem)
	// cond: t.Elem().HasPointers()
	// result: (MOVAB {sym} (SPanchored base mem))
	for {
		t := v.Type
		sym := auxToSym(v.Aux)
		base := v_0
		mem := v_1
		if !(t.Elem().HasPointers()) {
			break
		}
		v.reset(OpVAXMOVAB)
		v.Aux = symToAux(sym)
		v0 := b.NewValue0(v.Pos, OpSPanchored, typ.Uintptr)
		v0.AddArg2(base, mem)
		v.AddArg(v0)
		return true
	}
	// match: (LocalAddr <t> {sym} base _)
	// cond: !t.Elem().HasPointers()
	// result: (MOVAB {sym} base)
	for {
		t := v.Type
		sym := auxToSym(v.Aux)
		base := v_0
		if !(!t.Elem().HasPointers()) {
			break
		}
		v.reset(OpVAXMOVAB)
		v.Aux = symToAux(sym)
		v.AddArg(base)
		return true
	}
	return false
}
func rewriteValueVAX_OpLsh16x16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Lsh16x16 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SLLL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSLLL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	// match: (Lsh16x16 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSLLL <t> x (ZeroExt16to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSLLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v0.AddArg(y)
		v.AddArg2(x, v0)
		return true
	}
	return false
}
func rewriteValueVAX_OpLsh16x32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Lsh16x32 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SLLL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSLLL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	// match: (Lsh16x32 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSLLL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSLLL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpLsh16x64(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Lsh16x64 x (Const64 [c]))
	// cond: uint64(c) < 16
	// result: (SLLLconst x [int32(c)])
	for {
		x := v_0
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) < 16) {
			break
		}
		v.reset(OpVAXSLLLconst)
		v.AuxInt = int32ToAuxInt(int32(c))
		v.AddArg(x)
		return true
	}
	// match: (Lsh16x64 _ (Const64 [c]))
	// cond: uint64(c) >= 16
	// result: (MOVLconst [0])
	for {
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) >= 16) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	return false
}
func rewriteValueVAX_OpLsh16x8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Lsh16x8 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SLLL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSLLL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	// match: (Lsh16x8 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSLLL <t> x (ZeroExt8to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSLLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v0.AddArg(y)
		v.AddArg2(x, v0)
		return true
	}
	return false
}
func rewriteValueVAX_OpLsh32x16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Lsh32x16 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SLLL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSLLL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	// match: (Lsh32x16 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSLLL <t> x (ZeroExt16to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSLLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v0.AddArg(y)
		v.AddArg2(x, v0)
		return true
	}
	return false
}
func rewriteValueVAX_OpLsh32x32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Lsh32x32 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SLLL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSLLL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	// match: (Lsh32x32 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSLLL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSLLL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpLsh32x64(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Lsh32x64 x (Const64 [c]))
	// cond: uint64(c) < 32
	// result: (SLLLconst x [int32(c)])
	for {
		x := v_0
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) < 32) {
			break
		}
		v.reset(OpVAXSLLLconst)
		v.AuxInt = int32ToAuxInt(int32(c))
		v.AddArg(x)
		return true
	}
	// match: (Lsh32x64 _ (Const64 [c]))
	// cond: uint64(c) >= 32
	// result: (MOVLconst [0])
	for {
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) >= 32) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	return false
}
func rewriteValueVAX_OpLsh32x8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Lsh32x8 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SLLL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSLLL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	// match: (Lsh32x8 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSLLL <t> x (ZeroExt8to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSLLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v0.AddArg(y)
		v.AddArg2(x, v0)
		return true
	}
	return false
}
func rewriteValueVAX_OpLsh8x16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Lsh8x16 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SLLL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSLLL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	// match: (Lsh8x16 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSLLL <t> x (ZeroExt16to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSLLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v0.AddArg(y)
		v.AddArg2(x, v0)
		return true
	}
	return false
}
func rewriteValueVAX_OpLsh8x32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Lsh8x32 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SLLL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSLLL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	// match: (Lsh8x32 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSLLL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSLLL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpLsh8x64(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Lsh8x64 x (Const64 [c]))
	// cond: uint64(c) < 8
	// result: (SLLLconst x [int32(c)])
	for {
		x := v_0
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) < 8) {
			break
		}
		v.reset(OpVAXSLLLconst)
		v.AuxInt = int32ToAuxInt(int32(c))
		v.AddArg(x)
		return true
	}
	// match: (Lsh8x64 _ (Const64 [c]))
	// cond: uint64(c) >= 8
	// result: (MOVLconst [0])
	for {
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) >= 8) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	return false
}
func rewriteValueVAX_OpLsh8x8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Lsh8x8 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SLLL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSLLL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	// match: (Lsh8x8 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSLLL <t> x (ZeroExt8to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSLLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v0.AddArg(y)
		v.AddArg2(x, v0)
		return true
	}
	return false
}
func rewriteValueVAX_OpMod16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Mod16 x y)
	// result: (MODL (SignExt16to32 x) (SignExt16to32 y))
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXMODL)
		v0 := b.NewValue0(v.Pos, OpSignExt16to32, typ.Int32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpSignExt16to32, typ.Int32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
}
func rewriteValueVAX_OpMod16u(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Mod16u x y)
	// result: (MODL (ZeroExt16to32 x) (ZeroExt16to32 y))
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXMODL)
		v0 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
}
func rewriteValueVAX_OpMod32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Mod32 x y)
	// result: (MODL x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXMODL)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpMod32u(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Mod32u x y)
	// result: (Select1 (DIVMODLU x y))
	for {
		x := v_0
		y := v_1
		v.reset(OpSelect1)
		v0 := b.NewValue0(v.Pos, OpVAXDIVMODLU, types.NewTuple(typ.UInt32, typ.UInt32))
		v0.AddArg2(x, y)
		v.AddArg(v0)
		return true
	}
}
func rewriteValueVAX_OpMod8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Mod8 x y)
	// result: (MODL (SignExt8to32 x) (SignExt8to32 y))
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXMODL)
		v0 := b.NewValue0(v.Pos, OpSignExt8to32, typ.Int32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpSignExt8to32, typ.Int32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
}
func rewriteValueVAX_OpMod8u(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Mod8u x y)
	// result: (MODL (ZeroExt8to32 x) (ZeroExt8to32 y))
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXMODL)
		v0 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
}
func rewriteValueVAX_OpMove(v *Value) bool {
	v_2 := v.Args[2]
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Move [0] _ _ mem)
	// result: mem
	for {
		if auxIntToInt64(v.AuxInt) != 0 {
			break
		}
		mem := v_2
		v.copyOf(mem)
		return true
	}
	// match: (Move [1] dst src mem)
	// result: (MOVBstore dst (MOVBload src mem) mem)
	for {
		if auxIntToInt64(v.AuxInt) != 1 {
			break
		}
		dst := v_0
		src := v_1
		mem := v_2
		v.reset(OpVAXMOVBstore)
		v0 := b.NewValue0(v.Pos, OpVAXMOVBload, typ.UInt8)
		v0.AddArg2(src, mem)
		v.AddArg3(dst, v0, mem)
		return true
	}
	// match: (Move [2] dst src mem)
	// result: (MOVWstore dst (MOVWload src mem) mem)
	for {
		if auxIntToInt64(v.AuxInt) != 2 {
			break
		}
		dst := v_0
		src := v_1
		mem := v_2
		v.reset(OpVAXMOVWstore)
		v0 := b.NewValue0(v.Pos, OpVAXMOVWload, typ.UInt16)
		v0.AddArg2(src, mem)
		v.AddArg3(dst, v0, mem)
		return true
	}
	// match: (Move [4] dst src mem)
	// result: (MOVLstore dst (MOVLload src mem) mem)
	for {
		if auxIntToInt64(v.AuxInt) != 4 {
			break
		}
		dst := v_0
		src := v_1
		mem := v_2
		v.reset(OpVAXMOVLstore)
		v0 := b.NewValue0(v.Pos, OpVAXMOVLload, typ.UInt32)
		v0.AddArg2(src, mem)
		v.AddArg3(dst, v0, mem)
		return true
	}
	// match: (Move [s] dst src mem)
	// cond: (s == 3 || s > 4 && s <= vaxMoveQMax)
	// result: (MoveQ [s] dst src mem)
	for {
		s := auxIntToInt64(v.AuxInt)
		dst := v_0
		src := v_1
		mem := v_2
		if !(s == 3 || s > 4 && s <= vaxMoveQMax) {
			break
		}
		v.reset(OpVAXMoveQ)
		v.AuxInt = int64ToAuxInt(s)
		v.AddArg3(dst, src, mem)
		return true
	}
	// match: (Move [s] dst src mem)
	// cond: s > vaxMoveQMax && s <= vaxMoveCMax && logLargeCopy(v, s)
	// result: (MoveC [s] dst src mem)
	for {
		s := auxIntToInt64(v.AuxInt)
		dst := v_0
		src := v_1
		mem := v_2
		if !(s > vaxMoveQMax && s <= vaxMoveCMax && logLargeCopy(v, s)) {
			break
		}
		v.reset(OpVAXMoveC)
		v.AuxInt = int64ToAuxInt(s)
		v.AddArg3(dst, src, mem)
		return true
	}
	// match: (Move [s] dst src mem)
	// cond: s > vaxMoveCMax && logLargeCopy(v, s)
	// result: (MoveLoop [s] dst src mem)
	for {
		s := auxIntToInt64(v.AuxInt)
		dst := v_0
		src := v_1
		mem := v_2
		if !(s > vaxMoveCMax && logLargeCopy(v, s)) {
			break
		}
		v.reset(OpVAXMoveLoop)
		v.AuxInt = int64ToAuxInt(s)
		v.AddArg3(dst, src, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpNeq16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Neq16 x y)
	// result: (SETW [vaxNE] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETW)
		v.AuxInt = int64ToAuxInt(vaxNE)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpNeq32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Neq32 x y)
	// result: (SETL [vaxNE] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETL)
		v.AuxInt = int64ToAuxInt(vaxNE)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpNeq8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Neq8 x y)
	// result: (SETB [vaxNE] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETB)
		v.AuxInt = int64ToAuxInt(vaxNE)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpNeqPtr(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (NeqPtr x y)
	// result: (SETL [vaxNE] x y)
	for {
		x := v_0
		y := v_1
		v.reset(OpVAXSETL)
		v.AuxInt = int64ToAuxInt(vaxNE)
		v.AddArg2(x, y)
		return true
	}
}
func rewriteValueVAX_OpNot(v *Value) bool {
	v_0 := v.Args[0]
	// match: (Not x)
	// result: (XORLconst [1] x)
	for {
		x := v_0
		v.reset(OpVAXXORLconst)
		v.AuxInt = int32ToAuxInt(1)
		v.AddArg(x)
		return true
	}
}
func rewriteValueVAX_OpOffPtr(v *Value) bool {
	v_0 := v.Args[0]
	// match: (OffPtr [off] ptr)
	// result: (ADDLconst [int32(off)] ptr)
	for {
		off := auxIntToInt64(v.AuxInt)
		ptr := v_0
		v.reset(OpVAXADDLconst)
		v.AuxInt = int32ToAuxInt(int32(off))
		v.AddArg(ptr)
		return true
	}
}
func rewriteValueVAX_OpRotateLeft16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (RotateLeft16 <t> x y)
	// result: (ORL (SLLL <t> x (ANDLconst <typ.UInt32> [15] y)) (SRLL <t> (ZeroExt16to32 x) (ANDLconst <typ.UInt32> [15] (NEGL <typ.UInt32> y))))
	for {
		t := v.Type
		x := v_0
		y := v_1
		v.reset(OpVAXORL)
		v0 := b.NewValue0(v.Pos, OpVAXSLLL, t)
		v1 := b.NewValue0(v.Pos, OpVAXANDLconst, typ.UInt32)
		v1.AuxInt = int32ToAuxInt(15)
		v1.AddArg(y)
		v0.AddArg2(x, v1)
		v2 := b.NewValue0(v.Pos, OpVAXSRLL, t)
		v3 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v3.AddArg(x)
		v4 := b.NewValue0(v.Pos, OpVAXANDLconst, typ.UInt32)
		v4.AuxInt = int32ToAuxInt(15)
		v5 := b.NewValue0(v.Pos, OpVAXNEGL, typ.UInt32)
		v5.AddArg(y)
		v4.AddArg(v5)
		v2.AddArg2(v3, v4)
		v.AddArg2(v0, v2)
		return true
	}
}
func rewriteValueVAX_OpRotateLeft8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (RotateLeft8 <t> x y)
	// result: (ORL (SLLL <t> x (ANDLconst <typ.UInt32> [7] y)) (SRLL <t> (ZeroExt8to32 x) (ANDLconst <typ.UInt32> [7] (NEGL <typ.UInt32> y))))
	for {
		t := v.Type
		x := v_0
		y := v_1
		v.reset(OpVAXORL)
		v0 := b.NewValue0(v.Pos, OpVAXSLLL, t)
		v1 := b.NewValue0(v.Pos, OpVAXANDLconst, typ.UInt32)
		v1.AuxInt = int32ToAuxInt(7)
		v1.AddArg(y)
		v0.AddArg2(x, v1)
		v2 := b.NewValue0(v.Pos, OpVAXSRLL, t)
		v3 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v3.AddArg(x)
		v4 := b.NewValue0(v.Pos, OpVAXANDLconst, typ.UInt32)
		v4.AuxInt = int32ToAuxInt(7)
		v5 := b.NewValue0(v.Pos, OpVAXNEGL, typ.UInt32)
		v5.AddArg(y)
		v4.AddArg(v5)
		v2.AddArg2(v3, v4)
		v.AddArg2(v0, v2)
		return true
	}
}
func rewriteValueVAX_OpRsh16Ux16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh16Ux16 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRLL <t> (ZeroExt16to32 x) (ZeroExt16to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
	// match: (Rsh16Ux16 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRLL <t> (ZeroExt16to32 x) (ZeroExt16to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh16Ux32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh16Ux32 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRLL <t> (ZeroExt16to32 x) y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v0.AddArg(x)
		v.AddArg2(v0, y)
		return true
	}
	// match: (Rsh16Ux32 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRLL <t> (ZeroExt16to32 x) y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v0.AddArg(x)
		v.AddArg2(v0, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh16Ux64(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Rsh16Ux64 x (Const64 [c]))
	// cond: uint64(c) < 16
	// result: (EXTZV x [vaxField(int32(c), 16-int32(c))])
	for {
		x := v_0
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) < 16) {
			break
		}
		v.reset(OpVAXEXTZV)
		v.AuxInt = int32ToAuxInt(vaxField(int32(c), 16-int32(c)))
		v.AddArg(x)
		return true
	}
	// match: (Rsh16Ux64 _ (Const64 [c]))
	// cond: uint64(c) >= 16
	// result: (MOVLconst [0])
	for {
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) >= 16) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh16Ux8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh16Ux8 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRLL <t> (ZeroExt16to32 x) (ZeroExt8to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
	// match: (Rsh16Ux8 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRLL <t> (ZeroExt16to32 x) (ZeroExt8to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh16x16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh16x16 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRAL <t> (SignExt16to32 x) y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRAL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpSignExt16to32, typ.Int32)
		v0.AddArg(x)
		v.AddArg2(v0, y)
		return true
	}
	// match: (Rsh16x16 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRAL <t> (SignExt16to32 x) (ZeroExt16to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRAL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpSignExt16to32, typ.Int32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh16x32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh16x32 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRAL <t> (SignExt16to32 x) y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRAL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpSignExt16to32, typ.Int32)
		v0.AddArg(x)
		v.AddArg2(v0, y)
		return true
	}
	// match: (Rsh16x32 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRAL <t> (SignExt16to32 x) y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRAL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpSignExt16to32, typ.Int32)
		v0.AddArg(x)
		v.AddArg2(v0, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh16x64(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Rsh16x64 x (Const64 [c]))
	// cond: uint64(c) < 16
	// result: (EXTV x [vaxField(int32(c), 16-int32(c))])
	for {
		x := v_0
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) < 16) {
			break
		}
		v.reset(OpVAXEXTV)
		v.AuxInt = int32ToAuxInt(vaxField(int32(c), 16-int32(c)))
		v.AddArg(x)
		return true
	}
	// match: (Rsh16x64 x (Const64 [c]))
	// cond: uint64(c) >= 16
	// result: (EXTV x [vaxField(15, 1)])
	for {
		x := v_0
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) >= 16) {
			break
		}
		v.reset(OpVAXEXTV)
		v.AuxInt = int32ToAuxInt(vaxField(15, 1))
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh16x8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh16x8 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRAL <t> (SignExt16to32 x) y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRAL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpSignExt16to32, typ.Int32)
		v0.AddArg(x)
		v.AddArg2(v0, y)
		return true
	}
	// match: (Rsh16x8 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRAL <t> (SignExt16to32 x) (ZeroExt8to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRAL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpSignExt16to32, typ.Int32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh32Ux16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh32Ux16 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRLL <t> x (ZeroExt16to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v0.AddArg(y)
		v.AddArg2(x, v0)
		return true
	}
	// match: (Rsh32Ux16 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRLL <t> x (ZeroExt16to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v0.AddArg(y)
		v.AddArg2(x, v0)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh32Ux32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Rsh32Ux32 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRLL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRLL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	// match: (Rsh32Ux32 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRLL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRLL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh32Ux64(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Rsh32Ux64 x (Const64 [c]))
	// cond: uint64(c) < 32
	// result: (SRLLconst x [int32(c)])
	for {
		x := v_0
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) < 32) {
			break
		}
		v.reset(OpVAXSRLLconst)
		v.AuxInt = int32ToAuxInt(int32(c))
		v.AddArg(x)
		return true
	}
	// match: (Rsh32Ux64 _ (Const64 [c]))
	// cond: uint64(c) >= 32
	// result: (MOVLconst [0])
	for {
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) >= 32) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh32Ux8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh32Ux8 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRLL <t> x (ZeroExt8to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v0.AddArg(y)
		v.AddArg2(x, v0)
		return true
	}
	// match: (Rsh32Ux8 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRLL <t> x (ZeroExt8to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v0.AddArg(y)
		v.AddArg2(x, v0)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh32x16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh32x16 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRAL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRAL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	// match: (Rsh32x16 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRAL <t> x (ZeroExt16to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRAL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v0.AddArg(y)
		v.AddArg2(x, v0)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh32x32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Rsh32x32 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRAL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRAL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	// match: (Rsh32x32 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRAL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRAL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh32x64(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Rsh32x64 x (Const64 [c]))
	// cond: uint64(c) < 32
	// result: (SRALconst x [int32(c)])
	for {
		x := v_0
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) < 32) {
			break
		}
		v.reset(OpVAXSRALconst)
		v.AuxInt = int32ToAuxInt(int32(c))
		v.AddArg(x)
		return true
	}
	// match: (Rsh32x64 x (Const64 [c]))
	// cond: uint64(c) >= 32
	// result: (SRALconst x [31])
	for {
		x := v_0
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) >= 32) {
			break
		}
		v.reset(OpVAXSRALconst)
		v.AuxInt = int32ToAuxInt(31)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh32x8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh32x8 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRAL <t> x y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRAL)
		v.Type = t
		v.AddArg2(x, y)
		return true
	}
	// match: (Rsh32x8 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRAL <t> x (ZeroExt8to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRAL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v0.AddArg(y)
		v.AddArg2(x, v0)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh8Ux16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh8Ux16 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRLL <t> (ZeroExt8to32 x) (ZeroExt16to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
	// match: (Rsh8Ux16 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRLL <t> (ZeroExt8to32 x) (ZeroExt16to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh8Ux32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh8Ux32 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRLL <t> (ZeroExt8to32 x) y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v0.AddArg(x)
		v.AddArg2(v0, y)
		return true
	}
	// match: (Rsh8Ux32 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRLL <t> (ZeroExt8to32 x) y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v0.AddArg(x)
		v.AddArg2(v0, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh8Ux64(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Rsh8Ux64 x (Const64 [c]))
	// cond: uint64(c) < 8
	// result: (EXTZV x [vaxField(int32(c), 8-int32(c))])
	for {
		x := v_0
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) < 8) {
			break
		}
		v.reset(OpVAXEXTZV)
		v.AuxInt = int32ToAuxInt(vaxField(int32(c), 8-int32(c)))
		v.AddArg(x)
		return true
	}
	// match: (Rsh8Ux64 _ (Const64 [c]))
	// cond: uint64(c) >= 8
	// result: (MOVLconst [0])
	for {
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) >= 8) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh8Ux8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh8Ux8 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRLL <t> (ZeroExt8to32 x) (ZeroExt8to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
	// match: (Rsh8Ux8 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRLL <t> (ZeroExt8to32 x) (ZeroExt8to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRLL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh8x16(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh8x16 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRAL <t> (SignExt8to32 x) y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRAL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpSignExt8to32, typ.Int32)
		v0.AddArg(x)
		v.AddArg2(v0, y)
		return true
	}
	// match: (Rsh8x16 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRAL <t> (SignExt8to32 x) (ZeroExt16to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRAL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpSignExt8to32, typ.Int32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt16to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh8x32(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh8x32 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRAL <t> (SignExt8to32 x) y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRAL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpSignExt8to32, typ.Int32)
		v0.AddArg(x)
		v.AddArg2(v0, y)
		return true
	}
	// match: (Rsh8x32 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRAL <t> (SignExt8to32 x) y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRAL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpSignExt8to32, typ.Int32)
		v0.AddArg(x)
		v.AddArg2(v0, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh8x64(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Rsh8x64 x (Const64 [c]))
	// cond: uint64(c) < 8
	// result: (EXTV x [vaxField(int32(c), 8-int32(c))])
	for {
		x := v_0
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) < 8) {
			break
		}
		v.reset(OpVAXEXTV)
		v.AuxInt = int32ToAuxInt(vaxField(int32(c), 8-int32(c)))
		v.AddArg(x)
		return true
	}
	// match: (Rsh8x64 x (Const64 [c]))
	// cond: uint64(c) >= 8
	// result: (EXTV x [vaxField(7, 1)])
	for {
		x := v_0
		if v_1.Op != OpConst64 {
			break
		}
		c := auxIntToInt64(v_1.AuxInt)
		if !(uint64(c) >= 8) {
			break
		}
		v.reset(OpVAXEXTV)
		v.AuxInt = int32ToAuxInt(vaxField(7, 1))
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpRsh8x8(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Rsh8x8 <t> x y)
	// cond: shiftIsBounded(v)
	// result: (SRAL <t> (SignExt8to32 x) y)
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXSRAL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpSignExt8to32, typ.Int32)
		v0.AddArg(x)
		v.AddArg2(v0, y)
		return true
	}
	// match: (Rsh8x8 <t> x y)
	// cond: !shiftIsBounded(v)
	// result: (LoweredSRAL <t> (SignExt8to32 x) (ZeroExt8to32 y))
	for {
		t := v.Type
		x := v_0
		y := v_1
		if !(!shiftIsBounded(v)) {
			break
		}
		v.reset(OpVAXLoweredSRAL)
		v.Type = t
		v0 := b.NewValue0(v.Pos, OpSignExt8to32, typ.Int32)
		v0.AddArg(x)
		v1 := b.NewValue0(v.Pos, OpZeroExt8to32, typ.UInt32)
		v1.AddArg(y)
		v.AddArg2(v0, v1)
		return true
	}
	return false
}
func rewriteValueVAX_OpSelect0(v *Value) bool {
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Select0 (Mul32uover x y))
	// result: (Select1 <typ.UInt32> (EMULU x y))
	for {
		if v_0.Op != OpMul32uover {
			break
		}
		y := v_0.Args[1]
		x := v_0.Args[0]
		v.reset(OpSelect1)
		v.Type = typ.UInt32
		v0 := b.NewValue0(v.Pos, OpVAXEMULU, types.NewTuple(typ.UInt32, typ.UInt32))
		v0.AddArg2(x, y)
		v.AddArg(v0)
		return true
	}
	// match: (Select0 (DIVMODLU (MOVLconst [c]) (MOVLconst [d])))
	// cond: d != 0
	// result: (MOVLconst [int32(uint32(c)/uint32(d))])
	for {
		if v_0.Op != OpVAXDIVMODLU {
			break
		}
		_ = v_0.Args[1]
		v_0_0 := v_0.Args[0]
		if v_0_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0_0.AuxInt)
		v_0_1 := v_0.Args[1]
		if v_0_1.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_0_1.AuxInt)
		if !(d != 0) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(int32(uint32(c) / uint32(d)))
		return true
	}
	// match: (Select0 (EMULU (MOVLconst [c]) (MOVLconst [d])))
	// result: (MOVLconst [int32((uint64(uint32(c))*uint64(uint32(d)))>>32)])
	for {
		if v_0.Op != OpVAXEMULU {
			break
		}
		_ = v_0.Args[1]
		v_0_0 := v_0.Args[0]
		v_0_1 := v_0.Args[1]
		for _i0 := 0; _i0 <= 1; _i0, v_0_0, v_0_1 = _i0+1, v_0_1, v_0_0 {
			if v_0_0.Op != OpVAXMOVLconst {
				continue
			}
			c := auxIntToInt32(v_0_0.AuxInt)
			if v_0_1.Op != OpVAXMOVLconst {
				continue
			}
			d := auxIntToInt32(v_0_1.AuxInt)
			v.reset(OpVAXMOVLconst)
			v.AuxInt = int32ToAuxInt(int32((uint64(uint32(c)) * uint64(uint32(d))) >> 32))
			return true
		}
		break
	}
	// match: (Select0 (EMULU (MOVLconst [0]) _))
	// result: (MOVLconst [0])
	for {
		if v_0.Op != OpVAXEMULU {
			break
		}
		v_0_0 := v_0.Args[0]
		v_0_1 := v_0.Args[1]
		for _i0 := 0; _i0 <= 1; _i0, v_0_0, v_0_1 = _i0+1, v_0_1, v_0_0 {
			if v_0_0.Op != OpVAXMOVLconst || auxIntToInt32(v_0_0.AuxInt) != 0 {
				continue
			}
			v.reset(OpVAXMOVLconst)
			v.AuxInt = int32ToAuxInt(0)
			return true
		}
		break
	}
	// match: (Select0 (EMULU (MOVLconst [1]) _))
	// result: (MOVLconst [0])
	for {
		if v_0.Op != OpVAXEMULU {
			break
		}
		v_0_0 := v_0.Args[0]
		v_0_1 := v_0.Args[1]
		for _i0 := 0; _i0 <= 1; _i0, v_0_0, v_0_1 = _i0+1, v_0_1, v_0_0 {
			if v_0_0.Op != OpVAXMOVLconst || auxIntToInt32(v_0_0.AuxInt) != 1 {
				continue
			}
			v.reset(OpVAXMOVLconst)
			v.AuxInt = int32ToAuxInt(0)
			return true
		}
		break
	}
	return false
}
func rewriteValueVAX_OpSelect1(v *Value) bool {
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (Select1 (Mul32uover x y))
	// result: (SETLconst <typ.Bool> [vaxCC(vaxNE, 0)] (Select0 <typ.UInt32> (EMULU x y)))
	for {
		if v_0.Op != OpMul32uover {
			break
		}
		y := v_0.Args[1]
		x := v_0.Args[0]
		v.reset(OpVAXSETLconst)
		v.Type = typ.Bool
		v.AuxInt = int64ToAuxInt(vaxCC(vaxNE, 0))
		v0 := b.NewValue0(v.Pos, OpSelect0, typ.UInt32)
		v1 := b.NewValue0(v.Pos, OpVAXEMULU, types.NewTuple(typ.UInt32, typ.UInt32))
		v1.AddArg2(x, y)
		v0.AddArg(v1)
		v.AddArg(v0)
		return true
	}
	// match: (Select1 (DIVMODLU (MOVLconst [c]) (MOVLconst [d])))
	// cond: d != 0
	// result: (MOVLconst [int32(uint32(c)%uint32(d))])
	for {
		if v_0.Op != OpVAXDIVMODLU {
			break
		}
		_ = v_0.Args[1]
		v_0_0 := v_0.Args[0]
		if v_0_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0_0.AuxInt)
		v_0_1 := v_0.Args[1]
		if v_0_1.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_0_1.AuxInt)
		if !(d != 0) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(int32(uint32(c) % uint32(d)))
		return true
	}
	// match: (Select1 (EMULU (MOVLconst [c]) (MOVLconst [d])))
	// result: (MOVLconst [c*d])
	for {
		if v_0.Op != OpVAXEMULU {
			break
		}
		_ = v_0.Args[1]
		v_0_0 := v_0.Args[0]
		v_0_1 := v_0.Args[1]
		for _i0 := 0; _i0 <= 1; _i0, v_0_0, v_0_1 = _i0+1, v_0_1, v_0_0 {
			if v_0_0.Op != OpVAXMOVLconst {
				continue
			}
			c := auxIntToInt32(v_0_0.AuxInt)
			if v_0_1.Op != OpVAXMOVLconst {
				continue
			}
			d := auxIntToInt32(v_0_1.AuxInt)
			v.reset(OpVAXMOVLconst)
			v.AuxInt = int32ToAuxInt(c * d)
			return true
		}
		break
	}
	// match: (Select1 (EMULU (MOVLconst [0]) _))
	// result: (MOVLconst [0])
	for {
		if v_0.Op != OpVAXEMULU {
			break
		}
		v_0_0 := v_0.Args[0]
		v_0_1 := v_0.Args[1]
		for _i0 := 0; _i0 <= 1; _i0, v_0_0, v_0_1 = _i0+1, v_0_1, v_0_0 {
			if v_0_0.Op != OpVAXMOVLconst || auxIntToInt32(v_0_0.AuxInt) != 0 {
				continue
			}
			v.reset(OpVAXMOVLconst)
			v.AuxInt = int32ToAuxInt(0)
			return true
		}
		break
	}
	// match: (Select1 (EMULU (MOVLconst [1]) x))
	// result: x
	for {
		if v_0.Op != OpVAXEMULU {
			break
		}
		_ = v_0.Args[1]
		v_0_0 := v_0.Args[0]
		v_0_1 := v_0.Args[1]
		for _i0 := 0; _i0 <= 1; _i0, v_0_0, v_0_1 = _i0+1, v_0_1, v_0_0 {
			if v_0_0.Op != OpVAXMOVLconst || auxIntToInt32(v_0_0.AuxInt) != 1 {
				continue
			}
			x := v_0_1
			v.copyOf(x)
			return true
		}
		break
	}
	return false
}
func rewriteValueVAX_OpSignmask(v *Value) bool {
	v_0 := v.Args[0]
	// match: (Signmask x)
	// result: (SRALconst x [31])
	for {
		x := v_0
		v.reset(OpVAXSRALconst)
		v.AuxInt = int32ToAuxInt(31)
		v.AddArg(x)
		return true
	}
}
func rewriteValueVAX_OpSlicemask(v *Value) bool {
	v_0 := v.Args[0]
	b := v.Block
	// match: (Slicemask <t> x)
	// result: (SRALconst (NEGL <t> x) [31])
	for {
		t := v.Type
		x := v_0
		v.reset(OpVAXSRALconst)
		v.AuxInt = int32ToAuxInt(31)
		v0 := b.NewValue0(v.Pos, OpVAXNEGL, t)
		v0.AddArg(x)
		v.AddArg(v0)
		return true
	}
}
func rewriteValueVAX_OpStore(v *Value) bool {
	v_2 := v.Args[2]
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Store {t} ptr val mem)
	// cond: t.Size() == 4
	// result: (MOVLstore ptr val mem)
	for {
		t := auxToType(v.Aux)
		ptr := v_0
		val := v_1
		mem := v_2
		if !(t.Size() == 4) {
			break
		}
		v.reset(OpVAXMOVLstore)
		v.AddArg3(ptr, val, mem)
		return true
	}
	// match: (Store {t} ptr val mem)
	// cond: t.Size() == 2
	// result: (MOVWstore ptr val mem)
	for {
		t := auxToType(v.Aux)
		ptr := v_0
		val := v_1
		mem := v_2
		if !(t.Size() == 2) {
			break
		}
		v.reset(OpVAXMOVWstore)
		v.AddArg3(ptr, val, mem)
		return true
	}
	// match: (Store {t} ptr val mem)
	// cond: t.Size() == 1
	// result: (MOVBstore ptr val mem)
	for {
		t := auxToType(v.Aux)
		ptr := v_0
		val := v_1
		mem := v_2
		if !(t.Size() == 1) {
			break
		}
		v.reset(OpVAXMOVBstore)
		v.AddArg3(ptr, val, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXADDL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (ADDL x (MOVLconst <t> [c]))
	// cond: !t.IsPtr()
	// result: (ADDLconst [c] x)
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			x := v_0
			if v_1.Op != OpVAXMOVLconst {
				continue
			}
			t := v_1.Type
			c := auxIntToInt32(v_1.AuxInt)
			if !(!t.IsPtr()) {
				continue
			}
			v.reset(OpVAXADDLconst)
			v.AuxInt = int32ToAuxInt(c)
			v.AddArg(x)
			return true
		}
		break
	}
	// match: (ADDL x (SLLLconst [3] y))
	// result: (MOVAQidx x y)
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			x := v_0
			if v_1.Op != OpVAXSLLLconst || auxIntToInt32(v_1.AuxInt) != 3 {
				continue
			}
			y := v_1.Args[0]
			v.reset(OpVAXMOVAQidx)
			v.AddArg2(x, y)
			return true
		}
		break
	}
	// match: (ADDL x (SLLLconst [2] y))
	// result: (MOVALidx x y)
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			x := v_0
			if v_1.Op != OpVAXSLLLconst || auxIntToInt32(v_1.AuxInt) != 2 {
				continue
			}
			y := v_1.Args[0]
			v.reset(OpVAXMOVALidx)
			v.AddArg2(x, y)
			return true
		}
		break
	}
	// match: (ADDL x (SLLLconst [1] y))
	// result: (MOVAWidx x y)
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			x := v_0
			if v_1.Op != OpVAXSLLLconst || auxIntToInt32(v_1.AuxInt) != 1 {
				continue
			}
			y := v_1.Args[0]
			v.reset(OpVAXMOVAWidx)
			v.AddArg2(x, y)
			return true
		}
		break
	}
	// match: (ADDL z:(ADDLconst [c] x) y)
	// cond: z.Uses == 1
	// result: (MOVABidx [c] x y)
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			z := v_0
			if z.Op != OpVAXADDLconst {
				continue
			}
			c := auxIntToInt32(z.AuxInt)
			x := z.Args[0]
			y := v_1
			if !(z.Uses == 1) {
				continue
			}
			v.reset(OpVAXMOVABidx)
			v.AuxInt = int32ToAuxInt(c)
			v.AddArg2(x, y)
			return true
		}
		break
	}
	// match: (ADDL x (MOVAB [c] {s} y))
	// cond: x.Op != OpSB && y.Op != OpSB
	// result: (MOVABidx [c] {s} y x)
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			x := v_0
			if v_1.Op != OpVAXMOVAB {
				continue
			}
			c := auxIntToInt32(v_1.AuxInt)
			s := auxToSym(v_1.Aux)
			y := v_1.Args[0]
			if !(x.Op != OpSB && y.Op != OpSB) {
				continue
			}
			v.reset(OpVAXMOVABidx)
			v.AuxInt = int32ToAuxInt(c)
			v.Aux = symToAux(s)
			v.AddArg2(y, x)
			return true
		}
		break
	}
	// match: (ADDL x (NEGL y))
	// result: (SUBL x y)
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			x := v_0
			if v_1.Op != OpVAXNEGL {
				continue
			}
			y := v_1.Args[0]
			v.reset(OpVAXSUBL)
			v.AddArg2(x, y)
			return true
		}
		break
	}
	return false
}
func rewriteValueVAX_OpVAXADDLcarry(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (ADDLcarry x (MOVLconst [c]))
	// result: (ADDLconstcarry [c] x)
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			x := v_0
			if v_1.Op != OpVAXMOVLconst {
				continue
			}
			c := auxIntToInt32(v_1.AuxInt)
			v.reset(OpVAXADDLconstcarry)
			v.AuxInt = int32ToAuxInt(c)
			v.AddArg(x)
			return true
		}
		break
	}
	return false
}
func rewriteValueVAX_OpVAXADDLconst(v *Value) bool {
	v_0 := v.Args[0]
	// match: (ADDLconst [c] x:(SP))
	// result: (MOVAB [c] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		x := v_0
		if x.Op != OpSP {
			break
		}
		v.reset(OpVAXMOVAB)
		v.AuxInt = int32ToAuxInt(c)
		v.AddArg(x)
		return true
	}
	// match: (ADDLconst [c] z:(ADDL x y))
	// cond: z.Uses == 1
	// result: (MOVABidx [c] x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		z := v_0
		if z.Op != OpVAXADDL {
			break
		}
		y := z.Args[1]
		x := z.Args[0]
		if !(z.Uses == 1) {
			break
		}
		v.reset(OpVAXMOVABidx)
		v.AuxInt = int32ToAuxInt(c)
		v.AddArg2(x, y)
		return true
	}
	// match: (ADDLconst [c] (MOVAB [d] {s} x))
	// cond: is32Bit(int64(c)+int64(d))
	// result: (MOVAB [c+d] {s} x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		s := auxToSym(v_0.Aux)
		x := v_0.Args[0]
		if !(is32Bit(int64(c) + int64(d))) {
			break
		}
		v.reset(OpVAXMOVAB)
		v.AuxInt = int32ToAuxInt(c + d)
		v.Aux = symToAux(s)
		v.AddArg(x)
		return true
	}
	// match: (ADDLconst [c] (MOVABidx [d] {s} x y))
	// cond: is32Bit(int64(c)+int64(d))
	// result: (MOVABidx [c+d] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVABidx {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		s := auxToSym(v_0.Aux)
		y := v_0.Args[1]
		x := v_0.Args[0]
		if !(is32Bit(int64(c) + int64(d))) {
			break
		}
		v.reset(OpVAXMOVABidx)
		v.AuxInt = int32ToAuxInt(c + d)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	// match: (ADDLconst [c] (MOVAWidx [d] {s} x y))
	// cond: is32Bit(int64(c)+int64(d))
	// result: (MOVAWidx [c+d] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVAWidx {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		s := auxToSym(v_0.Aux)
		y := v_0.Args[1]
		x := v_0.Args[0]
		if !(is32Bit(int64(c) + int64(d))) {
			break
		}
		v.reset(OpVAXMOVAWidx)
		v.AuxInt = int32ToAuxInt(c + d)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	// match: (ADDLconst [c] (MOVALidx [d] {s} x y))
	// cond: is32Bit(int64(c)+int64(d))
	// result: (MOVALidx [c+d] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVALidx {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		s := auxToSym(v_0.Aux)
		y := v_0.Args[1]
		x := v_0.Args[0]
		if !(is32Bit(int64(c) + int64(d))) {
			break
		}
		v.reset(OpVAXMOVALidx)
		v.AuxInt = int32ToAuxInt(c + d)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	// match: (ADDLconst [c] (MOVAQidx [d] {s} x y))
	// cond: is32Bit(int64(c)+int64(d))
	// result: (MOVAQidx [c+d] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVAQidx {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		s := auxToSym(v_0.Aux)
		y := v_0.Args[1]
		x := v_0.Args[0]
		if !(is32Bit(int64(c) + int64(d))) {
			break
		}
		v.reset(OpVAXMOVAQidx)
		v.AuxInt = int32ToAuxInt(c + d)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	// match: (ADDLconst [0] x)
	// result: x
	for {
		if auxIntToInt32(v.AuxInt) != 0 {
			break
		}
		x := v_0
		v.copyOf(x)
		return true
	}
	// match: (ADDLconst [c] (MOVLconst [d]))
	// result: (MOVLconst [c+d])
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(c + d)
		return true
	}
	// match: (ADDLconst [c] (ADDLconst [d] x))
	// result: (ADDLconst [c+d] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXADDLconst)
		v.AuxInt = int32ToAuxInt(c + d)
		v.AddArg(x)
		return true
	}
	// match: (ADDLconst [c] (RSBLconst [d] x))
	// result: (RSBLconst [c+d] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXRSBLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXRSBLconst)
		v.AuxInt = int32ToAuxInt(c + d)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXADWC(v *Value) bool {
	v_2 := v.Args[2]
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (ADWC x (MOVLconst [c]) f)
	// result: (ADWCconst [c] x f)
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			x := v_0
			if v_1.Op != OpVAXMOVLconst {
				continue
			}
			c := auxIntToInt32(v_1.AuxInt)
			f := v_2
			v.reset(OpVAXADWCconst)
			v.AuxInt = int32ToAuxInt(c)
			v.AddArg2(x, f)
			return true
		}
		break
	}
	return false
}
func rewriteValueVAX_OpVAXANDL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (ANDL (SETLconst [a] x) (SETLconst [d] y))
	// cond: a == vaxCC(vaxEQ, 0) && d == a
	// result: (SETLconst [a] (ORL <typ.UInt32> x y))
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			if v_0.Op != OpVAXSETLconst {
				continue
			}
			a := auxIntToInt64(v_0.AuxInt)
			x := v_0.Args[0]
			if v_1.Op != OpVAXSETLconst {
				continue
			}
			d := auxIntToInt64(v_1.AuxInt)
			y := v_1.Args[0]
			if !(a == vaxCC(vaxEQ, 0) && d == a) {
				continue
			}
			v.reset(OpVAXSETLconst)
			v.AuxInt = int64ToAuxInt(a)
			v0 := b.NewValue0(v.Pos, OpVAXORL, typ.UInt32)
			v0.AddArg2(x, y)
			v.AddArg(v0)
			return true
		}
		break
	}
	// match: (ANDL (SETL [a] x y) (SETL [d] w z))
	// cond: a == vaxEQ && d == vaxEQ
	// result: (SETLconst [vaxCC(vaxEQ, 0)] (ORL <typ.UInt32> (XORL <typ.UInt32> x y) (XORL <typ.UInt32> w z)))
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			if v_0.Op != OpVAXSETL {
				continue
			}
			a := auxIntToInt64(v_0.AuxInt)
			y := v_0.Args[1]
			x := v_0.Args[0]
			if v_1.Op != OpVAXSETL {
				continue
			}
			d := auxIntToInt64(v_1.AuxInt)
			z := v_1.Args[1]
			w := v_1.Args[0]
			if !(a == vaxEQ && d == vaxEQ) {
				continue
			}
			v.reset(OpVAXSETLconst)
			v.AuxInt = int64ToAuxInt(vaxCC(vaxEQ, 0))
			v0 := b.NewValue0(v.Pos, OpVAXORL, typ.UInt32)
			v1 := b.NewValue0(v.Pos, OpVAXXORL, typ.UInt32)
			v1.AddArg2(x, y)
			v2 := b.NewValue0(v.Pos, OpVAXXORL, typ.UInt32)
			v2.AddArg2(w, z)
			v0.AddArg2(v1, v2)
			v.AddArg(v0)
			return true
		}
		break
	}
	// match: (ANDL x (MOVLconst [c]))
	// result: (ANDLconst [c] x)
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			x := v_0
			if v_1.Op != OpVAXMOVLconst {
				continue
			}
			c := auxIntToInt32(v_1.AuxInt)
			v.reset(OpVAXANDLconst)
			v.AuxInt = int32ToAuxInt(c)
			v.AddArg(x)
			return true
		}
		break
	}
	// match: (ANDL x x)
	// result: x
	for {
		x := v_0
		if x != v_1 {
			break
		}
		v.copyOf(x)
		return true
	}
	// match: (ANDL x (NOTL y))
	// result: (BICL x y)
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			x := v_0
			if v_1.Op != OpVAXNOTL {
				continue
			}
			y := v_1.Args[0]
			v.reset(OpVAXBICL)
			v.AddArg2(x, y)
			return true
		}
		break
	}
	return false
}
func rewriteValueVAX_OpVAXANDLconst(v *Value) bool {
	v_0 := v.Args[0]
	// match: (ANDLconst [m] (SRLLconst [c] x))
	// cond: m > 0 && isPowerOfTwo(int64(m)+1)
	// result: (EXTZV [vaxField(c, min(32-c, int32(log64(int64(m)+1))))] x)
	for {
		m := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXSRLLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		if !(m > 0 && isPowerOfTwo(int64(m)+1)) {
			break
		}
		v.reset(OpVAXEXTZV)
		v.AuxInt = int32ToAuxInt(vaxField(c, min(32-c, int32(log64(int64(m)+1)))))
		v.AddArg(x)
		return true
	}
	// match: (ANDLconst [m] x)
	// cond: m == 0xff
	// result: (MOVBLZX x)
	for {
		m := auxIntToInt32(v.AuxInt)
		x := v_0
		if !(m == 0xff) {
			break
		}
		v.reset(OpVAXMOVBLZX)
		v.AddArg(x)
		return true
	}
	// match: (ANDLconst [m] x)
	// cond: m == 0xffff
	// result: (MOVWLZX x)
	for {
		m := auxIntToInt32(v.AuxInt)
		x := v_0
		if !(m == 0xffff) {
			break
		}
		v.reset(OpVAXMOVWLZX)
		v.AddArg(x)
		return true
	}
	// match: (ANDLconst [c] (MOVBLZX x))
	// result: (ANDLconst [c & 0xff] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVBLZX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXANDLconst)
		v.AuxInt = int32ToAuxInt(c & 0xff)
		v.AddArg(x)
		return true
	}
	// match: (ANDLconst [c] (MOVWLZX x))
	// result: (ANDLconst [c & 0xffff] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVWLZX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXANDLconst)
		v.AuxInt = int32ToAuxInt(c & 0xffff)
		v.AddArg(x)
		return true
	}
	// match: (ANDLconst [0] _)
	// result: (MOVLconst [0])
	for {
		if auxIntToInt32(v.AuxInt) != 0 {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	// match: (ANDLconst [-1] x)
	// result: x
	for {
		if auxIntToInt32(v.AuxInt) != -1 {
			break
		}
		x := v_0
		v.copyOf(x)
		return true
	}
	// match: (ANDLconst [c] (MOVLconst [d]))
	// result: (MOVLconst [c&d])
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(c & d)
		return true
	}
	// match: (ANDLconst [c] (ANDLconst [d] x))
	// result: (ANDLconst [c&d] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXANDLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXANDLconst)
		v.AuxInt = int32ToAuxInt(c & d)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXBICL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (BICL x (MOVLconst [c]))
	// result: (ANDLconst [^c] x)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		v.reset(OpVAXANDLconst)
		v.AuxInt = int32ToAuxInt(^c)
		v.AddArg(x)
		return true
	}
	// match: (BICL (MOVLconst [0]) _)
	// result: (MOVLconst [0])
	for {
		if v_0.Op != OpVAXMOVLconst || auxIntToInt32(v_0.AuxInt) != 0 {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXBITL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (BITL x (MOVLconst [c]))
	// result: (BITLconst x [c])
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			x := v_0
			if v_1.Op != OpVAXMOVLconst {
				continue
			}
			c := auxIntToInt32(v_1.AuxInt)
			v.reset(OpVAXBITLconst)
			v.AuxInt = int32ToAuxInt(c)
			v.AddArg(x)
			return true
		}
		break
	}
	return false
}
func rewriteValueVAX_OpVAXCMPB(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (CMPB x (MOVLconst [c]))
	// result: (CMPBconst x [int32(int8(c))])
	for {
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		v.reset(OpVAXCMPBconst)
		v.AuxInt = int32ToAuxInt(int32(int8(c)))
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXCMPL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (CMPL x (MOVLconst [c]))
	// result: (CMPLconst x [c])
	for {
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		v.reset(OpVAXCMPLconst)
		v.AuxInt = int32ToAuxInt(c)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXCMPW(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (CMPW x (MOVLconst [c]))
	// result: (CMPWconst x [int32(int16(c))])
	for {
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		v.reset(OpVAXCMPWconst)
		v.AuxInt = int32ToAuxInt(int32(int16(c)))
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXDIVL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (DIVL (MOVLconst [c]) (MOVLconst [d]))
	// cond: d != 0
	// result: (MOVLconst [c/d])
	for {
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_1.AuxInt)
		if !(d != 0) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(c / d)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXEXTV(v *Value) bool {
	v_0 := v.Args[0]
	// match: (EXTV [f] (MOVLconst [d]))
	// result: (MOVLconst [d>>uint32(f&31)<<uint32(32-f>>5)>>uint32(32-f>>5)])
	for {
		f := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(d >> uint32(f&31) << uint32(32-f>>5) >> uint32(32-f>>5))
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXEXTZV(v *Value) bool {
	v_0 := v.Args[0]
	// match: (EXTZV [f] (MOVLconst [d]))
	// result: (MOVLconst [int32(uint32(d)>>uint32(f&31)<<uint32(32-f>>5)>>uint32(32-f>>5))])
	for {
		f := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(int32(uint32(d) >> uint32(f&31) << uint32(32-f>>5) >> uint32(32-f>>5)))
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXFFSL(v *Value) bool {
	v_0 := v.Args[0]
	// match: (FFSL (MOVLconst [c]))
	// result: (MOVLconst [int32(ntz32(c))])
	for {
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(int32(ntz32(c)))
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXLoweredPanicBoundsRC(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (LoweredPanicBoundsRC [kind] {p} (MOVLconst [c]) mem)
	// result: (LoweredPanicBoundsCC [kind] {PanicBoundsCC{Cx:int64(c), Cy:p.C}} mem)
	for {
		kind := auxIntToInt64(v.AuxInt)
		p := auxToPanicBoundsC(v.Aux)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		mem := v_1
		v.reset(OpVAXLoweredPanicBoundsCC)
		v.AuxInt = int64ToAuxInt(kind)
		v.Aux = panicBoundsCCToAux(PanicBoundsCC{Cx: int64(c), Cy: p.C})
		v.AddArg(mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXLoweredPanicBoundsRR(v *Value) bool {
	v_2 := v.Args[2]
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (LoweredPanicBoundsRR [kind] x (MOVLconst [c]) mem)
	// result: (LoweredPanicBoundsRC [kind] x {PanicBoundsC{C:int64(c)}} mem)
	for {
		kind := auxIntToInt64(v.AuxInt)
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		mem := v_2
		v.reset(OpVAXLoweredPanicBoundsRC)
		v.AuxInt = int64ToAuxInt(kind)
		v.Aux = panicBoundsCToAux(PanicBoundsC{C: int64(c)})
		v.AddArg2(x, mem)
		return true
	}
	// match: (LoweredPanicBoundsRR [kind] (MOVLconst [c]) y mem)
	// result: (LoweredPanicBoundsCR [kind] {PanicBoundsC{C:int64(c)}} y mem)
	for {
		kind := auxIntToInt64(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		y := v_1
		mem := v_2
		v.reset(OpVAXLoweredPanicBoundsCR)
		v.AuxInt = int64ToAuxInt(kind)
		v.Aux = panicBoundsCToAux(PanicBoundsC{C: int64(c)})
		v.AddArg2(y, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXLoweredPanicExtendRC(v *Value) bool {
	v_2 := v.Args[2]
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (LoweredPanicExtendRC [kind] {p} (MOVLconst [hi]) (MOVLconst [lo]) mem)
	// result: (LoweredPanicBoundsCC [kind] {PanicBoundsCC{Cx:int64(hi)<<32+int64(uint32(lo)), Cy:p.C}} mem)
	for {
		kind := auxIntToInt64(v.AuxInt)
		p := auxToPanicBoundsC(v.Aux)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		hi := auxIntToInt32(v_0.AuxInt)
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		lo := auxIntToInt32(v_1.AuxInt)
		mem := v_2
		v.reset(OpVAXLoweredPanicBoundsCC)
		v.AuxInt = int64ToAuxInt(kind)
		v.Aux = panicBoundsCCToAux(PanicBoundsCC{Cx: int64(hi)<<32 + int64(uint32(lo)), Cy: p.C})
		v.AddArg(mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXLoweredPanicExtendRR(v *Value) bool {
	v_3 := v.Args[3]
	v_2 := v.Args[2]
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (LoweredPanicExtendRR [kind] hi lo (MOVLconst [c]) mem)
	// result: (LoweredPanicExtendRC [kind] hi lo {PanicBoundsC{C:int64(c)}} mem)
	for {
		kind := auxIntToInt64(v.AuxInt)
		hi := v_0
		lo := v_1
		if v_2.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_2.AuxInt)
		mem := v_3
		v.reset(OpVAXLoweredPanicExtendRC)
		v.AuxInt = int64ToAuxInt(kind)
		v.Aux = panicBoundsCToAux(PanicBoundsC{C: int64(c)})
		v.AddArg3(hi, lo, mem)
		return true
	}
	// match: (LoweredPanicExtendRR [kind] (MOVLconst [hi]) (MOVLconst [lo]) y mem)
	// result: (LoweredPanicBoundsCR [kind] {PanicBoundsC{C:int64(hi)<<32 + int64(uint32(lo))}} y mem)
	for {
		kind := auxIntToInt64(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		hi := auxIntToInt32(v_0.AuxInt)
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		lo := auxIntToInt32(v_1.AuxInt)
		y := v_2
		mem := v_3
		v.reset(OpVAXLoweredPanicBoundsCR)
		v.AuxInt = int64ToAuxInt(kind)
		v.Aux = panicBoundsCToAux(PanicBoundsC{C: int64(hi)<<32 + int64(uint32(lo))})
		v.AddArg2(y, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXLoweredSLLL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (LoweredSLLL x (MOVLconst [c]))
	// cond: uint32(c) < 32
	// result: (SLLLconst [c] x)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		if !(uint32(c) < 32) {
			break
		}
		v.reset(OpVAXSLLLconst)
		v.AuxInt = int32ToAuxInt(c)
		v.AddArg(x)
		return true
	}
	// match: (LoweredSLLL _ (MOVLconst [c]))
	// cond: uint32(c) >= 32
	// result: (MOVLconst [0])
	for {
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		if !(uint32(c) >= 32) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	// match: (LoweredSLLL x y:(ANDLconst [m] _))
	// cond: uint32(m) < 32
	// result: (SLLL x y)
	for {
		x := v_0
		y := v_1
		if y.Op != OpVAXANDLconst {
			break
		}
		m := auxIntToInt32(y.AuxInt)
		if !(uint32(m) < 32) {
			break
		}
		v.reset(OpVAXSLLL)
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXLoweredSRAL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (LoweredSRAL x (MOVLconst [c]))
	// cond: uint32(c) < 32
	// result: (SRALconst [c] x)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		if !(uint32(c) < 32) {
			break
		}
		v.reset(OpVAXSRALconst)
		v.AuxInt = int32ToAuxInt(c)
		v.AddArg(x)
		return true
	}
	// match: (LoweredSRAL x (MOVLconst [c]))
	// cond: uint32(c) >= 32
	// result: (SRALconst [31] x)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		if !(uint32(c) >= 32) {
			break
		}
		v.reset(OpVAXSRALconst)
		v.AuxInt = int32ToAuxInt(31)
		v.AddArg(x)
		return true
	}
	// match: (LoweredSRAL x y:(ANDLconst [m] _))
	// cond: uint32(m) < 32
	// result: (SRAL x y)
	for {
		x := v_0
		y := v_1
		if y.Op != OpVAXANDLconst {
			break
		}
		m := auxIntToInt32(y.AuxInt)
		if !(uint32(m) < 32) {
			break
		}
		v.reset(OpVAXSRAL)
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXLoweredSRLL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (LoweredSRLL x (MOVLconst [c]))
	// cond: uint32(c) < 32
	// result: (SRLLconst [c] x)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		if !(uint32(c) < 32) {
			break
		}
		v.reset(OpVAXSRLLconst)
		v.AuxInt = int32ToAuxInt(c)
		v.AddArg(x)
		return true
	}
	// match: (LoweredSRLL _ (MOVLconst [c]))
	// cond: uint32(c) >= 32
	// result: (MOVLconst [0])
	for {
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		if !(uint32(c) >= 32) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	// match: (LoweredSRLL x y:(ANDLconst [m] _))
	// cond: uint32(m) < 32
	// result: (SRLL x y)
	for {
		x := v_0
		y := v_1
		if y.Op != OpVAXANDLconst {
			break
		}
		m := auxIntToInt32(y.AuxInt)
		if !(uint32(m) < 32) {
			break
		}
		v.reset(OpVAXSRLL)
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXLoweredZeromask(v *Value) bool {
	v_0 := v.Args[0]
	// match: (LoweredZeromask (MOVLconst [c]))
	// cond: c == 0
	// result: (MOVLconst [0])
	for {
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		if !(c == 0) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	// match: (LoweredZeromask (MOVLconst [c]))
	// cond: c != 0
	// result: (MOVLconst [-1])
	for {
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		if !(c != 0) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(-1)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMODL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MODL (MOVLconst [c]) (MOVLconst [d]))
	// cond: d != 0
	// result: (MOVLconst [c%d])
	for {
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_1.AuxInt)
		if !(d != 0) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(c % d)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVAB(v *Value) bool {
	v_0 := v.Args[0]
	// match: (MOVAB [c] {s} (ADDLconst [d] x))
	// cond: is32Bit(int64(c)+int64(d))
	// result: (MOVAB [c+d] {s} x)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		if !(is32Bit(int64(c) + int64(d))) {
			break
		}
		v.reset(OpVAXMOVAB)
		v.AuxInt = int32ToAuxInt(c + d)
		v.Aux = symToAux(s)
		v.AddArg(x)
		return true
	}
	// match: (MOVAB [c] {s} z:(ADDL x y))
	// cond: z.Uses == 1 && x.Op != OpSB && y.Op != OpSB
	// result: (MOVABidx [c] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		z := v_0
		if z.Op != OpVAXADDL {
			break
		}
		_ = z.Args[1]
		z_0 := z.Args[0]
		z_1 := z.Args[1]
		for _i0 := 0; _i0 <= 1; _i0, z_0, z_1 = _i0+1, z_1, z_0 {
			x := z_0
			y := z_1
			if !(z.Uses == 1 && x.Op != OpSB && y.Op != OpSB) {
				continue
			}
			v.reset(OpVAXMOVABidx)
			v.AuxInt = int32ToAuxInt(c)
			v.Aux = symToAux(s)
			v.AddArg2(x, y)
			return true
		}
		break
	}
	// match: (MOVAB [off1] {sym1} (MOVAB [off2] {sym2} x))
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVAB [off1+off2] {mergeSym(sym1,sym2)} x)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		x := v_0.Args[0]
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVAB)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg(x)
		return true
	}
	// match: (MOVAB [off1] {sym1} (MOVABidx [off2] {sym2} x y))
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVABidx [off1+off2] {mergeSym(sym1,sym2)} x y)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVABidx {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		y := v_0.Args[1]
		x := v_0.Args[0]
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVABidx)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVAB [off1] {sym1} (MOVAWidx [off2] {sym2} x y))
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVAWidx [off1+off2] {mergeSym(sym1,sym2)} x y)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAWidx {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		y := v_0.Args[1]
		x := v_0.Args[0]
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVAWidx)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVAB [off1] {sym1} (MOVALidx [off2] {sym2} x y))
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVALidx [off1+off2] {mergeSym(sym1,sym2)} x y)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVALidx {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		y := v_0.Args[1]
		x := v_0.Args[0]
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVALidx)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVAB [off1] {sym1} (MOVAQidx [off2] {sym2} x y))
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVAQidx [off1+off2] {mergeSym(sym1,sym2)} x y)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAQidx {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		y := v_0.Args[1]
		x := v_0.Args[0]
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVAQidx)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVABidx(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVABidx [c] {s} (ADDLconst [d] x) y)
	// cond: is32Bit(int64(c)+int64(d))
	// result: (MOVABidx [c+d] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		y := v_1
		if !(is32Bit(int64(c) + int64(d))) {
			break
		}
		v.reset(OpVAXMOVABidx)
		v.AuxInt = int32ToAuxInt(c + d)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVABidx [c] {s} x (ADDLconst [d] y))
	// cond: is32Bit(int64(c)+ int64(d))
	// result: (MOVABidx [c+ d] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		x := v_0
		if v_1.Op != OpVAXADDLconst {
			break
		}
		d := auxIntToInt32(v_1.AuxInt)
		y := v_1.Args[0]
		if !(is32Bit(int64(c) + int64(d))) {
			break
		}
		v.reset(OpVAXMOVABidx)
		v.AuxInt = int32ToAuxInt(c + d)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVABidx [off1] {sym1} (MOVAB [off2] {sym2} x) y)
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVABidx [off1+off2] {mergeSym(sym1,sym2)} x y)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		x := v_0.Args[0]
		y := v_1
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVABidx)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVABidx [c] {s} x (SLLLconst [1] y))
	// result: (MOVAWidx [c] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		x := v_0
		if v_1.Op != OpVAXSLLLconst || auxIntToInt32(v_1.AuxInt) != 1 {
			break
		}
		y := v_1.Args[0]
		v.reset(OpVAXMOVAWidx)
		v.AuxInt = int32ToAuxInt(c)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVABidx [c] {s} x (SLLLconst [2] y))
	// result: (MOVALidx [c] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		x := v_0
		if v_1.Op != OpVAXSLLLconst || auxIntToInt32(v_1.AuxInt) != 2 {
			break
		}
		y := v_1.Args[0]
		v.reset(OpVAXMOVALidx)
		v.AuxInt = int32ToAuxInt(c)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVABidx [c] {s} x (SLLLconst [3] y))
	// result: (MOVAQidx [c] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		x := v_0
		if v_1.Op != OpVAXSLLLconst || auxIntToInt32(v_1.AuxInt) != 3 {
			break
		}
		y := v_1.Args[0]
		v.reset(OpVAXMOVAQidx)
		v.AuxInt = int32ToAuxInt(c)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVALidx(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVALidx [c] {s} (ADDLconst [d] x) y)
	// cond: is32Bit(int64(c)+int64(d))
	// result: (MOVALidx [c+d] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		y := v_1
		if !(is32Bit(int64(c) + int64(d))) {
			break
		}
		v.reset(OpVAXMOVALidx)
		v.AuxInt = int32ToAuxInt(c + d)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVALidx [c] {s} x (ADDLconst [d] y))
	// cond: is32Bit(int64(c)+4*int64(d))
	// result: (MOVALidx [c+4*d] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		x := v_0
		if v_1.Op != OpVAXADDLconst {
			break
		}
		d := auxIntToInt32(v_1.AuxInt)
		y := v_1.Args[0]
		if !(is32Bit(int64(c) + 4*int64(d))) {
			break
		}
		v.reset(OpVAXMOVALidx)
		v.AuxInt = int32ToAuxInt(c + 4*d)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVALidx [off1] {sym1} (MOVAB [off2] {sym2} x) y)
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVALidx [off1+off2] {mergeSym(sym1,sym2)} x y)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		x := v_0.Args[0]
		y := v_1
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVALidx)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVALidx [c] {s} x (SLLLconst [1] y))
	// result: (MOVAQidx [c] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		x := v_0
		if v_1.Op != OpVAXSLLLconst || auxIntToInt32(v_1.AuxInt) != 1 {
			break
		}
		y := v_1.Args[0]
		v.reset(OpVAXMOVAQidx)
		v.AuxInt = int32ToAuxInt(c)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVAQidx(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVAQidx [c] {s} (ADDLconst [d] x) y)
	// cond: is32Bit(int64(c)+int64(d))
	// result: (MOVAQidx [c+d] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		y := v_1
		if !(is32Bit(int64(c) + int64(d))) {
			break
		}
		v.reset(OpVAXMOVAQidx)
		v.AuxInt = int32ToAuxInt(c + d)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVAQidx [c] {s} x (ADDLconst [d] y))
	// cond: is32Bit(int64(c)+8*int64(d))
	// result: (MOVAQidx [c+8*d] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		x := v_0
		if v_1.Op != OpVAXADDLconst {
			break
		}
		d := auxIntToInt32(v_1.AuxInt)
		y := v_1.Args[0]
		if !(is32Bit(int64(c) + 8*int64(d))) {
			break
		}
		v.reset(OpVAXMOVAQidx)
		v.AuxInt = int32ToAuxInt(c + 8*d)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVAQidx [off1] {sym1} (MOVAB [off2] {sym2} x) y)
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVAQidx [off1+off2] {mergeSym(sym1,sym2)} x y)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		x := v_0.Args[0]
		y := v_1
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVAQidx)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVAWidx(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVAWidx [c] {s} (ADDLconst [d] x) y)
	// cond: is32Bit(int64(c)+int64(d))
	// result: (MOVAWidx [c+d] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		y := v_1
		if !(is32Bit(int64(c) + int64(d))) {
			break
		}
		v.reset(OpVAXMOVAWidx)
		v.AuxInt = int32ToAuxInt(c + d)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVAWidx [c] {s} x (ADDLconst [d] y))
	// cond: is32Bit(int64(c)+2*int64(d))
	// result: (MOVAWidx [c+2*d] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		x := v_0
		if v_1.Op != OpVAXADDLconst {
			break
		}
		d := auxIntToInt32(v_1.AuxInt)
		y := v_1.Args[0]
		if !(is32Bit(int64(c) + 2*int64(d))) {
			break
		}
		v.reset(OpVAXMOVAWidx)
		v.AuxInt = int32ToAuxInt(c + 2*d)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVAWidx [off1] {sym1} (MOVAB [off2] {sym2} x) y)
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVAWidx [off1+off2] {mergeSym(sym1,sym2)} x y)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		x := v_0.Args[0]
		y := v_1
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVAWidx)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVAWidx [c] {s} x (SLLLconst [1] y))
	// result: (MOVALidx [c] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		x := v_0
		if v_1.Op != OpVAXSLLLconst || auxIntToInt32(v_1.AuxInt) != 1 {
			break
		}
		y := v_1.Args[0]
		v.reset(OpVAXMOVALidx)
		v.AuxInt = int32ToAuxInt(c)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	// match: (MOVAWidx [c] {s} x (SLLLconst [2] y))
	// result: (MOVAQidx [c] {s} x y)
	for {
		c := auxIntToInt32(v.AuxInt)
		s := auxToSym(v.Aux)
		x := v_0
		if v_1.Op != OpVAXSLLLconst || auxIntToInt32(v_1.AuxInt) != 2 {
			break
		}
		y := v_1.Args[0]
		v.reset(OpVAXMOVAQidx)
		v.AuxInt = int32ToAuxInt(c)
		v.Aux = symToAux(s)
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVBLSX(v *Value) bool {
	v_0 := v.Args[0]
	b := v.Block
	// match: (MOVBLSX (SRLLconst [c] x))
	// cond: c <= 24
	// result: (EXTV [vaxField(c, 8)] x)
	for {
		if v_0.Op != OpVAXSRLLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		if !(c <= 24) {
			break
		}
		v.reset(OpVAXEXTV)
		v.AuxInt = int32ToAuxInt(vaxField(c, 8))
		v.AddArg(x)
		return true
	}
	// match: (MOVBLSX x:(MOVBload [off] {sym} ptr mem))
	// cond: x.Uses == 1 && clobber(x)
	// result: @x.Block (MOVBLSXload <v.Type> [off] {sym} ptr mem)
	for {
		x := v_0
		if x.Op != OpVAXMOVBload {
			break
		}
		off := auxIntToInt32(x.AuxInt)
		sym := auxToSym(x.Aux)
		mem := x.Args[1]
		ptr := x.Args[0]
		if !(x.Uses == 1 && clobber(x)) {
			break
		}
		b = x.Block
		v0 := b.NewValue0(x.Pos, OpVAXMOVBLSXload, v.Type)
		v.copyOf(v0)
		v0.AuxInt = int32ToAuxInt(off)
		v0.Aux = symToAux(sym)
		v0.AddArg2(ptr, mem)
		return true
	}
	// match: (MOVBLSX (ANDLconst [c] x))
	// cond: c & 0x80 == 0
	// result: (ANDLconst [c & 0x7f] x)
	for {
		if v_0.Op != OpVAXANDLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		if !(c&0x80 == 0) {
			break
		}
		v.reset(OpVAXANDLconst)
		v.AuxInt = int32ToAuxInt(c & 0x7f)
		v.AddArg(x)
		return true
	}
	// match: (MOVBLSX (MOVBLSX x))
	// result: (MOVBLSX x)
	for {
		if v_0.Op != OpVAXMOVBLSX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXMOVBLSX)
		v.AddArg(x)
		return true
	}
	// match: (MOVBLSX (MOVBLZX x))
	// result: (MOVBLSX x)
	for {
		if v_0.Op != OpVAXMOVBLZX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXMOVBLSX)
		v.AddArg(x)
		return true
	}
	// match: (MOVBLSX (MOVWLSX x))
	// result: (MOVBLSX x)
	for {
		if v_0.Op != OpVAXMOVWLSX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXMOVBLSX)
		v.AddArg(x)
		return true
	}
	// match: (MOVBLSX (MOVWLZX x))
	// result: (MOVBLSX x)
	for {
		if v_0.Op != OpVAXMOVWLZX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXMOVBLSX)
		v.AddArg(x)
		return true
	}
	// match: (MOVBLSX (MOVLconst [c]))
	// result: (MOVLconst [int32(int8(c))])
	for {
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(int32(int8(c)))
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVBLSXload(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVBLSXload [off] {sym} ptr (MOVBstore [off2] {sym2} ptr2 x _))
	// cond: sym == sym2 && off == off2 && isSamePtr(ptr, ptr2)
	// result: (MOVBLSX x)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		ptr := v_0
		if v_1.Op != OpVAXMOVBstore {
			break
		}
		off2 := auxIntToInt32(v_1.AuxInt)
		sym2 := auxToSym(v_1.Aux)
		x := v_1.Args[1]
		ptr2 := v_1.Args[0]
		if !(sym == sym2 && off == off2 && isSamePtr(ptr, ptr2)) {
			break
		}
		v.reset(OpVAXMOVBLSX)
		v.AddArg(x)
		return true
	}
	// match: (MOVBLSXload [off1] {sym} (ADDLconst [off2] ptr) mem)
	// cond: is32Bit(int64(off1)+int64(off2))
	// result: (MOVBLSXload [off1+off2] {sym} ptr mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		ptr := v_0.Args[0]
		mem := v_1
		if !(is32Bit(int64(off1) + int64(off2))) {
			break
		}
		v.reset(OpVAXMOVBLSXload)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(sym)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (MOVBLSXload [off1] {sym1} (MOVAB [off2] {sym2} base) mem)
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVBLSXload [off1+off2] {mergeSym(sym1,sym2)} base mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		base := v_0.Args[0]
		mem := v_1
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVBLSXload)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(base, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVBLZX(v *Value) bool {
	v_0 := v.Args[0]
	b := v.Block
	// match: (MOVBLZX (SRLLconst [c] x))
	// result: (EXTZV [vaxField(c, min(32-c, 8))] x)
	for {
		if v_0.Op != OpVAXSRLLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXEXTZV)
		v.AuxInt = int32ToAuxInt(vaxField(c, min(32-c, 8)))
		v.AddArg(x)
		return true
	}
	// match: (MOVBLZX (EXTZV [f] x))
	// cond: f>>5 <= 8
	// result: (EXTZV [f] x)
	for {
		if v_0.Op != OpVAXEXTZV {
			break
		}
		f := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		if !(f>>5 <= 8) {
			break
		}
		v.reset(OpVAXEXTZV)
		v.AuxInt = int32ToAuxInt(f)
		v.AddArg(x)
		return true
	}
	// match: (MOVBLZX x:(MOVBload [off] {sym} ptr mem))
	// cond: x.Uses == 1 && clobber(x)
	// result: @x.Block (MOVBload <v.Type> [off] {sym} ptr mem)
	for {
		x := v_0
		if x.Op != OpVAXMOVBload {
			break
		}
		off := auxIntToInt32(x.AuxInt)
		sym := auxToSym(x.Aux)
		mem := x.Args[1]
		ptr := x.Args[0]
		if !(x.Uses == 1 && clobber(x)) {
			break
		}
		b = x.Block
		v0 := b.NewValue0(x.Pos, OpVAXMOVBload, v.Type)
		v.copyOf(v0)
		v0.AuxInt = int32ToAuxInt(off)
		v0.Aux = symToAux(sym)
		v0.AddArg2(ptr, mem)
		return true
	}
	// match: (MOVBLZX (ANDLconst [c] x))
	// result: (ANDLconst [c & 0xff] x)
	for {
		if v_0.Op != OpVAXANDLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXANDLconst)
		v.AuxInt = int32ToAuxInt(c & 0xff)
		v.AddArg(x)
		return true
	}
	// match: (MOVBLZX (MOVBLSX x))
	// result: (MOVBLZX x)
	for {
		if v_0.Op != OpVAXMOVBLSX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXMOVBLZX)
		v.AddArg(x)
		return true
	}
	// match: (MOVBLZX (MOVBLZX x))
	// result: (MOVBLZX x)
	for {
		if v_0.Op != OpVAXMOVBLZX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXMOVBLZX)
		v.AddArg(x)
		return true
	}
	// match: (MOVBLZX (MOVWLSX x))
	// result: (MOVBLZX x)
	for {
		if v_0.Op != OpVAXMOVWLSX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXMOVBLZX)
		v.AddArg(x)
		return true
	}
	// match: (MOVBLZX (MOVWLZX x))
	// result: (MOVBLZX x)
	for {
		if v_0.Op != OpVAXMOVWLZX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXMOVBLZX)
		v.AddArg(x)
		return true
	}
	// match: (MOVBLZX x:(MOVBloadidx _ _ _))
	// result: x
	for {
		x := v_0
		if x.Op != OpVAXMOVBloadidx {
			break
		}
		v.copyOf(x)
		return true
	}
	// match: (MOVBLZX (MOVLconst [c]))
	// result: (MOVLconst [int32(uint8(c))])
	for {
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(int32(uint8(c)))
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVBload(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVBload [off] {sym} ptr (MOVBstore [off2] {sym2} ptr2 x _))
	// cond: sym == sym2 && off == off2 && isSamePtr(ptr, ptr2)
	// result: (MOVBLZX x)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		ptr := v_0
		if v_1.Op != OpVAXMOVBstore {
			break
		}
		off2 := auxIntToInt32(v_1.AuxInt)
		sym2 := auxToSym(v_1.Aux)
		x := v_1.Args[1]
		ptr2 := v_1.Args[0]
		if !(sym == sym2 && off == off2 && isSamePtr(ptr, ptr2)) {
			break
		}
		v.reset(OpVAXMOVBLZX)
		v.AddArg(x)
		return true
	}
	// match: (MOVBload [off1] {sym} (ADDLconst [off2] ptr) mem)
	// cond: is32Bit(int64(off1)+int64(off2))
	// result: (MOVBload [off1+off2] {sym} ptr mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		ptr := v_0.Args[0]
		mem := v_1
		if !(is32Bit(int64(off1) + int64(off2))) {
			break
		}
		v.reset(OpVAXMOVBload)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(sym)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (MOVBload [off1] {sym1} (MOVAB [off2] {sym2} base) mem)
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVBload [off1+off2] {mergeSym(sym1,sym2)} base mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		base := v_0.Args[0]
		mem := v_1
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVBload)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(base, mem)
		return true
	}
	// match: (MOVBload [off1] {sym1} a:(MOVABidx [off2] {sym2} p i) mem)
	// cond: a.Uses == 1 && is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVBloadidx [off1+off2] {mergeSym(sym1,sym2)} p i mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		a := v_0
		if a.Op != OpVAXMOVABidx {
			break
		}
		off2 := auxIntToInt32(a.AuxInt)
		sym2 := auxToSym(a.Aux)
		i := a.Args[1]
		p := a.Args[0]
		mem := v_1
		if !(a.Uses == 1 && is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVBloadidx)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg3(p, i, mem)
		return true
	}
	// match: (MOVBload [off] {sym} a:(ADDL p i) mem)
	// cond: a.Uses == 1 && p.Op != OpSB
	// result: (MOVBloadidx [off] {sym} p i mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		a := v_0
		if a.Op != OpVAXADDL {
			break
		}
		_ = a.Args[1]
		a_0 := a.Args[0]
		a_1 := a.Args[1]
		for _i0 := 0; _i0 <= 1; _i0, a_0, a_1 = _i0+1, a_1, a_0 {
			p := a_0
			i := a_1
			mem := v_1
			if !(a.Uses == 1 && p.Op != OpSB) {
				continue
			}
			v.reset(OpVAXMOVBloadidx)
			v.AuxInt = int32ToAuxInt(off)
			v.Aux = symToAux(sym)
			v.AddArg3(p, i, mem)
			return true
		}
		break
	}
	return false
}
func rewriteValueVAX_OpVAXMOVBstore(v *Value) bool {
	v_2 := v.Args[2]
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVBstore [off] {sym} ptr (MOVBLSX x) mem)
	// result: (MOVBstore [off] {sym} ptr x mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		ptr := v_0
		if v_1.Op != OpVAXMOVBLSX {
			break
		}
		x := v_1.Args[0]
		mem := v_2
		v.reset(OpVAXMOVBstore)
		v.AuxInt = int32ToAuxInt(off)
		v.Aux = symToAux(sym)
		v.AddArg3(ptr, x, mem)
		return true
	}
	// match: (MOVBstore [off] {sym} ptr (MOVBLZX x) mem)
	// result: (MOVBstore [off] {sym} ptr x mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		ptr := v_0
		if v_1.Op != OpVAXMOVBLZX {
			break
		}
		x := v_1.Args[0]
		mem := v_2
		v.reset(OpVAXMOVBstore)
		v.AuxInt = int32ToAuxInt(off)
		v.Aux = symToAux(sym)
		v.AddArg3(ptr, x, mem)
		return true
	}
	// match: (MOVBstore [off] {sym} ptr (MOVWLSX x) mem)
	// result: (MOVBstore [off] {sym} ptr x mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		ptr := v_0
		if v_1.Op != OpVAXMOVWLSX {
			break
		}
		x := v_1.Args[0]
		mem := v_2
		v.reset(OpVAXMOVBstore)
		v.AuxInt = int32ToAuxInt(off)
		v.Aux = symToAux(sym)
		v.AddArg3(ptr, x, mem)
		return true
	}
	// match: (MOVBstore [off] {sym} ptr (MOVWLZX x) mem)
	// result: (MOVBstore [off] {sym} ptr x mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		ptr := v_0
		if v_1.Op != OpVAXMOVWLZX {
			break
		}
		x := v_1.Args[0]
		mem := v_2
		v.reset(OpVAXMOVBstore)
		v.AuxInt = int32ToAuxInt(off)
		v.Aux = symToAux(sym)
		v.AddArg3(ptr, x, mem)
		return true
	}
	// match: (MOVBstore [off1] {sym} (ADDLconst [off2] ptr) val mem)
	// cond: is32Bit(int64(off1)+int64(off2))
	// result: (MOVBstore [off1+off2] {sym} ptr val mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		ptr := v_0.Args[0]
		val := v_1
		mem := v_2
		if !(is32Bit(int64(off1) + int64(off2))) {
			break
		}
		v.reset(OpVAXMOVBstore)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(sym)
		v.AddArg3(ptr, val, mem)
		return true
	}
	// match: (MOVBstore [off1] {sym1} (MOVAB [off2] {sym2} base) val mem)
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVBstore [off1+off2] {mergeSym(sym1,sym2)} base val mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		base := v_0.Args[0]
		val := v_1
		mem := v_2
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVBstore)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg3(base, val, mem)
		return true
	}
	// match: (MOVBstore [off] {sym} ptr (MOVLconst [c]) mem)
	// result: (MOVBstoreconst [makeValAndOff(int32(int8(c)),off)] {sym} ptr mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		ptr := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		mem := v_2
		v.reset(OpVAXMOVBstoreconst)
		v.AuxInt = valAndOffToAuxInt(makeValAndOff(int32(int8(c)), off))
		v.Aux = symToAux(sym)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (MOVBstore [off1] {sym1} a:(MOVABidx [off2] {sym2} p i) val mem)
	// cond: a.Uses == 1 && is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVBstoreidx [off1+off2] {mergeSym(sym1,sym2)} p i val mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		a := v_0
		if a.Op != OpVAXMOVABidx {
			break
		}
		off2 := auxIntToInt32(a.AuxInt)
		sym2 := auxToSym(a.Aux)
		i := a.Args[1]
		p := a.Args[0]
		val := v_1
		mem := v_2
		if !(a.Uses == 1 && is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVBstoreidx)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg4(p, i, val, mem)
		return true
	}
	// match: (MOVBstore [off] {sym} a:(ADDL p i) val mem)
	// cond: a.Uses == 1 && p.Op != OpSB
	// result: (MOVBstoreidx [off] {sym} p i val mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		a := v_0
		if a.Op != OpVAXADDL {
			break
		}
		_ = a.Args[1]
		a_0 := a.Args[0]
		a_1 := a.Args[1]
		for _i0 := 0; _i0 <= 1; _i0, a_0, a_1 = _i0+1, a_1, a_0 {
			p := a_0
			i := a_1
			val := v_1
			mem := v_2
			if !(a.Uses == 1 && p.Op != OpSB) {
				continue
			}
			v.reset(OpVAXMOVBstoreidx)
			v.AuxInt = int32ToAuxInt(off)
			v.Aux = symToAux(sym)
			v.AddArg4(p, i, val, mem)
			return true
		}
		break
	}
	return false
}
func rewriteValueVAX_OpVAXMOVBstoreconst(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVBstoreconst [sc] {s} (ADDLconst [off] ptr) mem)
	// cond: sc.canAdd32(off)
	// result: (MOVBstoreconst [sc.addOffset32(off)] {s} ptr mem)
	for {
		sc := auxIntToValAndOff(v.AuxInt)
		s := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		off := auxIntToInt32(v_0.AuxInt)
		ptr := v_0.Args[0]
		mem := v_1
		if !(sc.canAdd32(off)) {
			break
		}
		v.reset(OpVAXMOVBstoreconst)
		v.AuxInt = valAndOffToAuxInt(sc.addOffset32(off))
		v.Aux = symToAux(s)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (MOVBstoreconst [sc] {sym1} (MOVAB [off] {sym2} ptr) mem)
	// cond: canMergeSym(sym1, sym2) && sc.canAdd32(off)
	// result: (MOVBstoreconst [sc.addOffset32(off)] {mergeSym(sym1, sym2)} ptr mem)
	for {
		sc := auxIntToValAndOff(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		ptr := v_0.Args[0]
		mem := v_1
		if !(canMergeSym(sym1, sym2) && sc.canAdd32(off)) {
			break
		}
		v.reset(OpVAXMOVBstoreconst)
		v.AuxInt = valAndOffToAuxInt(sc.addOffset32(off))
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(ptr, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVBstoreidx(v *Value) bool {
	v_3 := v.Args[3]
	v_2 := v.Args[2]
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVBstoreidx [off] {sym} p i (MOVBLSX x) mem)
	// result: (MOVBstoreidx [off] {sym} p i x mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		p := v_0
		i := v_1
		if v_2.Op != OpVAXMOVBLSX {
			break
		}
		x := v_2.Args[0]
		mem := v_3
		v.reset(OpVAXMOVBstoreidx)
		v.AuxInt = int32ToAuxInt(off)
		v.Aux = symToAux(sym)
		v.AddArg4(p, i, x, mem)
		return true
	}
	// match: (MOVBstoreidx [off] {sym} p i (MOVBLZX x) mem)
	// result: (MOVBstoreidx [off] {sym} p i x mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		p := v_0
		i := v_1
		if v_2.Op != OpVAXMOVBLZX {
			break
		}
		x := v_2.Args[0]
		mem := v_3
		v.reset(OpVAXMOVBstoreidx)
		v.AuxInt = int32ToAuxInt(off)
		v.Aux = symToAux(sym)
		v.AddArg4(p, i, x, mem)
		return true
	}
	// match: (MOVBstoreidx [off] {sym} p i (MOVWLSX x) mem)
	// result: (MOVBstoreidx [off] {sym} p i x mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		p := v_0
		i := v_1
		if v_2.Op != OpVAXMOVWLSX {
			break
		}
		x := v_2.Args[0]
		mem := v_3
		v.reset(OpVAXMOVBstoreidx)
		v.AuxInt = int32ToAuxInt(off)
		v.Aux = symToAux(sym)
		v.AddArg4(p, i, x, mem)
		return true
	}
	// match: (MOVBstoreidx [off] {sym} p i (MOVWLZX x) mem)
	// result: (MOVBstoreidx [off] {sym} p i x mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		p := v_0
		i := v_1
		if v_2.Op != OpVAXMOVWLZX {
			break
		}
		x := v_2.Args[0]
		mem := v_3
		v.reset(OpVAXMOVBstoreidx)
		v.AuxInt = int32ToAuxInt(off)
		v.Aux = symToAux(sym)
		v.AddArg4(p, i, x, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVLload(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVLload [off] {sym} ptr (MOVLstore [off2] {sym2} ptr2 x _))
	// cond: sym == sym2 && off == off2 && isSamePtr(ptr, ptr2)
	// result: x
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		ptr := v_0
		if v_1.Op != OpVAXMOVLstore {
			break
		}
		off2 := auxIntToInt32(v_1.AuxInt)
		sym2 := auxToSym(v_1.Aux)
		x := v_1.Args[1]
		ptr2 := v_1.Args[0]
		if !(sym == sym2 && off == off2 && isSamePtr(ptr, ptr2)) {
			break
		}
		v.copyOf(x)
		return true
	}
	// match: (MOVLload [off1] {sym} (ADDLconst [off2] ptr) mem)
	// cond: is32Bit(int64(off1)+int64(off2))
	// result: (MOVLload [off1+off2] {sym} ptr mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		ptr := v_0.Args[0]
		mem := v_1
		if !(is32Bit(int64(off1) + int64(off2))) {
			break
		}
		v.reset(OpVAXMOVLload)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(sym)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (MOVLload [off1] {sym1} (MOVAB [off2] {sym2} base) mem)
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVLload [off1+off2] {mergeSym(sym1,sym2)} base mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		base := v_0.Args[0]
		mem := v_1
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVLload)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(base, mem)
		return true
	}
	// match: (MOVLload [off1] {sym1} a:(MOVALidx [off2] {sym2} p i) mem)
	// cond: a.Uses == 1 && is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVLloadidx [off1+off2] {mergeSym(sym1,sym2)} p i mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		a := v_0
		if a.Op != OpVAXMOVALidx {
			break
		}
		off2 := auxIntToInt32(a.AuxInt)
		sym2 := auxToSym(a.Aux)
		i := a.Args[1]
		p := a.Args[0]
		mem := v_1
		if !(a.Uses == 1 && is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVLloadidx)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg3(p, i, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVLstore(v *Value) bool {
	v_2 := v.Args[2]
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVLstore [off1] {sym} (ADDLconst [off2] ptr) val mem)
	// cond: is32Bit(int64(off1)+int64(off2))
	// result: (MOVLstore [off1+off2] {sym} ptr val mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		ptr := v_0.Args[0]
		val := v_1
		mem := v_2
		if !(is32Bit(int64(off1) + int64(off2))) {
			break
		}
		v.reset(OpVAXMOVLstore)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(sym)
		v.AddArg3(ptr, val, mem)
		return true
	}
	// match: (MOVLstore [off1] {sym1} (MOVAB [off2] {sym2} base) val mem)
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVLstore [off1+off2] {mergeSym(sym1,sym2)} base val mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		base := v_0.Args[0]
		val := v_1
		mem := v_2
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVLstore)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg3(base, val, mem)
		return true
	}
	// match: (MOVLstore [off] {sym} ptr (MOVLconst [c]) mem)
	// result: (MOVLstoreconst [makeValAndOff(c,off)] {sym} ptr mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		ptr := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		mem := v_2
		v.reset(OpVAXMOVLstoreconst)
		v.AuxInt = valAndOffToAuxInt(makeValAndOff(c, off))
		v.Aux = symToAux(sym)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (MOVLstore [off1] {sym1} a:(MOVALidx [off2] {sym2} p i) val mem)
	// cond: a.Uses == 1 && is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVLstoreidx [off1+off2] {mergeSym(sym1,sym2)} p i val mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		a := v_0
		if a.Op != OpVAXMOVALidx {
			break
		}
		off2 := auxIntToInt32(a.AuxInt)
		sym2 := auxToSym(a.Aux)
		i := a.Args[1]
		p := a.Args[0]
		val := v_1
		mem := v_2
		if !(a.Uses == 1 && is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVLstoreidx)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg4(p, i, val, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVLstoreconst(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVLstoreconst [sc] {s} (ADDLconst [off] ptr) mem)
	// cond: sc.canAdd32(off)
	// result: (MOVLstoreconst [sc.addOffset32(off)] {s} ptr mem)
	for {
		sc := auxIntToValAndOff(v.AuxInt)
		s := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		off := auxIntToInt32(v_0.AuxInt)
		ptr := v_0.Args[0]
		mem := v_1
		if !(sc.canAdd32(off)) {
			break
		}
		v.reset(OpVAXMOVLstoreconst)
		v.AuxInt = valAndOffToAuxInt(sc.addOffset32(off))
		v.Aux = symToAux(s)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (MOVLstoreconst [sc] {sym1} (MOVAB [off] {sym2} ptr) mem)
	// cond: canMergeSym(sym1, sym2) && sc.canAdd32(off)
	// result: (MOVLstoreconst [sc.addOffset32(off)] {mergeSym(sym1, sym2)} ptr mem)
	for {
		sc := auxIntToValAndOff(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		ptr := v_0.Args[0]
		mem := v_1
		if !(canMergeSym(sym1, sym2) && sc.canAdd32(off)) {
			break
		}
		v.reset(OpVAXMOVLstoreconst)
		v.AuxInt = valAndOffToAuxInt(sc.addOffset32(off))
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(ptr, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVWLSX(v *Value) bool {
	v_0 := v.Args[0]
	b := v.Block
	// match: (MOVWLSX (SRLLconst [c] x))
	// cond: c <= 16
	// result: (EXTV [vaxField(c, 16)] x)
	for {
		if v_0.Op != OpVAXSRLLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		if !(c <= 16) {
			break
		}
		v.reset(OpVAXEXTV)
		v.AuxInt = int32ToAuxInt(vaxField(c, 16))
		v.AddArg(x)
		return true
	}
	// match: (MOVWLSX x:(MOVWload [off] {sym} ptr mem))
	// cond: x.Uses == 1 && clobber(x)
	// result: @x.Block (MOVWLSXload <v.Type> [off] {sym} ptr mem)
	for {
		x := v_0
		if x.Op != OpVAXMOVWload {
			break
		}
		off := auxIntToInt32(x.AuxInt)
		sym := auxToSym(x.Aux)
		mem := x.Args[1]
		ptr := x.Args[0]
		if !(x.Uses == 1 && clobber(x)) {
			break
		}
		b = x.Block
		v0 := b.NewValue0(x.Pos, OpVAXMOVWLSXload, v.Type)
		v.copyOf(v0)
		v0.AuxInt = int32ToAuxInt(off)
		v0.Aux = symToAux(sym)
		v0.AddArg2(ptr, mem)
		return true
	}
	// match: (MOVWLSX (ANDLconst [c] x))
	// cond: c & 0x8000 == 0
	// result: (ANDLconst [c & 0x7fff] x)
	for {
		if v_0.Op != OpVAXANDLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		if !(c&0x8000 == 0) {
			break
		}
		v.reset(OpVAXANDLconst)
		v.AuxInt = int32ToAuxInt(c & 0x7fff)
		v.AddArg(x)
		return true
	}
	// match: (MOVWLSX (MOVWLSX x))
	// result: (MOVWLSX x)
	for {
		if v_0.Op != OpVAXMOVWLSX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXMOVWLSX)
		v.AddArg(x)
		return true
	}
	// match: (MOVWLSX (MOVWLZX x))
	// result: (MOVWLSX x)
	for {
		if v_0.Op != OpVAXMOVWLZX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXMOVWLSX)
		v.AddArg(x)
		return true
	}
	// match: (MOVWLSX (MOVBLZX x))
	// result: (MOVBLZX x)
	for {
		if v_0.Op != OpVAXMOVBLZX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXMOVBLZX)
		v.AddArg(x)
		return true
	}
	// match: (MOVWLSX (MOVBLSX x))
	// result: (MOVBLSX x)
	for {
		if v_0.Op != OpVAXMOVBLSX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXMOVBLSX)
		v.AddArg(x)
		return true
	}
	// match: (MOVWLSX (MOVLconst [c]))
	// result: (MOVLconst [int32(int16(c))])
	for {
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(int32(int16(c)))
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVWLSXload(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVWLSXload [off] {sym} ptr (MOVWstore [off2] {sym2} ptr2 x _))
	// cond: sym == sym2 && off == off2 && isSamePtr(ptr, ptr2)
	// result: (MOVWLSX x)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		ptr := v_0
		if v_1.Op != OpVAXMOVWstore {
			break
		}
		off2 := auxIntToInt32(v_1.AuxInt)
		sym2 := auxToSym(v_1.Aux)
		x := v_1.Args[1]
		ptr2 := v_1.Args[0]
		if !(sym == sym2 && off == off2 && isSamePtr(ptr, ptr2)) {
			break
		}
		v.reset(OpVAXMOVWLSX)
		v.AddArg(x)
		return true
	}
	// match: (MOVWLSXload [off1] {sym} (ADDLconst [off2] ptr) mem)
	// cond: is32Bit(int64(off1)+int64(off2))
	// result: (MOVWLSXload [off1+off2] {sym} ptr mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		ptr := v_0.Args[0]
		mem := v_1
		if !(is32Bit(int64(off1) + int64(off2))) {
			break
		}
		v.reset(OpVAXMOVWLSXload)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(sym)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (MOVWLSXload [off1] {sym1} (MOVAB [off2] {sym2} base) mem)
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVWLSXload [off1+off2] {mergeSym(sym1,sym2)} base mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		base := v_0.Args[0]
		mem := v_1
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVWLSXload)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(base, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVWLZX(v *Value) bool {
	v_0 := v.Args[0]
	b := v.Block
	// match: (MOVWLZX (SRLLconst [c] x))
	// result: (EXTZV [vaxField(c, min(32-c, 16))] x)
	for {
		if v_0.Op != OpVAXSRLLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXEXTZV)
		v.AuxInt = int32ToAuxInt(vaxField(c, min(32-c, 16)))
		v.AddArg(x)
		return true
	}
	// match: (MOVWLZX (EXTZV [f] x))
	// cond: f>>5 <= 16
	// result: (EXTZV [f] x)
	for {
		if v_0.Op != OpVAXEXTZV {
			break
		}
		f := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		if !(f>>5 <= 16) {
			break
		}
		v.reset(OpVAXEXTZV)
		v.AuxInt = int32ToAuxInt(f)
		v.AddArg(x)
		return true
	}
	// match: (MOVWLZX x:(MOVWload [off] {sym} ptr mem))
	// cond: x.Uses == 1 && clobber(x)
	// result: @x.Block (MOVWload <v.Type> [off] {sym} ptr mem)
	for {
		x := v_0
		if x.Op != OpVAXMOVWload {
			break
		}
		off := auxIntToInt32(x.AuxInt)
		sym := auxToSym(x.Aux)
		mem := x.Args[1]
		ptr := x.Args[0]
		if !(x.Uses == 1 && clobber(x)) {
			break
		}
		b = x.Block
		v0 := b.NewValue0(x.Pos, OpVAXMOVWload, v.Type)
		v.copyOf(v0)
		v0.AuxInt = int32ToAuxInt(off)
		v0.Aux = symToAux(sym)
		v0.AddArg2(ptr, mem)
		return true
	}
	// match: (MOVWLZX (ANDLconst [c] x))
	// result: (ANDLconst [c & 0xffff] x)
	for {
		if v_0.Op != OpVAXANDLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXANDLconst)
		v.AuxInt = int32ToAuxInt(c & 0xffff)
		v.AddArg(x)
		return true
	}
	// match: (MOVWLZX (MOVWLSX x))
	// result: (MOVWLZX x)
	for {
		if v_0.Op != OpVAXMOVWLSX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXMOVWLZX)
		v.AddArg(x)
		return true
	}
	// match: (MOVWLZX (MOVWLZX x))
	// result: (MOVWLZX x)
	for {
		if v_0.Op != OpVAXMOVWLZX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXMOVWLZX)
		v.AddArg(x)
		return true
	}
	// match: (MOVWLZX (MOVBLZX x))
	// result: (MOVBLZX x)
	for {
		if v_0.Op != OpVAXMOVBLZX {
			break
		}
		x := v_0.Args[0]
		v.reset(OpVAXMOVBLZX)
		v.AddArg(x)
		return true
	}
	// match: (MOVWLZX x:(MOVWloadidx _ _ _))
	// result: x
	for {
		x := v_0
		if x.Op != OpVAXMOVWloadidx {
			break
		}
		v.copyOf(x)
		return true
	}
	// match: (MOVWLZX (MOVLconst [c]))
	// result: (MOVLconst [int32(uint16(c))])
	for {
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(int32(uint16(c)))
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVWload(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVWload [off] {sym} ptr (MOVWstore [off2] {sym2} ptr2 x _))
	// cond: sym == sym2 && off == off2 && isSamePtr(ptr, ptr2)
	// result: (MOVWLZX x)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		ptr := v_0
		if v_1.Op != OpVAXMOVWstore {
			break
		}
		off2 := auxIntToInt32(v_1.AuxInt)
		sym2 := auxToSym(v_1.Aux)
		x := v_1.Args[1]
		ptr2 := v_1.Args[0]
		if !(sym == sym2 && off == off2 && isSamePtr(ptr, ptr2)) {
			break
		}
		v.reset(OpVAXMOVWLZX)
		v.AddArg(x)
		return true
	}
	// match: (MOVWload [off1] {sym} (ADDLconst [off2] ptr) mem)
	// cond: is32Bit(int64(off1)+int64(off2))
	// result: (MOVWload [off1+off2] {sym} ptr mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		ptr := v_0.Args[0]
		mem := v_1
		if !(is32Bit(int64(off1) + int64(off2))) {
			break
		}
		v.reset(OpVAXMOVWload)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(sym)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (MOVWload [off1] {sym1} (MOVAB [off2] {sym2} base) mem)
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVWload [off1+off2] {mergeSym(sym1,sym2)} base mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		base := v_0.Args[0]
		mem := v_1
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVWload)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(base, mem)
		return true
	}
	// match: (MOVWload [off1] {sym1} a:(MOVAWidx [off2] {sym2} p i) mem)
	// cond: a.Uses == 1 && is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVWloadidx [off1+off2] {mergeSym(sym1,sym2)} p i mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		a := v_0
		if a.Op != OpVAXMOVAWidx {
			break
		}
		off2 := auxIntToInt32(a.AuxInt)
		sym2 := auxToSym(a.Aux)
		i := a.Args[1]
		p := a.Args[0]
		mem := v_1
		if !(a.Uses == 1 && is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVWloadidx)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg3(p, i, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVWstore(v *Value) bool {
	v_2 := v.Args[2]
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVWstore [off] {sym} ptr (MOVWLSX x) mem)
	// result: (MOVWstore [off] {sym} ptr x mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		ptr := v_0
		if v_1.Op != OpVAXMOVWLSX {
			break
		}
		x := v_1.Args[0]
		mem := v_2
		v.reset(OpVAXMOVWstore)
		v.AuxInt = int32ToAuxInt(off)
		v.Aux = symToAux(sym)
		v.AddArg3(ptr, x, mem)
		return true
	}
	// match: (MOVWstore [off] {sym} ptr (MOVWLZX x) mem)
	// result: (MOVWstore [off] {sym} ptr x mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		ptr := v_0
		if v_1.Op != OpVAXMOVWLZX {
			break
		}
		x := v_1.Args[0]
		mem := v_2
		v.reset(OpVAXMOVWstore)
		v.AuxInt = int32ToAuxInt(off)
		v.Aux = symToAux(sym)
		v.AddArg3(ptr, x, mem)
		return true
	}
	// match: (MOVWstore [off1] {sym} (ADDLconst [off2] ptr) val mem)
	// cond: is32Bit(int64(off1)+int64(off2))
	// result: (MOVWstore [off1+off2] {sym} ptr val mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		ptr := v_0.Args[0]
		val := v_1
		mem := v_2
		if !(is32Bit(int64(off1) + int64(off2))) {
			break
		}
		v.reset(OpVAXMOVWstore)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(sym)
		v.AddArg3(ptr, val, mem)
		return true
	}
	// match: (MOVWstore [off1] {sym1} (MOVAB [off2] {sym2} base) val mem)
	// cond: is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVWstore [off1+off2] {mergeSym(sym1,sym2)} base val mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off2 := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		base := v_0.Args[0]
		val := v_1
		mem := v_2
		if !(is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVWstore)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg3(base, val, mem)
		return true
	}
	// match: (MOVWstore [off] {sym} ptr (MOVLconst [c]) mem)
	// result: (MOVWstoreconst [makeValAndOff(int32(int16(c)),off)] {sym} ptr mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		ptr := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		mem := v_2
		v.reset(OpVAXMOVWstoreconst)
		v.AuxInt = valAndOffToAuxInt(makeValAndOff(int32(int16(c)), off))
		v.Aux = symToAux(sym)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (MOVWstore [off1] {sym1} a:(MOVAWidx [off2] {sym2} p i) val mem)
	// cond: a.Uses == 1 && is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)
	// result: (MOVWstoreidx [off1+off2] {mergeSym(sym1,sym2)} p i val mem)
	for {
		off1 := auxIntToInt32(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		a := v_0
		if a.Op != OpVAXMOVAWidx {
			break
		}
		off2 := auxIntToInt32(a.AuxInt)
		sym2 := auxToSym(a.Aux)
		i := a.Args[1]
		p := a.Args[0]
		val := v_1
		mem := v_2
		if !(a.Uses == 1 && is32Bit(int64(off1)+int64(off2)) && canMergeSym(sym1, sym2)) {
			break
		}
		v.reset(OpVAXMOVWstoreidx)
		v.AuxInt = int32ToAuxInt(off1 + off2)
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg4(p, i, val, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVWstoreconst(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVWstoreconst [sc] {s} (ADDLconst [off] ptr) mem)
	// cond: sc.canAdd32(off)
	// result: (MOVWstoreconst [sc.addOffset32(off)] {s} ptr mem)
	for {
		sc := auxIntToValAndOff(v.AuxInt)
		s := auxToSym(v.Aux)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		off := auxIntToInt32(v_0.AuxInt)
		ptr := v_0.Args[0]
		mem := v_1
		if !(sc.canAdd32(off)) {
			break
		}
		v.reset(OpVAXMOVWstoreconst)
		v.AuxInt = valAndOffToAuxInt(sc.addOffset32(off))
		v.Aux = symToAux(s)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (MOVWstoreconst [sc] {sym1} (MOVAB [off] {sym2} ptr) mem)
	// cond: canMergeSym(sym1, sym2) && sc.canAdd32(off)
	// result: (MOVWstoreconst [sc.addOffset32(off)] {mergeSym(sym1, sym2)} ptr mem)
	for {
		sc := auxIntToValAndOff(v.AuxInt)
		sym1 := auxToSym(v.Aux)
		if v_0.Op != OpVAXMOVAB {
			break
		}
		off := auxIntToInt32(v_0.AuxInt)
		sym2 := auxToSym(v_0.Aux)
		ptr := v_0.Args[0]
		mem := v_1
		if !(canMergeSym(sym1, sym2) && sc.canAdd32(off)) {
			break
		}
		v.reset(OpVAXMOVWstoreconst)
		v.AuxInt = valAndOffToAuxInt(sc.addOffset32(off))
		v.Aux = symToAux(mergeSym(sym1, sym2))
		v.AddArg2(ptr, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMOVWstoreidx(v *Value) bool {
	v_3 := v.Args[3]
	v_2 := v.Args[2]
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MOVWstoreidx [off] {sym} p i (MOVWLSX x) mem)
	// result: (MOVWstoreidx [off] {sym} p i x mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		p := v_0
		i := v_1
		if v_2.Op != OpVAXMOVWLSX {
			break
		}
		x := v_2.Args[0]
		mem := v_3
		v.reset(OpVAXMOVWstoreidx)
		v.AuxInt = int32ToAuxInt(off)
		v.Aux = symToAux(sym)
		v.AddArg4(p, i, x, mem)
		return true
	}
	// match: (MOVWstoreidx [off] {sym} p i (MOVWLZX x) mem)
	// result: (MOVWstoreidx [off] {sym} p i x mem)
	for {
		off := auxIntToInt32(v.AuxInt)
		sym := auxToSym(v.Aux)
		p := v_0
		i := v_1
		if v_2.Op != OpVAXMOVWLZX {
			break
		}
		x := v_2.Args[0]
		mem := v_3
		v.reset(OpVAXMOVWstoreidx)
		v.AuxInt = int32ToAuxInt(off)
		v.Aux = symToAux(sym)
		v.AddArg4(p, i, x, mem)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXMULL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (MULL x (MOVLconst [c]))
	// result: (MULLconst [c] x)
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			x := v_0
			if v_1.Op != OpVAXMOVLconst {
				continue
			}
			c := auxIntToInt32(v_1.AuxInt)
			v.reset(OpVAXMULLconst)
			v.AuxInt = int32ToAuxInt(c)
			v.AddArg(x)
			return true
		}
		break
	}
	return false
}
func rewriteValueVAX_OpVAXMULLconst(v *Value) bool {
	v_0 := v.Args[0]
	b := v.Block
	// match: (MULLconst [0] _)
	// result: (MOVLconst [0])
	for {
		if auxIntToInt32(v.AuxInt) != 0 {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	// match: (MULLconst [1] x)
	// result: x
	for {
		if auxIntToInt32(v.AuxInt) != 1 {
			break
		}
		x := v_0
		v.copyOf(x)
		return true
	}
	// match: (MULLconst [-1] x)
	// result: (NEGL x)
	for {
		if auxIntToInt32(v.AuxInt) != -1 {
			break
		}
		x := v_0
		v.reset(OpVAXNEGL)
		v.AddArg(x)
		return true
	}
	// match: (MULLconst [c] (MULLconst [d] x))
	// result: (MULLconst [c*d] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMULLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXMULLconst)
		v.AuxInt = int32ToAuxInt(c * d)
		v.AddArg(x)
		return true
	}
	// match: (MULLconst [3] x)
	// result: (MOVAWidx x x)
	for {
		if auxIntToInt32(v.AuxInt) != 3 {
			break
		}
		x := v_0
		v.reset(OpVAXMOVAWidx)
		v.AddArg2(x, x)
		return true
	}
	// match: (MULLconst [5] x)
	// result: (MOVALidx x x)
	for {
		if auxIntToInt32(v.AuxInt) != 5 {
			break
		}
		x := v_0
		v.reset(OpVAXMOVALidx)
		v.AddArg2(x, x)
		return true
	}
	// match: (MULLconst [9] x)
	// result: (MOVAQidx x x)
	for {
		if auxIntToInt32(v.AuxInt) != 9 {
			break
		}
		x := v_0
		v.reset(OpVAXMOVAQidx)
		v.AddArg2(x, x)
		return true
	}
	// match: (MULLconst [c] x)
	// cond: isPowerOfTwo(c)
	// result: (SLLLconst [int32(log32(c))] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		x := v_0
		if !(isPowerOfTwo(c)) {
			break
		}
		v.reset(OpVAXSLLLconst)
		v.AuxInt = int32ToAuxInt(int32(log32(c)))
		v.AddArg(x)
		return true
	}
	// match: (MULLconst [c] x)
	// cond: isPowerOfTwo(c+1) && c >= 7
	// result: (SUBL (SLLLconst <v.Type> [int32(log32(c+1))] x) x)
	for {
		c := auxIntToInt32(v.AuxInt)
		x := v_0
		if !(isPowerOfTwo(c+1) && c >= 7) {
			break
		}
		v.reset(OpVAXSUBL)
		v0 := b.NewValue0(v.Pos, OpVAXSLLLconst, v.Type)
		v0.AuxInt = int32ToAuxInt(int32(log32(c + 1)))
		v0.AddArg(x)
		v.AddArg2(v0, x)
		return true
	}
	// match: (MULLconst [c] x)
	// cond: isPowerOfTwo(c-1) && c >= 17
	// result: (ADDL (SLLLconst <v.Type> [int32(log32(c-1))] x) x)
	for {
		c := auxIntToInt32(v.AuxInt)
		x := v_0
		if !(isPowerOfTwo(c-1) && c >= 17) {
			break
		}
		v.reset(OpVAXADDL)
		v0 := b.NewValue0(v.Pos, OpVAXSLLLconst, v.Type)
		v0.AuxInt = int32ToAuxInt(int32(log32(c - 1)))
		v0.AddArg(x)
		v.AddArg2(v0, x)
		return true
	}
	// match: (MULLconst [c] x)
	// cond: c%3 == 0 && isPowerOfTwo(c/3)
	// result: (SLLLconst [int32(log32(c/3))] (MOVAWidx <v.Type> x x))
	for {
		c := auxIntToInt32(v.AuxInt)
		x := v_0
		if !(c%3 == 0 && isPowerOfTwo(c/3)) {
			break
		}
		v.reset(OpVAXSLLLconst)
		v.AuxInt = int32ToAuxInt(int32(log32(c / 3)))
		v0 := b.NewValue0(v.Pos, OpVAXMOVAWidx, v.Type)
		v0.AddArg2(x, x)
		v.AddArg(v0)
		return true
	}
	// match: (MULLconst [c] x)
	// cond: c%5 == 0 && isPowerOfTwo(c/5)
	// result: (SLLLconst [int32(log32(c/5))] (MOVALidx <v.Type> x x))
	for {
		c := auxIntToInt32(v.AuxInt)
		x := v_0
		if !(c%5 == 0 && isPowerOfTwo(c/5)) {
			break
		}
		v.reset(OpVAXSLLLconst)
		v.AuxInt = int32ToAuxInt(int32(log32(c / 5)))
		v0 := b.NewValue0(v.Pos, OpVAXMOVALidx, v.Type)
		v0.AddArg2(x, x)
		v.AddArg(v0)
		return true
	}
	// match: (MULLconst [c] x)
	// cond: c%9 == 0 && isPowerOfTwo(c/9)
	// result: (SLLLconst [int32(log32(c/9))] (MOVAQidx <v.Type> x x))
	for {
		c := auxIntToInt32(v.AuxInt)
		x := v_0
		if !(c%9 == 0 && isPowerOfTwo(c/9)) {
			break
		}
		v.reset(OpVAXSLLLconst)
		v.AuxInt = int32ToAuxInt(int32(log32(c / 9)))
		v0 := b.NewValue0(v.Pos, OpVAXMOVAQidx, v.Type)
		v0.AddArg2(x, x)
		v.AddArg(v0)
		return true
	}
	// match: (MULLconst [c] (MOVLconst [d]))
	// result: (MOVLconst [c*d])
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(c * d)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXNEGL(v *Value) bool {
	v_0 := v.Args[0]
	// match: (NEGL (SUBL x y))
	// result: (SUBL y x)
	for {
		if v_0.Op != OpVAXSUBL {
			break
		}
		y := v_0.Args[1]
		x := v_0.Args[0]
		v.reset(OpVAXSUBL)
		v.AddArg2(y, x)
		return true
	}
	// match: (NEGL (NEGL x))
	// result: x
	for {
		if v_0.Op != OpVAXNEGL {
			break
		}
		x := v_0.Args[0]
		v.copyOf(x)
		return true
	}
	// match: (NEGL (MOVLconst [c]))
	// result: (MOVLconst [-c])
	for {
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(-c)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXNOTL(v *Value) bool {
	v_0 := v.Args[0]
	// match: (NOTL (NOTL x))
	// result: x
	for {
		if v_0.Op != OpVAXNOTL {
			break
		}
		x := v_0.Args[0]
		v.copyOf(x)
		return true
	}
	// match: (NOTL (MOVLconst [c]))
	// result: (MOVLconst [^c])
	for {
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(^c)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXORL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	b := v.Block
	typ := &b.Func.Config.Types
	// match: (ORL (SETLconst [a] x) (SETLconst [d] y))
	// cond: a == vaxCC(vaxNE, 0) && d == a
	// result: (SETLconst [a] (ORL <typ.UInt32> x y))
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			if v_0.Op != OpVAXSETLconst {
				continue
			}
			a := auxIntToInt64(v_0.AuxInt)
			x := v_0.Args[0]
			if v_1.Op != OpVAXSETLconst {
				continue
			}
			d := auxIntToInt64(v_1.AuxInt)
			y := v_1.Args[0]
			if !(a == vaxCC(vaxNE, 0) && d == a) {
				continue
			}
			v.reset(OpVAXSETLconst)
			v.AuxInt = int64ToAuxInt(a)
			v0 := b.NewValue0(v.Pos, OpVAXORL, typ.UInt32)
			v0.AddArg2(x, y)
			v.AddArg(v0)
			return true
		}
		break
	}
	// match: (ORL (SETL [a] x y) (SETL [d] w z))
	// cond: a == vaxNE && d == vaxNE
	// result: (SETLconst [vaxCC(vaxNE, 0)] (ORL <typ.UInt32> (XORL <typ.UInt32> x y) (XORL <typ.UInt32> w z)))
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			if v_0.Op != OpVAXSETL {
				continue
			}
			a := auxIntToInt64(v_0.AuxInt)
			y := v_0.Args[1]
			x := v_0.Args[0]
			if v_1.Op != OpVAXSETL {
				continue
			}
			d := auxIntToInt64(v_1.AuxInt)
			z := v_1.Args[1]
			w := v_1.Args[0]
			if !(a == vaxNE && d == vaxNE) {
				continue
			}
			v.reset(OpVAXSETLconst)
			v.AuxInt = int64ToAuxInt(vaxCC(vaxNE, 0))
			v0 := b.NewValue0(v.Pos, OpVAXORL, typ.UInt32)
			v1 := b.NewValue0(v.Pos, OpVAXXORL, typ.UInt32)
			v1.AddArg2(x, y)
			v2 := b.NewValue0(v.Pos, OpVAXXORL, typ.UInt32)
			v2.AddArg2(w, z)
			v0.AddArg2(v1, v2)
			v.AddArg(v0)
			return true
		}
		break
	}
	// match: (ORL x (MOVLconst [c]))
	// result: (ORLconst [c] x)
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			x := v_0
			if v_1.Op != OpVAXMOVLconst {
				continue
			}
			c := auxIntToInt32(v_1.AuxInt)
			v.reset(OpVAXORLconst)
			v.AuxInt = int32ToAuxInt(c)
			v.AddArg(x)
			return true
		}
		break
	}
	// match: (ORL x x)
	// result: x
	for {
		x := v_0
		if x != v_1 {
			break
		}
		v.copyOf(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXORLconst(v *Value) bool {
	v_0 := v.Args[0]
	// match: (ORLconst [0] x)
	// result: x
	for {
		if auxIntToInt32(v.AuxInt) != 0 {
			break
		}
		x := v_0
		v.copyOf(x)
		return true
	}
	// match: (ORLconst [-1] _)
	// result: (MOVLconst [-1])
	for {
		if auxIntToInt32(v.AuxInt) != -1 {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(-1)
		return true
	}
	// match: (ORLconst [c] (MOVLconst [d]))
	// result: (MOVLconst [c|d])
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(c | d)
		return true
	}
	// match: (ORLconst [c] (ORLconst [d] x))
	// result: (ORLconst [c|d] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXORLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXORLconst)
		v.AuxInt = int32ToAuxInt(c | d)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXROTL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (ROTL x (MOVLconst [c]))
	// result: (ROTLconst [c&31] x)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		v.reset(OpVAXROTLconst)
		v.AuxInt = int32ToAuxInt(c & 31)
		v.AddArg(x)
		return true
	}
	// match: (ROTL x (MOVBLZX y))
	// result: (ROTL x y)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVBLZX {
			break
		}
		y := v_1.Args[0]
		v.reset(OpVAXROTL)
		v.AddArg2(x, y)
		return true
	}
	// match: (ROTL x (MOVBLSX y))
	// result: (ROTL x y)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVBLSX {
			break
		}
		y := v_1.Args[0]
		v.reset(OpVAXROTL)
		v.AddArg2(x, y)
		return true
	}
	// match: (ROTL x (MOVWLZX y))
	// result: (ROTL x y)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVWLZX {
			break
		}
		y := v_1.Args[0]
		v.reset(OpVAXROTL)
		v.AddArg2(x, y)
		return true
	}
	// match: (ROTL x (MOVWLSX y))
	// result: (ROTL x y)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVWLSX {
			break
		}
		y := v_1.Args[0]
		v.reset(OpVAXROTL)
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXROTLconst(v *Value) bool {
	v_0 := v.Args[0]
	// match: (ROTLconst [c] (ROTLconst [d] x))
	// result: (ROTLconst [(c+d)&31] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXROTLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXROTLconst)
		v.AuxInt = int32ToAuxInt((c + d) & 31)
		v.AddArg(x)
		return true
	}
	// match: (ROTLconst [0] x)
	// result: x
	for {
		if auxIntToInt32(v.AuxInt) != 0 {
			break
		}
		x := v_0
		v.copyOf(x)
		return true
	}
	// match: (ROTLconst [c] (MOVLconst [d]))
	// result: (MOVLconst [int32(uint32(d)<<uint32(c)|uint32(d)>>uint32(32-c))])
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(int32(uint32(d)<<uint32(c) | uint32(d)>>uint32(32-c)))
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXRSBLconst(v *Value) bool {
	v_0 := v.Args[0]
	// match: (RSBLconst [0] x)
	// result: (NEGL x)
	for {
		if auxIntToInt32(v.AuxInt) != 0 {
			break
		}
		x := v_0
		v.reset(OpVAXNEGL)
		v.AddArg(x)
		return true
	}
	// match: (RSBLconst [c] (MOVLconst [d]))
	// result: (MOVLconst [c-d])
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(c - d)
		return true
	}
	// match: (RSBLconst [c] (ADDLconst [d] x))
	// result: (RSBLconst [c-d] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXADDLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXRSBLconst)
		v.AuxInt = int32ToAuxInt(c - d)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSBWC(v *Value) bool {
	v_2 := v.Args[2]
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SBWC x (MOVLconst [c]) f)
	// result: (SBWCconst [c] x f)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		f := v_2
		v.reset(OpVAXSBWCconst)
		v.AuxInt = int32ToAuxInt(c)
		v.AddArg2(x, f)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSETB(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SETB [cc] x (MOVLconst [c]))
	// result: (SETBconst [vaxCC(cc, int32(int8(c)))] x)
	for {
		cc := auxIntToInt64(v.AuxInt)
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		v.reset(OpVAXSETBconst)
		v.AuxInt = int64ToAuxInt(vaxCC(cc, int32(int8(c))))
		v.AddArg(x)
		return true
	}
	// match: (SETB [cc] (MOVLconst [c]) x)
	// result: (SETBconst [vaxCC(vaxCondSwap(cc), int32(int8(c)))] x)
	for {
		cc := auxIntToInt64(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		x := v_1
		v.reset(OpVAXSETBconst)
		v.AuxInt = int64ToAuxInt(vaxCC(vaxCondSwap(cc), int32(int8(c))))
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSETBITL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SETBITL [cc] x (MOVLconst [c]))
	// result: (SETBITLconst [vaxCC(cc, c)] x)
	for {
		cc := auxIntToInt64(v.AuxInt)
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			x := v_0
			if v_1.Op != OpVAXMOVLconst {
				continue
			}
			c := auxIntToInt32(v_1.AuxInt)
			v.reset(OpVAXSETBITLconst)
			v.AuxInt = int64ToAuxInt(vaxCC(cc, c))
			v.AddArg(x)
			return true
		}
		break
	}
	return false
}
func rewriteValueVAX_OpVAXSETBITLconst(v *Value) bool {
	v_0 := v.Args[0]
	// match: (SETBITLconst [a] (MOVLconst [c]))
	// result: (MOVLconst [b2i32(vaxCondTrue(vaxCondOf(a), c&vaxConstOf(a), 0))])
	for {
		a := auxIntToInt64(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(b2i32(vaxCondTrue(vaxCondOf(a), c&vaxConstOf(a), 0)))
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSETBconst(v *Value) bool {
	v_0 := v.Args[0]
	// match: (SETBconst [a] (MOVLconst [c]))
	// result: (MOVLconst [b2i32(vaxCondTrue(vaxCondOf(a), int32(int8(c)), vaxConstOf(a)))])
	for {
		a := auxIntToInt64(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(b2i32(vaxCondTrue(vaxCondOf(a), int32(int8(c)), vaxConstOf(a))))
		return true
	}
	// match: (SETBconst [a] x)
	// cond: vaxConstOf(a) == 0 && vaxCondOf(a) == vaxUGT
	// result: (SETBconst [vaxCC(vaxNE, 0)] x)
	for {
		a := auxIntToInt64(v.AuxInt)
		x := v_0
		if !(vaxConstOf(a) == 0 && vaxCondOf(a) == vaxUGT) {
			break
		}
		v.reset(OpVAXSETBconst)
		v.AuxInt = int64ToAuxInt(vaxCC(vaxNE, 0))
		v.AddArg(x)
		return true
	}
	// match: (SETBconst [a] x)
	// cond: vaxConstOf(a) == 0 && vaxCondOf(a) == vaxULE
	// result: (SETBconst [vaxCC(vaxEQ, 0)] x)
	for {
		a := auxIntToInt64(v.AuxInt)
		x := v_0
		if !(vaxConstOf(a) == 0 && vaxCondOf(a) == vaxULE) {
			break
		}
		v.reset(OpVAXSETBconst)
		v.AuxInt = int64ToAuxInt(vaxCC(vaxEQ, 0))
		v.AddArg(x)
		return true
	}
	// match: (SETBconst [a] _)
	// cond: vaxConstOf(a) == 0 && vaxCondOf(a) == vaxULT
	// result: (MOVLconst [0])
	for {
		a := auxIntToInt64(v.AuxInt)
		if !(vaxConstOf(a) == 0 && vaxCondOf(a) == vaxULT) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	// match: (SETBconst [a] _)
	// cond: vaxConstOf(a) == 0 && vaxCondOf(a) == vaxUGE
	// result: (MOVLconst [1])
	for {
		a := auxIntToInt64(v.AuxInt)
		if !(vaxConstOf(a) == 0 && vaxCondOf(a) == vaxUGE) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(1)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSETL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SETL [cc] x (MOVLconst [c]))
	// result: (SETLconst [vaxCC(cc, c)] x)
	for {
		cc := auxIntToInt64(v.AuxInt)
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		v.reset(OpVAXSETLconst)
		v.AuxInt = int64ToAuxInt(vaxCC(cc, c))
		v.AddArg(x)
		return true
	}
	// match: (SETL [cc] (MOVLconst [c]) x)
	// result: (SETLconst [vaxCC(vaxCondSwap(cc), c)] x)
	for {
		cc := auxIntToInt64(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		x := v_1
		v.reset(OpVAXSETLconst)
		v.AuxInt = int64ToAuxInt(vaxCC(vaxCondSwap(cc), c))
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSETLconst(v *Value) bool {
	v_0 := v.Args[0]
	// match: (SETLconst [a] (MOVLconst [c]))
	// result: (MOVLconst [b2i32(vaxCondTrue(vaxCondOf(a), c, vaxConstOf(a)))])
	for {
		a := auxIntToInt64(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(b2i32(vaxCondTrue(vaxCondOf(a), c, vaxConstOf(a))))
		return true
	}
	// match: (SETLconst [a] x)
	// cond: vaxConstOf(a) == 0 && vaxCondOf(a) == vaxUGT
	// result: (SETLconst [vaxCC(vaxNE, 0)] x)
	for {
		a := auxIntToInt64(v.AuxInt)
		x := v_0
		if !(vaxConstOf(a) == 0 && vaxCondOf(a) == vaxUGT) {
			break
		}
		v.reset(OpVAXSETLconst)
		v.AuxInt = int64ToAuxInt(vaxCC(vaxNE, 0))
		v.AddArg(x)
		return true
	}
	// match: (SETLconst [a] x)
	// cond: vaxConstOf(a) == 0 && vaxCondOf(a) == vaxULE
	// result: (SETLconst [vaxCC(vaxEQ, 0)] x)
	for {
		a := auxIntToInt64(v.AuxInt)
		x := v_0
		if !(vaxConstOf(a) == 0 && vaxCondOf(a) == vaxULE) {
			break
		}
		v.reset(OpVAXSETLconst)
		v.AuxInt = int64ToAuxInt(vaxCC(vaxEQ, 0))
		v.AddArg(x)
		return true
	}
	// match: (SETLconst [a] _)
	// cond: vaxConstOf(a) == 0 && vaxCondOf(a) == vaxULT
	// result: (MOVLconst [0])
	for {
		a := auxIntToInt64(v.AuxInt)
		if !(vaxConstOf(a) == 0 && vaxCondOf(a) == vaxULT) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	// match: (SETLconst [a] _)
	// cond: vaxConstOf(a) == 0 && vaxCondOf(a) == vaxUGE
	// result: (MOVLconst [1])
	for {
		a := auxIntToInt64(v.AuxInt)
		if !(vaxConstOf(a) == 0 && vaxCondOf(a) == vaxUGE) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(1)
		return true
	}
	// match: (SETLconst [a] (ANDL x y))
	// cond: vaxConstOf(a) == 0 && vaxCondSigned(vaxCondOf(a))
	// result: (SETBITL [vaxCondOf(a)] x y)
	for {
		a := auxIntToInt64(v.AuxInt)
		if v_0.Op != OpVAXANDL {
			break
		}
		y := v_0.Args[1]
		x := v_0.Args[0]
		if !(vaxConstOf(a) == 0 && vaxCondSigned(vaxCondOf(a))) {
			break
		}
		v.reset(OpVAXSETBITL)
		v.AuxInt = int64ToAuxInt(vaxCondOf(a))
		v.AddArg2(x, y)
		return true
	}
	// match: (SETLconst [a] (ANDLconst [m] x))
	// cond: vaxConstOf(a) == 0 && vaxCondSigned(vaxCondOf(a))
	// result: (SETBITLconst [vaxCC(vaxCondOf(a), m)] x)
	for {
		a := auxIntToInt64(v.AuxInt)
		if v_0.Op != OpVAXANDLconst {
			break
		}
		m := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		if !(vaxConstOf(a) == 0 && vaxCondSigned(vaxCondOf(a))) {
			break
		}
		v.reset(OpVAXSETBITLconst)
		v.AuxInt = int64ToAuxInt(vaxCC(vaxCondOf(a), m))
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSETW(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SETW [cc] x (MOVLconst [c]))
	// result: (SETWconst [vaxCC(cc, int32(int16(c)))] x)
	for {
		cc := auxIntToInt64(v.AuxInt)
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		v.reset(OpVAXSETWconst)
		v.AuxInt = int64ToAuxInt(vaxCC(cc, int32(int16(c))))
		v.AddArg(x)
		return true
	}
	// match: (SETW [cc] (MOVLconst [c]) x)
	// result: (SETWconst [vaxCC(vaxCondSwap(cc), int32(int16(c)))] x)
	for {
		cc := auxIntToInt64(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		x := v_1
		v.reset(OpVAXSETWconst)
		v.AuxInt = int64ToAuxInt(vaxCC(vaxCondSwap(cc), int32(int16(c))))
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSETWconst(v *Value) bool {
	v_0 := v.Args[0]
	// match: (SETWconst [a] (MOVLconst [c]))
	// result: (MOVLconst [b2i32(vaxCondTrue(vaxCondOf(a), int32(int16(c)), vaxConstOf(a)))])
	for {
		a := auxIntToInt64(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(b2i32(vaxCondTrue(vaxCondOf(a), int32(int16(c)), vaxConstOf(a))))
		return true
	}
	// match: (SETWconst [a] x)
	// cond: vaxConstOf(a) == 0 && vaxCondOf(a) == vaxUGT
	// result: (SETWconst [vaxCC(vaxNE, 0)] x)
	for {
		a := auxIntToInt64(v.AuxInt)
		x := v_0
		if !(vaxConstOf(a) == 0 && vaxCondOf(a) == vaxUGT) {
			break
		}
		v.reset(OpVAXSETWconst)
		v.AuxInt = int64ToAuxInt(vaxCC(vaxNE, 0))
		v.AddArg(x)
		return true
	}
	// match: (SETWconst [a] x)
	// cond: vaxConstOf(a) == 0 && vaxCondOf(a) == vaxULE
	// result: (SETWconst [vaxCC(vaxEQ, 0)] x)
	for {
		a := auxIntToInt64(v.AuxInt)
		x := v_0
		if !(vaxConstOf(a) == 0 && vaxCondOf(a) == vaxULE) {
			break
		}
		v.reset(OpVAXSETWconst)
		v.AuxInt = int64ToAuxInt(vaxCC(vaxEQ, 0))
		v.AddArg(x)
		return true
	}
	// match: (SETWconst [a] _)
	// cond: vaxConstOf(a) == 0 && vaxCondOf(a) == vaxULT
	// result: (MOVLconst [0])
	for {
		a := auxIntToInt64(v.AuxInt)
		if !(vaxConstOf(a) == 0 && vaxCondOf(a) == vaxULT) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	// match: (SETWconst [a] _)
	// cond: vaxConstOf(a) == 0 && vaxCondOf(a) == vaxUGE
	// result: (MOVLconst [1])
	for {
		a := auxIntToInt64(v.AuxInt)
		if !(vaxConstOf(a) == 0 && vaxCondOf(a) == vaxUGE) {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(1)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSLLL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SLLL x (MOVLconst [c]))
	// cond: uint32(c) < 32
	// result: (SLLLconst [c] x)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		if !(uint32(c) < 32) {
			break
		}
		v.reset(OpVAXSLLLconst)
		v.AuxInt = int32ToAuxInt(c)
		v.AddArg(x)
		return true
	}
	// match: (SLLL x (MOVBLZX y))
	// result: (SLLL x y)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVBLZX {
			break
		}
		y := v_1.Args[0]
		v.reset(OpVAXSLLL)
		v.AddArg2(x, y)
		return true
	}
	// match: (SLLL x (MOVBLSX y))
	// result: (SLLL x y)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVBLSX {
			break
		}
		y := v_1.Args[0]
		v.reset(OpVAXSLLL)
		v.AddArg2(x, y)
		return true
	}
	// match: (SLLL x (MOVWLZX y))
	// result: (SLLL x y)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVWLZX {
			break
		}
		y := v_1.Args[0]
		v.reset(OpVAXSLLL)
		v.AddArg2(x, y)
		return true
	}
	// match: (SLLL x (MOVWLSX y))
	// result: (SLLL x y)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVWLSX {
			break
		}
		y := v_1.Args[0]
		v.reset(OpVAXSLLL)
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSLLLconst(v *Value) bool {
	v_0 := v.Args[0]
	// match: (SLLLconst [0] x)
	// result: x
	for {
		if auxIntToInt32(v.AuxInt) != 0 {
			break
		}
		x := v_0
		v.copyOf(x)
		return true
	}
	// match: (SLLLconst [c] (SLLLconst [d] x))
	// cond: c+d < 32
	// result: (SLLLconst [c+d] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXSLLLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		if !(c+d < 32) {
			break
		}
		v.reset(OpVAXSLLLconst)
		v.AuxInt = int32ToAuxInt(c + d)
		v.AddArg(x)
		return true
	}
	// match: (SLLLconst [c] (MOVLconst [d]))
	// result: (MOVLconst [d<<uint32(c)])
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(d << uint32(c))
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSRAL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SRAL x (MOVLconst [c]))
	// cond: uint32(c) < 32
	// result: (SRALconst [c] x)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		if !(uint32(c) < 32) {
			break
		}
		v.reset(OpVAXSRALconst)
		v.AuxInt = int32ToAuxInt(c)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSRALconst(v *Value) bool {
	v_0 := v.Args[0]
	// match: (SRALconst [0] x)
	// result: x
	for {
		if auxIntToInt32(v.AuxInt) != 0 {
			break
		}
		x := v_0
		v.copyOf(x)
		return true
	}
	// match: (SRALconst [c] (SLLLconst [d] x))
	// cond: c >= d
	// result: (EXTV [vaxField(c-d, 32-c)] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXSLLLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		if !(c >= d) {
			break
		}
		v.reset(OpVAXEXTV)
		v.AuxInt = int32ToAuxInt(vaxField(c-d, 32-c))
		v.AddArg(x)
		return true
	}
	// match: (SRALconst [c] (SRALconst [d] x))
	// result: (SRALconst [min(c+d, 31)] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXSRALconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXSRALconst)
		v.AuxInt = int32ToAuxInt(min(c+d, 31))
		v.AddArg(x)
		return true
	}
	// match: (SRALconst [c] (MOVLconst [d]))
	// result: (MOVLconst [d>>uint32(c)])
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(d >> uint32(c))
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSRLL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SRLL x (MOVLconst [c]))
	// cond: uint32(c) < 32
	// result: (SRLLconst [c] x)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		if !(uint32(c) < 32) {
			break
		}
		v.reset(OpVAXSRLLconst)
		v.AuxInt = int32ToAuxInt(c)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSRLLconst(v *Value) bool {
	v_0 := v.Args[0]
	// match: (SRLLconst [0] x)
	// result: x
	for {
		if auxIntToInt32(v.AuxInt) != 0 {
			break
		}
		x := v_0
		v.copyOf(x)
		return true
	}
	// match: (SRLLconst [c] (SLLLconst [d] x))
	// cond: c >= d
	// result: (EXTZV [vaxField(c-d, 32-c)] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXSLLLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		if !(c >= d) {
			break
		}
		v.reset(OpVAXEXTZV)
		v.AuxInt = int32ToAuxInt(vaxField(c-d, 32-c))
		v.AddArg(x)
		return true
	}
	// match: (SRLLconst [c] (SRLLconst [d] x))
	// cond: c+d < 32
	// result: (SRLLconst [c+d] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXSRLLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		if !(c+d < 32) {
			break
		}
		v.reset(OpVAXSRLLconst)
		v.AuxInt = int32ToAuxInt(c + d)
		v.AddArg(x)
		return true
	}
	// match: (SRLLconst [c] (MOVLconst [d]))
	// result: (MOVLconst [int32(uint32(d)>>uint32(c))])
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(int32(uint32(d) >> uint32(c)))
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSUBL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SUBL x (MOVLconst [c]))
	// result: (ADDLconst [-c] x)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		v.reset(OpVAXADDLconst)
		v.AuxInt = int32ToAuxInt(-c)
		v.AddArg(x)
		return true
	}
	// match: (SUBL (MOVLconst [c]) x)
	// result: (RSBLconst [c] x)
	for {
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_0.AuxInt)
		x := v_1
		v.reset(OpVAXRSBLconst)
		v.AuxInt = int32ToAuxInt(c)
		v.AddArg(x)
		return true
	}
	// match: (SUBL x (NEGL y))
	// result: (ADDL x y)
	for {
		x := v_0
		if v_1.Op != OpVAXNEGL {
			break
		}
		y := v_1.Args[0]
		v.reset(OpVAXADDL)
		v.AddArg2(x, y)
		return true
	}
	// match: (SUBL x x)
	// result: (MOVLconst [0])
	for {
		x := v_0
		if x != v_1 {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXSUBLcarry(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SUBLcarry x (MOVLconst [c]))
	// result: (SUBLconstcarry [c] x)
	for {
		x := v_0
		if v_1.Op != OpVAXMOVLconst {
			break
		}
		c := auxIntToInt32(v_1.AuxInt)
		v.reset(OpVAXSUBLconstcarry)
		v.AuxInt = int32ToAuxInt(c)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXXORL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (XORL x (MOVLconst [c]))
	// result: (XORLconst [c] x)
	for {
		for _i0 := 0; _i0 <= 1; _i0, v_0, v_1 = _i0+1, v_1, v_0 {
			x := v_0
			if v_1.Op != OpVAXMOVLconst {
				continue
			}
			c := auxIntToInt32(v_1.AuxInt)
			v.reset(OpVAXXORLconst)
			v.AuxInt = int32ToAuxInt(c)
			v.AddArg(x)
			return true
		}
		break
	}
	// match: (XORL x x)
	// result: (MOVLconst [0])
	for {
		x := v_0
		if x != v_1 {
			break
		}
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(0)
		return true
	}
	return false
}
func rewriteValueVAX_OpVAXXORLconst(v *Value) bool {
	v_0 := v.Args[0]
	// match: (XORLconst [1] (SETL [cc] x y))
	// result: (SETL [cc^1] x y)
	for {
		if auxIntToInt32(v.AuxInt) != 1 || v_0.Op != OpVAXSETL {
			break
		}
		cc := auxIntToInt64(v_0.AuxInt)
		y := v_0.Args[1]
		x := v_0.Args[0]
		v.reset(OpVAXSETL)
		v.AuxInt = int64ToAuxInt(cc ^ 1)
		v.AddArg2(x, y)
		return true
	}
	// match: (XORLconst [1] (SETW [cc] x y))
	// result: (SETW [cc^1] x y)
	for {
		if auxIntToInt32(v.AuxInt) != 1 || v_0.Op != OpVAXSETW {
			break
		}
		cc := auxIntToInt64(v_0.AuxInt)
		y := v_0.Args[1]
		x := v_0.Args[0]
		v.reset(OpVAXSETW)
		v.AuxInt = int64ToAuxInt(cc ^ 1)
		v.AddArg2(x, y)
		return true
	}
	// match: (XORLconst [1] (SETB [cc] x y))
	// result: (SETB [cc^1] x y)
	for {
		if auxIntToInt32(v.AuxInt) != 1 || v_0.Op != OpVAXSETB {
			break
		}
		cc := auxIntToInt64(v_0.AuxInt)
		y := v_0.Args[1]
		x := v_0.Args[0]
		v.reset(OpVAXSETB)
		v.AuxInt = int64ToAuxInt(cc ^ 1)
		v.AddArg2(x, y)
		return true
	}
	// match: (XORLconst [1] (SETBITL [cc] x y))
	// result: (SETBITL [cc^1] x y)
	for {
		if auxIntToInt32(v.AuxInt) != 1 || v_0.Op != OpVAXSETBITL {
			break
		}
		cc := auxIntToInt64(v_0.AuxInt)
		y := v_0.Args[1]
		x := v_0.Args[0]
		v.reset(OpVAXSETBITL)
		v.AuxInt = int64ToAuxInt(cc ^ 1)
		v.AddArg2(x, y)
		return true
	}
	// match: (XORLconst [1] (SETLconst [a] x))
	// result: (SETLconst [a^(1<<32)] x)
	for {
		if auxIntToInt32(v.AuxInt) != 1 || v_0.Op != OpVAXSETLconst {
			break
		}
		a := auxIntToInt64(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXSETLconst)
		v.AuxInt = int64ToAuxInt(a ^ (1 << 32))
		v.AddArg(x)
		return true
	}
	// match: (XORLconst [1] (SETWconst [a] x))
	// result: (SETWconst [a^(1<<32)] x)
	for {
		if auxIntToInt32(v.AuxInt) != 1 || v_0.Op != OpVAXSETWconst {
			break
		}
		a := auxIntToInt64(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXSETWconst)
		v.AuxInt = int64ToAuxInt(a ^ (1 << 32))
		v.AddArg(x)
		return true
	}
	// match: (XORLconst [1] (SETBconst [a] x))
	// result: (SETBconst [a^(1<<32)] x)
	for {
		if auxIntToInt32(v.AuxInt) != 1 || v_0.Op != OpVAXSETBconst {
			break
		}
		a := auxIntToInt64(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXSETBconst)
		v.AuxInt = int64ToAuxInt(a ^ (1 << 32))
		v.AddArg(x)
		return true
	}
	// match: (XORLconst [1] (SETBITLconst [a] x))
	// result: (SETBITLconst [a^(1<<32)] x)
	for {
		if auxIntToInt32(v.AuxInt) != 1 || v_0.Op != OpVAXSETBITLconst {
			break
		}
		a := auxIntToInt64(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXSETBITLconst)
		v.AuxInt = int64ToAuxInt(a ^ (1 << 32))
		v.AddArg(x)
		return true
	}
	// match: (XORLconst [0] x)
	// result: x
	for {
		if auxIntToInt32(v.AuxInt) != 0 {
			break
		}
		x := v_0
		v.copyOf(x)
		return true
	}
	// match: (XORLconst [-1] x)
	// result: (NOTL x)
	for {
		if auxIntToInt32(v.AuxInt) != -1 {
			break
		}
		x := v_0
		v.reset(OpVAXNOTL)
		v.AddArg(x)
		return true
	}
	// match: (XORLconst [c] (MOVLconst [d]))
	// result: (MOVLconst [c^d])
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXMOVLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		v.reset(OpVAXMOVLconst)
		v.AuxInt = int32ToAuxInt(c ^ d)
		return true
	}
	// match: (XORLconst [c] (XORLconst [d] x))
	// result: (XORLconst [c^d] x)
	for {
		c := auxIntToInt32(v.AuxInt)
		if v_0.Op != OpVAXXORLconst {
			break
		}
		d := auxIntToInt32(v_0.AuxInt)
		x := v_0.Args[0]
		v.reset(OpVAXXORLconst)
		v.AuxInt = int32ToAuxInt(c ^ d)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueVAX_OpZero(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (Zero [0] _ mem)
	// result: mem
	for {
		if auxIntToInt64(v.AuxInt) != 0 {
			break
		}
		mem := v_1
		v.copyOf(mem)
		return true
	}
	// match: (Zero [1] ptr mem)
	// result: (MOVBstoreconst [0] ptr mem)
	for {
		if auxIntToInt64(v.AuxInt) != 1 {
			break
		}
		ptr := v_0
		mem := v_1
		v.reset(OpVAXMOVBstoreconst)
		v.AuxInt = valAndOffToAuxInt(0)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (Zero [2] ptr mem)
	// result: (MOVWstoreconst [0] ptr mem)
	for {
		if auxIntToInt64(v.AuxInt) != 2 {
			break
		}
		ptr := v_0
		mem := v_1
		v.reset(OpVAXMOVWstoreconst)
		v.AuxInt = valAndOffToAuxInt(0)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (Zero [4] ptr mem)
	// result: (MOVLstoreconst [0] ptr mem)
	for {
		if auxIntToInt64(v.AuxInt) != 4 {
			break
		}
		ptr := v_0
		mem := v_1
		v.reset(OpVAXMOVLstoreconst)
		v.AuxInt = valAndOffToAuxInt(0)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (Zero [s] ptr mem)
	// cond: (s == 3 || s > 4 && s <= vaxMoveQMax)
	// result: (ZeroQ [s] ptr mem)
	for {
		s := auxIntToInt64(v.AuxInt)
		ptr := v_0
		mem := v_1
		if !(s == 3 || s > 4 && s <= vaxMoveQMax) {
			break
		}
		v.reset(OpVAXZeroQ)
		v.AuxInt = int64ToAuxInt(s)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (Zero [s] ptr mem)
	// cond: s > vaxMoveQMax && s <= vaxMoveCMax
	// result: (ZeroC [s] ptr mem)
	for {
		s := auxIntToInt64(v.AuxInt)
		ptr := v_0
		mem := v_1
		if !(s > vaxMoveQMax && s <= vaxMoveCMax) {
			break
		}
		v.reset(OpVAXZeroC)
		v.AuxInt = int64ToAuxInt(s)
		v.AddArg2(ptr, mem)
		return true
	}
	// match: (Zero [s] ptr mem)
	// cond: s > vaxMoveCMax
	// result: (ZeroLoop [s] ptr mem)
	for {
		s := auxIntToInt64(v.AuxInt)
		ptr := v_0
		mem := v_1
		if !(s > vaxMoveCMax) {
			break
		}
		v.reset(OpVAXZeroLoop)
		v.AuxInt = int64ToAuxInt(s)
		v.AddArg2(ptr, mem)
		return true
	}
	return false
}
func rewriteBlockVAX(b *Block) bool {
	switch b.Kind {
	case BlockVAXBLBS:
		// match: (BLBS (SETL [cc] x y) yes no)
		// result: (BR [cc] (CMPL x y) yes no)
		for b.Controls[0].Op == OpVAXSETL {
			v_0 := b.Controls[0]
			cc := auxIntToInt64(v_0.AuxInt)
			y := v_0.Args[1]
			x := v_0.Args[0]
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPL, types.TypeFlags)
			v0.AddArg2(x, y)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(cc)
			return true
		}
		// match: (BLBS (SETW [cc] x y) yes no)
		// result: (BR [cc] (CMPW x y) yes no)
		for b.Controls[0].Op == OpVAXSETW {
			v_0 := b.Controls[0]
			cc := auxIntToInt64(v_0.AuxInt)
			y := v_0.Args[1]
			x := v_0.Args[0]
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPW, types.TypeFlags)
			v0.AddArg2(x, y)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(cc)
			return true
		}
		// match: (BLBS (SETB [cc] x y) yes no)
		// result: (BR [cc] (CMPB x y) yes no)
		for b.Controls[0].Op == OpVAXSETB {
			v_0 := b.Controls[0]
			cc := auxIntToInt64(v_0.AuxInt)
			y := v_0.Args[1]
			x := v_0.Args[0]
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPB, types.TypeFlags)
			v0.AddArg2(x, y)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(cc)
			return true
		}
		// match: (BLBS (SETLconst [a] x) yes no)
		// result: (BR [vaxCondOf(a)] (CMPLconst [vaxConstOf(a)] x) yes no)
		for b.Controls[0].Op == OpVAXSETLconst {
			v_0 := b.Controls[0]
			a := auxIntToInt64(v_0.AuxInt)
			x := v_0.Args[0]
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPLconst, types.TypeFlags)
			v0.AuxInt = int32ToAuxInt(vaxConstOf(a))
			v0.AddArg(x)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(vaxCondOf(a))
			return true
		}
		// match: (BLBS (SETWconst [a] x) yes no)
		// result: (BR [vaxCondOf(a)] (CMPWconst [vaxConstOf(a)] x) yes no)
		for b.Controls[0].Op == OpVAXSETWconst {
			v_0 := b.Controls[0]
			a := auxIntToInt64(v_0.AuxInt)
			x := v_0.Args[0]
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPWconst, types.TypeFlags)
			v0.AuxInt = int32ToAuxInt(vaxConstOf(a))
			v0.AddArg(x)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(vaxCondOf(a))
			return true
		}
		// match: (BLBS (SETBconst [a] x) yes no)
		// result: (BR [vaxCondOf(a)] (CMPBconst [vaxConstOf(a)] x) yes no)
		for b.Controls[0].Op == OpVAXSETBconst {
			v_0 := b.Controls[0]
			a := auxIntToInt64(v_0.AuxInt)
			x := v_0.Args[0]
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPBconst, types.TypeFlags)
			v0.AuxInt = int32ToAuxInt(vaxConstOf(a))
			v0.AddArg(x)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(vaxCondOf(a))
			return true
		}
		// match: (BLBS (SETBITL [cc] x y) yes no)
		// result: (BR [cc] (BITL x y) yes no)
		for b.Controls[0].Op == OpVAXSETBITL {
			v_0 := b.Controls[0]
			cc := auxIntToInt64(v_0.AuxInt)
			_ = v_0.Args[1]
			v_0_0 := v_0.Args[0]
			v_0_1 := v_0.Args[1]
			for _i0 := 0; _i0 <= 1; _i0, v_0_0, v_0_1 = _i0+1, v_0_1, v_0_0 {
				x := v_0_0
				y := v_0_1
				v0 := b.NewValue0(v_0.Pos, OpVAXBITL, types.TypeFlags)
				v0.AddArg2(x, y)
				b.resetWithControl(BlockVAXBR, v0)
				b.AuxInt = int64ToAuxInt(cc)
				return true
			}
		}
		// match: (BLBS (SETBITLconst [a] x) yes no)
		// result: (BR [vaxCondOf(a)] (BITLconst [vaxConstOf(a)] x) yes no)
		for b.Controls[0].Op == OpVAXSETBITLconst {
			v_0 := b.Controls[0]
			a := auxIntToInt64(v_0.AuxInt)
			x := v_0.Args[0]
			v0 := b.NewValue0(v_0.Pos, OpVAXBITLconst, types.TypeFlags)
			v0.AuxInt = int32ToAuxInt(vaxConstOf(a))
			v0.AddArg(x)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(vaxCondOf(a))
			return true
		}
		// match: (BLBS (XORLconst [c] x) yes no)
		// cond: c&1 != 0
		// result: (BLBS x no yes)
		for b.Controls[0].Op == OpVAXXORLconst {
			v_0 := b.Controls[0]
			c := auxIntToInt32(v_0.AuxInt)
			x := v_0.Args[0]
			if !(c&1 != 0) {
				break
			}
			b.resetWithControl(BlockVAXBLBS, x)
			b.swapSuccessors()
			return true
		}
		// match: (BLBS (XORLconst [c] x) yes no)
		// cond: c&1 == 0
		// result: (BLBS x yes no)
		for b.Controls[0].Op == OpVAXXORLconst {
			v_0 := b.Controls[0]
			c := auxIntToInt32(v_0.AuxInt)
			x := v_0.Args[0]
			if !(c&1 == 0) {
				break
			}
			b.resetWithControl(BlockVAXBLBS, x)
			return true
		}
		// match: (BLBS (MOVBLZX x) yes no)
		// result: (BLBS x yes no)
		for b.Controls[0].Op == OpVAXMOVBLZX {
			v_0 := b.Controls[0]
			x := v_0.Args[0]
			b.resetWithControl(BlockVAXBLBS, x)
			return true
		}
		// match: (BLBS (MOVBLSX x) yes no)
		// result: (BLBS x yes no)
		for b.Controls[0].Op == OpVAXMOVBLSX {
			v_0 := b.Controls[0]
			x := v_0.Args[0]
			b.resetWithControl(BlockVAXBLBS, x)
			return true
		}
		// match: (BLBS (MOVWLZX x) yes no)
		// result: (BLBS x yes no)
		for b.Controls[0].Op == OpVAXMOVWLZX {
			v_0 := b.Controls[0]
			x := v_0.Args[0]
			b.resetWithControl(BlockVAXBLBS, x)
			return true
		}
		// match: (BLBS (MOVWLSX x) yes no)
		// result: (BLBS x yes no)
		for b.Controls[0].Op == OpVAXMOVWLSX {
			v_0 := b.Controls[0]
			x := v_0.Args[0]
			b.resetWithControl(BlockVAXBLBS, x)
			return true
		}
		// match: (BLBS (MOVLconst [c]) yes no)
		// cond: c&1 != 0
		// result: (First yes no)
		for b.Controls[0].Op == OpVAXMOVLconst {
			v_0 := b.Controls[0]
			c := auxIntToInt32(v_0.AuxInt)
			if !(c&1 != 0) {
				break
			}
			b.Reset(BlockFirst)
			return true
		}
		// match: (BLBS (MOVLconst [c]) yes no)
		// cond: c&1 == 0
		// result: (First no yes)
		for b.Controls[0].Op == OpVAXMOVLconst {
			v_0 := b.Controls[0]
			c := auxIntToInt32(v_0.AuxInt)
			if !(c&1 == 0) {
				break
			}
			b.Reset(BlockFirst)
			b.swapSuccessors()
			return true
		}
	case BlockVAXBR:
		// match: (BR [cc] (CMPL (MOVLconst [c]) x) yes no)
		// result: (BR [vaxCondSwap(cc)] (CMPLconst x [c]) yes no)
		for b.Controls[0].Op == OpVAXCMPL {
			v_0 := b.Controls[0]
			x := v_0.Args[1]
			v_0_0 := v_0.Args[0]
			if v_0_0.Op != OpVAXMOVLconst {
				break
			}
			c := auxIntToInt32(v_0_0.AuxInt)
			cc := auxIntToInt64(b.AuxInt)
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPLconst, types.TypeFlags)
			v0.AuxInt = int32ToAuxInt(c)
			v0.AddArg(x)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(vaxCondSwap(cc))
			return true
		}
		// match: (BR [cc] (CMPW (MOVLconst [c]) x) yes no)
		// result: (BR [vaxCondSwap(cc)] (CMPWconst x [int32(int16(c))]) yes no)
		for b.Controls[0].Op == OpVAXCMPW {
			v_0 := b.Controls[0]
			x := v_0.Args[1]
			v_0_0 := v_0.Args[0]
			if v_0_0.Op != OpVAXMOVLconst {
				break
			}
			c := auxIntToInt32(v_0_0.AuxInt)
			cc := auxIntToInt64(b.AuxInt)
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPWconst, types.TypeFlags)
			v0.AuxInt = int32ToAuxInt(int32(int16(c)))
			v0.AddArg(x)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(vaxCondSwap(cc))
			return true
		}
		// match: (BR [cc] (CMPB (MOVLconst [c]) x) yes no)
		// result: (BR [vaxCondSwap(cc)] (CMPBconst x [int32(int8(c))]) yes no)
		for b.Controls[0].Op == OpVAXCMPB {
			v_0 := b.Controls[0]
			x := v_0.Args[1]
			v_0_0 := v_0.Args[0]
			if v_0_0.Op != OpVAXMOVLconst {
				break
			}
			c := auxIntToInt32(v_0_0.AuxInt)
			cc := auxIntToInt64(b.AuxInt)
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPBconst, types.TypeFlags)
			v0.AuxInt = int32ToAuxInt(int32(int8(c)))
			v0.AddArg(x)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(vaxCondSwap(cc))
			return true
		}
		// match: (BR [cc] (CMPLconst (MOVLconst [x]) [y]) yes no)
		// cond: vaxCondTrue(cc, x, y)
		// result: (First yes no)
		for b.Controls[0].Op == OpVAXCMPLconst {
			v_0 := b.Controls[0]
			y := auxIntToInt32(v_0.AuxInt)
			v_0_0 := v_0.Args[0]
			if v_0_0.Op != OpVAXMOVLconst {
				break
			}
			x := auxIntToInt32(v_0_0.AuxInt)
			cc := auxIntToInt64(b.AuxInt)
			if !(vaxCondTrue(cc, x, y)) {
				break
			}
			b.Reset(BlockFirst)
			return true
		}
		// match: (BR [cc] (CMPLconst (MOVLconst [x]) [y]) yes no)
		// cond: !vaxCondTrue(cc, x, y)
		// result: (First no yes)
		for b.Controls[0].Op == OpVAXCMPLconst {
			v_0 := b.Controls[0]
			y := auxIntToInt32(v_0.AuxInt)
			v_0_0 := v_0.Args[0]
			if v_0_0.Op != OpVAXMOVLconst {
				break
			}
			x := auxIntToInt32(v_0_0.AuxInt)
			cc := auxIntToInt64(b.AuxInt)
			if !(!vaxCondTrue(cc, x, y)) {
				break
			}
			b.Reset(BlockFirst)
			b.swapSuccessors()
			return true
		}
		// match: (BR [cc] (CMPWconst (MOVLconst [x]) [y]) yes no)
		// cond: vaxCondTrue(cc, int32(int16(x)), y)
		// result: (First yes no)
		for b.Controls[0].Op == OpVAXCMPWconst {
			v_0 := b.Controls[0]
			y := auxIntToInt32(v_0.AuxInt)
			v_0_0 := v_0.Args[0]
			if v_0_0.Op != OpVAXMOVLconst {
				break
			}
			x := auxIntToInt32(v_0_0.AuxInt)
			cc := auxIntToInt64(b.AuxInt)
			if !(vaxCondTrue(cc, int32(int16(x)), y)) {
				break
			}
			b.Reset(BlockFirst)
			return true
		}
		// match: (BR [cc] (CMPWconst (MOVLconst [x]) [y]) yes no)
		// cond: !vaxCondTrue(cc, int32(int16(x)), y)
		// result: (First no yes)
		for b.Controls[0].Op == OpVAXCMPWconst {
			v_0 := b.Controls[0]
			y := auxIntToInt32(v_0.AuxInt)
			v_0_0 := v_0.Args[0]
			if v_0_0.Op != OpVAXMOVLconst {
				break
			}
			x := auxIntToInt32(v_0_0.AuxInt)
			cc := auxIntToInt64(b.AuxInt)
			if !(!vaxCondTrue(cc, int32(int16(x)), y)) {
				break
			}
			b.Reset(BlockFirst)
			b.swapSuccessors()
			return true
		}
		// match: (BR [cc] (CMPBconst (MOVLconst [x]) [y]) yes no)
		// cond: vaxCondTrue(cc, int32(int8(x)), y)
		// result: (First yes no)
		for b.Controls[0].Op == OpVAXCMPBconst {
			v_0 := b.Controls[0]
			y := auxIntToInt32(v_0.AuxInt)
			v_0_0 := v_0.Args[0]
			if v_0_0.Op != OpVAXMOVLconst {
				break
			}
			x := auxIntToInt32(v_0_0.AuxInt)
			cc := auxIntToInt64(b.AuxInt)
			if !(vaxCondTrue(cc, int32(int8(x)), y)) {
				break
			}
			b.Reset(BlockFirst)
			return true
		}
		// match: (BR [cc] (CMPBconst (MOVLconst [x]) [y]) yes no)
		// cond: !vaxCondTrue(cc, int32(int8(x)), y)
		// result: (First no yes)
		for b.Controls[0].Op == OpVAXCMPBconst {
			v_0 := b.Controls[0]
			y := auxIntToInt32(v_0.AuxInt)
			v_0_0 := v_0.Args[0]
			if v_0_0.Op != OpVAXMOVLconst {
				break
			}
			x := auxIntToInt32(v_0_0.AuxInt)
			cc := auxIntToInt64(b.AuxInt)
			if !(!vaxCondTrue(cc, int32(int8(x)), y)) {
				break
			}
			b.Reset(BlockFirst)
			b.swapSuccessors()
			return true
		}
		// match: (BR [cc] (BITLconst (MOVLconst [x]) [y]) yes no)
		// cond: vaxCondTrue(cc, x&y, 0)
		// result: (First yes no)
		for b.Controls[0].Op == OpVAXBITLconst {
			v_0 := b.Controls[0]
			y := auxIntToInt32(v_0.AuxInt)
			v_0_0 := v_0.Args[0]
			if v_0_0.Op != OpVAXMOVLconst {
				break
			}
			x := auxIntToInt32(v_0_0.AuxInt)
			cc := auxIntToInt64(b.AuxInt)
			if !(vaxCondTrue(cc, x&y, 0)) {
				break
			}
			b.Reset(BlockFirst)
			return true
		}
		// match: (BR [cc] (BITLconst (MOVLconst [x]) [y]) yes no)
		// cond: !vaxCondTrue(cc, x&y, 0)
		// result: (First no yes)
		for b.Controls[0].Op == OpVAXBITLconst {
			v_0 := b.Controls[0]
			y := auxIntToInt32(v_0.AuxInt)
			v_0_0 := v_0.Args[0]
			if v_0_0.Op != OpVAXMOVLconst {
				break
			}
			x := auxIntToInt32(v_0_0.AuxInt)
			cc := auxIntToInt64(b.AuxInt)
			if !(!vaxCondTrue(cc, x&y, 0)) {
				break
			}
			b.Reset(BlockFirst)
			b.swapSuccessors()
			return true
		}
		// match: (BR [cc] cmp:(CMPLconst [0] _) yes no)
		// cond: cc == vaxUGT
		// result: (BR [vaxNE] cmp yes no)
		for b.Controls[0].Op == OpVAXCMPLconst {
			cmp := b.Controls[0]
			if auxIntToInt32(cmp.AuxInt) != 0 {
				break
			}
			cc := auxIntToInt64(b.AuxInt)
			if !(cc == vaxUGT) {
				break
			}
			b.resetWithControl(BlockVAXBR, cmp)
			b.AuxInt = int64ToAuxInt(vaxNE)
			return true
		}
		// match: (BR [cc] cmp:(CMPWconst [0] _) yes no)
		// cond: cc == vaxUGT
		// result: (BR [vaxNE] cmp yes no)
		for b.Controls[0].Op == OpVAXCMPWconst {
			cmp := b.Controls[0]
			if auxIntToInt32(cmp.AuxInt) != 0 {
				break
			}
			cc := auxIntToInt64(b.AuxInt)
			if !(cc == vaxUGT) {
				break
			}
			b.resetWithControl(BlockVAXBR, cmp)
			b.AuxInt = int64ToAuxInt(vaxNE)
			return true
		}
		// match: (BR [cc] cmp:(CMPBconst [0] _) yes no)
		// cond: cc == vaxUGT
		// result: (BR [vaxNE] cmp yes no)
		for b.Controls[0].Op == OpVAXCMPBconst {
			cmp := b.Controls[0]
			if auxIntToInt32(cmp.AuxInt) != 0 {
				break
			}
			cc := auxIntToInt64(b.AuxInt)
			if !(cc == vaxUGT) {
				break
			}
			b.resetWithControl(BlockVAXBR, cmp)
			b.AuxInt = int64ToAuxInt(vaxNE)
			return true
		}
		// match: (BR [cc] cmp:(CMPLconst [0] _) yes no)
		// cond: cc == vaxULE
		// result: (BR [vaxEQ] cmp yes no)
		for b.Controls[0].Op == OpVAXCMPLconst {
			cmp := b.Controls[0]
			if auxIntToInt32(cmp.AuxInt) != 0 {
				break
			}
			cc := auxIntToInt64(b.AuxInt)
			if !(cc == vaxULE) {
				break
			}
			b.resetWithControl(BlockVAXBR, cmp)
			b.AuxInt = int64ToAuxInt(vaxEQ)
			return true
		}
		// match: (BR [cc] cmp:(CMPWconst [0] _) yes no)
		// cond: cc == vaxULE
		// result: (BR [vaxEQ] cmp yes no)
		for b.Controls[0].Op == OpVAXCMPWconst {
			cmp := b.Controls[0]
			if auxIntToInt32(cmp.AuxInt) != 0 {
				break
			}
			cc := auxIntToInt64(b.AuxInt)
			if !(cc == vaxULE) {
				break
			}
			b.resetWithControl(BlockVAXBR, cmp)
			b.AuxInt = int64ToAuxInt(vaxEQ)
			return true
		}
		// match: (BR [cc] cmp:(CMPBconst [0] _) yes no)
		// cond: cc == vaxULE
		// result: (BR [vaxEQ] cmp yes no)
		for b.Controls[0].Op == OpVAXCMPBconst {
			cmp := b.Controls[0]
			if auxIntToInt32(cmp.AuxInt) != 0 {
				break
			}
			cc := auxIntToInt64(b.AuxInt)
			if !(cc == vaxULE) {
				break
			}
			b.resetWithControl(BlockVAXBR, cmp)
			b.AuxInt = int64ToAuxInt(vaxEQ)
			return true
		}
		// match: (BR [cc] (CMPLconst [0] _) yes no)
		// cond: cc == vaxULT
		// result: (First no yes)
		for b.Controls[0].Op == OpVAXCMPLconst {
			v_0 := b.Controls[0]
			if auxIntToInt32(v_0.AuxInt) != 0 {
				break
			}
			cc := auxIntToInt64(b.AuxInt)
			if !(cc == vaxULT) {
				break
			}
			b.Reset(BlockFirst)
			b.swapSuccessors()
			return true
		}
		// match: (BR [cc] (CMPWconst [0] _) yes no)
		// cond: cc == vaxULT
		// result: (First no yes)
		for b.Controls[0].Op == OpVAXCMPWconst {
			v_0 := b.Controls[0]
			if auxIntToInt32(v_0.AuxInt) != 0 {
				break
			}
			cc := auxIntToInt64(b.AuxInt)
			if !(cc == vaxULT) {
				break
			}
			b.Reset(BlockFirst)
			b.swapSuccessors()
			return true
		}
		// match: (BR [cc] (CMPBconst [0] _) yes no)
		// cond: cc == vaxULT
		// result: (First no yes)
		for b.Controls[0].Op == OpVAXCMPBconst {
			v_0 := b.Controls[0]
			if auxIntToInt32(v_0.AuxInt) != 0 {
				break
			}
			cc := auxIntToInt64(b.AuxInt)
			if !(cc == vaxULT) {
				break
			}
			b.Reset(BlockFirst)
			b.swapSuccessors()
			return true
		}
		// match: (BR [cc] (CMPLconst [0] _) yes no)
		// cond: cc == vaxUGE
		// result: (First yes no)
		for b.Controls[0].Op == OpVAXCMPLconst {
			v_0 := b.Controls[0]
			if auxIntToInt32(v_0.AuxInt) != 0 {
				break
			}
			cc := auxIntToInt64(b.AuxInt)
			if !(cc == vaxUGE) {
				break
			}
			b.Reset(BlockFirst)
			return true
		}
		// match: (BR [cc] (CMPWconst [0] _) yes no)
		// cond: cc == vaxUGE
		// result: (First yes no)
		for b.Controls[0].Op == OpVAXCMPWconst {
			v_0 := b.Controls[0]
			if auxIntToInt32(v_0.AuxInt) != 0 {
				break
			}
			cc := auxIntToInt64(b.AuxInt)
			if !(cc == vaxUGE) {
				break
			}
			b.Reset(BlockFirst)
			return true
		}
		// match: (BR [cc] (CMPBconst [0] _) yes no)
		// cond: cc == vaxUGE
		// result: (First yes no)
		for b.Controls[0].Op == OpVAXCMPBconst {
			v_0 := b.Controls[0]
			if auxIntToInt32(v_0.AuxInt) != 0 {
				break
			}
			cc := auxIntToInt64(b.AuxInt)
			if !(cc == vaxUGE) {
				break
			}
			b.Reset(BlockFirst)
			return true
		}
		// match: (BR [cc] (CMPLconst [1] x) yes no)
		// cond: cc == vaxULT
		// result: (BR [vaxEQ] (CMPLconst [0] x) yes no)
		for b.Controls[0].Op == OpVAXCMPLconst {
			v_0 := b.Controls[0]
			if auxIntToInt32(v_0.AuxInt) != 1 {
				break
			}
			x := v_0.Args[0]
			cc := auxIntToInt64(b.AuxInt)
			if !(cc == vaxULT) {
				break
			}
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPLconst, types.TypeFlags)
			v0.AuxInt = int32ToAuxInt(0)
			v0.AddArg(x)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(vaxEQ)
			return true
		}
		// match: (BR [cc] (CMPLconst [1] x) yes no)
		// cond: cc == vaxUGE
		// result: (BR [vaxNE] (CMPLconst [0] x) yes no)
		for b.Controls[0].Op == OpVAXCMPLconst {
			v_0 := b.Controls[0]
			if auxIntToInt32(v_0.AuxInt) != 1 {
				break
			}
			x := v_0.Args[0]
			cc := auxIntToInt64(b.AuxInt)
			if !(cc == vaxUGE) {
				break
			}
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPLconst, types.TypeFlags)
			v0.AuxInt = int32ToAuxInt(0)
			v0.AddArg(x)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(vaxNE)
			return true
		}
		// match: (BR [cc] (CMPLconst [0] z:(ANDL x y)) yes no)
		// cond: z.Uses == 1 && vaxCondSigned(cc)
		// result: (BR [cc] (BITL x y) yes no)
		for b.Controls[0].Op == OpVAXCMPLconst {
			v_0 := b.Controls[0]
			if auxIntToInt32(v_0.AuxInt) != 0 {
				break
			}
			z := v_0.Args[0]
			if z.Op != OpVAXANDL {
				break
			}
			_ = z.Args[1]
			z_0 := z.Args[0]
			z_1 := z.Args[1]
			for _i0 := 0; _i0 <= 1; _i0, z_0, z_1 = _i0+1, z_1, z_0 {
				x := z_0
				y := z_1
				cc := auxIntToInt64(b.AuxInt)
				if !(z.Uses == 1 && vaxCondSigned(cc)) {
					continue
				}
				v0 := b.NewValue0(v_0.Pos, OpVAXBITL, types.TypeFlags)
				v0.AddArg2(x, y)
				b.resetWithControl(BlockVAXBR, v0)
				b.AuxInt = int64ToAuxInt(cc)
				return true
			}
			break
		}
		// match: (BR [cc] (CMPLconst [0] z:(ANDLconst [m] x)) yes no)
		// cond: z.Uses == 1 && vaxCondSigned(cc)
		// result: (BR [cc] (BITLconst [m] x) yes no)
		for b.Controls[0].Op == OpVAXCMPLconst {
			v_0 := b.Controls[0]
			if auxIntToInt32(v_0.AuxInt) != 0 {
				break
			}
			z := v_0.Args[0]
			if z.Op != OpVAXANDLconst {
				break
			}
			m := auxIntToInt32(z.AuxInt)
			x := z.Args[0]
			cc := auxIntToInt64(b.AuxInt)
			if !(z.Uses == 1 && vaxCondSigned(cc)) {
				break
			}
			v0 := b.NewValue0(v_0.Pos, OpVAXBITLconst, types.TypeFlags)
			v0.AuxInt = int32ToAuxInt(m)
			v0.AddArg(x)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(cc)
			return true
		}
	case BlockIf:
		// match: (If (SETL [cc] x y) yes no)
		// result: (BR [cc] (CMPL x y) yes no)
		for b.Controls[0].Op == OpVAXSETL {
			v_0 := b.Controls[0]
			cc := auxIntToInt64(v_0.AuxInt)
			y := v_0.Args[1]
			x := v_0.Args[0]
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPL, types.TypeFlags)
			v0.AddArg2(x, y)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(cc)
			return true
		}
		// match: (If (SETW [cc] x y) yes no)
		// result: (BR [cc] (CMPW x y) yes no)
		for b.Controls[0].Op == OpVAXSETW {
			v_0 := b.Controls[0]
			cc := auxIntToInt64(v_0.AuxInt)
			y := v_0.Args[1]
			x := v_0.Args[0]
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPW, types.TypeFlags)
			v0.AddArg2(x, y)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(cc)
			return true
		}
		// match: (If (SETB [cc] x y) yes no)
		// result: (BR [cc] (CMPB x y) yes no)
		for b.Controls[0].Op == OpVAXSETB {
			v_0 := b.Controls[0]
			cc := auxIntToInt64(v_0.AuxInt)
			y := v_0.Args[1]
			x := v_0.Args[0]
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPB, types.TypeFlags)
			v0.AddArg2(x, y)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(cc)
			return true
		}
		// match: (If (SETLconst [a] x) yes no)
		// result: (BR [vaxCondOf(a)] (CMPLconst [vaxConstOf(a)] x) yes no)
		for b.Controls[0].Op == OpVAXSETLconst {
			v_0 := b.Controls[0]
			a := auxIntToInt64(v_0.AuxInt)
			x := v_0.Args[0]
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPLconst, types.TypeFlags)
			v0.AuxInt = int32ToAuxInt(vaxConstOf(a))
			v0.AddArg(x)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(vaxCondOf(a))
			return true
		}
		// match: (If (SETWconst [a] x) yes no)
		// result: (BR [vaxCondOf(a)] (CMPWconst [vaxConstOf(a)] x) yes no)
		for b.Controls[0].Op == OpVAXSETWconst {
			v_0 := b.Controls[0]
			a := auxIntToInt64(v_0.AuxInt)
			x := v_0.Args[0]
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPWconst, types.TypeFlags)
			v0.AuxInt = int32ToAuxInt(vaxConstOf(a))
			v0.AddArg(x)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(vaxCondOf(a))
			return true
		}
		// match: (If (SETBconst [a] x) yes no)
		// result: (BR [vaxCondOf(a)] (CMPBconst [vaxConstOf(a)] x) yes no)
		for b.Controls[0].Op == OpVAXSETBconst {
			v_0 := b.Controls[0]
			a := auxIntToInt64(v_0.AuxInt)
			x := v_0.Args[0]
			v0 := b.NewValue0(v_0.Pos, OpVAXCMPBconst, types.TypeFlags)
			v0.AuxInt = int32ToAuxInt(vaxConstOf(a))
			v0.AddArg(x)
			b.resetWithControl(BlockVAXBR, v0)
			b.AuxInt = int64ToAuxInt(vaxCondOf(a))
			return true
		}
		// match: (If cond yes no)
		// result: (BLBS cond yes no)
		for {
			cond := b.Controls[0]
			b.resetWithControl(BlockVAXBLBS, cond)
			return true
		}
	}
	return false
}
