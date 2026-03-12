// Package module implements module resolution for Mirash.
//
// Modules are resolved first from MIRASH_MODULE_DIRECTORY, then from
// the local directory, then from built-in lib directories.
// Dotted module paths map to directory separators:
// Core.B.Component → Core/B/Component.mr
package module

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Resolver locates module source files.
type Resolver struct {
	moduleDir string   // from MIRASH_MODULE_DIRECTORY
	localDir  string   // directory of the main source file
	libDirs   []string // additional library directories
	loaded    map[string]bool
}

// NewResolver creates a module resolver.
// mainFile is the path to the entry-point source file.
func NewResolver(mainFile string) *Resolver {
	localDir := "."
	if mainFile != "" && mainFile != "<stdin>" && mainFile != "<expr>" {
		localDir = filepath.Dir(mainFile)
	}

	// Find the lib/ directory relative to the source tree
	var libDirs []string
	_, thisFile, _, ok := runtime.Caller(0)
	if ok {
		// thisFile is module/resolver.go → project root is ../
		projectRoot := filepath.Dir(filepath.Dir(thisFile))
		libDir := filepath.Join(projectRoot, "lib")
		if info, err := os.Stat(libDir); err == nil && info.IsDir() {
			libDirs = append(libDirs, libDir)
		}
	}

	return &Resolver{
		moduleDir: os.Getenv("MIRASH_MODULE_DIRECTORY"),
		localDir:  localDir,
		libDirs:   libDirs,
		loaded:    make(map[string]bool),
	}
}

// Resolve finds the source file for a module path (e.g., ["Core", "B", "Component"]).
// Returns the file path and source bytes, or an error if not found.
func (r *Resolver) Resolve(path []string) (string, []byte, error) {
	key := strings.Join(path, ".")
	if r.loaded[key] {
		return "", nil, fmt.Errorf("module %s: cycle detected or already loaded", key)
	}

	relPath := filepath.Join(path...) + ".mr"

	// Try MIRASH_MODULE_DIRECTORY first
	if r.moduleDir != "" {
		full := filepath.Join(r.moduleDir, relPath)
		if src, err := os.ReadFile(full); err == nil {
			r.loaded[key] = true
			return full, src, nil
		}
	}

	// Try local directory
	full := filepath.Join(r.localDir, relPath)
	if src, err := os.ReadFile(full); err == nil {
		r.loaded[key] = true
		return full, src, nil
	}

	// Try lib directories
	for _, lib := range r.libDirs {
		full := filepath.Join(lib, relPath)
		if src, err := os.ReadFile(full); err == nil {
			r.loaded[key] = true
			return full, src, nil
		}
	}

	return "", nil, fmt.Errorf("module %s not found (searched %s)", key, relPath)
}

// MarkLoaded marks a module as already loaded (e.g., the main module).
func (r *Resolver) MarkLoaded(path []string) {
	r.loaded[strings.Join(path, ".")] = true
}
