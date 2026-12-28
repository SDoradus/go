// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

// The assembly and the Go version of each function in softfloat_vax.s, with
// operands and results as uint64.

func b2u(b bool) uint64 {
	if b {
		return 1
	}
	return 0
}

type Softfloat2 struct {
	Name string
	F    func(a, b uint64) (asm, soft uint64)
}

type Softfloat1 struct {
	Name string
	F    func(a uint64) (asm, soft uint64)
}

var Softfloat64Pairs = []Softfloat2{
	{"fadd64", func(a, b uint64) (uint64, uint64) {
		return uint64(fadd64(uint64(a), uint64(b))), uint64(fadd64soft(uint64(a), uint64(b)))
	}},
	{"fmul64", func(a, b uint64) (uint64, uint64) {
		return uint64(fmul64(uint64(a), uint64(b))), uint64(fmul64soft(uint64(a), uint64(b)))
	}},
	{"fdiv64", func(a, b uint64) (uint64, uint64) {
		return uint64(fdiv64(uint64(a), uint64(b))), uint64(fdiv64soft(uint64(a), uint64(b)))
	}},
	{"feq64", func(a, b uint64) (uint64, uint64) {
		return b2u(feq64(uint64(a), uint64(b))), b2u(feq64soft(uint64(a), uint64(b)))
	}},
	{"fgt64", func(a, b uint64) (uint64, uint64) {
		return b2u(fgt64(uint64(a), uint64(b))), b2u(fgt64soft(uint64(a), uint64(b)))
	}},
	{"fge64", func(a, b uint64) (uint64, uint64) {
		return b2u(fge64(uint64(a), uint64(b))), b2u(fge64soft(uint64(a), uint64(b)))
	}},
}

var Softfloat32Pairs = []Softfloat2{
	{"fadd32", func(a, b uint64) (uint64, uint64) {
		return uint64(fadd32(uint32(a), uint32(b))), uint64(fadd32soft(uint32(a), uint32(b)))
	}},
	{"fmul32", func(a, b uint64) (uint64, uint64) {
		return uint64(fmul32(uint32(a), uint32(b))), uint64(fmul32soft(uint32(a), uint32(b)))
	}},
	{"fdiv32", func(a, b uint64) (uint64, uint64) {
		return uint64(fdiv32(uint32(a), uint32(b))), uint64(fdiv32soft(uint32(a), uint32(b)))
	}},
	{"feq32", func(a, b uint64) (uint64, uint64) {
		return b2u(feq32(uint32(a), uint32(b))), b2u(feq32soft(uint32(a), uint32(b)))
	}},
	{"fgt32", func(a, b uint64) (uint64, uint64) {
		return b2u(fgt32(uint32(a), uint32(b))), b2u(fgt32soft(uint32(a), uint32(b)))
	}},
	{"fge32", func(a, b uint64) (uint64, uint64) {
		return b2u(fge32(uint32(a), uint32(b))), b2u(fge32soft(uint32(a), uint32(b)))
	}},
}

var Softfloat64Unary = []Softfloat1{
	{"f64to32", func(a uint64) (uint64, uint64) { return uint64(f64to32(uint64(a))), uint64(f64to32soft(uint64(a))) }},
	{"f64toint32", func(a uint64) (uint64, uint64) {
		return uint64(f64toint32(uint64(a))), uint64(f64toint32soft(uint64(a)))
	}},
	{"f64toint64", func(a uint64) (uint64, uint64) {
		return uint64(f64toint64(uint64(a))), uint64(f64toint64soft(uint64(a)))
	}},
	{"f64touint64", func(a uint64) (uint64, uint64) {
		return uint64(f64touint64(uint64(a))), uint64(f64touint64soft(uint64(a)))
	}},
}

var Softfloat32Unary = []Softfloat1{
	{"f32to64", func(a uint64) (uint64, uint64) { return uint64(f32to64(uint32(a))), uint64(f32to64soft(uint32(a))) }},
	{"f32toint32", func(a uint64) (uint64, uint64) {
		return uint64(f32toint32(uint32(a))), uint64(f32toint32soft(uint32(a)))
	}},
	{"f32toint64", func(a uint64) (uint64, uint64) {
		return uint64(f32toint64(uint32(a))), uint64(f32toint64soft(uint32(a)))
	}},
	{"f32touint64", func(a uint64) (uint64, uint64) {
		return uint64(f32touint64(uint32(a))), uint64(f32touint64soft(uint32(a)))
	}},
}

var SoftfloatInt = []Softfloat1{
	{"fint32to32", func(a uint64) (uint64, uint64) { return uint64(fint32to32(int32(a))), uint64(fint32to32soft(int32(a))) }},
	{"fint32to64", func(a uint64) (uint64, uint64) { return uint64(fint32to64(int32(a))), uint64(fint32to64soft(int32(a))) }},
	{"fint64to32", func(a uint64) (uint64, uint64) { return uint64(fint64to32(int64(a))), uint64(fint64to32soft(int64(a))) }},
	{"fint64to64", func(a uint64) (uint64, uint64) { return uint64(fint64to64(int64(a))), uint64(fint64to64soft(int64(a))) }},
	{"fuint64to64", func(a uint64) (uint64, uint64) {
		return uint64(fuint64to64(uint64(a))), uint64(fuint64to64soft(uint64(a)))
	}},
	{"fuint64to32", func(a uint64) (uint64, uint64) {
		return uint64(fuint64to32(uint64(a))), uint64(fuint64to32soft(uint64(a)))
	}},
}
