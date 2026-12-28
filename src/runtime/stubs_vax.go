// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import "unsafe"

// stackcheck checks that SP is in range [g->stack.lo, g->stack.hi).
func stackcheck()

func emptyfunc()

//go:noescape
func asmcgocall_no_g(fn, arg unsafe.Pointer)

// getfp returns the frame pointer register of its caller or 0 if not implemented.
//
//go:nosplit
func getfp() uintptr { return 0 }

// Called from assembly only; declared for go vet.
func load_g()
func save_g()
