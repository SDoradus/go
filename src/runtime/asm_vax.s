// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "go_asm.h"
#include "funcdata.h"
#include "textflag.h"

// All registers belong to the caller. R9 is free at the entry of a function
// (REGTMP), R10 has the context of a closure (REGCTXT), g is R11.
// The block instructions such as MOVC3 write R0 to R5.

// Save all int registers that could have an index in them, R0 to R13, for
// panicBounds32. They may be pointers, but if they are they are dead.
#define SAVEREGS		\
	MOVQ	R0, 8(SP);	\
	MOVQ	R2, 16(SP);	\
	MOVQ	R4, 24(SP);	\
	MOVQ	R6, 32(SP);	\
	MOVQ	R8, 40(SP);	\
	MOVQ	R10, 48(SP);	\
	MOVQ	R12, 56(SP);	\
	CLRQ	64(SP);		\
	MOVL	72(SP), 0(SP);	/* PC immediately after call */ \
	MOVAB	8(SP), 4(SP)

// save_g for code that has just changed g. Writes R9 and the condition codes.
#define SAVE_G				\
	TSTB	runtime·iscgo(SB);	\
	BEQL	2(PC);			\
	CALL	runtime·save_g(SB)

TEXT runtime·rt0_go(SB),NOSPLIT|NOFRAME|TOPFRAME,$0
	// R0 = argc, R1 = argv
	SUBL2	$16, SP
	MOVL	R0, 0(SP)
	MOVL	R1, 4(SP)

	// create istack out of the given (operating system) stack.
	MOVL	$runtime·g0(SB), g
	MOVAB	(-64*1024)(SP), R0
	MOVL	R0, (g_stack+stack_lo)(g)
	ADDL2	$const_stackGuard, R0
	MOVL	R0, g_stackguard0(g)
	MOVL	R0, g_stackguard1(g)
	MOVL	SP, (g_stack+stack_hi)(g)

	// if there is a _cgo_init, call it with DEC's calling convention.
	MOVL	_cgo_init(SB), R0
	BEQL	nocgo
	PUSHL	$0			// arg 3: not used
	PUSHAB	runtime·tls_g(SB)	// arg 2: x_cgo_inittls sets it
	PUSHAB	setg_gcc<>(SB)		// arg 1: setg
	PUSHL	g			// arg 0: G
	CALLS	$4, (R0)		// keeps R6 to R13

	// update stackguard after _cgo_init
	MOVL	(g_stack+stack_lo)(g), R0
	ADDL2	$const_stackGuard, R0
	MOVL	R0, g_stackguard0(g)
	MOVL	R0, g_stackguard1(g)
	SAVE_G

nocgo:
	// set the per-goroutine and per-mach "registers"
	MOVL	$runtime·m0(SB), R0
	MOVL	g, m_g0(R0)
	MOVL	R0, g_m(g)

	CALL	runtime·emptyfunc(SB)	// fault if stack check is wrong

	CALL	runtime·check(SB)

	// args are already prepared
	CALL	runtime·args(SB)
	CALL	runtime·osinit(SB)
	CALL	runtime·schedinit(SB)

	// create a new goroutine to start program
	MOVL	$runtime·mainPC(SB), R0	// entry
	MOVL	R0, 0(SP)
	CALL	runtime·newproc(SB)

	// start this M
	CALL	runtime·mstart(SB)

	CALL	runtime·abort(SB)
	UNDEF

DATA	runtime·mainPC+0(SB)/4,$runtime·main(SB)
GLOBL	runtime·mainPC(SB),RODATA,$4

TEXT runtime·breakpoint(SB),NOSPLIT,$0-0
	BPT
	RET

TEXT runtime·asminit(SB),NOSPLIT,$0-0
	RET

TEXT runtime·mstart(SB),NOSPLIT|TOPFRAME,$0
	CALL	runtime·mstart0(SB)
	RET // not reached

/*
 *  go-routine
 */

// void gogo(Gobuf*)
// restore state from Gobuf; longjmp
TEXT runtime·gogo(SB),NOSPLIT,$0-4
	MOVL	buf+0(FP), R0		// gobuf
	MOVL	gobuf_g(R0), R1
	TSTL	0(R1)			// make sure g != nil
	JMP	gogo<>(SB)

