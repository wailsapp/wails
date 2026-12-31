package windows

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Every role a UI can publish has a UI Automation control type: a snapshot
// with a role it does not know is refused whole.
func TestEveryRoleHasAControlType(t *testing.T) {
	var nodes []fluidui.AccessibilityNode
	for i, role := range fluidui.AccessibilityRoles() {
		if controlType(role) == 0 {
			t.Errorf("%q has no control type", role)
		}
		nodes = append(nodes, fluidui.AccessibilityNode{ID: fluidui.AccessibilityID(i + 1), Role: role, Name: string(role)})
	}
	if _, err := makeSnapshot(nodes); err != nil {
		t.Fatal(err)
	}
}

// The newer roles are the control types Windows' own controls use: a
// heading is text with a heading level, and a status is a status bar.
func TestNewRolesControlTypes(t *testing.T) {
	for role, want := range map[fluidui.AccessibilityRole]int32{
		fluidui.AccessibilityHeading:     50020, // Text
		fluidui.AccessibilityMenuBar:     50010, // MenuBar
		fluidui.AccessibilityMenuBarItem: 50011, // MenuItem
		fluidui.AccessibilityListBox:     50008, // List
		fluidui.AccessibilityOption:      50007, // ListItem
		fluidui.AccessibilityStatus:      50017, // StatusBar
	} {
		if got := controlType(role); got != want {
			t.Errorf("%s: %d, want %d", role, got, want)
		}
	}
}

// HeadingLevel is HeadingLevel1 to HeadingLevel9 for a heading and
// HeadingLevel_None otherwise; LiveSetting is Off, Polite or Assertive.
func TestHeadingLevelAndLiveSetting(t *testing.T) {
	for _, c := range []struct {
		node fluidui.AccessibilityNode
		want int32
	}{
		{fluidui.AccessibilityNode{Role: fluidui.AccessibilityHeading, Level: 1}, 80051},
		{fluidui.AccessibilityNode{Role: fluidui.AccessibilityHeading, Level: 6}, 80056},
		{fluidui.AccessibilityNode{Role: fluidui.AccessibilityHeading, Level: 12}, 80059},
		{fluidui.AccessibilityNode{Role: fluidui.AccessibilityHeading}, 80050},
		{fluidui.AccessibilityNode{Role: fluidui.AccessibilityTreeItem, Level: 2}, 80050},
	} {
		if got := headingLevel(c.node); got != c.want {
			t.Errorf("heading level of %+v: %d, want %d", c.node, got, c.want)
		}
	}
	for live, want := range map[fluidui.AccessibilityLive]int32{"": 0, fluidui.AccessibilityLivePolite: 1, fluidui.AccessibilityLiveAssertive: 2} {
		if got := liveSetting(fluidui.AccessibilityNode{Role: fluidui.AccessibilityStatus, Live: live}); got != want {
			t.Errorf("live setting of %q: %d, want %d", live, got, want)
		}
	}
}
