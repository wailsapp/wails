package fluidui

import (
	"errors"
	"slices"
	"testing"
)

// dockGesture drags a tab across the workspace and releases it, as a pointer does.
func dockGesture(t *testing.T, w *DockWorkspace, ui *UI, panel string, x, y float64) {
	t.Helper()
	b := ui.worldBounds(ui.byID[w.PanelTabID(panel)])
	fromX, fromY := b.X+b.W/2, b.Y+b.H/2
	ui.PointerMove(fromX, fromY)
	ui.PointerDown(fromX, fromY)
	for i := 1; i <= 10; i++ {
		ui.PointerMove(fromX+(x-fromX)*float64(i)/10, fromY+(y-fromY)*float64(i)/10)
	}
	ui.PointerUp(x, y)
	ui.Layout(Rect{W: 800, H: 600})
}

func dockLoneTabsFixture(t *testing.T) (*DockWorkspace, *UI) {
	t.Helper()
	w, err := NewDockWorkspace([]DockPanel{{ID: "a"}, {ID: "b"}, {ID: "c"}}, DockLayout{Version: 1, Root: &DockNode{ID: "root", Axis: DockHorizontal, Ratio: .5,
		First: &DockNode{ID: "left", Tabs: []string{"a", "b"}, Active: "a"}, Second: &DockNode{ID: "right", Tabs: []string{"c"}, Active: "c"}}})
	if err != nil {
		t.Fatal(err)
	}
	ui := NewUI()
	if err := w.Mount(ui, DockMountOptions{ID: "dock", Flex: FlexStyle{Width: Px(800), Height: Px(600)}}); err != nil {
		t.Fatal(err)
	}
	ui.Layout(Rect{W: 800, H: 600})
	return w, ui
}

// A panel dropped at an edge gets a generated group and split. Dragging it to
// another edge issues the next generated ID, which must not repeat either.
func TestDockEdgeDockedPanelMovesAgain(t *testing.T) {
	w, ui := dockLoneTabsFixture(t)
	var failures []any
	ui.OnEvent = func(e Event) {
		if e.Type == DockError {
			failures = append(failures, e.Value)
		}
	}
	dockGesture(t, w, ui, "b", 780, 300)
	moved := dockLocate(&w.layout, "b")
	if moved == nil || !slices.Equal(moved.Tabs, []string{"b"}) {
		t.Fatalf("first edge drop did not move the tab: %+v", w.layout.Root)
	}
	first := moved.ID
	dockGesture(t, w, ui, "b", 20, 300)
	parent := dockParent(w.layout.Root, dockLocate(&w.layout, "b").ID)
	if parent == nil || parent.Second.ID != "left" {
		t.Fatalf("second edge drop left the panel in place: %+v (was %s)", w.layout.Root, first)
	}
	if err := w.validate(w.layout); err != nil {
		t.Fatal(err)
	}
	if len(failures) != 0 {
		t.Fatalf("drop reported failures: %v", failures)
	}
}

// A programmatic move hits the same allocator with the group already detached.
func TestDockGroupKeepsItsIDWhenTheSerialCollides(t *testing.T) {
	w := dockFixture(t)
	group := &DockNode{ID: "dock-1", Tabs: []string{"console"}, Active: "console"}
	w.layout.Root.Second.Second = group
	if err := w.DockGroup("dock-1", DockTarget{Node: "tools", Edge: DockLeft}); err != nil {
		t.Fatal(err)
	}
	if dockLocate(&w.layout, "console").ID != "dock-1" {
		t.Fatalf("the moved group lost its ID: %+v", w.layout.Root)
	}
}

// The gap beside a split belongs to that split's first child, which may be the
// split holding the source. Detaching the source collapses it, so the drop goes
// beside whatever survives.
func TestDockDropOnDividerOfCollapsingSplit(t *testing.T) {
	w := dockFixture(t)
	if err := w.DockGroup("terminal", DockTarget{Node: "documents", Edge: DockRight}); err != nil {
		t.Fatal(err)
	}
	// work now has one child: tools | (documents | terminal), with the split
	// between tools and the rest. Dropping documents beside "root.Second" splits
	// what remains of that subtree.
	split := dockParent(w.layout.Root, "documents")
	if split == nil {
		t.Fatal("fixture has no parent split")
	}
	if err := w.DockGroup("documents", DockTarget{Node: split.ID, Edge: DockBottom, Index: -1}); err != nil {
		t.Fatal(err)
	}
	parent := dockParent(w.layout.Root, "documents")
	if parent == nil || parent.Axis != DockVertical || parent.First.ID != "terminal" || parent.Second.ID != "documents" {
		t.Fatalf("drop did not land beside the survivor: %+v", w.layout.Root)
	}
}

func TestDockDropOnASplitOfOnlyTheSourceChangesNothing(t *testing.T) {
	w := dockFixture(t)
	revision := w.revision
	if err := w.Dock("files", DockTarget{Node: "tools", Edge: DockRight}); err != nil {
		t.Fatal(err)
	}
	if w.revision != revision {
		t.Fatal("dropping a panel on itself committed a change")
	}
}

// Nothing may eat a drop quietly: if the staged move cannot be made, the release
// reports why, and the layout is unchanged.
func TestDockFailedDropReportsItsError(t *testing.T) {
	w, ui := dockLoneTabsFixture(t)
	var failures []error
	ui.OnEvent = func(e Event) {
		if e.Type != DockError {
			return
		}
		if err, ok := e.Value.(error); ok {
			failures = append(failures, err)
		}
	}
	before := w.Layout()
	b := ui.worldBounds(ui.byID[w.PanelTabID("c")])
	ui.PointerMove(b.X+4, b.Y+4)
	ui.PointerDown(b.X+4, b.Y+4)
	ui.PointerMove(100, 300)
	ui.PointerMove(120, 300)
	w.view.drag.closed = true
	w.view.arrangement.valid = false
	ui.PointerUp(120, 300)
	if len(failures) != 1 {
		t.Fatalf("a failed drop was silent: %v", failures)
	}
	if errors.Unwrap(failures[0]) == nil {
		t.Fatalf("failure lost its cause: %v", failures[0])
	}
	if after := w.Layout(); !dockLayoutsEqual(t, before, after) {
		t.Fatalf("a failed drop changed the layout: %+v", after)
	}
}

func dockLayoutsEqual(t *testing.T, a, b DockLayout) bool {
	t.Helper()
	left, err := (&DockWorkspace{layout: a}).SaveJSON()
	if err != nil {
		t.Fatal(err)
	}
	right, err := (&DockWorkspace{layout: b}).SaveJSON()
	if err != nil {
		t.Fatal(err)
	}
	return string(left) == string(right)
}
