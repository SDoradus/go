// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

// A C library may install a signal handler of its own and call Go's from it.
// Functions of C keep R6 to R11, so Go's handler has to do the same.

/*
#include <signal.h>

static struct sigaction oldAction;
static volatile int changedRegs = -1;

// Sets R6 to R11, calls fn(sig, info, ctx) and returns a bit for each of
// these registers that has another value then.
int sigRegsCall(void *fn, int sig, void *info, void *ctx);
__asm__(
	".text\n"
	"	.globl sigRegsCall\n"
	"sigRegsCall:\n"
	"	.word 0x0fc0\n"
	"	movl $0x60606060, %r6\n"
	"	movl $0x70707070, %r7\n"
	"	movl $0x80808080, %r8\n"
	"	movl $0x90909090, %r9\n"
	"	movl $0xa0a0a0a0, %r10\n"
	"	movl $0xb0b0b0b0, %r11\n"
	"	pushl 16(%ap)\n"
	"	pushl 12(%ap)\n"
	"	pushl 8(%ap)\n"
	"	calls $3, *4(%ap)\n"
	"	clrl %r0\n"
	"	cmpl %r6, $0x60606060\n"
	"	beql 1f\n"
	"	bisl2 $1, %r0\n"
	"1:	cmpl %r7, $0x70707070\n"
	"	beql 1f\n"
	"	bisl2 $2, %r0\n"
	"1:	cmpl %r8, $0x80808080\n"
	"	beql 1f\n"
	"	bisl2 $4, %r0\n"
	"1:	cmpl %r9, $0x90909090\n"
	"	beql 1f\n"
	"	bisl2 $8, %r0\n"
	"1:	cmpl %r10, $0xa0a0a0a0\n"
	"	beql 1f\n"
	"	bisl2 $16, %r0\n"
	"1:	cmpl %r11, $0xb0b0b0b0\n"
	"	beql 1f\n"
	"	bisl2 $32, %r0\n"
	"1:	ret\n");

static void sigRegsHandler(int sig, siginfo_t *info, void *ctx) {
	changedRegs = sigRegsCall(oldAction.sa_sigaction, sig, info, ctx);
}

static int sigRegsRaise(int sig) {
	struct sigaction sa = {0};
	sa.sa_sigaction = sigRegsHandler;
	sa.sa_flags = SA_SIGINFO | SA_ONSTACK | SA_RESTART;
	if (sigaction(sig, &sa, &oldAction) != 0 || raise(sig) != 0)
		return -1;
	return changedRegs;
}
*/
import "C"

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func init() {
	register("CgoSigCallerRegs", CgoSigCallerRegs)
}

func CgoSigCallerRegs() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGUSR1)
	if changed := C.sigRegsRaise(C.int(syscall.SIGUSR1)); changed != 0 {
		fmt.Printf("registers changed by Go's signal handler, from R6: %#b\n", changed)
		os.Exit(1)
	}
	<-c // Go's handler did its work, too.
	fmt.Println("OK")
}
