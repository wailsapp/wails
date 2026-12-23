//go:build darwin && !ios

package window

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// A macOS build with no cgo has the native window, not the stand-in that refuses.
func TestMacOSHasItsWindowWithoutCgo(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the go command")
	}
	for _, mode := range []struct{ cgo, tags string }{{"0", "purego"}, {"1", ""}, {"1", "purego"}} {
		list := exec.Command("go", "list", "-tags", mode.tags, "-f", `{{join .GoFiles " "}}`, ".")
		list.Env = append(os.Environ(), "CGO_ENABLED="+mode.cgo, "GOOS=darwin")
		out, err := list.CombinedOutput()
		if err != nil {
			t.Fatalf("cgo %s, tags %q: %v\n%s", mode.cgo, mode.tags, err, out)
		}
		files := " " + strings.TrimSpace(string(out)) + " "
		if !strings.Contains(files, " window_native.go ") || strings.Contains(files, " window_unsupported.go ") ||
			!strings.Contains(files, " workspace_windows_supported.go ") || strings.Contains(files, " workspace_windows_unsupported.go ") {
			t.Fatalf("cgo %s, tags %q builds %s", mode.cgo, mode.tags, files)
		}
	}
	// And it compiles, with the application backend and the GPU host under it.
	build := exec.Command("go", "build", "-tags", "purego", "-o", os.DevNull, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=darwin")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("no-cgo build: %v\n%s", err, out)
	}
}
