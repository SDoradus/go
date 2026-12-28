// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !purego

package field

import (
	"math/rand"
	"testing"
)

// The assembly carries further than the Go code does, so the limbs of the same
// number can differ. TestVAX compares the numbers.
func TestVAX(t *testing.T) {
	limbs := []uint64{0, 1, 18, 19, 1<<25 - 1, 1 << 25, 1<<26 - 1, 1 << 26,
		1<<51 - 20, 1<<51 - 19, 1<<51 - 18, 1<<51 - 1, 1 << 51, 1<<51 + 1,
		1<<52 - 1<<26, 1<<52 - 2, 1<<52 - 1}
	r := rand.New(rand.NewSource(1))
	limb := func() uint64 {
		if r.Intn(3) == 0 {
			return r.Uint64() >> 12
		}
		return limbs[r.Intn(len(limbs))]
	}
	element := func() Element {
		return Element{limb(), limb(), limb(), limb(), limb()}
	}
	n := 200000
	if testing.Short() {
		n = 5000
	}
	const max = 1<<52 - 1
	for i := range n {
		a, b := element(), element()
		if i == 0 {
			a = Element{max, max, max, max, max}
			b = a
		}
		var got, want Element
		feMul(&got, &a, &b)
		feMulGeneric(&want, &a, &b)
		if got.Equal(&want) != 1 || !isInBounds(&got) {
			t.Fatalf("%#v * %#v = %#v, want %#v", a, b, got, want)
		}
		feSquare(&got, &a)
		feSquareGeneric(&want, &a)
		if got.Equal(&want) != 1 || !isInBounds(&got) {
			t.Fatalf("%#v squared = %#v, want %#v", a, got, want)
		}
	}
}
