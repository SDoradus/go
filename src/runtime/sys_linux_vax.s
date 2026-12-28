// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// System calls and other sys.stuff for VAX, Linux
//
// The number is in R0, the arguments are in R1 to R6, the instruction is
// CHMK $0, and the result or a negative errno is in R0. The other registers
// keep their values. All times have 64 bits.
//

#include "go_asm.h"
#include "textflag.h"

#define CLOCK_REALTIME	0
#define CLOCK_MONOTONIC	1
#define AT_FDCWD	-100

#define SYS_openat		56
#define SYS_close		57
#define SYS_pipe2		59
#define SYS_read		63
#define SYS_write		64
#define SYS_exit		93
#define SYS_exit_group		94
#define SYS_setitimer		103
#define SYS_timer_create	107
#define SYS_timer_delete	111
#define SYS_sched_getaffinity	123
#define SYS_sched_yield		124
#define SYS_kill		129
#define SYS_tgkill		131
#define SYS_sigaltstack		132
#define SYS_rt_sigaction	134
#define SYS_rt_sigprocmask	135
#define SYS_getpid		172
#define SYS_gettid		178
#define SYS_brk			214
#define SYS_munmap		215
#define SYS_clone		220
#define SYS_mmap2		222
#define SYS_mincore		232
#define SYS_madvise		233
#define SYS_clock_gettime64	403
#define SYS_clock_nanosleep_time64	407
#define SYS_timer_settime64	409
#define SYS_futex_time64	422

#define SYSCALL(n) \
	MOVL	$n, R0;	\
	CHMK	$0

TEXT runtime·exit(SB),NOSPLIT,$0-4
	MOVL	code+0(FP), R1
	SYSCALL(SYS_exit_group)
	UNDEF
	RET

// func exitThread(wait *atomic.Uint32)
TEXT runtime·exitThread(SB),NOSPLIT,$0-4
	MOVL	wait+0(FP), R2
	CLRL	R1	// exit code
	// We're done using the stack.
	CLRL	(R2)
	SYSCALL(SYS_exit)
	// We may not even have a stack any more.
	UNDEF
	JMP	0(PC)

TEXT runtime·open(SB),NOSPLIT,$0-16
	MOVL	$AT_FDCWD, R1
	MOVL	name+0(FP), R2
	MOVL	mode+4(FP), R3
	MOVL	perm+8(FP), R4
	SYSCALL(SYS_openat)
	TSTL	R0
	BGEQ	2(PC)
	MOVL	$-1, R0
	MOVL	R0, ret+12(FP)
	RET

TEXT runtime·closefd(SB),NOSPLIT,$0-8
	MOVL	fd+0(FP), R1
	SYSCALL(SYS_close)
	TSTL	R0
	BGEQ	2(PC)
	MOVL	$-1, R0
	MOVL	R0, ret+4(FP)
	RET

TEXT runtime·write1(SB),NOSPLIT,$0-16
	MOVL	fd+0(FP), R1
	MOVL	p+4(FP), R2
	MOVL	n+8(FP), R3
	SYSCALL(SYS_write)
	MOVL	R0, ret+12(FP)
	RET

TEXT runtime·read(SB),NOSPLIT,$0-16
	MOVL	fd+0(FP), R1
	MOVL	p+4(FP), R2
	MOVL	n+8(FP), R3
	SYSCALL(SYS_read)
	MOVL	R0, ret+12(FP)
	RET

// func pipe2(flags int32) (r, w int32, errno int32)
TEXT runtime·pipe2(SB),NOSPLIT,$0-16
	MOVAB	r+4(FP), R1
	MOVL	flags+0(FP), R2
	SYSCALL(SYS_pipe2)
	MOVL	R0, errno+12(FP)
	RET

TEXT runtime·usleep(SB),NOSPLIT,$16-4
	MOVL	usec+0(FP), R0
	CLRL	R1
	EDIV	$1000000, R0, 0(SP), R0	// seconds
	CLRL	4(SP)
	MULL3	$1000, R0, 8(SP)	// nanoseconds
	CLRL	12(SP)
	MOVL	$CLOCK_MONOTONIC, R1
	CLRL	R2
	MOVL	SP, R3
	CLRL	R4
	SYSCALL(SYS_clock_nanosleep_time64)
	RET

TEXT runtime·gettid(SB),NOSPLIT,$0-4
	SYSCALL(SYS_gettid)
	MOVL	R0, ret+0(FP)
	RET

TEXT runtime·raise(SB),NOSPLIT,$0-4
	SYSCALL(SYS_getpid)
	MOVL	R0, R1	// arg 1 pid
	SYSCALL(SYS_gettid)
	MOVL	R0, R2	// arg 2 tid
	MOVL	sig+0(FP), R3	// arg 3
	SYSCALL(SYS_tgkill)
	RET

TEXT runtime·raiseproc(SB),NOSPLIT,$0-4
	SYSCALL(SYS_getpid)
	MOVL	R0, R1	// arg 1 pid
	MOVL	sig+0(FP), R2	// arg 2
	SYSCALL(SYS_kill)
	RET

