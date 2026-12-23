package windows

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestMixedCheckboxSnapshotAndToggleState(t *testing.T) {
	n := testNode(1, 0)
	n.Role, n.Checked = fluidui.AccessibilityCheckbox, fluidui.AccessibilityMixed
	s, err := makeSnapshot([]fluidui.AccessibilityNode{n})
	if err != nil {
		t.Fatal(err)
	}
	if s.nodes[1].Checked != fluidui.AccessibilityMixed || toggleState(s.nodes[1]) != 2 {
		t.Fatal("mixed checkbox was not mapped to ToggleState_Indeterminate")
	}
	for _, state := range []fluidui.AccessibilityBoolean{fluidui.AccessibilityFalse, fluidui.AccessibilityTrue} {
		n.Checked = state
		if toggleState(n) != booleanState(state) {
			t.Fatalf("ordinary toggle state changed: %q", state)
		}
	}
	for _, invalid := range []fluidui.AccessibilityNode{
		{ID: 1, Role: fluidui.AccessibilitySwitch, Checked: fluidui.AccessibilityMixed},
		{ID: 1, Role: fluidui.AccessibilityCheckbox, Pressed: fluidui.AccessibilityMixed},
		{ID: 1, Role: fluidui.AccessibilityCheckbox, Expanded: fluidui.AccessibilityMixed},
	} {
		if _, err := makeSnapshot([]fluidui.AccessibilityNode{invalid}); err == nil {
			t.Fatalf("accepted mixed state outside checkbox Checked: %+v", invalid)
		}
	}
}

func TestMixedCheckboxRoleOverrideSnapshot(t *testing.T) {
	view := fluidui.NewUI()
	control := fluidui.NewCheckbox(fluidui.CheckboxProps{Indeterminate: true}).ID("all").Widget
	control.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilitySwitch}
	if err := view.Add(control); err != nil {
		t.Fatal(err)
	}
	s, err := makeSnapshot(view.AccessibilityTree())
	if err != nil {
		t.Fatalf("checkbox role override rejected the accessibility tree: %v", err)
	}
	n := s.nodes[s.order[0]]
	if n.Role != fluidui.AccessibilitySwitch || n.Checked != fluidui.AccessibilityFalse {
		t.Fatalf("overridden switch did not retain boolean semantics: %+v", n)
	}
}
