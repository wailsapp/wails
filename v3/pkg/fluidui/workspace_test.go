package fluidui

import (
	"fmt"
	"reflect"
	"testing"
)

func fixture(t *testing.T) (*Workspace, *UI) {
	t.Helper()
	panels := []DockPanel{
		{ID: "a", Title: "Alpha", Content: idNewText("a-body", "Alpha", TextProps{})},
		{ID: "b", Title: "Beta", Content: idNewText("b-body", "Beta", TextProps{})},
		{ID: "c", Title: "Gamma", Content: idNewText("c-body", "Gamma", TextProps{})},
	}
	root := HorizontalSplit("cols", .5,
		TabGroup("left", "a", "a", "b"),
		TabGroup("right", "c", "c"))
	w, err := NewWorkspace(panels, root)
	if err != nil {
		t.Fatal(err)
	}
	app := NewUI()
	if err := w.Mount(app, WorkspaceProps{ID: "ws"}); err != nil {
		t.Fatal(err)
	}
	return w, app
}

func find(n *DockNode, id string) *DockNode {
	if n == nil {
		return nil
	}
	if n.ID == id {
		return n
	}
	if f := find(n.First, id); f != nil {
		return f
	}
	return find(n.Second, id)
}

func TestJoinTabsKeepsContent(t *testing.T) {
	w, app := fixture(t)
	before, _ := app.Lookup("a-body")
	if err := w.Dock("c", DockTarget{Node: "left", Edge: DockCenter, Index: -1}); err != nil {
		t.Fatal(err)
	}
	if got := find(w.Layout().Root, "left").Tabs; !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Fatalf("tabs after join: %v", got)
	}
	if after, _ := app.Lookup("a-body"); after != before {
		t.Fatal("content widget replaced by a move")
	}
}

func TestSplitFromEdgeAndReorder(t *testing.T) {
	w, _ := fixture(t)
	if err := w.Dock("b", DockTarget{Node: "right", Edge: DockBottom}); err != nil {
		t.Fatal(err)
	}
	root := w.Layout().Root
	if find(root, "left").Tabs[0] != "a" || len(find(root, "left").Tabs) != 1 {
		t.Fatalf("left group: %v", find(root, "left").Tabs)
	}
	if err := w.Dock("a", DockTarget{Node: "right", Edge: DockCenter, Index: 0}); err != nil {
		t.Fatal(err)
	}
	if find(w.Layout().Root, "left") != nil {
		t.Fatal("empty group survived")
	}
}

func TestInvalidLayoutRejected(t *testing.T) {
	_, err := NewWorkspace([]DockPanel{{ID: "a"}, {ID: "b"}}, TabGroup("g", "a", "a"))
	if err == nil {
		t.Fatal("panel b missing from layout should be rejected")
	}
}

// center returns the middle of a mounted widget in window coordinates.
func center(t *testing.T, app *UI, id string) (float64, float64) {
	t.Helper()
	b, ok := app.Bounds(id)
	if !ok || b.W <= 0 || b.H <= 0 {
		t.Fatalf("%s has no bounds: %+v", id, b)
	}
	return b.X + b.W/2, b.Y + b.H/2
}

