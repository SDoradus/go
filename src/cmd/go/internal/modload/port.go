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
// a module that is replaced by one with another path. Older versions are fine. The
// packages that are replaced as a whole only ever add to their API, and if a file
// does not fit into an older package, the compiler says so.
//
// The main module and modules that are replaced by a local directory are left alone:
// whoever works on golang.org/x/sys wants that one.

// portDir returns the directory to use for the package path of module m, which is
// in dir. repl is what the module is replaced with, if anything.
func portDir(path string, m, repl module.Version, dir string) (string, error) {
	if cfg.Goos != "linux" || cfg.Goarch != "vax" {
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
	max := known[m.Path]
	if max == "" {
		return "", fmt.Errorf("GOROOT/lib/vax has files for package %s, but modules.txt there does not list module %s", path, m.Path)
	}
	if !semver.IsValid(m.Version) || semver.Compare(m.Version, max) > 0 {
		return "", fmt.Errorf("%s %s is not known to work on linux/vax: GOROOT/lib/vax has files for versions up to %s", m.Path, m.Version, max)
	}

	if hasWhole {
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

// portModules returns the newest known version of each module in lib/vax/modules.txt.
var portModules = sync.OnceValues(func() (map[string]string, error) {
	name := filepath.Join(cfg.GOROOT, "lib", cfg.Goarch, "modules.txt")
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	known := make(map[string]string)
	for i, line := range strings.Split(string(data), "\n") {
		line, _, _ = strings.Cut(line, "#")
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) != 2 || !semver.IsValid(f[1]) {
			return nil, fmt.Errorf("%s:%d: want a module path and a version", name, i+1)
		}
		known[f[0]] = f[1]
	}
	return known, nil
})
