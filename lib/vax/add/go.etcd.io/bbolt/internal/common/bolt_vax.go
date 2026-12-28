// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package common

// MaxMapSize is the size of the largest database that can be mapped. A program
// has 1GB of addresses for everything it allocates.
const MaxMapSize = 0x3FFFFFFF

// MaxAllocSize is the length of the array types that pointers are converted to.
const MaxAllocSize = 0xFFFFFFF