TEXT ·getpid(SB),NOSPLIT,$0-4
	SYSCALL(SYS_getpid)
	MOVL	R0, ret+0(FP)
	RET

TEXT ·tgkill(SB),NOSPLIT,$0-12
	MOVL	tgid+0(FP), R1
	MOVL	tid+4(FP), R2
	MOVL	sig+8(FP), R3
	SYSCALL(SYS_tgkill)
	RET

TEXT runtime·setitimer(SB),NOSPLIT,$0-12
	MOVL	mode+0(FP), R1
	MOVL	new+4(FP), R2
	MOVL	old+8(FP), R3
	SYSCALL(SYS_setitimer)
	RET

TEXT runtime·timer_create(SB),NOSPLIT,$0-16
	MOVL	clockid+0(FP), R1
	MOVL	sevp+4(FP), R2
	MOVL	timerid+8(FP), R3
	SYSCALL(SYS_timer_create)
	MOVL	R0, ret+12(FP)
	RET

TEXT runtime·timer_settime(SB),NOSPLIT,$0-20
	MOVL	timerid+0(FP), R1
	MOVL	flags+4(FP), R2
	MOVL	new+8(FP), R3
	MOVL	old+12(FP), R4
	SYSCALL(SYS_timer_settime64)
	MOVL	R0, ret+16(FP)
	RET

TEXT runtime·timer_delete(SB),NOSPLIT,$0-8
	MOVL	timerid+0(FP), R1
	SYSCALL(SYS_timer_delete)
	MOVL	R0, ret+4(FP)
	RET

TEXT runtime·mincore(SB),NOSPLIT,$0-16
	MOVL	addr+0(FP), R1
	MOVL	n+4(FP), R2
	MOVL	dst+8(FP), R3
	SYSCALL(SYS_mincore)
	MOVL	R0, ret+12(FP)
	RET

// func walltime() (sec int64, nsec int32)
TEXT runtime·walltime(SB),NOSPLIT,$16-12
	MOVL	$CLOCK_REALTIME, R1
	MOVL	SP, R2
	SYSCALL(SYS_clock_gettime64)
	MOVL	0(SP), sec_lo+0(FP)
	MOVL	4(SP), sec_hi+4(FP)
	MOVL	8(SP), nsec+8(FP)
	RET

// func nanotime1() int64
TEXT runtime·nanotime1(SB),NOSPLIT,$16-8
	MOVL	$CLOCK_MONOTONIC, R1
	MOVL	SP, R2
	SYSCALL(SYS_clock_gettime64)
	EMUL	$1000000000, 0(SP), 8(SP), R0
	MOVL	R0, ret_lo+0(FP)
	MOVL	R1, ret_hi+4(FP)
	RET

TEXT runtime·rtsigprocmask(SB),NOSPLIT,$0-16
	MOVL	how+0(FP), R1
	MOVL	new+4(FP), R2
	MOVL	old+8(FP), R3
	MOVL	size+12(FP), R4
	SYSCALL(SYS_rt_sigprocmask)
	TSTL	R0
	BGEQ	2(PC)
	UNDEF	// crash
	RET

TEXT runtime·rt_sigaction(SB),NOSPLIT,$0-20
	MOVL	sig+0(FP), R1
	MOVL	new+4(FP), R2
	MOVL	old+8(FP), R3
	MOVL	size+12(FP), R4
	SYSCALL(SYS_rt_sigaction)
	MOVL	R0, ret+16(FP)
	RET

// Call fn, a function with DEC's calling convention.
TEXT runtime·sigfwd(SB),NOSPLIT,$0-16
	MOVL	fn+0(FP), R0
	MOVL	sig+4(FP), R1
	MOVL	info+8(FP), R2
	PUSHL	ctx+12(FP)
	PUSHL	R2
	PUSHL	R1
	PUSHL	$3
	CALLG	(SP), (R0)
	ADDL2	$16, SP
	RET

// The kernel calls this with CALLS $3, on the signal stack. All registers
// come back from the signal frame in the end, but the RET of the processor
// (RETP) needs FP, R13. AP is R12.
TEXT runtime·sigtramp(SB),NOSPLIT|TOPFRAME,$0
	WORD	$0	// entry mask: no registers to save
	PUSHL	R13
	PUSHL	12(R12)	// ucontext
	PUSHL	8(R12)	// siginfo
	PUSHL	4(R12)	// signal
	CALL	runtime·sigtrampgo(SB)
	ADDL2	$12, SP
	POPL	R13
	RETP

// The same for programs with cgo. The signal may have come while C code was
// running, on a thread of C even, so g comes from the thread's memory.
TEXT runtime·cgoSigtramp(SB),NOSPLIT|TOPFRAME,$0
	WORD	$0x0fc0	// entry mask: save R6 to R11, the caller may be a C signal handler
	PUSHL	R13
	CALL	runtime·load_g(SB)
	PUSHL	12(R12)	// ucontext
	PUSHL	8(R12)	// siginfo
	PUSHL	4(R12)	// signal
	CALL	runtime·sigtrampgo(SB)
	ADDL2	$12, SP
	POPL	R13
	RETP

