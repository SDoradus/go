// asmcheck

// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package codegen

// The assembler makes one MOVQ of two MOVL for neighbours in memory and in the
// registers.

func addToUint64(p *uint64) {
	// vax:"MOVQ"
	*p += 5
}

func storeProduct(p *uint64, a, b uint32) {
	// vax:"MOVQ"
	*p = uint64(a) * uint64(b)
}

type notNeighbours struct{ a, x, b uint32 }

func sum(p *notNeighbours) uint32 {
	// vax:-"MOVQ"
	return p.a + p.b
}
