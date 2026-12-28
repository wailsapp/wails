package fluidui

import "testing"

func TestDockWholeRootEdgeAfterSourcePrunesRoot(t *testing.T) {
	w := dockFixture(t)
	if err := w.DockGroup("tools", DockTarget{Node: "root", Edge: DockRight, Index: -1}); err != nil {
		t.Fatal(err)
	}
	if w.layout.Root.Second.ID != "tools" || w.layout.Root.First.ID != "work" {
		t.Fatal("edge drop lost the surviving layout")
	}
}
func TestDockReopenBesideFloatedFormerNeighbour(t *testing.T) {
	w, err := NewDockWorkspace([]DockPanel{{ID: "a"}, {ID: "b"}}, DockLayout{Version: 1, Root: &DockNode{ID: "root", Axis: DockHorizontal, Ratio: .5, First: &DockNode{ID: "left", Tabs: []string{"a"}, Active: "a"}, Second: &DockNode{ID: "right", Tabs: []string{"b"}, Active: "b"}}})
	if err != nil {
		t.Fatal(err)
	}
	if err = w.Hide("a"); err != nil {
		t.Fatal(err)
	}
	if err = w.Float("b", Rect{X: .1, Y: .1, W: .5, H: .5}); err != nil {
		t.Fatal(err)
	}
	if err = w.Reopen("a"); err != nil {
		t.Fatal(err)
	}
	if w.layout.Root == nil || w.layout.Root.Active != "a" || len(w.layout.Floating) != 1 {
		t.Fatal("reopen lost a panel")
	}
}
func TestDockReopenIntoRememberedFloatingTabGroup(t *testing.T) {
	w := dockFixture(t)
	if err := w.Hide("editor"); err != nil {
		t.Fatal(err)
	}
	if err := w.Float("preview", Rect{X: .1, Y: .1, W: .5, H: .5}); err != nil {
		t.Fatal(err)
	}
	if err := w.Reopen("editor"); err != nil {
		t.Fatal(err)
	}
	if len(w.layout.Floating) != 1 || len(w.layout.Floating[0].Group.Tabs) != 2 {
		t.Fatal("reopen lost the remembered floating tab group")
	}
}