TEXT gogo<>(SB),NOSPLIT,$0
	MOVL	R1, g
	SAVE_G
	MOVL	gobuf_sp(R0), SP	// restore SP
	MOVL	gobuf_ctxt(R0), R10
	CLRL	gobuf_sp(R0)		// clear to help garbage collector
	CLRL	gobuf_ctxt(R0)
	MOVL	gobuf_pc(R0), R0
	JMP	(R0)

// func mcall(fn func(*g))
// Switch to m->g0's stack, call fn(g).
// Fn must never return. It should gogo(&g->sched)
// to keep running g.
TEXT runtime·mcall(SB),NOSPLIT,$0-4
	MOVL	fn+0(FP), R10

	// save state in g->sched
	MOVL	0(SP), (g_sched+gobuf_pc)(g)	// caller's PC
	MOVAB	fn+0(FP), (g_sched+gobuf_sp)(g)	// caller's SP

	// switch to m->g0 & its stack, call fn
	MOVL	g, R0
	MOVL	g_m(g), R1
	MOVL	m_g0(R1), g
	CMPL	g, R0	// if g == m->g0 call badmcall
	BNEQ	ok
	MOVL	$runtime·badmcall(SB), R1
	JMP	(R1)
ok:
	SAVE_G
	MOVL	(g_sched+gobuf_sp)(g), SP	// sp = m->g0->sched.sp
	PUSHL	R0
	MOVL	(R10), R1
	CALL	(R1)
	POPL	R0
	MOVL	$runtime·badmcall2(SB), R1
	JMP	(R1)
	RET

// systemstack_switch is a dummy routine that systemstack leaves at the bottom
// of the G stack. We need to distinguish the routine that
// lives at the bottom of the G stack from the one that lives
// at the top of the system stack because the one at the top of
// the system stack terminates the stack walk (see topofstack()).
TEXT runtime·systemstack_switch(SB),NOSPLIT,$0-0
	RET

// func systemstack(fn func())
TEXT runtime·systemstack(SB),NOSPLIT,$0-4
	MOVL	fn+0(FP), R10	// R10 = fn
	MOVL	g_m(g), R1	// R1 = m

	CMPL	g, m_gsignal(R1)
	BEQL	noswitch

	MOVL	m_g0(R1), R2	// R2 = g0
	CMPL	g, R2
	BEQL	noswitch

	CMPL	g, m_curg(R1)
	BNEQ	bad

	// switch stacks
	// save our state in g->sched. Pretend to
	// be systemstack_switch if the G stack is scanned.
	CALL	gosave_systemstack_switch<>(SB)

	// switch to g0
	MOVL	R2, g
	SAVE_G
	MOVL	(g_sched+gobuf_sp)(g), SP

	// call target function
	MOVL	(R10), R0
	CALL	(R0)

	// switch back to g
	MOVL	g_m(g), R0
	MOVL	m_curg(R0), g
	SAVE_G
	MOVL	(g_sched+gobuf_sp)(g), SP
	CLRL	(g_sched+gobuf_sp)(g)
	RET

noswitch:
	// already on system stack; tail call the function
	// Using a tail call here cleans up tracebacks since we won't stop
	// at an intermediate systemstack.
	MOVL	(R10), R0
	JMP	(R0)

bad:
	// Bad: g is not gsignal, not g0, not curg. What is it?
	// Hide call from linker nosplit analysis.
	MOVL	$runtime·badsystemstack(SB), R0
	CALL	(R0)
	UNDEF

// func switchToCrashStack0(fn func())
TEXT runtime·switchToCrashStack0(SB),NOSPLIT,$0-4
	MOVL	fn+0(FP), R10
	MOVL	g_m(g), R1	// curm

	// set g to gcrash
	MOVL	$runtime·gcrash(SB), g	// g = &gcrash
	SAVE_G
	MOVL	R1, g_m(g)		// g.m = curm
	MOVL	g, m_g0(R1)		// curm.g0 = g

	// switch to crashstack
	MOVL	(g_stack+stack_hi)(g), SP
	SUBL2	$(4*8), SP

	// call target function
	MOVL	(R10), R0
	CALL	(R0)

	// should never return
	CALL	runtime·abort(SB)
	UNDEF

/*
 * support for morestack
 */

