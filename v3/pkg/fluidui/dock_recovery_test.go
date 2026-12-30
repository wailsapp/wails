package fluidui

import (
	"reflect"
	"slices"
	"testing"
)

func recoveryDockFixture(t *testing.T) *DockWorkspace {
	t.Helper()
	w := dockFixture(t)
	if err := w.AddPanel(DockPanel{ID: "third"}, DockTarget{Node: "documents", Index: -1}); err != nil {
		t.Fatal(err)
	}
	return w
}

func TestDockCloseGroupAtomicAndIndividualRecovery(t *testing.T) {
	for _, order := range [][]string{{"editor", "preview", "third"}, {"third", "editor", "preview"}, {"preview", "third", "editor"}} {
		t.Run(order[0], func(t *testing.T) {
			w := recoveryDockFixture(t)
			var events []DockEvent
			w.OnEvent = func(e DockEvent) { events = append(events, e) }
			if err := w.CloseGroup("documents"); err != nil {
				t.Fatal(err)
			}
			if len(events) != 1 || events[0].Kind != DockHiddenEvent || len(events[0].PanelIDs) != 3 || dockGroup(&w.layout, "documents") != nil {
				t.Fatalf("group close was not atomic: %+v", events)
			}
			data, err := w.SaveJSON()
			if err != nil {
				t.Fatal(err)
			}
			if err := w.RestoreJSON(data); err != nil {
				t.Fatal(err)
			}
			for i, panel := range order {
				if err := w.Reopen(panel); err != nil {
					t.Fatal(err)
				}
				group := dockLocate(&w.layout, panel)
				if len(group.Tabs) != i+1 || group.Active != panel {
					t.Fatalf("reopened more than requested: %+v", group)
				}
				parent := dockParent(w.layout.Root, group.ID)
				if parent == nil || parent.Axis != DockVertical || parent.First != group || parent.Ratio != .7 {
					t.Fatalf("lost original split location/ratio: %+v", parent)
				}
			}
			if tabs := dockLocate(&w.layout, "editor").Tabs; !slices.Equal(tabs, []string{"editor", "preview", "third"}) {
				t.Fatalf("reopening changed original order: %v", tabs)
			}
		})
	}
}

func TestDockCloseGroupKeepsProtectedTabsAndRestoresOrder(t *testing.T) {
	w := recoveryDockFixture(t)
	panel := w.panels["preview"]
	panel.Unclosable = true
	w.panels["preview"] = panel
	if err := w.CloseGroup("documents"); err != nil {
		t.Fatal(err)
	}
	if got := dockGroup(&w.layout, "documents").Tabs; !slices.Equal(got, []string{"preview"}) {
		t.Fatalf("protected tab closed: %v", got)
	}
	before := w.Layout()
	if err := w.CloseGroup("documents"); err == nil || !reflect.DeepEqual(before, w.Layout()) {
		t.Fatal("protected-only close must fail atomically")
	}
	for _, panel := range []string{"third", "editor"} {
		if err := w.Reopen(panel); err != nil {
			t.Fatal(err)
		}
	}
	if got := dockGroup(&w.layout, "documents").Tabs; !slices.Equal(got, []string{"editor", "preview", "third"}) {
		t.Fatalf("protected tabs lost order: %v", got)
	}
}

func TestDockRecoveryReunitesPreviouslyClosedTabs(t *testing.T) {
	w := recoveryDockFixture(t)
	for _, panel := range []string{"preview", "editor", "third"} {
		if err := w.Close(panel); err != nil {
			t.Fatal(err)
		}
	}
	for _, panel := range []string{"editor", "third", "preview"} {
		if err := w.Reopen(panel); err != nil {
			t.Fatal(err)
		}
	}
	if got := dockLocate(&w.layout, "editor").Tabs; !slices.Equal(got, []string{"editor", "preview", "third"}) {
		t.Fatalf("individually closed tabs did not reunite: %v", got)
	}
}

