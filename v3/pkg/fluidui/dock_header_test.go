package fluidui

import (
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func menuLabels(options []SelectOption) []string {
	var labels []string
	for _, option := range options {
		if option.Kind == MenuItem || option.Kind == MenuCheckbox {
			labels = append(labels, option.Label)
		}
	}
	return labels
}

func TestDockHeaderHasOneMenuAndNoHandles(t *testing.T) {
	w, ui := mountedDockFixture(t)
	if err := w.Float("preview", Rect{}); err != nil {
		t.Fatal(err)
	}
	for _, group := range dockGroups(w.layout) {
		for _, kind := range []string{"move", "zoom", "close", "tabs"} {
			if ui.byID[w.view.controlID(group.ID, kind)] != nil {
				t.Fatalf("group %s still has a %s control", group.ID, kind)
			}
		}
		menu := ui.byID[w.view.controlID(group.ID, "menu")]
		if menu == nil || !ui.available(menu) {
			t.Fatalf("group %s has no menu", group.ID)
		}
		if !ui.tabStop(menu) {
			t.Fatal("the menu cannot be reached with Tab")
		}
	}
}

func TestDockMenuListsWhatApplies(t *testing.T) {
	w, _ := mountedDockFixture(t)
	w.WindowActions = &DockWindowActions{Detach: func(string, DockWindowMode) error { return nil }}
	labels := func(group string) []string {
		return menuLabels(w.view.panelMenuOptions(dockGroup(&w.layout, group)))
	}
	docked := labels("documents")
	for _, want := range []string{"Float", "Maximize", "Open in window", "Move to", "Tabs", "Close", "Pin to header"} {
		if !slices.Contains(docked, want) {
			t.Fatalf("%q missing from %v", want, docked)
		}
	}
	if slices.Contains(labels("tools"), "Close") {
		t.Fatal("an unclosable panel's menu offers Close")
	}
	if err := w.FloatGroup("documents", Rect{}); err != nil {
		t.Fatal(err)
	}
	if floated := labels("documents"); !slices.Contains(floated, "Dock") || slices.Contains(floated, "Float") {
		t.Fatalf("floating menu: %v", floated)
	}
	// A panel with content and no Recreate cannot leave: the action says so.
	for _, command := range w.view.commands(dockGroup(&w.layout, "documents")) {
		if command.action.ID == DockActionWindow && !command.disabled {
			t.Fatal("offered a window to a panel that cannot be rebuilt in one")
		}
	}
}

func TestDockPinsPersistAndAppActionsRun(t *testing.T) {
	ran := 0
	make := func() (*DockWorkspace, *UI) {
		w, err := NewDockWorkspace([]DockPanel{
			{ID: "a", Pins: []string{"save"}, Actions: []DockAction{{ID: "save", Label: "Save", Icon: lucide.Save, Run: func() error { ran++; return nil }}, {ID: "fail", Label: "Fail", Run: func() error { return errors.New("no") }}}},
			{ID: "b"},
		}, DockLayout{Version: 1, Root: &DockNode{ID: "group", Tabs: []string{"a", "b"}, Active: "a"}})
		if err != nil {
			t.Fatal(err)
		}
		ui := NewUI()
		if err := w.Mount(ui, DockMountOptions{ID: "dock"}); err != nil {
			t.Fatal(err)
		}
		if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
			t.Fatal(err)
		}
		return w, ui
	}
	w, ui := make()
	save := ui.byID[w.view.controlID("group", "pin:save")]
	if save == nil || !ui.available(save) {
		t.Fatal("a default pin is not in the header")
	}
	b := ui.worldBounds(save)
	ui.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	ui.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	if ran != 1 {
		t.Fatal("the pinned action did not run")
	}
	if err := w.Pin("a", DockActionFloat); err != nil {
		t.Fatal(err)
	}
	if err := w.Unpin("a", "save"); err != nil {
		t.Fatal(err)
	}
	if ui.byID[w.view.controlID("group", "pin:save")] != nil || ui.byID[w.view.controlID("group", "pin:float")] == nil {
		t.Fatal("the header did not follow the pins")
	}
	if err := w.Select("b"); err != nil {
		t.Fatal(err)
	}
	if ui.byID[w.view.controlID("group", "pin:float")] != nil {
		t.Fatal("the next tab kept the first tab's pins")
	}
	saved, err := w.SaveJSON()
	if err != nil {
		t.Fatal(err)
	}
	again, ui := make()
	if err := again.RestoreJSON(saved); err != nil {
		t.Fatal(err)
	}
	if err := again.Select("a"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(again.Pins("a"), []string{"float"}) || ui.byID[again.view.controlID("group", "pin:float")] == nil {
		t.Fatalf("pins did not survive a save: %v", again.Pins("a"))
	}
	// Removing every pin is itself a choice that a default must not undo.
	if err := again.Unpin("a", DockActionFloat); err != nil {
		t.Fatal(err)
	}
	if pins := again.Pins("a"); len(pins) != 0 {
		t.Fatalf("defaults returned: %v", pins)
	}
}

func TestDockActionLastComesAfterTheBuiltIns(t *testing.T) {
	w, err := NewDockWorkspace([]DockPanel{{ID: "a", Actions: []DockAction{{ID: "early", Label: "Early", Run: func() error { return nil }}, {ID: "late", Label: "Late", Last: true, Run: func() error { return nil }}}}},
		DockLayout{Version: 1, Root: &DockNode{ID: "group", Tabs: []string{"a"}, Active: "a"}})
	if err != nil {
		t.Fatal(err)
	}
	ui := NewUI()
	if err := w.Mount(ui, DockMountOptions{ID: "dock"}); err != nil {
		t.Fatal(err)
	}
	labels := menuLabels(w.view.panelMenuOptions(dockGroup(&w.layout, "group")))
	early, float, late := slices.Index(labels, "Early"), slices.Index(labels, "Float"), slices.Index(labels, "Late")
	if early != 0 || late < float {
		t.Fatalf("menu order: %v", labels)
	}
}

func TestDockActionsMustBeDistinctAndDoSomething(t *testing.T) {
	root := DockLayout{Version: 1, Root: &DockNode{ID: "group", Tabs: []string{"a"}, Active: "a"}}
	run := func() error { return nil }
	for _, actions := range [][]DockAction{
		{{ID: "", Run: run}}, {{ID: "x"}}, {{ID: "x", Run: run}, {ID: "x", Run: run}}, {{ID: DockActionFloat, Run: run}},
	} {
		if _, err := NewDockWorkspace([]DockPanel{{ID: "a", Actions: actions}}, root); err == nil {
			t.Fatalf("accepted %+v", actions)
		}
	}
}

func TestDockLayoutFromBeforePinsAndOriginsLoads(t *testing.T) {
	w, _ := mountedDockFixture(t)
	old := `{"version":1,"root":{"id":"root","axis":"horizontal","ratio":0.25,"first":{"id":"tools","tabs":["files"],"active":"files"},
		"second":{"id":"work","axis":"vertical","ratio":0.7,"first":{"id":"documents","tabs":["editor","preview"],"active":"editor"},"second":{"id":"terminal","tabs":["console"],"active":"console"}}}}`
	if err := w.RestoreJSON([]byte(old)); err != nil {
		t.Fatal(err)
	}
}

func TestDockFloatRedocksWhereItWas(t *testing.T) {
	cases := []struct {
		name  string
		float func(*DockWorkspace) error
		panel string
	}{
		{"whole group", func(w *DockWorkspace) error { return w.FloatGroup("terminal", Rect{}) }, "console"},
		{"tab", func(w *DockWorkspace) error { return w.Float("editor", Rect{}) }, "editor"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w, ui := mountedDockFixture(t)
			before := w.Layout()
			editor := ui.byID["editor-text"]
			if err := c.float(w); err != nil {
				t.Fatal(err)
			}
			saved, err := w.SaveJSON()
			if err != nil {
				t.Fatal(err)
			}
			if err := w.RestoreJSON(saved); err != nil {
				t.Fatal(err)
			}
			if err := w.Redock(c.panel); err != nil {
				t.Fatal(err)
			}
			got := dockLocate(&w.layout, c.panel)
			want := dockLocate(&before, c.panel)
			if got.ID != want.ID || !slices.Equal(got.Tabs, want.Tabs) {
				t.Fatalf("returned to %+v, not %+v", got, want)
			}
			parent, original := dockParent(w.layout.Root, got.ID), dockParent(before.Root, want.ID)
			if parent == nil || parent.Axis != original.Axis || parent.Ratio != original.Ratio {
				t.Fatalf("the split did not come back: %+v", parent)
			}
			if ui.byID["editor-text"] != editor {
				t.Fatal("content was rebuilt")
			}
		})
	}
}

