package macos

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"reflect"
	"testing"
)

func TestOutlineRowUsesNativeSubrole(t *testing.T) {
	node := fluidui.AccessibilityNode{Role: fluidui.AccessibilityTreeItem}
	if got := nativeSubrole(node); got != "AXOutlineRow" {
		t.Fatalf("outline subrole=%q", got)
	}
	node.Role = fluidui.AccessibilityListItem
	if got := nativeSubrole(node); got != "" {
		t.Fatalf("list row received outline subrole: %q", got)
	}
}

func TestOutlineDisclosureUsesHierarchyInsteadOfSiblingPosition(t *testing.T) {
	rows := []fluidui.AccessibilityNode{
		{Role: fluidui.AccessibilityTreeItem, Level: 1, Expanded: fluidui.AccessibilityTrue},
		{Role: fluidui.AccessibilityTreeItem, Level: 2, Expanded: fluidui.AccessibilityTrue},
		{Role: fluidui.AccessibilityTreeItem, Level: 3},
		{Role: fluidui.AccessibilityTreeItem, Level: 2},
		{Role: fluidui.AccessibilityTreeItem, Level: 1},
	}
	for _, tc := range []struct {
		index, parent int
		children      []int
	}{{0, -1, []int{1, 3}}, {1, 0, []int{2}}, {2, 1, nil}, {3, 0, nil}, {4, -1, nil}, {-1, -1, nil}, {5, -1, nil}} {
		parent, children := outlineRelations(rows, tc.index)
		if parent != tc.parent || !reflect.DeepEqual(children, tc.children) {
			t.Errorf("row%d: parent%d children%v; want parent%d children%v", tc.index, parent, children, tc.parent, tc.children)
		}
	}
	rows[0].Expanded = fluidui.AccessibilityFalse
	if _, children := outlineRelations(rows, 0); len(children) != 0 {
		t.Fatal("collapsed row exposes disclosed rows")
	}
	// A virtual window can begin within a branch whose ancestor is not realised.
	if parent, _ := outlineRelations(rows[2:], 0); parent != -1 {
		t.Fatal("virtual window invented an unrealised disclosure parent")
	}
}