// Called during function prolog when more stack is needed.
//
// The traceback routines see morestack on a g0 as being
// the top of a stack (for example, morestack calling newstack
// calling the scheduler calling newm calling gc), so we must
// record an argument size. For that purpose, it has no arguments.
TEXT runtime·morestack(SB),NOSPLIT|NOFRAME,$0-0
	// Cannot grow scheduler stack (m->g0).
	MOVL	g_m(g), R1

	// Set g->sched to context in f.
	MOVL	0(SP), (g_sched+gobuf_pc)(g)	// f's PC
	MOVAB	4(SP), (g_sched+gobuf_sp)(g)	// f's SP
	MOVL	R10, (g_sched+gobuf_ctxt)(g)

	CMPL	g, m_g0(R1)
	BNEQ	ok1
	CALL	runtime·badmorestackg0(SB)
	CALL	runtime·abort(SB)
ok1:
	// Cannot grow signal stack.
	CMPL	g, m_gsignal(R1)
	BNEQ	ok2
	CALL	runtime·badmorestackgsignal(SB)
	CALL	runtime·abort(SB)
ok2:
	// Called from f.
	// Set m->morebuf to f's caller.
	MOVL	4(SP), (m_morebuf+gobuf_pc)(R1)	// f's caller's PC
	MOVAB	8(SP), (m_morebuf+gobuf_sp)(R1)	// f's caller's SP
	MOVL	g, (m_morebuf+gobuf_g)(R1)

	// Call newstack on m->g0's stack.
	MOVL	m_g0(R1), g
	SAVE_G
	MOVL	(g_sched+gobuf_sp)(g), R0
	TSTL	-4(R0)		// fault if CALL would, before smashing SP
	MOVL	R0, SP
	CALL	runtime·newstack(SB)
	CALL	runtime·abort(SB)	// crash if newstack returns
	RET

TEXT runtime·morestack_noctxt(SB),NOSPLIT,$0-0
	CLRL	R10
	JMP	runtime·morestack(SB)

// reflectcall: call a function with the given argument list
// func call(stackArgsType *_type, f *FuncVal, stackArgs *byte, stackArgsSize, stackRetOffset, frameSize uint32, regArgs *abi.RegArgs).
// we don't have variable-sized frames, so we use a small number
// of constant-sized-frame functions to encode a few bits of size in the pc.
// Caution: ugly multiline assembly macros in your future!

#define DISPATCH(NAME,MAXSIZE)		\
	CMPL	R0, $MAXSIZE;		\
	BGTRU	3(PC);			\
	MOVL	$NAME(SB), R1;		\
	JMP	(R1)
// Note: can't just "JMP NAME(SB)" - bad inlining results.

TEXT ·reflectcall(SB),NOSPLIT,$0-28
	MOVL	frameSize+20(FP), R0
	DISPATCH(runtime·call16, 16)
	DISPATCH(runtime·call32, 32)
	DISPATCH(runtime·call64, 64)
	DISPATCH(runtime·call128, 128)
	DISPATCH(runtime·call256, 256)
	DISPATCH(runtime·call512, 512)
	DISPATCH(runtime·call1024, 1024)
	DISPATCH(runtime·call2048, 2048)
	DISPATCH(runtime·call4096, 4096)
	DISPATCH(runtime·call8192, 8192)
	DISPATCH(runtime·call16384, 16384)
	DISPATCH(runtime·call32768, 32768)
	DISPATCH(runtime·call65536, 65536)
	DISPATCH(runtime·call131072, 131072)
	DISPATCH(runtime·call262144, 262144)
	DISPATCH(runtime·call524288, 524288)
	DISPATCH(runtime·call1048576, 1048576)
	DISPATCH(runtime·call2097152, 2097152)
	DISPATCH(runtime·call4194304, 4194304)
	DISPATCH(runtime·call8388608, 8388608)
	DISPATCH(runtime·call16777216, 16777216)
	DISPATCH(runtime·call33554432, 33554432)
	DISPATCH(runtime·call67108864, 67108864)
	DISPATCH(runtime·call134217728, 134217728)
	DISPATCH(runtime·call268435456, 268435456)
	DISPATCH(runtime·call536870912, 536870912)
	DISPATCH(runtime·call1073741824, 1073741824)
	MOVL	$runtime·badreflectcall(SB), R1
	JMP	(R1)

