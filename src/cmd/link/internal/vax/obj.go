// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package vax is the part of the linker for linux/vax.
package vax

import (
	"cmd/internal/objabi"
	"cmd/internal/sys"
	"cmd/link/internal/ld"
	"cmd/link/internal/loader"
	"cmd/link/internal/sym"
	"debug/elf"
	"log"
)

const (
	maxAlign  = 32 // max data alignment
	minAlign  = 1  // min data alignment
	funcAlign = 4  // the processor fetches longwords

	dwarfRegSP = 14
	dwarfRegPC = 15 // there is no link register

	// Programs begin at 64 KB, as those of the GNU linker do.
	textStart = 0x10000
)

// Relocations of the ELF supplement for the VAX that Go needs.
const (
	relocAddr32 = 1 // R_VAX_32
	relocPC32   = 4 // R_VAX_PC32
)

func Init() (*sys.Arch, ld.Arch) {
	return sys.ArchVAX, ld.Arch{
		Funcalign:  funcAlign,
		Maxalign:   maxAlign,
		Minalign:   minAlign,
		Dwarfregsp: dwarfRegSP,
		Dwarfreglr: dwarfRegPC,
		CodePad:    []byte{0x00}, // HALT, which a program cannot execute

		Adddynrel:        adddynrel,
		Archinit:         archinit,
		Archreloc:        archreloc,
		Archrelocvariant: archrelocvariant,
		Gentext:          func(*ld.Link, *loader.Loader) {},
		Machoreloc1:      machoreloc1,

		ELF: ld.ELFArch{
			Linuxdynld:     "/lib/ld-musl-vax.so.1",
			LinuxdynldMusl: "/lib/ld-musl-vax.so.1",
			Reloc1:         elfreloc1,
			RelocSize:      12,
			SetupPLT:       elfsetupplt,
		},
	}
}

func archinit(ctxt *ld.Link) {
	if ctxt.HeadType != objabi.Hlinux {
		ld.Exitf("unknown -H option: %v", ctxt.HeadType)
	}
	ld.Elfinit(ctxt)
	ld.HEADR = ld.ELFRESERVE
	if *ld.FlagRound == -1 {
		*ld.FlagRound = 4096
	}
	if *ld.FlagTextAddr == -1 {
		*ld.FlagTextAddr = ld.Rnd(textStart, *ld.FlagRound) + int64(ld.HEADR)
	}
}

func adddynrel(target *ld.Target, ldr *loader.Loader, syms *ld.ArchSyms, s loader.Sym, r loader.Reloc, rIdx int) bool {
	// There is no dynamic linking of Go programs.
	return false
}

// elfreloc1 writes a relocation for the external linker, with its addend.
func elfreloc1(ctxt *ld.Link, out *ld.OutBuf, ldr *loader.Loader, s loader.Sym, r loader.ExtReloc, ri int, sectoff int64) bool {
	if r.Size != 4 {
		return false
	}
	var typ, add uint32
	switch r.Type {
	case objabi.R_ADDR, objabi.R_DWARFSECREF:
		typ, add = relocAddr32, uint32(r.Xadd)
	case objabi.R_CALL, objabi.R_PCREL:
		// R_VAX_PC32 counts from the end of the field, and Xadd from its
		// beginning.
		typ, add = relocPC32, uint32(r.Xadd+int64(r.Size))
	default:
		return false
	}
	out.Write32(uint32(sectoff))
	out.Write32(elf.R_INFO32(uint32(ld.ElfSymForReloc(ctxt, r.Xsym)), typ))
	out.Write32(add)
	return true
}

func machoreloc1(*sys.Arch, *ld.OutBuf, *loader.Loader, loader.Sym, loader.ExtReloc, int64) bool {
	return false
}

func archreloc(*ld.Target, *loader.Loader, *ld.ArchSyms, loader.Reloc, loader.Sym, int64) (int64, int, bool) {
	return -1, 0, false
}

func archrelocvariant(*ld.Target, *loader.Loader, loader.Reloc, sym.RelocVariant, loader.Sym, int64, []byte) int64 {
	log.Fatalf("unexpected relocation variant")
	return -1
}

func elfsetupplt(*ld.Link, *loader.Loader, *loader.SymbolBuilder, *loader.SymbolBuilder, loader.Sym) {
}
