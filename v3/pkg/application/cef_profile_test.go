//go:build cef && !server && (darwin || windows || linux)

package application

import (
	"os"
	"path/filepath"
	"testing"
)

// Two copies of an application must not be given the same profile directory:
// Chromium refuses to start the second one.
func TestEachRunningCopyGetsItsOwnCefProfile(t *testing.T) {
	base := filepath.Join(t.TempDir(), "My App", "cef")

	first, firstLock, err := claimCefProfile(base)
	if err != nil {
		t.Fatal(err)
	}
	if first != base {
		t.Errorf("the first copy got %q, not %q, so it would lose the storage it already has", first, base)
	}
	second, secondLock, err := claimCefProfile(base)
	if err != nil {
		t.Fatal(err)
	}
	defer secondLock.Close()
	if second == first {
		t.Fatalf("both copies got %q", first)
	}

	// A directory is free again once its copy has exited.
	if err := firstLock.Close(); err != nil {
		t.Fatal(err)
	}
	third, thirdLock, err := claimCefProfile(base)
	if err != nil {
		t.Fatal(err)
	}
	defer thirdLock.Close()
	if third != base {
		t.Errorf("the profile at %q was not used again, but %q", base, third)
	}
}

// Some file systems cannot lock a file. The application must still start there.
func TestCefProfileWithoutLockingIsStillUsable(t *testing.T) {
	base := filepath.Join(t.TempDir(), "cef")
	// A directory in place of the lock file makes the lock fail everywhere.
	if err := os.MkdirAll(filepath.Join(base, "wails.lock"), 0o755); err != nil {
		t.Fatal(err)
	}
	dir, lock, err := claimCefProfile(base)
	if err != nil {
		t.Fatalf("the application would not start: %v", err)
	}
	if dir != base || lock != nil {
		t.Errorf("got %q with lock %v, want %q without one", dir, lock, base)
	}
}

func TestProfilePathIsOneDirectoryBelowTheCache(t *testing.T) {
	for name, want := range map[string]string{
		"My App":       "My App",
		"Acme: Editor": "Acme- Editor",
		`a/b\c`:        "a-b-c",
		"..":           "wails",
		"":             "wails",
		"Notes.":       "Notes",
		"Café":         "Café",
		"NUL.txt":      "_NUL.txt",
		"Console":      "Console",
	} {
		if got := cefProfilePath("cache", name); got != filepath.Join("cache", want, "cef") {
			t.Errorf("%q: got %q, want the directory %q", name, got, want)
		}
	}
}