#define CALLFN(NAME,MAXSIZE)			\
TEXT NAME(SB),WRAPPER,$MAXSIZE-28;		\
	NO_LOCAL_POINTERS;			\
	/* copy arguments to stack */		\
	MOVL	stackArgs+8(FP), R1;		\
	MOVL	stackArgsSize+12(FP), R6;	\
	MOVL	SP, R3;				\
	CALL	callArgs<>(SB);			\
	/* call function */			\
	MOVL	f+4(FP), R10;			\
	MOVL	(R10), R0;			\
	PCDATA	$PCDATA_StackMapIndex, $0;	\
	CALL	(R0);				\
	/* copy return values back */		\
	MOVL	stackRetOffset+16(FP), R0;	\
	MOVL	stackArgsType+0(FP), R1;	\
	ADDL3	R0, stackArgs+8(FP), R2;	\
	ADDL3	R0, SP, R3;			\
	SUBL3	R0, stackArgsSize+12(FP), R4;	\
	CALL	callRet<>(SB);			\
	RET

// callArgs copies R6 bytes at (R1) to (R3).
TEXT callArgs<>(SB),NOSPLIT,$0-0
	// The length of a MOVC3 is a word. It leaves the ends of both
	// blocks in R1 and R3.
loop:
	CMPL	R6, $0xfffc
	BLEQU	last
	MOVC3	$0xfffc, (R1), (R3)
	SUBL2	$0xfffc, R6
	JMP	loop
last:
	MOVC3	R6, (R1), (R3)
	RET

// callRet copies return values back at the end of call*. This is a
// separate function so it can allocate stack space for the arguments
// to reflectcallmove. It does not follow the Go ABI; it expects its
// arguments in registers.
TEXT callRet<>(SB),NOSPLIT,$20-0
	MOVL	R1, 0(SP)
	MOVL	R2, 4(SP)
	MOVL	R3, 8(SP)
	MOVL	R4, 12(SP)
	CLRL	16(SP)
	CALL	runtime·reflectcallmove(SB)
	RET

CALLFN(·call16, 16)
CALLFN(·call32, 32)
CALLFN(·call64, 64)
CALLFN(·call128, 128)
CALLFN(·call256, 256)
CALLFN(·call512, 512)
CALLFN(·call1024, 1024)
CALLFN(·call2048, 2048)
CALLFN(·call4096, 4096)
CALLFN(·call8192, 8192)
CALLFN(·call16384, 16384)
CALLFN(·call32768, 32768)
CALLFN(·call65536, 65536)
CALLFN(·call131072, 131072)
CALLFN(·call262144, 262144)
CALLFN(·call524288, 524288)
CALLFN(·call1048576, 1048576)
CALLFN(·call2097152, 2097152)
CALLFN(·call4194304, 4194304)
CALLFN(·call8388608, 8388608)
CALLFN(·call16777216, 16777216)
CALLFN(·call33554432, 33554432)
CALLFN(·call67108864, 67108864)
CALLFN(·call134217728, 134217728)
CALLFN(·call268435456, 268435456)
CALLFN(·call536870912, 536870912)
CALLFN(·call1073741824, 1073741824)

// Waiting for another processor is pointless on a machine with one.
TEXT runtime·procyieldAsm(SB),NOSPLIT,$0-4
	RET

TEXT ·publicationBarrier(SB),NOSPLIT,$0-0
	RET

// Save state of caller into g->sched,
// but using fake PC from systemstack_switch.
// Must only be called from functions with no locals ($0)
// or else unwinding from systemstack_switch is incorrect.
// Writes R9 only.
TEXT gosave_systemstack_switch<>(SB),NOSPLIT,$0
	MOVAB	arg+0(FP), (g_sched+gobuf_sp)(g)
	MOVL	$runtime·systemstack_switch(SB), R9
	MOVL	R9, (g_sched+gobuf_pc)(g)
	// Assert ctxt is zero. See func save.
	TSTL	(g_sched+gobuf_ctxt)(g)
	BEQL	ok
	CALL	runtime·abort(SB)
ok:
	RET

// C functions have DEC's calling convention: CALLS pushes the number of
// arguments and saves PC, FP, AP and the registers in the entry mask of the
// function, and RET of the processor (RETP) restores all of that and removes the
// arguments. GCC's functions keep R6 to R11, and with them g.

// func asmcgocall_no_g(fn, arg unsafe.Pointer)
// Call fn(arg) aligned appropriately for the gcc ABI.
// Called on a system stack, and there may be no g yet (during needm).
TEXT ·asmcgocall_no_g(SB),NOSPLIT,$0-8
	MOVL	fn+0(FP), R0
	PUSHL	arg+4(FP)
	CALLS	$1, (R0)
	RET

