package fluidui

import (
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestDockSplitGestureCommitCancelAndKeyboard(t *testing.T) {
	w, ui := mountedDockFixture(t)
	handle := w.view.dividers["root"]
	b := ui.worldBounds(handle)
	x, y := b.X+b.W/2, b.Y+b.H/2
	initial := w.Layout()
	ui.PointerDown(x, y)
	ui.PointerMove(x+100, y)
	if w.view.geometryDrag == nil || reflect.DeepEqual(w.view.geometryDrag.next, initial) {
		t.Fatal("divider did not stage geometry")
	}
	if !reflect.DeepEqual(w.Layout(), initial) {
		t.Fatal("drag mutated committed layout")
	}
	ui.CancelPointer()
	if w.view.geometryDrag != nil || !reflect.DeepEqual(w.Layout(), initial) {
		t.Fatal("focus loss did not cancel geometry")
	}
	ui.PointerDown(x, y)
	ui.PointerMove(x+100, y)
	ui.PointerUp(x+100, y)
	if w.layout.Root.Ratio <= initial.Root.Ratio {
		t.Fatal("release did not resize")
	}
	if err := ui.Focus(handle.ID); err != nil {
		t.Fatal(err)
	}
	ratio := w.layout.Root.Ratio
	ui.KeyDown(KeyLeft, false)
	if w.layout.Root.Ratio >= ratio {
		t.Fatal("keyboard did not resize split")
	}
}

func TestDockFloatMoveResizeAndStaleGesture(t *testing.T) {
	w, ui := mountedDockFixture(t)
	if err := w.Float("editor", Rect{X: .1, Y: .1, W: .5, H: .5}); err != nil {
		t.Fatal(err)
	}
	group := w.layout.Floating[0].Group.ID
	move := func(dx, dy float64) {
		t.Helper()
		list := ui.worldBounds(ui.byID[w.view.groups[group].ID+"::list"])
		x, y := list.X+list.W/2, list.Y+list.H/2
		ui.PointerDown(x, y)
		ui.PointerMove(x+dx, y+dy)
		if w.view.drag == nil || !w.view.ghost.floating {
			t.Fatal("a floating header did not start moving the float")
		}
		ui.PointerUp(x+dx, y+dy)
	}
	gesture := func(kind string, dx, dy float64, finish bool) {
		t.Helper()
		b := ui.worldBounds(ui.byID[w.view.controlID(group, kind)])
		x, y := b.X+b.W/2, b.Y+b.H/2
		ui.PointerDown(x, y)
		ui.PointerMove(x+dx, y+dy)
		if w.view.geometryDrag == nil {
			t.Fatalf("%s gesture did not start", kind)
		}
		if finish {
			ui.PointerUp(x+dx, y+dy)
		}
	}
	move(60, 40)
	b := w.layout.Floating[0].Bounds
	if b.X <= .1 || b.Y <= .1 {
		t.Fatalf("float did not move: %+v", b)
	}
	gesture("resize", 50, 30, true)
	after := w.layout.Floating[0].Bounds
	if after.W <= b.W || after.H <= b.H {
		t.Fatalf("float did not resize: %+v", after)
	}
	gesture("resize:w", 10, 0, true)
	left := w.layout.Floating[0].Bounds
	if left.X <= after.X || left.W >= after.W || left.X+left.W != after.X+after.W {
		t.Fatalf("left edge did not hold the right edge still: %+v", left)
	}
	gesture("resize", 20, 20, false)
	if err := w.ResizeSplit("root", .4); err != nil {
		t.Fatal(err)
	}
	ui.PointerMove(400, 400)
	if ui.drag != nil || w.view.geometryDrag != nil {
		t.Fatal("concurrent model change retained stale gesture")
	}
	if w.layout.Floating[0].Bounds != left {
		t.Fatal("stale drag overwrote floating bounds")
	}
}

func TestDockWorkspaceKeyboardZoomAndStepOut(t *testing.T) {
	w, ui := mountedDockFixture(t)
	if err := ui.Focus("editor-text"); err != nil {
		t.Fatal(err)
	}
	if err := ui.KeyDownWithModifiers(KeyEnter, Modifiers{Control: true, Shift: true}); err != nil {
		t.Fatal(err)
	}
	if w.layout.Frame != "documents" {
		t.Fatal("shortcut did not frame focused group")
	}
	ui.KeyDown(KeyEscape, false)
	if w.layout.Frame != "work" {
		t.Fatal("Escape did not widen to parent split")
	}
}

func TestDockNestedWorkspaceRetainsIndependentFrameAndContent(t *testing.T) {
	ui := NewUI()
	outer, err := NewDockWorkspace([]DockPanel{{ID: "nested", Content: idFlexRow("nested-host").Grow(1).Fluid().Height(Percent(100))}, {ID: "other"}}, DockLayout{Version: 1, Root: &DockNode{ID: "outer-group", Tabs: []string{"nested", "other"}, Active: "nested"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := outer.Mount(ui, DockMountOptions{ID: "outer"}); err != nil {
		t.Fatal(err)
	}
	inner := dockFixture(t)
	if err := inner.Mount(ui, DockMountOptions{ID: "inner", Parent: "nested-host", Flex: FlexStyle{Grow: 1, Width: Percent(100), Height: Percent(100)}}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 1100, H: 800}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus("editor-text"); err != nil {
		t.Fatal(err)
	}
	ui.TextInput(" nested")
	editor := ui.byID["editor-text"]
	if err := ui.KeyDownWithModifiers(KeyEnter, Modifiers{Control: true, Shift: true}); err != nil {
		t.Fatal(err)
	}
	if inner.layout.Frame != "documents" || outer.layout.Frame != "" {
		t.Fatal("inner maximise changed outer navigation")
	}
	if err := outer.Float("nested", Rect{X: .2, Y: .15, W: .7, H: .7}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	if inner.layout.Frame != "documents" || ui.byID["editor-text"] != editor || editor.Text != "retained nested" {
		t.Fatal("moving nested workspace lost state")
	}
	if err := outer.Hide("nested"); err != nil {
		t.Fatal(err)
	}
	if ui.available(editor) {
		t.Fatal("hidden nested content remained interactive")
	}
	if err := outer.Reopen("nested"); err != nil {
		t.Fatal(err)
	}
	if !ui.available(editor) {
		t.Fatal("reopened nested content unavailable")
	}
}

func TestDockNarrowGroupClipsPointerAndPreservesRatios(t *testing.T) {
	w, ui := mountedDockFixture(t)
	before := w.layout.Root.Ratio
	if err := ui.Layout(Rect{W: 180, H: 180}); err != nil {
		t.Fatal(err)
	}
	group := w.view.groups["tools"]
	b := ui.worldBounds(group)
	trigger := w.view.panels["files"].trigger
	if ui.pointVisible(trigger, b.X+b.W+1, b.Y+10) {
		t.Fatal("tab can hit outside its narrow group")
	}
	if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	if w.layout.Root.Ratio != before {
		t.Fatal("narrow resize overwrote saved ratio")
	}
}

func TestDockReorderedTabsKeyboardUsesVisibleOrder(t *testing.T) {
	w, ui := mountedDockFixture(t)
	if err := w.Dock("editor", DockTarget{Node: "documents", Index: 1}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus(w.view.panels["editor"].trigger.ID); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyHome, false)
	if dockFind(w.layout.Root, "documents").Active != "preview" {
		t.Fatal("Home followed registration order after tab reorder")
	}
	ui.KeyDown(KeyEnd, false)
	if dockFind(w.layout.Root, "documents").Active != "editor" {
		t.Fatal("End followed registration order after tab reorder")
	}
}

func TestDockFloatingMaximizeSurvivesCloseSaveAndReopen(t *testing.T) {
	w, ui := mountedDockFixture(t)
	initial := Rect{X: .2, Y: .15, W: .6, H: .65}
	if err := w.Float("editor", initial); err != nil {
		t.Fatal(err)
	}
	id := w.layout.Floating[0].Group.ID
	if err := w.ToggleMaximize(id); err != nil {
		t.Fatal(err)
	}
	if w.layout.Floating[0].Bounds != (Rect{W: 1, H: 1}) {
		t.Fatal("floating maximise did not fill workspace")
	}
	if err := w.Close("editor"); err != nil {
		t.Fatal(err)
	}
	data, err := w.SaveJSON()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.RestoreJSON(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Reopen("editor"); err != nil {
		t.Fatal(err)
	}
	if err := w.ToggleMaximize(w.layout.Floating[0].Group.ID); err != nil {
		t.Fatal(err)
	}
	if w.layout.Floating[0].Bounds != initial || !ui.available(ui.byID["editor-text"]) {
		t.Fatal("restore lost floating bounds or editor")
	}
}

func TestDockFocusCallbackCanMoveTheNewSelection(t *testing.T) {
	w, ui := mountedDockFixture(t)
	if err := ui.Focus("editor-text"); err != nil {
		t.Fatal(err)
	}
	ui.byID["editor-text"].OnEvent = func(e Event) {
		if e.Type == Blur {
			if err := w.Dock("preview", DockTarget{Node: "terminal", Index: -1}); err != nil {
				t.Error(err)
			}
		}
	}
	if err := w.Select("preview"); err != nil {
		t.Fatal(err)
	}
	if dockLocate(&w.layout, "preview").ID != "terminal" {
		t.Fatal("outer selection overwrote reentrant move")
	}
	if err := ui.Layout(Rect{W: 1000, H: 700}); err != nil {
		t.Fatal(err)
	}
	if w.view.groups["terminal"].Tabs.Value != "preview" {
		t.Fatal("view retained stale selection")
	}
}

func TestDockMaximizeActionTracksDockedAndFloatingState(t *testing.T) {
	w, _ := mountedDockFixture(t)
	check := func(group string, restored bool) {
		t.Helper()
		label := "Maximise"
		if restored {
			label = "Restore"
		}
		commands := w.view.commands(dockGroup(&w.layout, group))
		index := slices.IndexFunc(commands, func(c dockCommand) bool { return c.action.ID == DockActionMaximize })
		if index < 0 || commands[index].action.Label != label {
			t.Fatalf("maximise action does not match the layout: want %q in %+v", label, commands)
		}
	}
	for _, floating := range []bool{false, true} {
		group := "documents"
		if floating {
			if err := w.Float("editor", Rect{X: .1, Y: .1, W: .5, H: .5}); err != nil {
				t.Fatal(err)
			}
			group = w.layout.Floating[0].Group.ID
		}
		check(group, false)
		for _, maximized := range []bool{true, false} {
			if err := w.ToggleMaximize(group); err != nil {
				t.Fatal(err)
			}
			check(group, maximized)
		}
	}
}

func TestDockEmptyTitleBarDragsTheGroup(t *testing.T) {
	w, ui := mountedDockFixture(t)
	bar := ui.worldBounds(ui.byID[w.view.groups["documents"].ID+"::list"])
	x, y := bar.X+bar.W-48, bar.Y+bar.H/2 // past the last tab, before the menu at the strip's end
	ui.PointerDown(x, y)
	ui.PointerMove(x-40, y+60)
	if w.view.drag == nil || w.view.drag.group != "documents" {
		t.Fatal("empty title bar did not drag the whole group")
	}
	ui.CancelDrag()
}

// dockedScroller is a dock of two panels, the first a scroll area holding content placed
// by its size, as a panel's owner places it. Its divider is at the scroll area's edge.
func dockedScroller(t *testing.T, size func(view Rect) (float64, float64)) (*UI, *Widget, *Widget, float64, float64) {
	t.Helper()
	content := Element{Widget: &Widget{ID: "content", Kind: FlexKind, Bounds: Rect{W: 4, H: 4}, Flex: &FlexStyle{Position: Absolute, Left: Px(0), Top: Px(0), Width: Px(4), Height: Px(4)}}}
	scroller := Element{Widget: &Widget{ID: "scroller", Kind: ScrollAreaKind, Bounds: Rect{W: 4, H: 4}, Flex: &FlexStyle{Grow: 1, Width: Percent(100), MinHeight: Px(0)}}, Children: []Element{content}}
	w, err := NewDockWorkspace([]DockPanel{{ID: "a", Fill: true, Content: scroller}, {ID: "b"}}, DockLayout{Version: 1, Root: &DockNode{ID: "root", Axis: DockHorizontal, Ratio: .5,
		First:  &DockNode{ID: "left", Tabs: []string{"a"}, Active: "a"},
		Second: &DockNode{ID: "right", Tabs: []string{"b"}, Active: "b"}}})
	if err != nil {
		t.Fatal(err)
	}
	ui := NewUI()
	if err := w.Mount(ui, DockMountOptions{ID: "workspace"}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	host, placed := ui.byID["scroller"], ui.byID["content"]
	width, height := size(ui.scrollViewport(host))
	placed.Bounds.W, placed.Bounds.H = width, height
	placed.Flex.Width, placed.Flex.Height = Px(width), Px(height)
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	handle := ui.worldBounds(w.view.dividers["root"])
	return ui, host, placed, handle.X + handle.W/2, handle.Y + handle.H/2
}

// A divider sits at the edge of the panel beside it, where a drag of something being
// carried scrolls the panel to reach what is out of sight. A divider carries nothing:
// dragging it leaves the panel as it was.
func TestDraggingADividerScrollsNothing(t *testing.T) {
	ui, host, _, x, y := dockedScroller(t, func(Rect) (float64, float64) { return 3000, 3000 })
	ui.PointerDown(x, y)
	for i := 2; i <= 8; i++ {
		ui.PointerMove(x-float64(i*3), y)
		if ui.drag == nil || !ui.drag.active {
			t.Fatal("the divider is not being dragged")
		}
		ui.drag.lastScroll = ui.drag.lastScroll.Add(-time.Second)
		if host.ScrollX != 0 || host.ScrollY != 0 {
			t.Fatalf("after %d pixels the panel scrolled to %g,%g", i*3, host.ScrollX, host.ScrollY)
		}
	}
	ui.PointerUp(x-24, y)
	if host.ScrollX != 0 || host.ScrollY != 0 {
		t.Fatalf("the panel scrolled to %g,%g", host.ScrollX, host.ScrollY)
	}
}

// A panel moves with its divider before what is in it is sized again, so it overflows for
// the length of the drag. A scrollbar for that would come and go over content that fits.
func TestADividerDragShowsNoScrollbarForWhatFits(t *testing.T) {
	ui, host, placed, x, y := dockedScroller(t, func(view Rect) (float64, float64) { return view.W, view.H })
	if _, _, shown := ui.scrollBar(host, true); shown {
		t.Fatal("a bar before the drag")
	}
	ui.PointerDown(x, y)
	ui.PointerMove(x-80, y)
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	if ui.scrollLimits(host).X <= 0 {
		t.Fatalf("the content does not overflow the panel: %v in %v", placed.Bounds, ui.scrollViewport(host))
	}
	if _, _, shown := ui.scrollBar(host, true); shown {
		t.Fatal("a bar for an overflow that only lasts as long as the drag")
	}
	ui.PointerUp(x-80, y)
	if ui.heldScrollbars != nil {
		t.Fatal("the bars are still held")
	}
	if _, _, shown := ui.scrollBar(host, true); !shown {
		t.Fatal("content left too wide for its panel has a bar once the drag is over")
	}
}

func TestADividerDragKeepsABarThatWasThere(t *testing.T) {
	ui, host, _, x, y := dockedScroller(t, func(view Rect) (float64, float64) { return view.W, 3000 })
	if _, _, shown := ui.scrollBar(host, false); !shown {
		t.Fatal("no bar before the drag")
	}
	ui.PointerDown(x, y)
	ui.PointerMove(x-80, y)
	if _, _, shown := ui.scrollBar(host, false); !shown {
		t.Fatal("the drag took away a bar the content needs")
	}
	ui.CancelPointer()
	if ui.heldScrollbars != nil {
		t.Fatal("the bars are still held after a cancelled drag")
	}
}

func TestADividerShowsWhichWayItMoves(t *testing.T) {
	w := recoveryDockFixture(t)
	ui := NewUI()
	if err := w.Mount(ui, DockMountOptions{ID: "workspace"}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	if len(w.view.dividers) == 0 {
		t.Fatal("no dividers")
	}
	for _, handle := range w.view.dividers {
		if handle.Hidden {
			continue
		}
		b := ui.worldBounds(handle)
		want := CursorEWResize
		if b.W > b.H {
			want = CursorNSResize
		}
		ui.PointerMove(b.X+b.W/2, b.Y+b.H/2)
		if got := ui.Cursor(); got != want {
			t.Fatalf("over %+v the cursor is %v, not %v", b, got, want)
		}
		ui.PointerDown(b.X+b.W/2, b.Y+b.H/2)
		ui.PointerMove(b.X+b.W/2+12, b.Y+b.H/2+12)
		if got := ui.Cursor(); got != want {
			t.Fatalf("dragging, the cursor is %v, not %v", got, want)
		}
		ui.PointerUp(b.X+b.W/2+12, b.Y+b.H/2+12)
		break
	}
}

func TestATabDroppedAtTheWindowsEdgeStaysInItsStrip(t *testing.T) {
	w := recoveryDockFixture(t)
	bounds := Rect{W: 800, H: 600}
	g, err := w.Geometry(bounds)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Groups) == 0 {
		t.Fatal("no groups")
	}
	var left Rect
	for _, id := range g.Groups {
		if b := g.Nodes[id]; b.X == bounds.X {
			left = b
		}
	}
	target, _, valid := w.DropTarget(bounds, left.X+2, left.Y+w.title()/2)
	if !valid || target.Edge != DockCenter {
		t.Fatalf("a drop on the first tab went to %+v", target)
	}
}

// TestDockMenuSitsAfterTheTabs: as in an IDE's tool window, a group's menu is at the
// end of its strip, and the tabs begin at its start.
func TestDockMenuSitsAfterTheTabs(t *testing.T) {
	w, ui := mountedDockFixture(t)
	for _, group := range dockGroups(w.layout) {
		if len(group.Tabs) == 0 {
			continue
		}
		bar := ui.worldBounds(ui.byID[w.view.groups[group.ID].ID+"::list"])
		menu := ui.worldBounds(ui.byID[w.view.controlID(group.ID, "menu")])
		last := ui.worldBounds(w.view.panels[group.Tabs[len(group.Tabs)-1]].trigger)
		if bar.X+bar.W-(menu.X+menu.W) > 6 || last.X+last.W > menu.X {
			t.Fatalf("group %s: strip %+v, menu %+v, last tab %+v", group.ID, bar, menu, last)
		}
	}
}