func TestDockFloatKeepsFocusAndScroll(t *testing.T) {
	w, ui := mountedDockFixture(t)
	body := w.view.groupID("documents") + "::body:editor"
	if err := ui.Add(&Widget{ID: "tall", Parent: body, Kind: CustomKind, Bounds: Rect{W: 100, H: 2000}}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus("editor-text"); err != nil {
		t.Fatal(err)
	}
	if err := ui.ScrollTo(body, 0, 300); err != nil {
		t.Fatal(err)
	}
	check := func(when string) {
		t.Helper()
		if ui.focused != "editor-text" {
			t.Fatalf("focus lost %s: %q", when, ui.focused)
		}
		if state, err := ui.ScrollState(body); err != nil || state.Offset.Y != 300 {
			t.Fatalf("scroll lost %s: %+v %v", when, state, err)
		}
	}
	check("before")
	if err := w.FloatGroup("documents", Rect{}); err != nil {
		t.Fatal(err)
	}
	check("floating")
	if err := w.Redock("editor"); err != nil {
		t.Fatal(err)
	}
	check("redocking")
}

func TestDockRedockWithItsPlaceGoneDocksBeside(t *testing.T) {
	w, _ := mountedDockFixture(t)
	if err := w.Float("editor", Rect{}); err != nil {
		t.Fatal(err)
	}
	if err := w.Hide("preview"); err != nil {
		t.Fatal(err)
	}
	if err := w.Redock("editor"); err != nil {
		t.Fatal(err)
	}
	if dockFind(w.layout.Root, dockLocate(&w.layout, "editor").ID) == nil {
		t.Fatal("the panel did not dock")
	}
}

func TestDockFreeFloatsDoNotStackExactly(t *testing.T) {
	w, _ := mountedDockFixture(t)
	if err := w.Float("editor", Rect{}); err != nil {
		t.Fatal(err)
	}
	if err := w.Float("preview", Rect{}); err != nil {
		t.Fatal(err)
	}
	if w.layout.Floating[0].Bounds == w.layout.Floating[1].Bounds {
		t.Fatal("two floats sit exactly on one another")
	}
	for _, f := range w.layout.Floating {
		if err := validDockFloat(f.Bounds); err != nil {
			t.Fatalf("off screen: %+v", f.Bounds)
		}
	}
}

func dragTo(t *testing.T, ui *UI, source string, x, y float64) {
	t.Helper()
	b := ui.worldBounds(ui.byID[source])
	ui.PointerMove(b.X+b.W/2, b.Y+b.H/2)
	ui.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	ui.PointerMove(b.X+b.W/2+8, b.Y+b.H/2+8)
	ui.PointerMove(x, y)
}

func TestDockDropOnOwnSlotIsANoOp(t *testing.T) {
	w, ui := mountedDockFixture(t)
	before := w.Layout()
	revision := w.revision
	group := ui.worldBounds(w.view.groups["terminal"])
	dragTo(t, ui, w.PanelTabID("console"), group.X+group.W/2, group.Y+group.H/2)
	ui.PointerUp(group.X+group.W/2, group.Y+group.H/2)
	if w.revision != revision || !dockLayoutsEqual(t, before, w.Layout()) {
		t.Fatal("dropping a panel where it was changed something")
	}
}

func TestDockShiftFloatsAtTheDropPoint(t *testing.T) {
	w, ui := mountedDockFixture(t)
	content := ui.byID["editor-text"]
	target := ui.worldBounds(w.view.groups["terminal"])
	x, y := target.X+target.W/2, target.Y+target.H/2
	dragTo(t, ui, w.PanelTabID("editor"), x, y)
	ui.SetPointerModifiers(Modifiers{Shift: true})
	ui.PointerUp(x, y)
	if !w.Floating("editor") {
		t.Fatalf("Shift did not float the panel: %+v", w.layout)
	}
	if origin := w.layout.Floating[0].Origin; origin == nil || origin.Target != "documents" {
		t.Fatalf("the float forgot where it came from: %+v", origin)
	}
	if ui.byID["editor-text"] != content {
		t.Fatal("content was rebuilt")
	}
	ui.SetPointerModifiers(Modifiers{})
}

func TestDockShiftWithoutMovingAnswersAtOnce(t *testing.T) {
	w, ui := mountedDockFixture(t)
	target := ui.worldBounds(w.view.groups["terminal"])
	dragTo(t, ui, w.PanelTabID("editor"), target.X+target.W/2, target.Y+target.H/2)
	if !ui.SetPointerModifiers(Modifiers{Shift: true}) {
		t.Fatal("Shift did not reach the drag")
	}
	if w.view.dropLabel != "Float" {
		t.Fatalf("no float preview: %q", w.view.dropLabel)
	}
	ui.SetPointerModifiers(Modifiers{})
	if w.view.dropLabel == "Float" {
		t.Fatal("releasing Shift kept the float preview")
	}
	ui.CancelDrag()
}

func TestDockReleaseOutsideCancelsWithoutAMove(t *testing.T) {
	for _, recreate := range []bool{false, true} {
		w, ui := mountedDockFixture(t)
		detached := ""
		w.WindowActions = &DockWindowActions{Detach: func(panel string, _ DockWindowMode) error { detached = panel; return nil }}
		if recreate {
			panel := w.panels["console"]
			panel.Recreate = func(*UI) (DockContent, error) { return DockContent{}, nil }
			w.panels["console"] = panel
		}
		before := w.Layout()
		dragTo(t, ui, w.PanelTabID("console"), -40, -40)
		ui.PointerUp(-40, -40)
		if !dockLayoutsEqual(t, before, w.Layout()) {
			t.Fatal("a release outside moved the panel")
		}
		// The fixture's console has no content, so it can always leave.
		if detached != "console" {
			t.Fatalf("release outside the window did not tear out (recreate=%t): %q", recreate, detached)
		}
	}
}

func TestDockReleaseOutsideWithoutRecreateCancels(t *testing.T) {
	w, ui := mountedDockFixture(t)
	detached := false
	w.WindowActions = &DockWindowActions{Detach: func(string, DockWindowMode) error { detached = true; return nil }}
	before := w.Layout()
	dragTo(t, ui, w.PanelTabID("editor"), -40, -40)
	ui.PointerUp(-40, -40)
	if detached || !dockLayoutsEqual(t, before, w.Layout()) {
		t.Fatal("a panel that cannot be rebuilt left its window")
	}
}

func TestDockFloatMovesByItsHeaderAndStaysFloating(t *testing.T) {
	w, ui := mountedDockFixture(t)
	if err := w.FloatGroup("terminal", Rect{X: .1, Y: .1, W: .3, H: .3}); err != nil {
		t.Fatal(err)
	}
	over := ui.worldBounds(w.view.groups["documents"])
	x, y := over.X+over.W/2, over.Y+over.H/2
	dragTo(t, ui, w.PanelTabID("console"), x, y)
	if !w.view.ghost.floating {
		t.Fatal("a lone tab on a float should move the float")
	}
	if root := w.view.groups["terminal"]; root.Opacity != nil {
		t.Fatal("the float is not showing itself as it moves")
	}
	ui.PointerUp(x, y)
	if !w.Floating("console") || w.layout.Floating[0].Bounds.X <= .1 {
		t.Fatalf("the float did not stay afloat where it was put: %+v", w.layout.Floating)
	}
}

func TestDockFloatDocksOnATabBar(t *testing.T) {
	w, ui := mountedDockFixture(t)
	if err := w.FloatGroup("terminal", Rect{X: .1, Y: .1, W: .3, H: .3}); err != nil {
		t.Fatal(err)
	}
	bar := ui.worldBounds(ui.byID[w.view.groups["documents"].ID+"::list"])
	x, y := bar.X+bar.W/2, bar.Y+bar.H/2
	dragTo(t, ui, w.PanelTabID("console"), x, y)
	ui.PointerUp(x, y)
	if w.Floating("console") || dockLocate(&w.layout, "console").ID != "documents" {
		t.Fatalf("a float dropped on a tab bar did not join it: %+v", w.layout.Root)
	}
}

func TestDockDoublePressRedocksAFloatAndMaximizesADock(t *testing.T) {
	w, ui := mountedDockFixture(t)
	press := func(group string) {
		t.Helper()
		bar := ui.worldBounds(ui.byID[w.view.groups[group].ID+"::list"])
		x, y := bar.X+bar.W-48, bar.Y+bar.H/2 // before the menu at the strip's end
		for range 2 {
			ui.PointerDown(x, y)
			ui.PointerUp(x, y)
		}
	}
	if err := w.FloatGroup("terminal", Rect{X: .1, Y: .1, W: .3, H: .3}); err != nil {
		t.Fatal(err)
	}
	press("terminal")
	if w.Floating("console") {
		t.Fatal("double press did not redock the float")
	}
	press("documents")
	if w.layout.Frame != "documents" {
		t.Fatal("double press did not maximize the docked group")
	}
}

func TestDockTargetSettlesBeforeTheLayoutMoves(t *testing.T) {
	w, ui := animatedDock(t)
	w.DropSettle = 150 * time.Millisecond
	target := w.view.groups["terminal"].Bounds
	x, y := target.X+10, target.Y+target.H/2
	b := ui.worldBounds(w.view.panels["editor"].trigger)
	ui.Update(time.Second)
	ui.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	ui.PointerMove(x, y)
	w.view.ghost.ready = true
	if w.view.drag.candidate != nil {
		t.Fatal("a passing target moved the layout")
	}
	ui.Update(time.Second + 100*time.Millisecond)
	if w.view.drag.candidate != nil {
		t.Fatal("the layout moved before the target settled")
	}
	ui.Update(time.Second + 200*time.Millisecond)
	if w.view.drag.candidate == nil {
		t.Fatal("a settled target did not make room")
	}
	ui.CancelDrag()
}

func TestDockReleaseBeforeSettlingStillDrops(t *testing.T) {
	w, ui := animatedDock(t)
	w.DropSettle = time.Hour
	target := w.view.groups["terminal"].Bounds
	x, y := target.X+target.W/2, target.Y+target.H/2
	b := ui.worldBounds(w.view.panels["preview"].trigger)
	ui.Update(time.Second)
	ui.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	ui.PointerMove(x, y)
	w.view.ghost.ready = true
	ui.PointerUp(x, y)
	if dockLocate(&w.layout, "preview").ID != "terminal" {
		t.Fatal("a release took no notice of the target under it")
	}
}

func TestDockReducedMotionKeepsTheSettleButNotTheMotion(t *testing.T) {
	w, ui := animatedDock(t)
	ui.ReducedMotion = true
	w.DropSettle = 150 * time.Millisecond
	target := w.view.groups["terminal"].Bounds
	x, y := target.X+target.W/2, target.Y+target.H/2
	b := ui.worldBounds(w.view.panels["editor"].trigger)
	ui.Update(time.Second)
	ui.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	ui.PointerMove(x, y)
	w.view.ghost.ready = true
	if w.view.drag.candidate != nil {
		t.Fatal("reduced motion dropped the settle")
	}
	ui.Update(1200 * time.Millisecond)
	if w.view.drag.candidate == nil || w.view.motion != nil {
		t.Fatal("reduced motion should rearrange at once, without animating")
	}
	if w.view.ghost.shrink != 1 {
		ui.Update(1250 * time.Millisecond)
	}
	if w.view.ghost.shrink != 1 {
		t.Fatal("the card did not jump to compact")
	}
	ui.KeyDown(KeyEscape, false)
	if w.view.flight != nil {
		t.Fatal("reduced motion flew the card back")
	}
}

func TestDockTabCloseIsOptional(t *testing.T) {
	w, ui := mountedDockFixture(t)
	close := ui.byID[w.PanelTabID("editor")+"::tabx"]
	if close == nil || !close.Hidden {
		t.Fatal("tabs have a close button by default")
	}
	w.SetTabClose(true)
	if close.Hidden {
		t.Fatal("SetTabClose did not show the button")
	}
	if protected := ui.byID[w.PanelTabID("files")+"::tabx"]; protected != nil && !protected.Hidden {
		t.Fatal("an unclosable tab shows a close button")
	}
	w.SetTabClose(false)
	if !close.Hidden {
		t.Fatal("SetTabClose did not hide the button")
	}
}

func TestDockKeyboardMovesAndResizesAFloat(t *testing.T) {
	w, ui := mountedDockFixture(t)
	if err := w.FloatGroup("terminal", Rect{X: .2, Y: .2, W: .3, H: .3}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus(w.PanelTabID("console")); err != nil {
		t.Fatal(err)
	}
	if err := ui.KeyDownWithModifiers(KeyRight, Modifiers{Alt: true}); err != nil {
		t.Fatal(err)
	}
	if b := w.layout.Floating[0].Bounds; b.X <= .2 || b.W != .3 {
		t.Fatalf("Alt+Right did not move the float: %+v", b)
	}
	if err := ui.KeyDownWithModifiers(KeyDown, Modifiers{Alt: true, Shift: true}); err != nil {
		t.Fatal(err)
	}
	if b := w.layout.Floating[0].Bounds; b.H <= .3 {
		t.Fatalf("Alt+Shift+Down did not resize the float: %+v", b)
	}
}

func TestDockHeaderMenuFromKeyboardAndSecondaryButton(t *testing.T) {
	w, ui := mountedDockFixture(t)
	if err := ui.Focus(w.PanelTabID("editor")); err != nil {
		t.Fatal(err)
	}
	if err := ui.KeyDownWithModifiers(KeyF10, Modifiers{Shift: true}); err != nil {
		t.Fatal(err)
	}
	if ui.selectMenu == nil {
		t.Fatal("Shift+F10 on a tab opened nothing")
	}
	ui.CloseSelect()
	tab := ui.worldBounds(ui.byID[w.PanelTabID("preview")])
	ui.SecondaryPointerDown(tab.X+tab.W/2, tab.Y+tab.H/2)
	if ui.selectMenu == nil {
		t.Fatal("the secondary button on a tab opened nothing")
	}
	if dockGroup(&w.layout, "documents").Active != "preview" {
		t.Fatal("the menu does not belong to the tab that was clicked")
	}
	ui.CloseSelect()
	body := ui.worldBounds(ui.byID["editor-text"])
	ui.SecondaryPointerDown(body.X+4, body.Y+4)
	if ui.selectMenu != nil {
		t.Fatal("content answered with the header menu")
	}
}

func TestPartialChromeDrawsWithTheBuiltInRest(t *testing.T) {
	w := dockFixture(t)
	ui := NewUI()
	if err := w.Mount(ui, DockMountOptions{ID: "dock", Chrome: &DockChrome{TabBarHeight: 38}, Flex: FlexStyle{Width: Px(800), Height: Px(600)}}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	r, _ := gpuRoutingRenderer(t, 800, 600, 1, NeutralLight())
	ui.DrawPrepared(r)
}

func TestEveryDockGetsShapedTabs(t *testing.T) {
	if chrome := dockChrome(NewUI(), DockMountOptions{}); chrome == nil || chrome.Tab == nil || chrome.TabBar == nil {
		t.Fatal("a bare dock fell back to plain tabs")
	}
}

func TestTheMenuSitsLevelWithTheTabs(t *testing.T) {
	for _, chrome := range []*DockChrome{{TabBarHeight: 38}, workspaceChrome()} {
		w := dockFixture(t)
		ui := NewUI()
		if err := w.Mount(ui, DockMountOptions{ID: "dock", Chrome: chrome, Flex: FlexStyle{Width: Px(800), Height: Px(600)}}); err != nil {
			t.Fatal(err)
		}
		if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
			t.Fatal(err)
		}
		menu := ui.worldBounds(ui.byID[w.view.controlID("documents", "menu")])
		tab := ui.worldBounds(w.view.panels["editor"].trigger)
		tab.Y, tab.H = tab.Y+chrome.TabTop, tab.H-chrome.TabTop // as the tab is drawn
		if middle, level := menu.Y+menu.H/2, tab.Y+tab.H/2; math.Abs(middle-level) > .5 {
			t.Fatalf("strip %v: the menu's middle is at %.1f and the drawn tab's at %.1f", chrome.TabBarHeight, middle, level)
		}
	}
}

func TestThePanelMenuOpensUnderItsButton(t *testing.T) {
	w, ui := mountedDockFixture(t)
	button := ui.byID[w.view.controlID("documents", "menu")]
	if err := w.OpenPanelMenu("editor", button.ID); err != nil {
		t.Fatal(err)
	}
	anchor, menu := ui.screenBounds(button), ui.selectBounds(ui.byID[w.view.tabMenuID()])
	// The button is at the strip's end: the menu ends where it does, below it.
	if math.Abs(menu.X+menu.W-anchor.X-anchor.W) > .5 || menu.Y < anchor.Y+anchor.H {
		t.Fatalf("the menu is at %v under a button at %v: it should end at the button's right edge, below it", menu, anchor)
	}
}