// func asmcgocall(fn, arg unsafe.Pointer) int32
// Call fn(arg) on the scheduler stack.
// See cgocall.go for more details.
TEXT ·asmcgocall(SB),NOSPLIT,$0-12
	MOVL	fn+0(FP), R0
	MOVL	arg+4(FP), R1
	MOVL	SP, R2

	// Figure out if we need to switch to m->g0 stack.
	// We get called to create new OS threads too, and those
	// come in on the m->g0 stack already. Or we might already
	// be on the m->gsignal stack.
	MOVL	g, R6
	BEQL	nosave		// Don't even have a G yet.
	MOVL	g_m(g), R3
	CMPL	g, m_gsignal(R3)
	BEQL	noswitch
	MOVL	m_g0(R3), R4
	CMPL	g, R4
	BEQL	noswitch
	CALL	gosave_systemstack_switch<>(SB)
	MOVL	R4, g
	SAVE_G
	MOVL	(g_sched+gobuf_sp)(g), SP

noswitch:
	// Now on a scheduling stack (a pthread-created stack). R6 is the g of the
	// caller. Its stack might be copied during a callback, so keep the depth
	// in the stack, not SP. crosscall2 restores R6 and R7 after a callback.
	SUBL3	R2, (g_stack+stack_hi)(R6), R7
	PUSHL	R1
	CALLS	$1, (R0)

	MOVL	R6, g
	SAVE_G
	SUBL3	R7, (g_stack+stack_hi)(g), SP
	MOVL	R0, ret+8(FP)
	RET

nosave:
	PUSHL	R1
	CALLS	$1, (R0)
	MOVL	R0, ret+8(FP)
	RET

// cgocallback(fn, frame unsafe.Pointer, ctxt uintptr)
// See cgocall.go for more details. crosscall2 has loaded g.
TEXT ·cgocallback(SB),NOSPLIT,$12-12	// Frame size must match commented places below
	NO_LOCAL_POINTERS

	// Skip cgocallbackg, just dropm when fn is nil, and frame is the saved g.
	// It is used to dropm while thread is exiting.
	TSTL	fn+0(FP)
	BNEQ	loadg
	// Restore the g from frame.
	MOVL	frame+4(FP), g
	SAVE_G
	JMP	dropm

loadg:
	// If g is nil, Go did not create the current thread,
	// or this thread never called into Go.
	// Call needm to obtain one for temporary use.
	// In this case, we're running on the thread stack, so there's
	// lots of space, but the linker doesn't know. Hide the call from
	// the linker analysis by using an indirect call through R0.
	TSTL	g
	BEQL	needm
	MOVL	g_m(g), R1
	MOVL	R1, savedm-4(SP)	// saved copy of oldm
	JMP	havem

needm:
	CLRL	savedm-4(SP)
	MOVL	$runtime·needAndBindM(SB), R0
	CALL	(R0)

	// Set m->sched.sp = SP, so that if a panic happens
	// during the function we are about to execute, it will
	// have a valid SP to run on the g0 stack.
	// The next few lines (after the havem label)
	// will save this SP onto the stack and then write
	// the same SP back to m->sched.sp. That seems redundant,
	// but if an unrecovered panic happens, unwindm will
	// restore the g->sched.sp from the stack location
	// and then systemstack will try to use it. If we don't set it here,
	// that restored SP will be uninitialized (typically 0) and
	// will not be usable.
	MOVL	g_m(g), R1
	MOVL	m_g0(R1), R2
	MOVL	SP, (g_sched+gobuf_sp)(R2)

