// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package vax

import (
	"cmd/internal/obj"
	"fmt"
)

func init() {
	obj.RegisterRegister(obj.RBaseVAX, REG_LAST+1, rconv)
	obj.RegisterOpcode(obj.ABaseVAX, Anames)
}

func rconv(r int) string {
	switch {
	case r == REGG:
		return "g"
	case REG_R0 <= r && r <= REG_R13:
		return fmt.Sprintf("R%d", r-REG_R0)
	case r == REG_SP:
		return "SP"
	case r == REG_PC:
		return "PC"
	}
	return fmt.Sprintf("Rgok(%d)", r-obj.RBaseVAX)
}