func TestDockCloseFloatingGroupRecoversBoundsAndOrder(t *testing.T) {
	w := recoveryDockFixture(t)
	bounds := Rect{X: .1, Y: .15, W: .6, H: .7}
	if err := w.FloatGroup("documents", bounds); err != nil {
		t.Fatal(err)
	}
	if err := w.ToggleMaximize("documents"); err != nil {
		t.Fatal(err)
	}
	if err := w.CloseGroup("documents"); err != nil {
		t.Fatal(err)
	}
	if err := w.Reopen("third"); err != nil {
		t.Fatal(err)
	}
	if err := w.Reopen("editor"); err != nil {
		t.Fatal(err)
	}
	if len(w.layout.Floating) != 1 || !slices.Equal(w.layout.Floating[0].Group.Tabs, []string{"editor", "third"}) || w.layout.Floating[0].Bounds != (Rect{W: 1, H: 1}) {
		t.Fatalf("floating group recovery: %+v", w.layout.Floating)
	}
	if err := w.ToggleMaximize(w.layout.Floating[0].Group.ID); err != nil {
		t.Fatal(err)
	}
	if w.layout.Floating[0].Bounds != bounds {
		t.Fatal("floating restore lost bounds")
	}
}

func TestDockAddPanelKeepsRequestedWholeWorkspaceEdge(t *testing.T) {
	for _, edge := range []DockEdge{DockTop, DockBottom, DockLeft, DockRight} {
		w := dockFixture(t)
		if err := w.AddPanel(DockPanel{ID: "new"}, DockTarget{Edge: edge, Index: -1}); err != nil {
			t.Fatal(err)
		}
		root := w.layout.Root
		if (edge == DockTop || edge == DockBottom) != (root.Axis == DockVertical) {
			t.Fatalf("%s addition used %s split", edge, root.Axis)
		}
		expected := root.Second
		if edge == DockTop || edge == DockLeft {
			expected = root.First
		}
		if expected.Active != "new" {
			t.Fatalf("ignored %s edge", edge)
		}
	}
}

func TestDockHeaderCloseClosesGroupEvenWhenProtectedTabSelected(t *testing.T) {
	w, _ := mountedDockFixture(t)
	if err := w.Dock("preview", DockTarget{Node: "tools", Index: -1}); err != nil {
		t.Fatal(err)
	}
	if err := w.Select("files"); err != nil {
		t.Fatal(err)
	}
	commands := w.view.commands(dockGroup(&w.layout, "tools"))
	if slices.ContainsFunc(commands, func(c dockCommand) bool { return c.action.ID == DockActionClose }) {
		t.Fatal("the menu offered to close a protected tab")
	}
	if err := w.CloseGroup("tools"); err != nil {
		t.Fatal(err)
	}
	if dockLocate(&w.layout, "preview") != nil || dockLocate(&w.layout, "files") == nil {
		t.Fatal("closing the group ignored inactive or protected tabs")
	}
}

func TestDockTabListRecoversRetainedContentAndKeyboardFocus(t *testing.T) {
	w, ui := mountedDockFixture(t)
	editor := ui.byID["editor-text"]
	if err := ui.Focus(editor.ID); err != nil {
		t.Fatal(err)
	}
	ui.TextInput(" changed")
	text, cursor, anchor := editor.Text, editor.cursor, editor.selectionAnchor
	if err := w.CloseGroup("documents"); err != nil {
		t.Fatal(err)
	}
	button := ui.byID[w.view.controlID("tools", "menu")]
	if err := ui.Focus(button.ID); err != nil {
		t.Fatal(err)
	}
	if err := w.OpenTabList(button.ID); err != nil {
		t.Fatal(err)
	}
	options := ui.byID[ui.selectMenu.owner].Options
	index := slices.IndexFunc(options, func(o SelectOption) bool { return o.Value == "editor" })
	if index < 0 || options[index].Shortcut != "Reopen" {
		t.Fatal("closed editor absent from menu")
	}
	ui.chooseSelect(index)
	if ui.byID[editor.ID] != editor || editor.Text != text || editor.cursor != cursor || editor.selectionAnchor != anchor {
		t.Fatal("menu rebuilt editor state")
	}
	if dockLocate(&w.layout, "preview") != nil || ui.focused != w.PanelTabID("editor") || ui.selectMenu != nil {
		t.Fatal("menu did not recover only chosen tab and focus it")
	}
	if err := w.OpenTabList(button.ID); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEscape, false)
	if ui.selectMenu != nil || ui.focused != button.ID {
		t.Fatal("Escape did not return focus")
	}
}

