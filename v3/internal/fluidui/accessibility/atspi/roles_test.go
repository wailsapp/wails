package atspi

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Every role a UI can publish has an AT-SPI2 role: a snapshot with a role it
// does not know is refused whole.
func TestEveryRoleHasANativeRole(t *testing.T) {
	for _, role := range fluidui.AccessibilityRoles() {
		if code, name := nativeRole(role); code == 0 || name == "" {
			t.Errorf("%q has no AT-SPI2 role", role)
		}
	}
}

// The newer roles are the AT-SPI2 roles GTK publishes for the same things,
// and a heading says its level.
func TestNewRolesNativeRoles(t *testing.T) {
	for role, want := range map[fluidui.AccessibilityRole]struct {
		code uint32
		name string
	}{
		fluidui.AccessibilityHeading:     {83, "heading"},
		fluidui.AccessibilityMenuBar:     {34, "menu bar"},
		fluidui.AccessibilityMenuBarItem: {33, "menu"},
		fluidui.AccessibilityListBox:     {98, "list box"},
		fluidui.AccessibilityOption:      {32, "list item"},
		fluidui.AccessibilityStatus:      {54, "status bar"},
	} {
		node := fluidui.AccessibilityNode{ID: 1, Role: role, Name: "Name"}
		if role == fluidui.AccessibilityHeading {
			node.Level = 2
		}
		a := testAdapter(t, []fluidui.AccessibilityNode{node})
		object := &accessible{a, nodePath(1)}
		code, err := object.GetRole()
		name, nameErr := object.GetRoleName()
		if err != nil || nameErr != nil || code != want.code || name != want.name {
			t.Fatalf("%s: role %d %q (%v, %v), want %d %q", role, code, name, err, nameErr, want.code, want.name)
		}
		attributes, err := object.GetAttributes()
		if err != nil {
			t.Fatal(err)
		}
		if level := attributes["level"]; role == fluidui.AccessibilityHeading && level != "2" || role != fluidui.AccessibilityHeading && level != "" {
			t.Fatalf("%s: level %q", role, level)
		}
	}
}

// A menu bar title says it opens a menu, and a list box is where its
// options' selection is read.
func TestNewRolesStates(t *testing.T) {
	bits := stateBits(fluidui.AccessibilityNode{Role: fluidui.AccessibilityMenuBarItem, Popup: fluidui.AccessibilityMenu, Expanded: fluidui.AccessibilityFalse})
	if bits[1]&(1<<(42-32)) == 0 || stateNames[42] != "has-popup" {
		t.Fatal("a menu bar title does not say it has a popup")
	}
	if !selectionContainer(fluidui.AccessibilityListBox) {
		t.Fatal("a list box is not a selection container")
	}
}