havem:
	// Now there's a valid m, and we're running on its m->g0.
	// Save current m->g0->sched.sp on stack and then set it to SP.
	// Save current sp in m->g0->sched.sp in preparation for
	// switch back to m->curg stack.
	// NOTE: unwindm knows that the saved g->sched.sp is at 0(SP).
	MOVL	m_g0(R1), R2
	MOVL	(g_sched+gobuf_sp)(R2), 0(SP)
	MOVL	SP, (g_sched+gobuf_sp)(R2)

	// Switch to m->curg stack and call runtime.cgocallbackg.
	// Because we are taking over the execution of m->curg
	// but *not* resuming what had been running, we need to
	// save that information (m->curg->sched) so we can restore it.
	// We can restore m->curg->sched.sp easily, because calling
	// runtime.cgocallbackg leaves SP unchanged upon return.
	// To save m->curg->sched.pc, we push it onto the curg stack and
	// open a frame the same size as cgocallback's g0 frame.
	// Once we switch to the curg stack, the pushed PC will appear
	// to be the return PC of cgocallback, so that the traceback
	// will seamlessly trace back into the earlier calls.
	MOVL	m_curg(R1), g
	SAVE_G
	MOVL	(g_sched+gobuf_sp)(g), R4	// prepare stack as R4
	MOVL	(g_sched+gobuf_pc)(g), -4(R4)	// "push" return PC on the g stack
	// Gather our arguments into registers.
	MOVL	fn+0(FP), R0
	MOVL	frame+4(FP), R1
	MOVL	ctxt+8(FP), R2
	MOVAB	-(4+12)(R4), SP	// Must match declared frame size
	MOVL	R0, 0(SP)
	MOVL	R1, 4(SP)
	MOVL	R2, 8(SP)
	CALL	runtime·cgocallbackg(SB)

	// Restore g->sched (== m->curg->sched) from saved values.
	MOVL	12(SP), (g_sched+gobuf_pc)(g)	// Must match declared frame size
	MOVAB	(12+4)(SP), (g_sched+gobuf_sp)(g)	// Must match declared frame size

	// Switch back to m->g0's stack and restore m->g0->sched.sp.
	// (Unlike m->curg, the g0 goroutine never uses sched.pc,
	// so we do not have to restore it.)
	MOVL	g_m(g), R1
	MOVL	m_g0(R1), g
	SAVE_G
	MOVL	(g_sched+gobuf_sp)(g), SP
	MOVL	0(SP), (g_sched+gobuf_sp)(g)

	// If the m on entry was nil, we called needm above to borrow an m,
	// 1. for the duration of the call on non-pthread platforms,
	// 2. or the duration of the C thread alive on pthread platforms.
	// If the m on entry wasn't nil,
	// 1. the thread might be a Go thread,
	// 2. or it wasn't the first call from a C thread on pthread platforms,
	//    since then we skip dropm to reuse the m in the first call.
	TSTL	savedm-4(SP)
	BNEQ	droppedm

	// Skip dropm to reuse it in the next call, when a pthread key has been created.
	MOVL	_cgo_pthread_key_created(SB), R0
	// It means cgo is disabled when _cgo_pthread_key_created is a nil pointer, need dropm.
	BEQL	dropm
	TSTL	(R0)
	BNEQ	droppedm

dropm:
	MOVL	$runtime·dropm(SB), R0
	CALL	(R0)
droppedm:

	// Done!
	RET

// called from cgo wrappers, this function returns g->m->curg.stack.hi.
// Must obey the gcc calling convention. C code may use R11 for something else.
TEXT _cgo_topofstack(SB),NOSPLIT|NOFRAME,$0
	WORD	$0x0a00	// entry mask: save R9 and R11
	CALL	runtime·load_g(SB)
	MOVL	g_m(g), R0
	MOVL	m_curg(R0), R0
	MOVL	(g_stack+stack_hi)(R0), R0
	RETP

// void setg(G*); set g. for use by needm.
TEXT runtime·setg(SB),NOSPLIT,$0-4
	MOVL	gg+0(FP), g
	SAVE_G
	RET

// void setg_gcc(G*); set g, called by crosscall1 with JSB and g in R0.
TEXT setg_gcc<>(SB),NOSPLIT,$0
	MOVL	R0, g
	JMP	runtime·save_g(SB)

TEXT runtime·abort(SB),NOSPLIT,$0-0
	UNDEF
loop:
	JMP	loop

// check that SP is in range [g->stack.lo, g->stack.hi)
TEXT runtime·stackcheck(SB),NOSPLIT,$0-0
	CMPL	(g_stack+stack_hi)(g), SP
	BGTRU	ok1
	CALL	runtime·abort(SB)
ok1:
	CMPL	SP, (g_stack+stack_lo)(g)
	BGTRU	ok2
	CALL	runtime·abort(SB)
ok2:
	RET

TEXT runtime·emptyfunc(SB),0,$0-0
	RET

