//go:build windows

// Package dll loads native libraries with their adjacent dependencies on Windows.
package dll

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/sys/windows"
)

var search struct {
	sync.Once
	dirs []string
	err  error
}

func directories(cwd, exe, additional string) []string {
	dirs := filepath.SplitList(additional)
	if exe != "" {
		dirs = append(dirs, filepath.Dir(exe))
	}
	for _, base := range []string{cwd, filepath.Dir(exe)} {
		for base != "" && base != "." {
			if info, err := os.Stat(filepath.Join(base, "go.mod")); err == nil && !info.IsDir() {
				dirs = append(dirs, filepath.Join(base, "native", "windows", "ucrt64", "bin"))
				break
			}
			parent := filepath.Dir(base)
			if parent == base {
				break
			}
			base = parent
		}
	}
	var result []string
	seen := make(map[string]bool)
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		absolute, err := filepath.Abs(dir)
		if err != nil {
			continue
		}
		key := strings.ToLower(absolute)
		info, err := os.Stat(absolute)
		if err == nil && info.IsDir() && !seen[key] {
			result = append(result, absolute)
			seen[key] = true
		}
	}
	return result
}

// Load keeps the DLL's dependencies in the same controlled search path. The
// caller owns the handle, although permanent function bindings should keep it
// loaded for the process lifetime. FLUIDUI_NATIVE_DIR accepts a Windows path list.
func Load(name string) (windows.Handle, error) {
	search.Do(func() {
		cwd, _ := os.Getwd()
		exe, _ := os.Executable()
		search.dirs = directories(cwd, exe, os.Getenv("FLUIDUI_NATIVE_DIR"))
		for _, dir := range search.dirs {
			path, err := windows.UTF16PtrFromString(dir)
			if err != nil {
				search.err = err
				return
			}
			if _, err = windows.AddDllDirectory(path); err != nil {
				search.err = fmt.Errorf("add native DLL directory %s: %w", dir, err)
				return
			}
		}
	})
	if search.err != nil {
		return 0, search.err
	}
	path := name
	if !filepath.IsAbs(path) {
		if strings.ContainsAny(path, `/\`) {
			path, _ = filepath.Abs(path)
		} else {
			for _, dir := range search.dirs {
				if dir == "" {
					continue
				}
				candidate := filepath.Join(dir, name)
				if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
					path = candidate
					break
				}
			}
		}
	}
	flags := uintptr(windows.LOAD_LIBRARY_SEARCH_DEFAULT_DIRS)
	if filepath.IsAbs(path) {
		flags |= windows.LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR
	}
	handle, err := windows.LoadLibraryEx(path, 0, flags)
	if err != nil {
		return 0, fmt.Errorf("load %s: %w (run scripts/setup-windows-native.ps1 or set FLUIDUI_NATIVE_DIR)", path, err)
	}
	return handle, nil
}

func Symbol(handle windows.Handle, name string) (uintptr, error) {
	return windows.GetProcAddress(handle, name)
}
