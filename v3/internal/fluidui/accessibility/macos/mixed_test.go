package macos

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"slices"
	"testing"
)

func TestMixedCheckboxValueAndNotification(t *testing.T) {
	for state, want := range map[fluidui.AccessibilityBoolean]float64{fluidui.AccessibilityFalse: 0, fluidui.AccessibilityTrue: 1, fluidui.AccessibilityMixed: 2} {
		if checkedValue(state) != want {
			t.Fatalf("AXValue for %q = %g, want %g", state, checkedValue(state), want)
		}
	}
	before := fluidui.AccessibilityNode{ID: 1, Role: fluidui.AccessibilityCheckbox, Checked: fluidui.AccessibilityMixed}
	if err := validateSnapshot([]fluidui.AccessibilityNode{before}); err != nil {
		t.Fatal(err)
	}
	after := before
	after.Checked = fluidui.AccessibilityTrue
	if !slices.Contains(notificationNames(before, after), "AXValueChanged") {
		t.Fatal("mixed-to-checked transition did not notify native clients")
	}
}
