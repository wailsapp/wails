//go:build darwin && !ios

package macos

import (
	"os"
	"os/exec"
	"testing"
)

func TestNativeAppKitAdapter(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for real AppKit checks")
	}
	cmd := exec.Command("go", "run", "./internal/probe")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("native probe: %v\n%s", err, output)
	}
	t.Log(string(output))
}
