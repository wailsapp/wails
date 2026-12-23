package atspi

import (
	"reflect"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestInterfaceNamesPreserveCapabilitiesAndOrder(t *testing.T) {
	cases := []struct {
		name  string
		path  dbus.ObjectPath
		node  fluidui.AccessibilityNode
		extra []string
	}{
		{name: "plain"},
		{name: "application", path: rootPath, extra: []string{applicationInterface}},
		{name: "focus only", node: fluidui.AccessibilityNode{Actions: fluidui.AccessibilityFocus}},
		{name: "clipboard only", node: fluidui.AccessibilityNode{Actions: fluidui.AccessibilityCopyText}},
		{name: "action", node: fluidui.AccessibilityNode{Actions: fluidui.AccessibilityActivate}, extra: []string{actionInterface}},
		{name: "editable", node: fluidui.AccessibilityNode{Text: &fluidui.AccessibilityTextSnapshot{}}, extra: []string{textInterface, editableTextInterface}},
		{name: "read only", node: fluidui.AccessibilityNode{Text: &fluidui.AccessibilityTextSnapshot{ReadOnly: true}}, extra: []string{textInterface}},
		{name: "protected", node: fluidui.AccessibilityNode{Text: &fluidui.AccessibilityTextSnapshot{Protected: true}}, extra: []string{textInterface, editableTextInterface}},
		{name: "list", node: fluidui.AccessibilityNode{Role: fluidui.AccessibilityList}, extra: []string{selectionInterface}},
		{name: "table", node: fluidui.AccessibilityNode{Role: fluidui.AccessibilityTable}, extra: []string{selectionInterface, tableInterface}},
		{name: "cell", node: fluidui.AccessibilityNode{Role: fluidui.AccessibilityCell}, extra: []string{tableCellInterface}},
		{name: "value", node: fluidui.AccessibilityNode{Range: &fluidui.AccessibilityRange{}}, extra: []string{valueInterface}},
		{name: "combined", path: rootPath, node: fluidui.AccessibilityNode{Role: fluidui.AccessibilityGrid, Actions: fluidui.AccessibilityScrollIntoView, Text: &fluidui.AccessibilityTextSnapshot{}, Range: &fluidui.AccessibilityRange{}}, extra: []string{applicationInterface, actionInterface, textInterface, editableTextInterface, selectionInterface, tableInterface, valueInterface}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := tc.path
			if path == "" {
				path = nodePath(1)
			}
			want := append([]string{accessibleInterface, componentInterface}, tc.extra...)
			if got := interfaces(path, entry{node: tc.node}); !reflect.DeepEqual(got, want) {
				t.Fatalf("interfaces=%v want=%v", got, want)
			}
		})
	}
	// All supported actions preserve the public action interface, including a
	// disabled node: availability is reported separately through its state set.
	for _, action := range []fluidui.AccessibilityAction{fluidui.AccessibilityActivate, fluidui.AccessibilityIncrement, fluidui.AccessibilityDecrement, fluidui.AccessibilitySelect, fluidui.AccessibilityExpand, fluidui.AccessibilityCollapse, fluidui.AccessibilityScrollIntoView} {
		node := fluidui.AccessibilityNode{Actions: action, Disabled: true}
		got := interfaces(nodePath(1), entry{node: node})
		if len(got) != 3 || got[2] != actionInterface {
			t.Fatalf("action %v interfaces=%v", action, got)
		}
	}
}
