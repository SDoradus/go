// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#ifndef _GNU_SOURCE // dl_iterate_phdr
#define _GNU_SOURCE
#endif

#include <elf.h>
#include <link.h>
#include <stdio.h>
#include <stdlib.h>
#include "libcgo.h"

extern char *_cgo_tls_g_addr;

// The kernel keeps the thread pointer of the running thread here.
#define THREAD_POINTER (*(char *volatile *)0x80001ff0)

static int
findtls(struct dl_phdr_info *info, size_t size, void *arg)
{
	int i;
	const ElfW(Phdr) *ph;

	// The first object is the program itself.
	for (i = 0; i < info->dlpi_phnum; i++) {
		ph = &info->dlpi_phdr[i];
		if (ph->p_type == PT_TLS && info->dlpi_tls_data != NULL) {
			*(char **)arg = (char *)info->dlpi_tls_data +
				((uintptr_t)_cgo_tls_g_addr - info->dlpi_addr - ph->p_vaddr);
		}
	}
	return 1;
}

// inittls sets runtime.tls_g to the distance of this thread's _cgo_tls_g from
// the thread pointer.
static void
inittls(void **tlsg, void **tlsbase __attribute__((unused)))
{
	char *p = NULL;

	dl_iterate_phdr(findtls, &p);
	if (p == NULL) {
		fprintf(stderr, "runtime/cgo: no thread-local memory for g\n");
		abort();
	}
	*(uintptr_t *)tlsg = (uintptr_t)(p - THREAD_POINTER);
}

// x_cgo_init calls this. It overrides the weak variable in gcc_unix.c.
void (*x_cgo_inittls)(void **tlsg, void **tlsbase) = inittls;
