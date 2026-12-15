package modulename

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"golang.org/x/mod/module"
)

func TestFromName(t *testing.T) {
	for name, want := range map[string]string{"Notes App": "notes-app", "a__b": "a-b", "日本語": "app", "--x--": "x", "": "app"} {
		if got := FromName(name); got != want {
			t.Errorf("FromName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestCheckRefusesWhatGoRefuses(t *testing.T) {
	for _, path := range []string{"go", "toolchain", "std", "cmd", "all", "tool", "work", "vendor", "time", "log", "con", "NUL", "com1", "lpt9.txt", "", "-a", "a b", "a//b", "a/", "/a", "a/.", "x./y", "a~1", "日本語"} {
		if err := Check(path); err == nil {
			t.Errorf("Check(%q) passed", path)
		}
	}
	for _, path := range []string{"notes", "notes-app", "go-app", "changeme", "main", "test", "example.com/notes", "example.com/acme/notes/v2", "a_b", "a.b", "text", "index"} {
		if err := Check(path); err != nil {
			t.Errorf("Check(%q) = %v", path, err)
		}
	}
}

// module.CheckImportPath is what go.mod is held to. It cannot be called from the
// package itself: applications link that, and they do not link this module.
func TestCheckAgreesWithTheModuleRules(t *testing.T) {
	for _, path := range []string{"con", "aux.go", "com0", "a b", "a//b", "a/", "/a", "a/.", "a/..", "x./y", "a~1", "a~1.b", "-a", "notes", "a.b/c", "a_b/c~d", "foo-v2"} {
		if real, ours := module.CheckImportPath(path), Check(path); (real == nil) != (ours == nil) {
			t.Errorf("%q: module.CheckImportPath says %v, Check says %v", path, real, ours)
		}
	}
}

// A new Go release can add a one-word package; this says so.
func TestStandardPackagesAreCurrent(t *testing.T) {
	output, err := exec.Command("go", "list", "std").Output()
	if err != nil {
		t.Skipf("go list std: %v", err)
	}
	for _, path := range strings.Fields(string(output)) {
		if !strings.Contains(path, "/") && !slices.Contains(standardPackages, path) {
			t.Errorf("add %q to standardPackages", path)
		}
	}
}
