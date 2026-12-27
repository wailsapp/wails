package windows

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestHeadingLevels(t *testing.T) {
	if got := controlType(fluidui.AccessibilityHeading); got != 50020 { // UIA_TextControlTypeId
		t.Errorf("heading control type = %d, want text", got)
	}
	for _, test := range []struct {
		role        fluidui.AccessibilityRole
		level, want int
	}{
		{fluidui.AccessibilityHeading, 1, 80051},
		{fluidui.AccessibilityHeading, 4, 80054},
		{fluidui.AccessibilityHeading, 12, 80059},
		{fluidui.AccessibilityHeading, 0, 80050},
		{fluidui.AccessibilityTreeItem, 2, 80050},
	} {
		if got := headingLevel(fluidui.AccessibilityNode{Role: test.role, Level: test.level}); got != int32(test.want) {
			t.Errorf("%s level %d = %d, want %d", test.role, test.level, got, test.want)
		}
	}
}
