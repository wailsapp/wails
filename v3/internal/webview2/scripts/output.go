package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"updater/generator/types"
)

// normalize drops carriage returns, so a checkout with CRLF line endings
// (core.autocrlf on Windows) compares equal to the generator's LF output.
func normalize(content []byte) []byte {
	return bytes.ReplaceAll(content, []byte("\r\n"), []byte("\n"))
}

// isGenerated reports whether content was written by this generator.
func isGenerated(content []byte) bool {
	return bytes.HasPrefix(normalize(content), []byte(types.GeneratedHeader))
}

// planBindings compares the generated files with dir and returns what to
// write and what to remove. Files without the generated header (tests, any
// hand-written helper) are never touched; a generated file that would
// overwrite one is an error.
func planBindings(dir string, files []*types.GeneratedFile) (write []*types.GeneratedFile, remove []string, unchanged int, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return nil, nil, 0, err
	}
	existing := map[string][]byte{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		content, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, nil, 0, err
		}
		existing[entry.Name()] = content
	}
	produced := map[string]bool{}
	for _, file := range files {
		produced[file.FileName] = true
		old, ok := existing[file.FileName]
		switch {
		case !ok:
			write = append(write, file)
		case !isGenerated(old):
			return nil, nil, 0, fmt.Errorf("%s: generated file would overwrite a hand-written file", file.FileName)
		case bytes.Equal(normalize(old), file.Content.Bytes()):
			unchanged++
		default:
			write = append(write, file)
		}
	}
	for name, content := range existing {
		if !produced[name] && isGenerated(content) {
			remove = append(remove, name)
		}
	}
	sort.Strings(remove)
	return write, remove, unchanged, nil
}

// writeFileAtomic replaces path with data through a temporary file and a
// rename, so a failed write never leaves a truncated file behind.
func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// writeBindings brings dir in line with files. Every changed file is staged
// as a temporary file first, so a failed write leaves dir unchanged; the
// staged files are then renamed into place and stale generated files are
// removed.
func writeBindings(dir string, files []*types.GeneratedFile) (string, error) {
	write, remove, unchanged, err := planBindings(dir, files)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	staged := make([]string, 0, len(write))
	discard := func() {
		for _, tmp := range staged {
			os.Remove(tmp)
		}
	}
	for _, file := range write {
		tmp := filepath.Join(dir, file.FileName) + ".tmp"
		staged = append(staged, tmp)
		if err := os.WriteFile(tmp, file.Content.Bytes(), 0o644); err != nil {
			discard()
			return "", err
		}
	}
	for index, file := range write {
		if err := os.Rename(staged[index], filepath.Join(dir, file.FileName)); err != nil {
			discard()
			return "", fmt.Errorf("%w (bindings partially updated; restore with git checkout)", err)
		}
	}
	for _, name := range remove {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%s: %d written, %d unchanged, %d removed", dir, len(write), unchanged, len(remove)), nil
}
