package atspi

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestMixedCheckboxStates(t *testing.T) {
	for _, checked := range []fluidui.AccessibilityBoolean{fluidui.AccessibilityFalse, fluidui.AccessibilityMixed, fluidui.AccessibilityTrue} {
		n := testNodes()[1]
		n.Checked = checked
		a := testAdapter(t, []fluidui.AccessibilityNode{testNodes()[0], n})
		got, err := (&accessible{a, nodePath(n.ID)}).GetState()
		if err != nil {
			t.Fatal(err)
		}
		if (got[1]&1 != 0) != (checked == fluidui.AccessibilityMixed) || (got[0]&(1<<4) != 0) != (checked == fluidui.AccessibilityTrue) {
			t.Fatalf("checked/indeterminate AT-SPI bits for %q: %v", checked, got)
		}
		if got[1]&(1<<9) == 0 || stateNames[32] != "indeterminate" {
			t.Fatal("mixed checkbox lost checkable state or change-event name")
		}
	}
}