func TestDockEmptyWorkspaceHasTabListRecovery(t *testing.T) {
	w, err := NewDockWorkspace([]DockPanel{{ID: "one"}, {ID: "two"}}, DockLayout{Version: 1, Root: &DockNode{ID: "all", Tabs: []string{"one", "two"}, Active: "one"}})
	if err != nil {
		t.Fatal(err)
	}
	ui := NewUI()
	if err := w.Mount(ui, DockMountOptions{ID: "workspace"}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 500, H: 300}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus(w.PanelTabID("one")); err != nil {
		t.Fatal(err)
	}
	if err := w.CloseGroup("all"); err != nil {
		t.Fatal(err)
	}
	recovery := ui.byID["workspace::tabs"]
	if !ui.available(recovery) || ui.focused != recovery.ID {
		t.Fatal("empty workspace lost keyboard recovery")
	}
	ui.KeyDown(KeyEnter, false)
	if ui.selectMenu == nil {
		t.Fatal("empty recovery did not open menu")
	}
	ui.KeyDown(KeyEnter, false)
	if w.layout.Root == nil || len(w.layout.Root.Tabs) != 1 || !recovery.Hidden || ui.focused != w.PanelTabID("one") {
		t.Fatal("empty workspace recovery failed")
	}
}

func TestDockTabListExternalAnchorAndStaleLayout(t *testing.T) {
	w, ui := mountedDockFixture(t)
	if err := ui.AddTree(idButton("global-tabs", "Tabs").WithBounds(Rect{X: 5, Y: 5, W: 60, H: 30})); err != nil {
		t.Fatal(err)
	}
	if err := w.OpenTabList("global-tabs"); err != nil {
		t.Fatal(err)
	}
	if ui.selectMenu == nil || ui.selectMenu.returnFocus != "global-tabs" {
		t.Fatal("global menu lost anchor")
	}
	if err := w.Close("editor"); err != nil {
		t.Fatal(err)
	}
	if ui.selectMenu != nil {
		t.Fatal("layout change left stale actions")
	}
	if err := w.OpenTabList("unknown"); err == nil {
		t.Fatal("accepted missing anchor")
	}
}

func TestDockCloseFocusedGroupPreservesOtherSelectionAndEvent(t *testing.T) {
	w, ui := mountedDockFixture(t)
	if err := w.Hide("files"); err != nil {
		t.Fatal(err)
	}
	if err := w.Select("preview"); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus(w.PanelTabID("console")); err != nil {
		t.Fatal(err)
	}
	var events []DockEvent
	w.OnEvent = func(e DockEvent) { events = append(events, e) }
	if err := w.CloseGroup("terminal"); err != nil {
		t.Fatal(err)
	}
	if dockLocate(&w.layout, "preview").Active != "preview" || len(events) != 1 || events[0].Kind != DockHiddenEvent {
		t.Fatalf("fallback focus changed selection/event: %+v", events)
	}
}

func TestDockNarrowTabsKeepCloseButtonsInsideTheirTabs(t *testing.T) {
	w := recoveryDockFixture(t)
	w.TabClose = true
	ui := NewUI()
	if err := w.Mount(ui, DockMountOptions{ID: "workspace", Chrome: &DockChrome{TabCloseSize: 22, TabCloseInset: 10, TabOverlap: 12}}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 180, H: 180}); err != nil {
		t.Fatal(err)
	}
	previous := -1.
	for _, id := range dockGroup(&w.layout, "documents").Tabs {
		tab := w.view.panels[id].trigger
		close := ui.byID[tab.ID+"::tabx"]
		if tab.Bounds.X < previous || !close.Hidden {
			t.Fatal("cramped tabs reversed order or retained overlapping close targets")
		}
		previous = tab.Bounds.X
	}
	button := ui.byID[w.view.controlID("documents", "menu")]
	if !ui.available(button) {
		t.Fatal("narrow workspace lost its menu")
	}
}

func TestDockTabListCloseCallbackCanRemoveWorkspace(t *testing.T) {
	w, ui := mountedDockFixture(t)
	if err := w.OpenTabList(w.view.controlID("tools", "menu")); err != nil {
		t.Fatal(err)
	}
	owner := ui.byID[ui.selectMenu.owner]
	owner.OnEvent = func(e Event) {
		if e.Type == OpenChange && e.Value == false {
			if err := ui.Remove("workspace"); err != nil {
				t.Error(err)
			}
		}
	}
	if err := w.Close("editor"); err != nil {
		t.Fatal(err)
	}
	if w.view != nil || ui.selectMenu != nil {
		t.Fatal("removed workspace retained its menu")
	}
}
