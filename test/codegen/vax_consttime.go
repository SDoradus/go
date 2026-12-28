// asmcheck

// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package codegen

import (
	"crypto/subtle"
	"math/bits"
)

// Cryptography relies on these having no branches. EMUL is signed, so the
// product of unsigned numbers needs a correction.

func vaxMul32(x, y uint32) (uint32, uint32) {
	// vax:"EMUL" "BICL3" -"BGEQ" -"BLSS"
	return bits.Mul32(x, y)
}

func vaxMul64(x, y uint64) (uint64, uint64) {
	// vax:"EMUL" "BICL3" -"BGEQ" -"BLSS"
	return bits.Mul64(x, y)
}

func vaxByteEq(x, y uint8) int {
	// vax:"MOVPSL" -"BNEQ" -"BEQL"
	return subtle.ConstantTimeByteEq(x, y)
}

func vaxLessOrEq(x, y int) int {
	// vax:"MOVPSL" -"BGTR" -"BLEQ" -"BLSS" -"BGEQ"
	return subtle.ConstantTimeLessOrEq(x, y)
}
