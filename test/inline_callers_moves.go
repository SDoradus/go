// run

// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The address of an ordinary instruction can stand for the call of an inlined
// function. On vax, joining two moves removed that instruction, and the
// inlined function became its own caller, without end.

package main

import (
	"fmt"
	"runtime"
)

type S struct{ a, b, c, d int }

var G = S{1, 20, 3, 4}

var names []string

func h(y, z int) int {
	if y > z-100000 {
		callers(y)
	}
	return y * 7
}

//go:noinline
func callers(k int) {
	pc := make([]uintptr, 50)
	frames := runtime.CallersFrames(pc[:runtime.Callers(1, pc)])
	for {
		f, more := frames.Next()
		names = append(names, fmt.Sprint(f.Function, ":", f.Line))
		if f.Function == "main.main" || !more {
			return
		}
	}
}

//go:noinline
func f(a, b, c int, s *S) int {
	x := c * G.b
	z := s.d
	y := h(s.a, s.b)
	return x + y + z
}

func main() {
	f(3, 5, 7, &G)
	got := fmt.Sprint(names)
	want := "[main.callers:34 main.h:26 main.f:48 main.main:53]"
	if got != want {
		panic("got " + got + ", want " + want)
	}
}
