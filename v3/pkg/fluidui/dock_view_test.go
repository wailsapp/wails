package fluidui

import "testing"

func mountedDockFixture(t *testing.T) (*DockWorkspace, *UI) {
	t.Helper()
	w := dockFixture(t)
	ui := NewUI()
	if err := w.Mount(ui, DockMountOptions{ID: "workspace"}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	return w, ui
}

func TestDockMountPreservesEditorAcrossAllPlacements(t *testing.T) {
	w, ui := mountedDockFixture(t)
	editor := ui.byID["editor-text"]
	if err := ui.Focus(editor.ID); err != nil {
		t.Fatal(err)
	}
	ui.TextInput(" changed")
	text, cursor, anchor := editor.Text, editor.cursor, editor.selectionAnchor
	for _, operation := range []func() error{
		func() error { return w.Dock("editor", DockTarget{Node: "tools", Edge: DockCenter, Index: -1}) },
		func() error { return w.Float("editor", Rect{X: .2, Y: .2, W: .5, H: .5}) },
		func() error { return w.Hide("editor") },
		func() error { return w.Reopen("editor") },
		func() error { return w.Dock("editor", DockTarget{Node: "terminal", Edge: DockLeft}) },
	} {
		if err := operation(); err != nil {
			t.Fatal(err)
		}
		if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
			t.Fatal(err)
		}
		if ui.byID[editor.ID] != editor || editor.Text != text || editor.cursor != cursor || editor.selectionAnchor != anchor {
			t.Fatal("move replaced editor or its editing state")
		}
		if focused := ui.byID[ui.focused]; focused != nil && !ui.available(focused) {
			t.Fatalf("focus left in unavailable content: %s", ui.focused)
		}
		for _, root := range w.view.groups {
			if !root.Hidden {
				list := ui.byID[root.ID+"::list"]
				if list.Bounds.Y != 0 {
					t.Fatalf("reparented tab strip moved below content: %+v", list.Bounds)
				}
			}
		}
	}
	if !ui.available(editor) {
		t.Fatal("redocked editor is unavailable")
	}
}

func TestDockPointerTransferAndEscapeRollback(t *testing.T) {
	w, ui := mountedDockFixture(t)
	source, _ := ui.Bounds(w.view.panels["editor"].trigger.ID)
	target := ui.worldBounds(w.view.groups["tools"])
	x, y := source.X+source.W/2, source.Y+source.H/2
	ui.PointerDown(x, y)
	ui.PointerMove(target.X+target.W/2, target.Y+target.H/2)
	if w.view.drag == nil || w.view.preview.W <= 0 {
		t.Fatal("pointer drag did not produce a docking preview")
	}
	ui.KeyDown(KeyEscape, false)
	if w.view.drag != nil || dockLocate(&w.layout, "editor").ID != "documents" {
		t.Fatal("Escape changed layout or retained capture")
	}
	ui.PointerDown(x, y)
	ui.PointerMove(target.X+target.W/2, target.Y+target.H/2)
	ui.PointerUp(target.X+target.W/2, target.Y+target.H/2)
	if dockLocate(&w.layout, "editor").ID != "tools" || !ui.available(ui.byID["editor-text"]) {
		t.Fatal("pointer release did not transfer retained editor")
	}
}

func TestDockMountedTabsUseKeyboardAndRetainInactivePanel(t *testing.T) {
	w, ui := mountedDockFixture(t)
	trigger := w.view.panels["editor"].trigger
	if err := ui.Focus(trigger.ID); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyRight, false)
	if dockFind(w.layout.Root, "documents").Active != "preview" || ui.available(ui.byID["editor-text"]) {
		t.Fatal("Tabs keyboard navigation did not update workspace selection")
	}
	ui.KeyDown(KeyLeft, false)
	if !ui.available(ui.byID["editor-text"]) || dockFind(w.layout.Root, "documents").Active != "editor" {
		t.Fatal("keyboard selection did not restore retained content")
	}
}

func TestDockMountFailureIsAtomicAndUnmountAllowsReuse(t *testing.T) {
	w := dockFixture(t)
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "editor-text", Kind: InputKind})
	count := len(ui.widgets)
	if err := w.Mount(ui, DockMountOptions{ID: "workspace"}); err == nil || len(ui.widgets) != count || w.view != nil {
		t.Fatal("failed mount left partial widgets")
	}
	ui = NewUI()
	if err := w.Mount(ui, DockMountOptions{ID: "workspace"}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Remove("workspace"); err != nil || w.view != nil {
		t.Fatalf("unmount failed: %v", err)
	}
}

func TestADropDoesNotReachThroughAPanelOverIt(t *testing.T) {
	below := idNewFlex("below", FlexStyle{Grow: 1, Width: Percent(100), Height: Percent(100)})
	below.Widget.DropTypes = []string{"thing"}
	w, err := NewDockWorkspace([]DockPanel{{ID: "main", Fill: true, Content: below}, {ID: "panel", Content: idNewFlex("panel-body", FlexStyle{})}},
		DockLayout{Version: 1, Root: &DockNode{ID: "root", Axis: DockHorizontal, Ratio: .8,
			First:  &DockNode{ID: "left", Tabs: []string{"main"}, Active: "main"},
			Second: &DockNode{ID: "right", Tabs: []string{"panel"}, Active: "panel"}}})
	if err != nil {
		t.Fatal(err)
	}
	ui := NewUI()
	if err := w.Mount(ui, DockMountOptions{ID: "workspace"}); err != nil {
		t.Fatal(err)
	}
	if err := w.Float("panel", Rect{X: .3, Y: .3, W: .4, H: .4}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	float := ui.worldBounds(w.view.groups[w.layout.Floating[0].Group.ID])
	x, y := float.X+float.W/2, float.Y+float.H/2
	under := ui.worldBounds(ui.byID["below"])
	if !under.Contains(x, y) {
		t.Fatalf("the panel %+v is not over %+v", float, under)
	}
	if got := ui.dropTarget(DragEvent{DataType: "thing", X: x, Y: y}); got != nil {
		t.Fatalf("a drop on the panel went through to %s", got.ID)
	}
	if got := ui.dropTarget(DragEvent{DataType: "thing", X: float.X - 20, Y: y}); got == nil || got.ID != "below" {
		t.Fatalf("a drop beside the panel went to %+v", got)
	}
	// The dock itself holds the panel, and tabs land on it.
	if got := ui.dropTarget(DragEvent{DataType: "workspace::dock", X: x, Y: y}); got == nil || got.ID != "workspace" {
		t.Fatalf("a tab over the panel went to %+v", got)
	}
}
