//go:build darwin && !ios

package stage

import (
	"os"
	"testing"
)

func TestMacMotionPreferenceAvailable(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native AppKit preference check")
	}
	reduced, err := SystemReducedMotion()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("macOS reduced motion: %v", reduced)
}
