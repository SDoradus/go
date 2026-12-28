// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

// In softfloat_vax.s, which leaves the special cases to softfloat64.go.

func fadd64(x, y uint64) uint64

func fmul64(x, y uint64) uint64

func fdiv64(x, y uint64) uint64

func fadd32(x, y uint32) uint32

func fmul32(x, y uint32) uint32

func fdiv32(x, y uint32) uint32

func feq32(x, y uint32) bool

func fgt32(x, y uint32) bool

func fge32(x, y uint32) bool

func feq64(x, y uint64) bool

func fgt64(x, y uint64) bool

func fge64(x, y uint64) bool

func f32to64(x uint32) uint64

func f64to32(x uint64) uint32

func fint32to32(x int32) uint32

func fint32to64(x int32) uint64

func fint64to32(x int64) uint32

func fint64to64(x int64) uint64

func f32toint32(x uint32) int32

func f32toint64(x uint32) int64

func f64toint32(x uint64) int32

func f64toint64(x uint64) int64

func f64touint64(x uint64) uint64

func f32touint64(x uint32) uint64

func fuint64to64(x uint64) uint64

func fuint64to32(x uint64) uint32
