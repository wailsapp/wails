package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	err := Run(false)
	if err != nil {
		t.Errorf("TestRun failed: %v", err)
	}
}

func TestRunJSON(t *testing.T) {
	err := Run(true)
	if err != nil {
		t.Errorf("TestRunJSON failed: %v", err)
	}
}

func TestNativeProjectHere(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if nativeProjectHere() {
		t.Fatal("an empty folder is not a native project")
	}
	if err := os.WriteFile(filepath.Join(dir, "wails.yaml"), []byte("version: 3\nproject:\n  name: demo\n  native: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !nativeProjectHere() {
		t.Fatal("a wails.yaml marked native was not detected")
	}
	if err := os.WriteFile(filepath.Join(dir, "wails.yaml"), []byte("version: 3\nproject:\n  name: demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if nativeProjectHere() {
		t.Fatal("a web project was taken for a native one")
	}
}

// With no npm on the path, a native project is still ready and a web project is not.
func TestMissingNpmOnlyFailsWebProjects(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, native := range []bool{true, false} {
		result := map[string]string{}
		ok := true
		checkCommonDependencies(result, &ok, native)
		if ok != native {
			t.Errorf("native=%t: ready=%t", native, ok)
		}
		if native && !strings.HasPrefix(result["npm"], notNeededNative) {
			t.Errorf("npm reported as %q", result["npm"])
		}
	}
}
