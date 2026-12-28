package macos

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A dropdown menu's button is a menu button, open or shut; a collapsible's trigger
// stays a disclosure triangle.
func TestMenuButtonRole(t *testing.T) {
	for _, expanded := range []fluidui.AccessibilityBoolean{fluidui.AccessibilityFalse, fluidui.AccessibilityTrue} {
		if got := nativeRole(fluidui.AccessibilityNode{Role: fluidui.AccessibilityButton, Expanded: expanded, Popup: fluidui.AccessibilityMenu}); got != "AXMenuButton" {
			t.Fatalf("menu button (expanded %s) maps to %q", expanded, got)
		}
	}
	if got := nativeRole(fluidui.AccessibilityNode{Role: fluidui.AccessibilityButton, Expanded: fluidui.AccessibilityFalse}); got != "AXDisclosureTriangle" {
		t.Fatalf("disclosure maps to %q", got)
	}
	before := fluidui.AccessibilityNode{ID: 1, Role: fluidui.AccessibilityButton, Expanded: fluidui.AccessibilityFalse, Popup: fluidui.AccessibilityMenu}
	after := before
	after.Expanded = fluidui.AccessibilityTrue
	if len(notificationNames(before, after)) == 0 {
		t.Fatal("opening the menu posts nothing")
	}
}
