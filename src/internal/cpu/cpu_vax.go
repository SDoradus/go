// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cpu

// CacheLinePadSize is as small as the runtime allows, because linux/vax runs on
// one processor only.
const CacheLinePadSize = 16

func doinit() {
}