func TestPointerDragJoinsTabsAndSplits(t *testing.T) {
	w, app := fixture(t)
	if err := app.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	// Drag Gamma's tab onto the middle of the left group: tabs join.
	sx, sy := center(t, app, w.TabID("c"))
	tb, _ := app.Bounds(w.GroupID("left"))
	tx, ty := tb.X+tb.W/2, tb.Y+tb.H/2
	app.PointerDown(sx, sy)
	app.PointerMove(tx, ty)
	app.PointerUp(tx, ty)
	left := find(w.Layout().Root, "left")
	if left == nil || !reflect.DeepEqual(left.Tabs, []string{"a", "b", "c"}) {
		t.Fatalf("pointer drag did not join tabs: %+v", w.Layout().Root)
	}
	if err := app.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	// Drag Beta's tab to the bottom edge of the group: it splits out.
	sx, sy = center(t, app, w.TabID("b"))
	gb, _ := app.Bounds(w.GroupID("left"))
	ex, ey := gb.X+gb.W/2, gb.Y+gb.H-6
	app.PointerDown(sx, sy)
	app.PointerMove(ex, ey)
	app.PointerUp(ex, ey)
	root := w.Layout().Root
	if root.Axis == "" || find(root, "left") == nil {
		t.Fatalf("edge drop did not create a split: %+v", root)
	}
	var tabs [][]string
	var walk func(*DockNode)
	walk = func(n *DockNode) {
		if n == nil {
			return
		}
		if len(n.Tabs) > 0 {
			tabs = append(tabs, n.Tabs)
		}
		walk(n.First)
		walk(n.Second)
	}
	walk(root)
	found := false
	for _, g := range tabs {
		if len(g) == 1 && g[0] == "b" {
			found = true
		}
	}
	if !found {
		t.Fatalf("beta not isolated in its own group: %v", tabs)
	}
}

func TestPointerDragEscapeCancels(t *testing.T) {
	w, app := fixture(t)
	if err := app.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	before := w.Layout()
	sx, sy := center(t, app, w.TabID("c"))
	tb, _ := app.Bounds(w.GroupID("left"))
	app.PointerDown(sx, sy)
	app.PointerMove(tb.X+tb.W/2, tb.Y+tb.H/2)
	app.KeyDown(KeyEscape, false)
	app.PointerUp(tb.X+tb.W/2, tb.Y+tb.H/2)
	if !reflect.DeepEqual(before, w.Layout()) {
		t.Fatal("Escape did not roll the drag back")
	}
}

func TestPointerDragMovesWholeGroup(t *testing.T) {
	w, app := fixture(t)
	if err := app.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	// Empty title bar drags the entire left group (Alpha + Beta) onto the
	// bottom edge of the right group; both tabs travel together.
	bar, _ := app.Bounds(w.GroupID("left") + "::list")
	sx, sy := bar.X+bar.W-60, bar.Y+bar.H/2 // past the tabs, before the menu at the strip's end
	rb, _ := app.Bounds(w.GroupID("right"))
	ex, ey := rb.X+rb.W/2, rb.Y+rb.H-6
	app.PointerDown(sx, sy)
	app.PointerMove(ex, ey)
	app.PointerUp(ex, ey)
	root := w.Layout().Root
	if root.Axis != "vertical" || root.First.ID != "right" || root.Second.ID != "left" {
		t.Fatalf("want right above left in a vertical split: %+v", root)
	}
	if !reflect.DeepEqual(root.Second.Tabs, []string{"a", "b"}) || !reflect.DeepEqual(root.First.Tabs, []string{"c"}) {
		t.Fatalf("tabs changed: left=%v right=%v", root.Second.Tabs, root.First.Tabs)
	}
}

func TestPointerDragGroupOntoCenterMergesTabs(t *testing.T) {
	w, app := fixture(t)
	if err := app.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	bar, _ := app.Bounds(w.GroupID("left") + "::list")
	sx, sy := bar.X+bar.W-60, bar.Y+bar.H/2 // past the tabs, before the menu at the strip's end
	rb, _ := app.Bounds(w.GroupID("right"))
	ex, ey := rb.X+rb.W/2, rb.Y+rb.H/2
	app.PointerDown(sx, sy)
	app.PointerMove(ex, ey)
	app.PointerUp(ex, ey)
	root := w.Layout().Root
	if root.Axis != "" || len(root.Tabs) != 3 {
		t.Fatalf("centre drop did not merge all tabs into one group: %+v", root)
	}
}

// chrome.go paints the strip assuming tabs sit tabListInset above its bottom.
func TestTabsSitInsetAboveStripBottom(t *testing.T) {
	w, app := fixture(t)
	if err := app.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	list, _ := app.Bounds(w.GroupID("left") + "::list")
	tab, _ := app.Bounds(w.TabID("a"))
	if gap := list.Y + list.H - (tab.Y + tab.H); gap != 3.5 {
		t.Fatalf("tab bottom is %.1f above the strip bottom; chrome.go assumes 3.5", gap)
	}
}

