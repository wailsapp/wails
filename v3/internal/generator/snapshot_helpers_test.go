package generator

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/internal/generator/config"
)

// snapshot compares got with testdata/snapshots/name, ignoring CRLF differences.
// Set UPDATE_GOLDEN=1 to rewrite the file.
func snapshot(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", "snapshots", name)
	got = strings.ReplaceAll(got, "\r\n", "\n")
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("missing snapshot (run with UPDATE_GOLDEN=1): %v", err)
	}
	assert.Equal(t, strings.ReplaceAll(string(want), "\r\n", "\n"), got, "snapshot %s", name)
}

// memoryOutput is a concurrency-safe in-memory FileCreator.
type memoryOutput struct {
	mu    sync.Mutex
	files map[string]string
}

type memoryFile struct {
	bytes.Buffer
	out  *memoryOutput
	path string
}

func (f *memoryFile) Close() error {
	f.out.mu.Lock()
	defer f.out.mu.Unlock()
	f.out.files[f.path] = f.String()
	return nil
}

func newMemoryOutput() *memoryOutput { return &memoryOutput{files: map[string]string{}} }

func (m *memoryOutput) Create(path string) (io.WriteCloser, error) {
	return &memoryFile{out: m, path: filepath.ToSlash(path)}, nil
}

var _ config.FileCreator = (*memoryOutput)(nil)

func (m *memoryOutput) dump() string {
	var paths []string
	for path := range m.files {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	var b strings.Builder
	for _, path := range paths {
		b.WriteString("-- " + path + " --\n")
		b.WriteString(m.files[path])
		if !strings.HasSuffix(m.files[path], "\n") {
			b.WriteString("\n")
		}
	}
	return b.String()
}

// normaliseMessages sorts messages and strips checkout-specific path prefixes.
func normaliseMessages(msgs []string) string {
	out := make([]string, len(msgs))
	for i, msg := range msgs {
		msg = strings.ReplaceAll(msg, "\\", "/")
		if !strings.HasPrefix(msg, "package ") {
			if idx := strings.Index(msg, "/testcases/"); idx >= 0 {
				msg = msg[idx:]
			}
		}
		out[i] = msg
	}
	slices.Sort(out)
	return strings.Join(out, "\n") + "\n"
}
