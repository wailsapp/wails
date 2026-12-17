package atspi

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A control that opens a menu has ATSPI_STATE_HAS_POPUP (42); others do not.
func TestHasPopupState(t *testing.T) {
	has := func(n fluidui.AccessibilityNode) bool { return stateBits(n)[1]&(1<<(42-32)) != 0 }
	if !has(fluidui.AccessibilityNode{Role: fluidui.AccessibilityButton, Popup: fluidui.AccessibilityMenu}) || stateNames[42] != "has-popup" {
		t.Fatal("a menu button lacks has-popup")
	}
	if has(fluidui.AccessibilityNode{Role: fluidui.AccessibilityButton, Expanded: fluidui.AccessibilityFalse}) {
		t.Fatal("a disclosure has has-popup")
	}
}