func TestTabCloseButtonHidesItsPanel(t *testing.T) {
	panels := []DockPanel{
		{ID: "a", Title: "Alpha", Content: idNewText("a-body", "Alpha", TextProps{})},
		{ID: "b", Title: "Beta", Content: idNewText("b-body", "Beta", TextProps{})},
		{ID: "pin", Title: "Pinned", Unclosable: true, Content: idNewText("p-body", "Pinned", TextProps{})},
	}
	w, err := NewWorkspace(panels, TabGroup("g", "a", "a", "b", "pin"))
	if err != nil {
		t.Fatal(err)
	}
	w.SetTabClose(true)
	app := NewUI()
	if err := w.Mount(app, WorkspaceProps{ID: "ws"}); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	x, y := center(t, app, w.TabID("b")+"::tabx")
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	root := w.Layout().Root
	if !reflect.DeepEqual(root.Tabs, []string{"a", "pin"}) || len(w.Layout().Hidden) != 1 {
		t.Fatalf("tab ✕ did not hide Beta: tabs=%v hidden=%+v", root.Tabs, w.Layout().Hidden)
	}
	if err := app.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	if pin, ok := app.Lookup(w.TabID("pin") + "::tabx"); !ok || !pin.Hidden {
		t.Fatalf("unclosable tab must have a hidden close button: %+v", pin)
	}
	if err := w.Reopen("b"); err != nil {
		t.Fatal(err)
	}
}

func TestAddPanelAtRuntimeAndNewTabButton(t *testing.T) {
	w, err := NewWorkspace([]DockPanel{
		{ID: "a", Title: "Alpha", Content: idNewText("a-body", "Alpha", TextProps{})},
	}, TabGroup("g", "a", "a"))
	if err != nil {
		t.Fatal(err)
	}
	w.SetTabClose(true)
	app := NewUI()
	n := 0
	var added []string
	err = w.Mount(app, WorkspaceProps{ID: "ws", OnNewTab: func(group string) {
		n++
		id := fmt.Sprintf("new-%d", n)
		if err := w.AddPanel(DockPanel{ID: id, Title: id, Content: idNewText(id+"-body", id, TextProps{})}, DockTarget{Node: group, Edge: DockCenter, Index: -1}); err != nil {
			t.Error(err)
		}
		added = append(added, id)
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	// Click "+": a new tab appears in that group, active, with retained content.
	x, y := center(t, app, w.GroupID("g")+"::add")
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	if err := app.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	g := find(w.Layout().Root, "g")
	if !reflect.DeepEqual(g.Tabs, []string{"a", "new-1"}) || g.Active != "new-1" {
		t.Fatalf("after +: tabs=%v active=%s", g.Tabs, g.Active)
	}
	if body, ok := app.Lookup("new-1-body"); !ok || body.Hidden {
		t.Fatalf("new panel content missing or hidden: %v", ok)
	}
	// The new tab can be closed and reopened like any other, and + still works.
	x, y = center(t, app, w.TabID("new-1")+"::tabx")
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	if g = find(w.Layout().Root, "g"); !reflect.DeepEqual(g.Tabs, []string{"a"}) {
		t.Fatalf("closing the new tab: %v", g.Tabs)
	}
	x, y = center(t, app, w.GroupID("g")+"::add")
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	if g = find(w.Layout().Root, "g"); len(g.Tabs) != 2 || g.Active != "new-2" {
		t.Fatalf("second +: tabs=%v active=%s", g.Tabs, g.Active)
	}
	if err := w.AddPanel(DockPanel{ID: "a"}, DockTarget{}); err == nil {
		t.Fatal("duplicate panel ID should be rejected")
	}
	if err := w.AddPanel(DockPanel{ID: "z"}, DockTarget{Node: "missing"}); err == nil {
		t.Fatal("unknown target should be rejected")
	}
	_ = added
}
