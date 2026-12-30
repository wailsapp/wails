//go:build linux || darwin

// Package nativelib finds the optional native reference renderer dependencies.
package nativelib

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/ebitengine/purego"
)

// Open uses the system loader and the standard macOS package manager prefixes.
// Callers retain successful handles for as long as their function pointers live.
func Open(linuxName, darwinName string, flags int) (uintptr, error) {
	paths := []string{linuxName}
	if runtime.GOOS == "darwin" {
		paths = []string{darwinName}
		for _, prefix := range []string{os.Getenv("HOMEBREW_PREFIX"), "/opt/homebrew", "/usr/local", "/opt/local"} {
			if prefix != "" {
				paths = append(paths, filepath.Join(prefix, "lib", darwinName))
			}
		}
	}
	var failures []error
	for _, path := range paths {
		handle, err := purego.Dlopen(path, flags)
		if err == nil {
			return handle, nil
		}
		failures = append(failures, err)
	}
	return 0, fmt.Errorf("load native library %s: %w", paths[0], errors.Join(failures...))
}
