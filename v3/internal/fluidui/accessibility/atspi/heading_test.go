package atspi

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestHeadingNativeRole(t *testing.T) {
	// ATSPI_ROLE_HEADING
	if role, name := nativeRole(fluidui.AccessibilityHeading); role != 83 || name != "heading" {
		t.Errorf("heading is %d %q, want 83 %q", role, name, "heading")
	}
}
