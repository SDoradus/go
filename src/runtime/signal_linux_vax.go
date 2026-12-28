// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import "unsafe"

type sigctxt struct {
	info *siginfo
	ctxt unsafe.Pointer
}

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) regs() *sigcontext { return &(*ucontext)(c.ctxt).uc_mcontext }

// reg returns R0 to R13 and SP.
func (c *sigctxt) reg(n int) uint32 { return c.regs().sc_regs[n] }

func (c *sigctxt) sp() uint32 { return c.regs().sc_regs[14] }

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) pc() uint32 { return c.regs().sc_pc }

func (c *sigctxt) psl() uint32     { return c.regs().sc_psl }
func (c *sigctxt) sigcode() uint32 { return uint32(c.info.si_code) }
func (c *sigctxt) sigaddr() uint32 { return c.info.si_addr }

func (c *sigctxt) set_g(x uint32)       { c.regs().sc_regs[11] = x }
func (c *sigctxt) set_sp(x uint32)      { c.regs().sc_regs[14] = x }
func (c *sigctxt) set_pc(x uint32)      { c.regs().sc_pc = x }
func (c *sigctxt) set_psl(x uint32)     { c.regs().sc_psl = x }
func (c *sigctxt) set_sigcode(x uint32) { c.info.si_code = int32(x) }
func (c *sigctxt) set_sigaddr(x uint32) { c.info.si_addr = x }