// func mmap(addr unsafe.Pointer, n uintptr, prot, flags, fd int32, off uint32) (p unsafe.Pointer, err int)
TEXT runtime·mmap(SB),NOSPLIT,$0-32
	MOVL	addr+0(FP), R1
	MOVL	n+4(FP), R2
	MOVL	prot+8(FP), R3
	MOVL	flags+12(FP), R4
	MOVL	fd+16(FP), R5
	EXTZV	$12, $20, off+20(FP), R6	// in pages
	SYSCALL(SYS_mmap2)
	CMPL	R0, $-4095
	BGEQU	bad
	MOVL	R0, p+24(FP)
	CLRL	err+28(FP)
	RET
bad:
	CLRL	p+24(FP)
	MNEGL	R0, err+28(FP)
	RET

TEXT runtime·munmap(SB),NOSPLIT,$0-8
	MOVL	addr+0(FP), R1
	MOVL	n+4(FP), R2
	SYSCALL(SYS_munmap)
	TSTL	R0
	BGEQ	2(PC)
	UNDEF	// crash
	RET

TEXT runtime·madvise(SB),NOSPLIT,$0-16
	MOVL	addr+0(FP), R1
	MOVL	n+4(FP), R2
	MOVL	flags+8(FP), R3
	SYSCALL(SYS_madvise)
	MOVL	R0, ret+12(FP)
	RET

// int32 futex(int32 *uaddr, int32 op, int32 val,
//	struct timespec *timeout, int32 *uaddr2, int32 val2);
TEXT runtime·futex(SB),NOSPLIT,$0-28
	MOVL	addr+0(FP), R1
	MOVL	op+4(FP), R2
	MOVL	val+8(FP), R3
	MOVL	ts+12(FP), R4
	MOVL	addr2+16(FP), R5
	MOVL	val3+20(FP), R6
	SYSCALL(SYS_futex_time64)
	MOVL	R0, ret+24(FP)
	RET

// int32 clone(int32 flags, void *stk, M *mp, G *gp, void (*fn)(void));
TEXT runtime·clone(SB),NOSPLIT,$0-24
	MOVL	flags+0(FP), R1
	MOVL	stk+4(FP), R2
	CLRL	R3	// parent tid ptr
	CLRL	R4	// child tid ptr
	CLRL	R5	// tls
	// The child has the same registers.
	MOVL	mp+8(FP), R6
	MOVL	gp+12(FP), R7
	MOVL	fn+16(FP), R8
	SYSCALL(SYS_clone)

	// In parent, return.
	TSTL	R0
	BEQL	child
	MOVL	R0, ret+20(FP)
	RET

child:
	// In child, on new stack.
	TSTL	R6	// m
	BEQL	nog
	TSTL	R7	// g
	BEQL	nog

	// Initialize m->procid to Linux tid
	SYSCALL(SYS_gettid)
	MOVL	R0, m_procid(R6)

	MOVL	R7, g
	MOVL	R6, g_m(g)
	CALL	runtime·stackcheck(SB)

nog:
	// Call fn
	CALL	(R8)

	// It shouldn't return. If it does, exit that thread.
	MOVL	$111, R1
	SYSCALL(SYS_exit)
	UNDEF

TEXT runtime·sigaltstack(SB),NOSPLIT,$0-8
	MOVL	new+0(FP), R1
	MOVL	old+4(FP), R2
	SYSCALL(SYS_sigaltstack)
	TSTL	R0
	BGEQ	2(PC)
	UNDEF	// crash
	RET

TEXT runtime·osyield(SB),NOSPLIT,$0
	SYSCALL(SYS_sched_yield)
	RET

TEXT runtime·sched_getaffinity(SB),NOSPLIT,$0-16
	MOVL	pid+0(FP), R1
	MOVL	len+4(FP), R2
	MOVL	buf+8(FP), R3
	SYSCALL(SYS_sched_getaffinity)
	MOVL	R0, ret+12(FP)
	RET

// func sbrk0() uintptr
TEXT runtime·sbrk0(SB),NOSPLIT,$0-4
	// Implemented as brk(NULL).
	CLRL	R1
	SYSCALL(SYS_brk)
	MOVL	R0, ret+0(FP)
	RET

// These are only needed for android; declared in stubs_linux.go.
TEXT runtime·access(SB),NOSPLIT,$0-12
	UNDEF
	CLRL	ret+8(FP)	// for vet
	RET

TEXT runtime·connect(SB),NOSPLIT,$0-16
	UNDEF
	CLRL	ret+12(FP)	// for vet
	RET

TEXT runtime·socket(SB),NOSPLIT,$0-16
	UNDEF
	CLRL	ret+12(FP)	// for vet
	RET
