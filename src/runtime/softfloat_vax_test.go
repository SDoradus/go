// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime_test

import (
	"math/rand/v2"
	. "runtime"
	"testing"
)

// floatOperand returns a number with f fraction and e exponent bits, of one of
// several kinds.
func floatOperand(r *rand.Rand, f, e int) uint64 {
	max := 1<<e - 1
	bias := max >> 1
	frac := r.Uint64() & (1<<f - 1)
	exp := 0
	switch r.IntN(4) {
	case 0: // few bits, for ties
		frac = 0
		for range r.IntN(4) {
			frac |= 1 << r.IntN(f)
		}
	case 1: // a run of ones or zeros at the end
		n := r.IntN(f + 1)
		frac = frac >> n << n
		if r.IntN(2) == 0 {
			frac |= 1<<n - 1
		}
	}
	switch r.IntN(8) {
	case 0: // any
		exp = r.IntN(max + 1)
	case 1: // the ends
		exp = r.IntN(4)
		if r.IntN(2) == 0 {
			exp = max - exp
		}
	case 2: // integers
		exp = bias + r.IntN(70)
	default: // ordinary, with some distance
		exp = bias - f/2 + r.IntN(f+4)
	}
	if exp > max {
		exp = max
	}
	return uint64(r.IntN(2))<<(f+e) | uint64(exp)<<f | frac
}

// partner returns an operand that makes a tie or a cancellation with a likely.
func partner(r *rand.Rand, a uint64, f, e int) uint64 {
	max := 1<<e - 1
	exp := int(a >> f & uint64(max))
	sign := uint64(r.IntN(2)) << (f + e)
	switch r.IntN(6) {
	case 0: // half of the last bit, and next to it
		if exp > f+1 && exp < max {
			return (uint64(exp-f-1)<<f | sign) + uint64(r.IntN(3)-1)
		}
	case 1: // the same or nearly
		return a ^ sign ^ uint64(r.IntN(3))
	case 2: // the opposite
		return a ^ 1<<(f+e)
	case 3: // close exponent, few bits
		if exp > 3 && exp < max-3 {
			return sign | uint64(exp-3+r.IntN(6))<<f | uint64(r.IntN(16))<<r.IntN(f-4)
		}
	}
	return floatOperand(r, f, e)
}

func TestSoftfloatVAX(t *testing.T) {
	n := 300000
	if testing.Short() {
		n = 20000
	}
	r := rand.New(rand.NewPCG(1, uint64(n)))
	bad := 0
	check := func(name string, a, b, got, want uint64) {
		if got != want {
			if bad++; bad < 50 {
				t.Errorf("%s(%#x, %#x) = %#x, want %#x", name, a, b, got, want)
			}
		}
	}
	for range n {
		a := floatOperand(r, 52, 11)
		b := partner(r, a, 52, 11)
		for _, f := range Softfloat64Pairs {
			got, want := f.F(a, b)
			check(f.Name, a, b, got, want)
		}
		for _, f := range Softfloat64Unary {
			got, want := f.F(a)
			check(f.Name, a, 0, got, want)
		}
		a = floatOperand(r, 23, 8)
		b = partner(r, a, 23, 8) & (1<<32 - 1)
		for _, f := range Softfloat32Pairs {
			got, want := f.F(a, b)
			check(f.Name, a, b, got, want)
		}
		for _, f := range Softfloat32Unary {
			got, want := f.F(a)
			check(f.Name, a, 0, got, want)
		}
		// Integers of all lengths, with bits to round.
		a = r.Uint64() >> r.IntN(64)
		switch r.IntN(4) {
		case 0:
			a = -a
		case 1:
			a = 1<<r.IntN(64) + 1<<r.IntN(64) + uint64(r.IntN(3)) - 1
		}
		for _, f := range SoftfloatInt {
			got, want := f.F(a)
			check(f.Name, a, 0, got, want)
		}
	}
	// All that is special, with each other.
	sp64 := []uint64{0, 1, 2, 1<<52 - 1, 1 << 52, 1<<52 + 1, 0x3fe0000000000000, 0x3fefffffffffffff,
		0x3ff0000000000000, 0x3ff0000000000001, 0x7fefffffffffffff, 0x7fe0000000000000, 0x7ff0000000000000,
		0x7ff0000000000001, 0x7ff8000000000000, 0x41dfffffffc00000, 0x41e0000000000000, 0x41f0000000000000,
		0x43dfffffffffffff, 0x43e0000000000000, 0x43f0000000000000, 0x00000001_00000000, 0x3810000000000000,
		0x380fffffffffffff, 0x47efffffe0000000, 0x47effffff0000000, 0x36a0000000000000}
	sp32 := []uint64{0, 1, 2, 1<<23 - 1, 1 << 23, 1<<23 + 1, 0x3f000000, 0x3f7fffff, 0x3f800000, 0x3f800001,
		0x7f7fffff, 0x7f000000, 0x7f800000, 0x7f800001, 0x7fc00000, 0x4effffff, 0x4f000000, 0x4f800000,
		0x5effffff, 0x5f000000, 0x5f800000}
	for i := range 4 {
		for _, a := range sp64 {
			a |= uint64(i&1) << 63
			for _, b := range sp64 {
				b |= uint64(i>>1) << 63
				for _, f := range Softfloat64Pairs {
					got, want := f.F(a, b)
					check(f.Name, a, b, got, want)
				}
			}
			for _, f := range Softfloat64Unary {
				got, want := f.F(a)
				check(f.Name, a, 0, got, want)
			}
		}
		for _, a := range sp32 {
			a |= uint64(i&1) << 31
			for _, b := range sp32 {
				b |= uint64(i>>1) << 31
				for _, f := range Softfloat32Pairs {
					got, want := f.F(a, b)
					check(f.Name, a, b, got, want)
				}
			}
			for _, f := range Softfloat32Unary {
				got, want := f.F(a)
				check(f.Name, a, 0, got, want)
			}
		}
	}
	if bad > 0 {
		t.Logf("%d wrong results", bad)
	}
}

var softfloatSink uint64

func BenchmarkSoftfloatVAX(b *testing.B) {
	const x, y = 0x4005bf0a8b145769, 0x3ff3c0ca428c59fb
	for _, f := range Softfloat64Pairs {
		b.Run(f.Name, func(b *testing.B) {
			for range b.N {
				softfloatSink, _ = f.F(x, y)
			}
		})
	}
}
