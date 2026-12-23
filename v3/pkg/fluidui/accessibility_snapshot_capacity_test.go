package fluidui

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
)

type snapshotCapacityChildren struct {
	name  string
	calls int
}

func (s *snapshotCapacityChildren) AccessibilityChildren() []AccessibilityChild {
	s.calls++
	return []AccessibilityChild{{Key: "part", Node: AccessibilityNode{Role: AccessibilityText, Name: s.name}}}
}
func (*snapshotCapacityChildren) PerformAccessibilityChildRequest(string, AccessibilityRequest) bool {
	return false
}

func TestAccessibilitySnapshotCapacityKeepsFreshDetachedState(t *testing.T) {
	app := NewUI()
	parent := &Widget{ID: "parent", Kind: FlexKind}
	addWidget(t, app, parent)
	source := &snapshotCapacityChildren{name: "Before"}
	var children []*Widget
	for i := 0; i < 12; i++ {
		w := &Widget{ID: fmt.Sprintf("button-%d", i), Parent: parent.ID, Kind: ButtonKind, Text: "Button", Accessibility: &AccessibilityOptions{Children: source}}
		addWidget(t, app, w)
		children = append(children, w)
	}
	before := app.AccessibilityTree()
	saved := slices.Clone(before)
	if len(before) != 25 || source.calls != 12 {
		t.Fatalf("initial snapshot: nodes=%d provider calls=%d", len(before), source.calls)
	}
	source.name = "After"
	children[0].Text = "Changed"
	children[0].Parent = "" // Public reparenting must remain observable.
	parent.Disabled = true
	after := app.AccessibilityTree()
	if source.calls != 24 {
		t.Fatalf("provider calls=%d, want24", source.calls)
	}
	if !reflect.DeepEqual(before, saved) {
		t.Fatal("new snapshot changed storage retained by earlier reader")
	}
	find := func(nodes []AccessibilityNode, id string) AccessibilityNode {
		t.Helper()
		index := slices.IndexFunc(nodes, func(n AccessibilityNode) bool { return n.WidgetID == id })
		if index < 0 {
			t.Fatalf("missing %s", id)
		}
		return nodes[index]
	}
	moved := find(after, children[0].ID)
	if moved.Parent != 0 || moved.Disabled || moved.Name != "Changed" {
		t.Fatalf("raw reparent/name ignored: %+v", moved)
	}
	part := find(after, children[1].ID+"::a11y:part")
	if part.Name != "After" || !part.Disabled {
		t.Fatalf("provider state or inherited disabled ignored: %+v", part)
	}
	after[0].Name = "Reader-owned edit"
	if app.AccessibilityTree()[0].Name == "Reader-owned edit" {
		t.Fatal("snapshot backing storage reused")
	}
	parent.Hidden = true
	hidden := app.AccessibilityTree()
	if len(hidden) != 2 || hidden[0].WidgetID != children[0].ID {
		t.Fatalf("hidden subtree remained: %+v", hidden)
	}
	if !reflect.DeepEqual(before, saved) {
		t.Fatal("later edits mutated original detached snapshot")
	}
}

func TestAccessibilitySnapshotCapacityShrinksWithTree(t *testing.T) {
	app := NewUI()
	for i := 0; i < 128; i++ {
		addWidget(t, app, &Widget{ID: fmt.Sprint(i), Kind: TextKind, Text: "Caption"})
	}
	app.AccessibilityTree()
	for i := 1; i < 128; i++ {
		if err := app.Remove(fmt.Sprint(i)); err != nil {
			t.Fatal(err)
		}
	}
	one := app.AccessibilityTree()
	if len(one) != 1 || cap(one) > 2 {
		t.Fatalf("small tree retained oversized allocation: len=%d cap=%d", len(one), cap(one))
	}
	if err := app.Remove("0"); err != nil {
		t.Fatal(err)
	}
	empty := app.AccessibilityTree()
	if len(empty) != 0 || cap(empty) != 0 {
		t.Fatalf("empty tree allocated stale capacity: len=%d cap=%d", len(empty), cap(empty))
	}
}
