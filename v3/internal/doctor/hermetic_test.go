//go:build linux

package doctor

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestMain isolates every test in the package, including the Run tests: only
// stub tools are on PATH and HOME/XDG point at a scratch directory. A fake apt
// is installed because collecting a report without any package manager panics.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "doctor-test-*")
	if err != nil {
		panic(err)
	}
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "apt"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		panic(err)
	}
	os.Setenv("PATH", bin)
	for _, key := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME", "GNUPGHOME"} {
		os.Setenv(key, filepath.Join(dir, key))
	}
	for _, key := range []string{"ANDROID_HOME", "ANDROID_SDK_ROOT", "ANDROID_NDK_HOME", "JAVA_HOME", "LOCALAPPDATA"} {
		os.Unsetenv(key)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// newPath replaces PATH with an empty stub directory.
func newPath(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	return dir
}

// stub writes a shell script (builtins only) and checks that it is what runs.
func stub(t *testing.T, dir, name, body string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if dir == os.Getenv("PATH") {
		if got, err := exec.LookPath(name); err != nil || got != path {
			t.Fatalf("stub %s is not what would run: %q %v", name, got, err)
		}
	}
}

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
