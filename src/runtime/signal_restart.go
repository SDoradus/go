// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build unix && !vax

package runtime

// midInstruction reports whether the signal came in the middle of an
// instruction that goes on from there. Only the VAX has such instructions.
func (c *sigctxt) midInstruction() bool { return false }
