// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package vax

import (
	"cmd/compile/internal/objw"
	"cmd/internal/obj"
	"cmd/internal/obj/vax"
)

// zerorange clears cnt bytes of the frame at the entry of a function. Only
// the closure context, g and SP are in use there.
func zerorange(pp *objw.Progs, p *obj.Prog, off, cnt int64, _ *uint32) *obj.Prog {
	if cnt > 40 {
		// MOVC5 changes R0 to R5.
		for cnt > 0 {
			n := min(cnt, moveChunk)
			p = pp.Append(p, vax.AMOVC5, obj.TYPE_CONST, 0, 0, obj.TYPE_MEM, vax.REGSP, off)
			p.AddRestSourceArgs([]obj.Addr{
				{Type: obj.TYPE_MEM, Reg: vax.REGSP}, // no source
				{Type: obj.TYPE_CONST, Offset: 0},    // the byte to fill with
				{Type: obj.TYPE_CONST, Offset: n},
			})
			off += n
			cnt -= n
		}
		return p
	}
	for ; cnt >= 8; cnt -= 8 {
		p = pp.Append(p, vax.ACLRQ, obj.TYPE_NONE, 0, 0, obj.TYPE_MEM, vax.REGSP, off)
		off += 8
	}
	if cnt != 0 {
		p = pp.Append(p, vax.ACLRL, obj.TYPE_NONE, 0, 0, obj.TYPE_MEM, vax.REGSP, off)
	}
	return p
}

func ginsnop(pp *objw.Progs) *obj.Prog {
	return pp.Prog(vax.ANOOP)
}
