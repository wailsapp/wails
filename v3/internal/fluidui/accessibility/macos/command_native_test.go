//go:build darwin && !ios

package macos

import (
	"os"
	"os/exec"
	"testing"
)

func TestNativeCommandAppKitAdapter(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for real AppKit checks")
	}
	cmd := exec.Command("go", "run", "-buildvcs=false", "./internal/probe")
	cmd.Env = append(os.Environ(), "FLUIDUI_COMMAND_PROBE_ONLY=1")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("native command probe: %v\n%s", err, output)
	}
	t.Log(string(output))
}
