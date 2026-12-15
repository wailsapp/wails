package templates

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/debug"
)

// fakeCheckout is a checkout, with the toolkit's engine or without it.
func fakeCheckout(t *testing.T, engine bool) string {
	t.Helper()
	root := t.TempDir()
	if engine {
		folder := filepath.Join(root, filepath.FromSlash(nativeToolkitDir))
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, "doc.go"), []byte("package gpu\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// TestCheckNativeToolkitNeedsOnlyTheCheckout holds that a native project needs nothing
// prepared: the engine is in the repository, and a copy without it is called
// incomplete, with the fix.
func TestCheckNativeToolkitNeedsOnlyTheCheckout(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // no Python, no Go, nothing to run
	if err := CheckNativeToolkit(fakeCheckout(t, true)); err != nil {
		t.Fatalf("a whole checkout: %v", err)
	}
	err := CheckNativeToolkit(fakeCheckout(t, false))
	if err == nil || !strings.Contains(err.Error(), "fluidui/gpu") || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("without the engine: %v", err)
	}
}

// TestTheRepositoryHasTheNativeToolkit is the real checkout: the engine is committed,
// not prepared on a tester's machine.
func TestTheRepositoryHasTheNativeToolkit(t *testing.T) {
	if debug.LocalModulePath == "" {
		t.Skip("not built from a checkout")
	}
	if err := CheckNativeToolkit(debug.LocalModulePath); err != nil {
		t.Fatal(err)
	}
}

func TestCheckToolkitNamesAFixForAToolkitThatIsGone(t *testing.T) {
	if err := CheckToolkit(""); err == nil || !strings.Contains(err.Error(), "not built from a wails-gpu checkout") {
		t.Fatalf("no checkout: %v", err)
	}
	gone := filepath.Join(t.TempDir(), "moved")
	if err := CheckToolkit(gone); err == nil || !strings.Contains(err.Error(), gone+", which is not there") {
		t.Fatalf("a moved checkout: %v", err)
	}
	checkout := t.TempDir()
	if err := os.MkdirAll(filepath.Join(checkout, "v3"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(checkout, "v3", "go.mod"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CheckToolkit(checkout); err != nil {
		t.Fatal(err)
	}
}
