//go:build linux

package packagemanager

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestMain keeps the whole package hermetic: no real package manager is
// reachable and nothing is written to the user's home.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "pm-test-*")
	if err != nil {
		panic(err)
	}
	for _, key := range []string{"PATH", "HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME"} {
		os.Setenv(key, filepath.Join(dir, key))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type reply struct {
	out  string
	exit int
}

type stubs struct {
	t        *testing.T
	dir, log string
}

func newStubs(t *testing.T) *stubs {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	return &stubs{t: t, dir: dir, log: filepath.Join(t.TempDir(), "argv.log")}
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// add writes a fake tool. Replies are keyed by the space-joined arguments; "*"
// is the fallback, which otherwise exits 1 with no output.
func (s *stubs) add(name string, replies map[string]reply) {
	s.t.Helper()
	keys := make([]string, 0, len(replies))
	for k := range replies {
		if k != "*" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("#!/bin/sh\n")
	b.WriteString("printf '%s\\n' " + quote(name) + "\" $*\" >> " + quote(s.log) + "\n")
	b.WriteString("case \"$*\" in\n")
	for _, k := range keys {
		r := replies[k]
		b.WriteString(quote(k) + ") printf '%s' " + quote(r.out) + "; exit " + itoa(r.exit) + ";;\n")
	}
	fallback, ok := replies["*"]
	if !ok {
		fallback = reply{exit: 1}
	}
	b.WriteString("*) printf '%s' " + quote(fallback.out) + "; exit " + itoa(fallback.exit) + ";;\nesac\n")
	path := filepath.Join(s.dir, name)
	if err := os.WriteFile(path, []byte(b.String()), 0o755); err != nil {
		s.t.Fatal(err)
	}
	if got, err := exec.LookPath(name); err != nil || got != path {
		s.t.Fatalf("stub %s is not what would run: %q %v", name, got, err)
	}
}

func (s *stubs) calls() string {
	data, _ := os.ReadFile(s.log)
	return string(data)
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var digits []byte
	for ; i > 0; i /= 10 {
		digits = append([]byte{byte('0' + i%10)}, digits...)
	}
	return string(digits)
}

// golden compares got with testdata/golden/<name>.golden, ignoring CRLF.
// Regenerate with UPDATE_GOLDEN=1.
func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", "golden", name+".golden")
	got = strings.ReplaceAll(got, "\r\n", "\n")
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if w := strings.ReplaceAll(string(want), "\r\n", "\n"); w != got {
		t.Errorf("%s differs\n--- want\n%s\n--- got\n%s", path, w, got)
	}
}
