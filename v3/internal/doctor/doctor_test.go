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

// What a platform check found missing stays missing. Linux checks its libraries first,
// and a good npm said everything was ready.
func TestCommonChecksDoNotUndoAFailure(t *testing.T) {
	result := map[string]string{}
	ok := false
	checkCommonDependencies(result, &ok, false)
	if ok {
		t.Fatal("a failure from an earlier check was cleared")
	}
	if _, asked := result["Python"]; asked {
		t.Fatal("doctor asks for Python, which nothing needs: the renderer is in the checkout")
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
