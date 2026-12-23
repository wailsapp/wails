package fluidui

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// titledDock is the fixture with a chrome that heads a lone panel with a title, and
// console with a header row of its own.
func titledDock(t *testing.T) (*DockWorkspace, *UI) {
	t.Helper()
	w, err := NewDockWorkspace([]DockPanel{
		{ID: "editor", Content: idInput("editor-text").Value("retained")},
		{ID: "preview"}, {ID: "files", Unclosable: true}, {ID: "console", Header: true},
	}, DockLayout{Version: 1, Root: &DockNode{ID: "root", Axis: DockHorizontal, Ratio: .25,
		First: &DockNode{ID: "tools", Tabs: []string{"files"}, Active: "files"},
		Second: &DockNode{ID: "work", Axis: DockVertical, Ratio: .7,
			First:  &DockNode{ID: "documents", Tabs: []string{"editor", "preview"}, Active: "editor"},
			Second: &DockNode{ID: "terminal", Tabs: []string{"console"}, Active: "console"}}}})
	if err != nil {
		t.Fatal(err)
	}
	w.TabClose = true
	chrome := workspaceChrome()
	chrome.Title = func(*Renderer, *Widget, ControlState) bool { return true }
	ui := NewUI()
	if err := w.Mount(ui, DockMountOptions{ID: "workspace", Chrome: chrome}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	return w, ui
}

// A lone panel is headed by its title, which has no close button; panels that share a
// group keep their tabs.
func TestALonePanelIsATitleAndSharedOnesAreTabs(t *testing.T) {
	w, ui := titledDock(t)
	files := w.view.panels["files"].trigger
	if files.PaintControl == nil || files.Bounds.W == 0 {
		t.Fatal("the lone Files panel has no title")
	}
	if x := ui.byID[files.ID+"::tabx"]; x != nil && !x.Hidden {
		t.Fatal("a title has a close button")
	}
	editor := w.view.panels["editor"].trigger
	if ui.byID[editor.ID+"::tabx"].Hidden {
		t.Fatal("a tab among others lost its close button")
	}
	// Joining another group makes it a tab again.
	if err := w.Dock("files", DockTarget{Node: "documents", Edge: DockCenter, Index: -1}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	if ui.byID[editor.ID+"::tabx"].Hidden || w.view.panels["files"].trigger.Bounds.W == 0 {
		t.Fatal("a panel that joined a group is not a tab")
	}
}

// A lone panel with a header row is named by what the row holds: it has no title, its
// row has the strip's room, and a press on a control in it works the control rather
// than dragging the panel.
func TestAHeaderRowHeadsALonePanel(t *testing.T) {
	w, ui := titledDock(t)
	row := w.PanelHeaderID("console")
	if row == "" || w.PanelHeaderID("editor") != "" {
		t.Fatalf("header rows: console %q, editor %q", row, w.PanelHeaderID("editor"))
	}
	clicked := 0
	if err := ui.Add(&Widget{ID: "console-file", Parent: row, Kind: ButtonKind, Text: "main.go", Flex: &FlexStyle{Width: Px(90), Height: Px(24)}, OnEvent: func(e Event) {
		if e.Type == Click {
			clicked++
		}
	}}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	if w.view.panels["console"].trigger.Bounds.W != 0 {
		t.Fatal("a panel named by its header row still has a title")
	}
	slot, button := ui.worldBounds(ui.byID[row]), ui.worldBounds(ui.byID["console-file"])
	strip := ui.worldBounds(ui.byID[w.view.groups["terminal"].ID+"::list"])
	if ui.byID[row].Hidden || slot.W < strip.W/2 || button.W != 90 {
		t.Fatalf("strip %v, row %v, button %v", strip, slot, button)
	}
	x, y := button.X+button.W/2, button.Y+button.H/2
	ui.PointerDown(x, y)
	ui.PointerMove(x+60, y+80)
	if w.view.drag != nil {
		t.Fatal("pressing a control in the header row dragged the panel")
	}
	ui.CancelPointer()
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if clicked != 1 {
		t.Fatalf("the control was clicked %d times", clicked)
	}
	// The row's empty part is still the strip, which drags the group.
	ex := slot.X + slot.W - 10
	ui.PointerDown(ex, y)
	ui.PointerMove(ex-80, y+120)
	if w.view.drag == nil || w.view.drag.group != "terminal" {
		t.Fatal("the header row's empty part did not drag its group")
	}
	ui.CancelDrag()
}

// A fixed panel stays where it is: neither it nor its group drags, and its menu offers
// no way to float or move it. Others can still be dropped beside it.
func TestAFixedPanelStaysWhereItIs(t *testing.T) {
	w, ui := titledDock(t)
	p := w.panels["files"]
	p.Fixed = true
	w.panels["files"] = p
	w.view.sync()
	if _, err := w.BeginTabDrag("files"); err == nil {
		t.Fatal("a fixed panel began a drag")
	}
	if _, err := w.BeginGroupDrag("tools"); err == nil {
		t.Fatal("a group holding a fixed panel began a drag")
	}
	bar := ui.worldBounds(ui.byID[w.view.groups["tools"].ID+"::list"])
	x, y := bar.X+bar.W-48, bar.Y+bar.H/2
	ui.PointerDown(x, y)
	ui.PointerMove(x+80, y+100)
	if w.view.drag != nil {
		t.Fatal("a fixed panel's strip dragged it")
	}
	ui.CancelPointer()
	for _, command := range w.view.commands(dockGroup(&w.layout, "tools")) {
		switch command.action.ID {
		case DockActionFloat, DockActionMove, DockActionAutoHide, DockActionWindow:
			t.Fatalf("a fixed panel's menu offers %q", command.action.Label)
		}
	}
	if err := w.Dock("console", DockTarget{Node: "tools", Edge: DockBottom, Index: -1}); err != nil {
		t.Fatalf("another panel could not be put beside a fixed one: %v", err)
	}
}

// With a host that reports the secondary button's release, a header held with it and
// dragged moves its panel, over its tabs and controls too; a press let go where it was
// opens the header's menu then, as a plain secondary click does.
func TestASecondaryPressHeldDragsTheHeader(t *testing.T) {
	w, ui := mountedDockFixture(t)
	ui.ReportsSecondaryRelease = true
	tab := ui.worldBounds(w.view.panels["preview"].trigger)
	x, y := tab.X+tab.W/2, tab.Y+tab.H/2
	ui.SecondaryPointerDown(x, y)
	if ui.selectMenu != nil {
		t.Fatal("the menu opened before the press was let go")
	}
	ui.SecondaryPointerUp(x, y)
	if ui.selectMenu == nil || ui.selectMenu.owner != w.view.tabMenuID() {
		t.Fatal("a secondary click did not open the header's menu")
	}
	ui.CloseSelect()

	target := ui.worldBounds(w.view.groups["tools"])
	ui.SecondaryPointerDown(x, y)
	ui.PointerMove(x+20, y+20)
	ui.PointerMove(target.X+target.W/2, target.Y+target.H/2)
	if w.view.drag == nil {
		t.Fatal("holding the secondary button and moving did not drag the tab")
	}
	ui.SecondaryPointerUp(target.X+target.W/2, target.Y+target.H/2)
	if ui.selectMenu != nil {
		t.Fatal("a secondary drag opened the menu")
	}
	if group := dockLocate(&w.layout, "preview"); group == nil || group.ID == "documents" {
		t.Fatalf("the dragged tab stayed in its group: %+v", group)
	}
}

// A panel dropped beside another keeps the width it had, rather than taking half: a
// narrow tree stays narrow. One wider than half shares, as before.
func TestADroppedPanelKeepsItsWidth(t *testing.T) {
	w, ui := mountedDockFixture(t)
	g, err := w.Geometry(Rect{W: 1200, H: 800})
	if err != nil {
		t.Fatal(err)
	}
	before := g.Nodes["tools"].W
	if err := w.Dock("files", DockTarget{Node: "work", Edge: DockRight, Index: -1}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	g, _ = w.Geometry(Rect{W: 1200, H: 800})
	after := g.Nodes[dockLocate(&w.layout, "files").ID].W
	if after < before-2 || after > before+2 {
		t.Fatalf("Files was %.0f wide and is %.0f after the drop", before, after)
	}
}

// A menu is as wide as its widest row needs: a check box and an icon each take room.
func TestAMenuMakesRoomForItsChecksAndIcons(t *testing.T) {
	ui := NewUI()
	plain := ui.menuNaturalWidth([]SelectOption{{Label: "Move to the left group", Kind: MenuCheckbox}}, 14)
	icon, _ := lucide.Lookup("pin")
	withIcon := ui.menuNaturalWidth([]SelectOption{{Label: "Move to the left group", Kind: MenuCheckbox, Icons: IconSlots{Leading: icon}}}, 14)
	if withIcon < plain+20 {
		t.Fatalf("an icon added %.0f to the menu's width", withIcon-plain)
	}
}
