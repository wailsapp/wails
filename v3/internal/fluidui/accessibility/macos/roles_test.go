package macos

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Every role a UI can publish has an AppKit role: Validate refuses a tree
// with one it does not know.
func TestEveryRoleHasANativeRole(t *testing.T) {
	for _, role := range fluidui.AccessibilityRoles() {
		if nativeRole(fluidui.AccessibilityNode{Role: role}) == "" {
			t.Errorf("%q has no AppKit role", role)
		}
	}
}

// The newer roles are what AppKit and WebKit publish for the same things: a
// select's list is a pop-up button's menu, and a menu bar's titles stay menu
// bar items though they open menus.
func TestNewRolesNativeRoles(t *testing.T) {
	for role, want := range map[fluidui.AccessibilityRole]struct{ role, subrole, description string }{
		fluidui.AccessibilityHeading:     {"AXHeading", "", "heading"},
		fluidui.AccessibilityMenuBar:     {"AXMenuBar", "", ""},
		fluidui.AccessibilityMenuBarItem: {"AXMenuBarItem", "", ""},
		fluidui.AccessibilityListBox:     {"AXMenu", "", ""},
		fluidui.AccessibilityOption:      {"AXMenuItem", "", ""},
		fluidui.AccessibilityStatus:      {"AXGroup", "AXApplicationStatus", "status"},
		fluidui.AccessibilityAlert:       {"AXGroup", "AXApplicationAlert", "alert"},
		fluidui.AccessibilityGroup:       {"AXGroup", "", ""},
	} {
		node := fluidui.AccessibilityNode{Role: role, Popup: fluidui.AccessibilityMenu, Expanded: fluidui.AccessibilityFalse}
		if role != fluidui.AccessibilityMenuBarItem {
			node.Popup, node.Expanded = "", ""
		}
		if got := nativeRole(node); got != want.role {
			t.Errorf("%s: role %q, want %q", role, got, want.role)
		}
		if got := nativeSubrole(node); got != want.subrole {
			t.Errorf("%s: subrole %q, want %q", role, got, want.subrole)
		}
		if got := nativeRoleDescription(node); got != want.description {
			t.Errorf("%s: description %q, want %q", role, got, want.description)
		}
	}
}

// A heading's value is its level, as WebKit publishes it; a level means
// nothing for another role.
func TestHeadingValueIsItsLevel(t *testing.T) {
	for _, c := range []struct {
		node fluidui.AccessibilityNode
		want int
	}{
		{fluidui.AccessibilityNode{Role: fluidui.AccessibilityHeading, Level: 3}, 3},
		{fluidui.AccessibilityNode{Role: fluidui.AccessibilityHeading}, 0},
		{fluidui.AccessibilityNode{Role: fluidui.AccessibilityTreeItem, Level: 3}, 0},
	} {
		if got := headingValue(c.node); got != c.want {
			t.Errorf("%+v: %d, want %d", c.node, got, c.want)
		}
	}
}

// A heading whose level changes tells VoiceOver its value changed.
func TestHeadingLevelChangeIsAValueChange(t *testing.T) {
	before := fluidui.AccessibilityNode{ID: 1, Role: fluidui.AccessibilityHeading, Name: "Overdue", Level: 2}
	after := before
	after.Level = 3
	if got := notificationNames(before, after); len(got) != 1 || got[0] != "AXValueChanged" {
		t.Fatalf("notifications %v", got)
	}
}
