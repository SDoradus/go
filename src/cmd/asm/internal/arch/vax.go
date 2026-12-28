// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package arch

// jumpVAX reports whether the last operand of an instruction is a label.
func jumpVAX(word string) bool {
	switch word {
	case "CALL", "JMP",
		"BNEQ", "BNEQU", "BEQL", "BEQLU", "BGTR", "BLEQ", "BGEQ", "BLSS", "BGTRU", "BLEQU",
		"BGEQU", "BLSSU", "BVC", "BVS", "BCC", "BCS", "BLBS", "BLBC",
		"BBS", "BBC", "BBSS", "BBCS", "BBSC", "BBCC", "BBSSI", "BBCCI",
		"AOBLSS", "AOBLEQ", "SOBGEQ", "SOBGTR", "ACBB", "ACBW", "ACBL":
		return true
	}
	return false
}
