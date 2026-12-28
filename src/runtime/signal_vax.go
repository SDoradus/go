// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build linux

package runtime

import (
	"internal/abi"
	"internal/goarch"
	"unsafe"
)

func dumpregs(c *sigctxt) {
	for i := 0; i < 14; i++ {
		print("r", i)
		if i < 10 {
			print(" ")
		}
		print("  ", hex(c.reg(i)), "\n")
	}
	print("sp   ", hex(c.sp()), "\n")
	print("pc   ", hex(c.pc()), "\n")
	print("psl  ", hex(c.psl()), "\n")
}

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) sigpc() uintptr { return uintptr(c.pc()) }

func (c *sigctxt) sigsp() uintptr { return uintptr(c.sp()) }
func (c *sigctxt) siglr() uintptr { return 0 }
func (c *sigctxt) fault() uintptr { return uintptr(c.sigaddr()) }

// _PSL_FPD, "first part done", is set in the processor status if a signal
// came while a long instruction such as MOVC3 was not finished. Its state is
// in R0 to R5 then, and the processor goes on in the middle.
const _PSL_FPD = 1 << 27

// midInstruction reports whether the signal came in the middle of an
// instruction. No call can be put in there.
func (c *sigctxt) midInstruction() bool { return c.psl()&_PSL_FPD != 0 }

// preparePanic sets up the stack to look like a call to sigpanic.
func (c *sigctxt) preparePanic(sig uint32, gp *g) {
	pc := uintptr(c.pc())
	sp := uintptr(c.sp())

	if shouldPushSigpanic(gp, pc, *(*uintptr)(unsafe.Pointer(sp))) {
		c.pushCall(abi.FuncPCABIInternal(sigpanic), pc)
	} else {
		// Not safe to push the call. Just clobber the frame.
		c.set_pc(uint32(abi.FuncPCABIInternal(sigpanic)))
	}
	// The instruction is given up.
	c.set_psl(c.psl() &^ _PSL_FPD)

	// In case we are panicking from external C code
	c.set_g(uint32(uintptr(unsafe.Pointer(gp))))
}

func (c *sigctxt) pushCall(targetPC, resumePC uintptr) {
	// Make it look like we called target at resumePC.
	sp := uintptr(c.sp())
	sp -= goarch.PtrSize
	*(*uintptr)(unsafe.Pointer(sp)) = resumePC
	c.set_sp(uint32(sp))
	c.set_pc(uint32(targetPC))
}
