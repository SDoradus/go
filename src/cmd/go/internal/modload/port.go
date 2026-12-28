// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package modload

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"cmd/go/internal/cfg"
	"cmd/go/internal/fsys"
	"cmd/internal/par"

	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
)

// Few modules know the VAX. The ones that need files for each architecture,
// golang.org/x/sys above all, are required by many programs, in many versions.
// So that the programs need no change, GOROOT/lib/vax has the files that are
// missing, and the go command uses them for linux/vax:
//
//   - A package in lib/vax/<import path> takes the place of the one in the module.
//   - The files in lib/vax/add/<import path> are added to the package.
//
// lib/vax/modules.txt has the newest version of each module that this was checked
// with. A newer one is an error: its package may have code that the one in lib/vax
// lacks, or a constant may have got another meaning, and nobody would notice. So is
// a module that is replaced by one with another path. Older versions are accepted. If
// a program or an added file does not fit, the compiler says so. But a constant that
// changed between the versions, as a few of golang.org/x/sys/unix do, has the value of
// the newer one.
//
// The main module and modules that are replaced by a local directory are left alone:
// whoever works on golang.org/x/sys wants that one. Changes to a vendored copy of a
// package that is replaced here have no effect.

// portDir returns the directory to use for the package path of module m, which is
// in dir. repl is what the module is replaced with, if anything.
func portDir(path string, m, repl module.Version, dir string) (string, error) {
	if cfg.Goos != "linux" || cfg.Goarch != "vax" {
		return dir, nil
	}
	switch cfg.CmdName {
	case "get", "mod tidy", "mod vendor", "mod why", "work sync", "work vendor":
		// These look at the files for all systems, and must not copy ours.
		return dir, nil
	}
	lib := filepath.Join(cfg.GOROOT, "lib", cfg.Goarch)
	whole := filepath.Join(lib, filepath.FromSlash(path))
	add := filepath.Join(lib, "add", filepath.FromSlash(path))
	hasWhole, err := portIsGoDir(whole)
	if err != nil {
		return "", err
	}
	hasAdd, err := portIsGoDir(add)
	if err != nil {
		return "", err
	}
	if !hasWhole && !hasAdd {
		return dir, nil
	}

	known, err := portModules()
	if err != nil {
		return "", err
	}
	if repl.Path != "" {
		if repl.Path != m.Path {
			return "", fmt.Errorf("%s is replaced by %s, and GOROOT/lib/vax has files for %s only", m.Path, repl.Path, m.Path)
		}
		m = repl
	}
	max, ok := known[m.Path]
	if !ok {
		return "", fmt.Errorf("GOROOT/lib/vax has files for package %s, but modules.txt there does not list module %s", path, m.Path)
	}
	if !max.includes(m.Version) {
		return "", fmt.Errorf("%s %s is not known to work on linux/vax: GOROOT/lib/vax has files for versions up to %v", m.Path, m.Version, max)
	}

	if hasWhole {
		if file, ok := fsys.DirContainsReplacement(dir); ok {
			return "", fmt.Errorf("overlay contains a replacement for %s, but for linux/vax the package %s is in GOROOT/lib/vax", file, path)
		}
		return whole, nil
	}
	_, err = portAdded.Do(dir, func() (bool, error) {
		return true, fsys.AddFiles(add, dir)
	})
	return dir, err
}

var (
	portGoDirs par.ErrCache[string, bool]
	portAdded  par.ErrCache[string, bool]
)

func portIsGoDir(dir string) (bool, error) {
	return portGoDirs.Do(dir, func() (bool, error) {
		ok, err := fsys.IsGoDir(dir)
		if os.IsNotExist(err) {
			return false, nil
		}
		return ok, err
	})
}

// A portVersion is the newest known version of a module.
type portVersion struct {
	version string
	time    time.Time // when it was made, zero if modules.txt does not say
}

func (max portVersion) String() string {
	if max.time.IsZero() {
		return max.version
	}
	return max.version + " and commits up to " + max.time.UTC().Format(time.DateOnly)
}

// includes reports whether version is not newer than max. The number in a
// pseudo-version says little: a commit of today can be v0.0.0-<date>-<commit>. So
// its date must not be later, either. An older commit of another branch passes. Its
// version does not show that.
func (max portVersion) includes(version string) bool {
	if !semver.IsValid(version) || semver.Compare(version, max.version) > 0 {
		return false
	}
	if module.IsPseudoVersion(version) {
		t, err := module.PseudoVersionTime(version)
		return err == nil && !t.After(max.time)
	}
	return true
}

// portModules returns the newest known version of each module in lib/vax/modules.txt.
var portModules = sync.OnceValues(func() (map[string]portVersion, error) {
	name := filepath.Join(cfg.GOROOT, "lib", cfg.Goarch, "modules.txt")
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	known := make(map[string]portVersion)
	for i, line := range strings.Split(string(data), "\n") {
		line, _, _ = strings.Cut(line, "#")
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) < 2 || len(f) > 3 || !semver.IsValid(f[1]) {
			return nil, fmt.Errorf("%s:%d: want a module path, a version and perhaps its time", name, i+1)
		}
		v := portVersion{version: f[1]}
		var err error
		if len(f) == 3 {
			v.time, err = time.Parse(time.RFC3339, f[2])
		} else if module.IsPseudoVersion(v.version) {
			v.time, err = module.PseudoVersionTime(v.version)
		}
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %v", name, i+1, err)
		}
		known[f[0]] = v
	}
	return known, nil
})