// The top-most function running on a goroutine
// returns to goexit+PCQuantum.
TEXT runtime·goexit(SB),NOSPLIT|TOPFRAME,$0-0
	NOOP
	CALL	runtime·goexit1(SB)	// does not return
	// traceback from goexit1 must hit code range of goexit
	NOOP

// gcWriteBarrier informs the GC about heap pointer writes.
//
// gcWriteBarrier returns space in a write barrier buffer which
// should be filled in by the caller.
// gcWriteBarrier does NOT follow the Go ABI. It accepts the
// number of bytes of buffer needed in R9, and returns a pointer
// to the buffer space in R9.
// It clobbers the condition codes. It does not clobber any other registers.
TEXT gcWriteBarrier<>(SB),NOSPLIT,$48
	// Save the registers clobbered by the fast path. This is slightly
	// faster than having the caller spill these.
	MOVQ	R0, 0(SP)
retry:
	// TODO: Consider passing g.m.p in as an argument so they can be shared
	// across a sequence of write barriers.
	MOVL	g_m(g), R0
	MOVL	m_p(R0), R0
	// Get current buffer write position.
	ADDL3	(p_wbBuf+wbBuf_next)(R0), R9, R1	// new next position
	// Is the buffer full?
	CMPL	R1, (p_wbBuf+wbBuf_end)(R0)
	BGTRU	flush
	// Make return value (the original next position)
	MOVL	(p_wbBuf+wbBuf_next)(R0), R9
	// Commit to the larger buffer.
	MOVL	R1, (p_wbBuf+wbBuf_next)(R0)
	// Restore registers.
	MOVQ	0(SP), R0
	RET

flush:
	// Save all general purpose registers since these could be
	// clobbered by wbBufFlush and were not saved by the caller.
	// R0 and R1 are already saved, g does not change.
	MOVQ	R2, 8(SP)
	MOVQ	R4, 16(SP)
	MOVQ	R6, 24(SP)
	MOVQ	R8, 32(SP)	// and R9
	MOVL	R10, 40(SP)
	MOVL	R12, 44(SP)
	PUSHL	R13

	CALL	runtime·wbBufFlush(SB)

	POPL	R13
	MOVL	44(SP), R12
	MOVL	40(SP), R10
	MOVQ	32(SP), R8
	MOVQ	24(SP), R6
	MOVQ	16(SP), R4
	MOVQ	8(SP), R2
	JMP	retry

TEXT runtime·gcWriteBarrier1<ABIInternal>(SB),NOSPLIT,$0
	MOVL	$4, R9
	JMP	gcWriteBarrier<>(SB)
TEXT runtime·gcWriteBarrier2<ABIInternal>(SB),NOSPLIT,$0
	MOVL	$8, R9
	JMP	gcWriteBarrier<>(SB)
TEXT runtime·gcWriteBarrier3<ABIInternal>(SB),NOSPLIT,$0
	MOVL	$12, R9
	JMP	gcWriteBarrier<>(SB)
TEXT runtime·gcWriteBarrier4<ABIInternal>(SB),NOSPLIT,$0
	MOVL	$16, R9
	JMP	gcWriteBarrier<>(SB)
TEXT runtime·gcWriteBarrier5<ABIInternal>(SB),NOSPLIT,$0
	MOVL	$20, R9
	JMP	gcWriteBarrier<>(SB)
TEXT runtime·gcWriteBarrier6<ABIInternal>(SB),NOSPLIT,$0
	MOVL	$24, R9
	JMP	gcWriteBarrier<>(SB)
TEXT runtime·gcWriteBarrier7<ABIInternal>(SB),NOSPLIT,$0
	MOVL	$28, R9
	JMP	gcWriteBarrier<>(SB)
TEXT runtime·gcWriteBarrier8<ABIInternal>(SB),NOSPLIT,$0
	MOVL	$32, R9
	JMP	gcWriteBarrier<>(SB)

TEXT runtime·panicBounds<ABIInternal>(SB),NOSPLIT,$72-0
	NO_LOCAL_POINTERS
	SAVEREGS
	CALL	runtime·panicBounds32<ABIInternal>(SB)
	RET

TEXT runtime·panicExtend<ABIInternal>(SB),NOSPLIT,$72-0
	NO_LOCAL_POINTERS
	SAVEREGS
	CALL	runtime·panicBounds32X<ABIInternal>(SB)
	RET
