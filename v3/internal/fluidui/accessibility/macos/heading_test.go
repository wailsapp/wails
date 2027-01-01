package macos

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestHeadingRole(t *testing.T) {
	before := fluidui.AccessibilityNode{Role: fluidui.AccessibilityHeading, Name: "Fixes", Level: 2}
	if got := nativeRole(before); got != "AXHeading" {
		t.Errorf("heading role = %q, want AXHeading", got)
	}
	after := before
	after.Level = 3
	if len(notificationNames(before, after)) == 0 {
		t.Error("a new heading level is not announced as a change")
	}
}
