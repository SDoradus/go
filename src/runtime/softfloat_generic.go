// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !vax

package runtime

// The VAX has these in assembly language.

func fadd64(f, g uint64) uint64 { return fadd64soft(f, g) }

func fmul64(f, g uint64) uint64 { return fmul64soft(f, g) }

func fdiv64(f, g uint64) uint64 { return fdiv64soft(f, g) }

func fadd32(x, y uint32) uint32 { return fadd32soft(x, y) }

func fmul32(x, y uint32) uint32 { return fmul32soft(x, y) }

func fdiv32(x, y uint32) uint32 { return fdiv32soft(x, y) }

func feq32(x, y uint32) bool { return feq32soft(x, y) }

func fgt32(x, y uint32) bool { return fgt32soft(x, y) }

func fge32(x, y uint32) bool { return fge32soft(x, y) }

func feq64(x, y uint64) bool { return feq64soft(x, y) }

func fgt64(x, y uint64) bool { return fgt64soft(x, y) }

func fge64(x, y uint64) bool { return fge64soft(x, y) }

func f32to64(f uint32) uint64 { return f32to64soft(f) }

func f64to32(f uint64) uint32 { return f64to32soft(f) }

func fint32to32(x int32) uint32 { return fint32to32soft(x) }

func fint32to64(x int32) uint64 { return fint32to64soft(x) }

func fint64to32(x int64) uint32 { return fint64to32soft(x) }

func fint64to64(x int64) uint64 { return fint64to64soft(x) }

func f32toint32(x uint32) int32 { return f32toint32soft(x) }

func f32toint64(x uint32) int64 { return f32toint64soft(x) }

func f64toint32(x uint64) int32 { return f64toint32soft(x) }

func f64toint64(x uint64) int64 { return f64toint64soft(x) }

func f64touint64(x uint64) uint64 { return f64touint64soft(x) }

func f32touint64(x uint32) uint64 { return f32touint64soft(x) }

func fuint64to64(x uint64) uint64 { return fuint64to64soft(x) }

func fuint64to32(x uint64) uint32 { return fuint64to32soft(x) }
