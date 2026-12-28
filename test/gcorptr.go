// run

// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The result of p != nil || q != nil may be computed as the OR of the two
// pointers. If that value is kept across a call, it must not look like a pointer
// to the garbage collector. The compiler for vax once got this wrong.

package main

import "runtime"

type T struct{ a [30]*T }

//go:noinline
func collect() { runtime.GC() }

//go:noinline
func or(p, q *T, c bool) bool {
	x := q != nil
	y := p != nil || x
	if c {
		collect()
	}
	return y
}

//go:noinline
func and(p, q *T, c bool) bool {
	x := q == nil
	y := p == nil && x
	if c {
		collect()
	}
	return y
}

func main() {
	// Few of these objects survive, so that most ORs of two addresses are the
	// address of a free object.
	var ps []*T
	for i := 0; i < 20000; i++ {
		t := new(T)
		if i%50 == 0 {
			ps = append(ps, t)
		}
	}
	runtime.GC()
	runtime.GC()
	for i := 0; i < 60; i++ {
		for j := 0; j < i; j += 37 {
			if !or(ps[i], ps[j], true) {
				panic("or")
			}
			if and(ps[i], ps[j], true) {
				panic("and")
			}
		}
	}
	runtime.KeepAlive(ps)
}
