// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package vax

import (
	"cmd/compile/internal/ssa"
	"cmd/compile/internal/ssagen"
	"cmd/internal/obj/vax"
)

func Init(arch *ssagen.ArchInfo) {
	arch.LinkArch = &vax.LinkVAX
	arch.REGSP = vax.REGSP
	arch.MAXWIDTH = (1 << 31) - 1
	arch.SoftFloat = true // the VAX has no IEEE floating point
	arch.ZeroRange = zerorange
	arch.Ginsnop = ginsnop
	arch.SSAMarkMoves = func(s *ssagen.State, b *ssa.Block) {}
	arch.SSAGenValue = ssaGenValue
	arch.SSAGenBlock = ssaGenBlock
}
