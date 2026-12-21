package fluidui

import (
	"encoding/json"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"
)

var autoHideView = Rect{W: 1200, H: 800}

// hideClock drives Update, which takes the time since the start.
type hideClock struct {
	ui  *UI
	now time.Duration
}

func (c *hideClock) wait(d time.Duration) bool {
	end := c.now + d
	changed := false
	for c.now < end {
		c.now = min(end, c.now+8*time.Millisecond)
		changed = c.ui.Update(c.now) || changed
	}
	return changed
}

func hiddenDock(t *testing.T, panels ...string) (*DockWorkspace, *UI, *hideClock) {
	t.Helper()
	w, ui := mountedDockFixture(t)
	w.AnimationDuration = 180 * time.Millisecond
	for _, panel := range panels {
		if err := w.SetAutoHide(panel, true); err != nil {
			t.Fatal(err)
		}
	}
	clock := &hideClock{ui: ui}
	ui.PointerMove(600, 200)
	clock.wait(time.Second) // what SetAutoHide left out goes away
	return w, ui, clock
}

func shownOf(w *DockWorkspace, id string) float64 { return w.view.revealShown(id) }

func stripPoint(w *DockWorkspace, ui *UI, id string) (float64, float64) {
	b := ui.worldBounds(w.view.strips[id])
	return b.X + b.W/2, b.Y + b.H/2
}

func TestAutoHideGivesTheSplitsSpaceToNeighbours(t *testing.T) {
	w := dockFixture(t)
	before, _ := w.Geometry(autoHideView)
	if err := w.SetAutoHide("files", true); err != nil {
		t.Fatal(err)
	}
	if err := w.SetAutoHide("console", true); err != nil {
		t.Fatal(err)
	}
	g, err := w.Geometry(autoHideView)
	if err != nil {
		t.Fatal(err)
	}
	if b := g.Nodes["tools"]; b.W != dockStripSize || b.H != 800 || b.X != 0 {
		t.Fatalf("left panel is not a thin vertical strip: %+v", b)
	}
	if b := g.Nodes["terminal"]; b.H != dockStripSize || b.Y+b.H != 800 {
		t.Fatalf("bottom panel is not a thin horizontal strip: %+v", b)
	}
	if b := g.Nodes["documents"]; b.X != dockStripSize+dockDividerSize || b.X+b.W != 1200 || b.H != 800-dockStripSize-dockDividerSize {
		t.Fatalf("neighbour did not take the space: %+v", b)
	}
	if g.Strips["tools"].Edge != DockLeft || g.Strips["terminal"].Edge != DockBottom {
		t.Fatalf("strips: %+v", g.Strips)
	}
	if len(g.Dividers) != 0 {
		t.Fatalf("a strip kept a divider: %+v", g.Dividers)
	}
	if got, want := g.Strips["tools"].Panel, before.Nodes["tools"]; got.W != want.W || got.X != 0 {
		t.Fatalf("panel lost its size: %+v, was %+v", got, want)
	}
	if got, want := g.Strips["terminal"].Panel.H, before.Nodes["terminal"].H; got != want {
		t.Fatalf("panel lost its size: %v, was %v", got, want)
	}
	if got := g.Strips["terminal"].Panel; got.Y+got.H != 800 {
		t.Fatalf("bottom panel does not come out of its edge: %+v", got)
	}
	if err := w.SetAutoHide("console", false); err != nil {
		t.Fatal(err)
	}
	if err := w.SetAutoHide("files", false); err != nil {
		t.Fatal(err)
	}
	after, _ := w.Geometry(autoHideView)
	for id, b := range before.Nodes {
		if after.Nodes[id] != b {
			t.Fatalf("turning it off did not restore %s: %+v, was %+v", id, after.Nodes[id], b)
		}
	}
}

func TestAutoHideKeepsPixelSizedSplitsAndRightEdge(t *testing.T) {
	w, err := NewDockWorkspace([]DockPanel{{ID: "a"}, {ID: "b"}, {ID: "c"}}, DockLayout{Version: 1, Root: &DockNode{ID: "root", Axis: DockHorizontal, Ratio: .2, FirstSize: 240,
		First: &DockNode{ID: "left", Tabs: []string{"a"}, Active: "a"},
		Second: &DockNode{ID: "rest", Axis: DockHorizontal, Ratio: .7, SecondSize: 300,
			First: &DockNode{ID: "middle", Tabs: []string{"b"}, Active: "b"}, Second: &DockNode{ID: "right", Tabs: []string{"c"}, Active: "c", AutoHide: true}}}})
	if err != nil {
		t.Fatal(err)
	}
	g, _ := w.Geometry(autoHideView)
	strip := g.Nodes["right"]
	if strip.W != dockStripSize || strip.X+strip.W != 1200 {
		t.Fatalf("right strip: %+v", strip)
	}
	panel := g.Strips["right"].Panel
	if g.Strips["right"].Edge != DockRight || panel.W != 300 || panel.X+panel.W != 1200 {
		t.Fatalf("right panel: %+v", g.Strips["right"])
	}
	if g.Nodes["left"].W != 240 {
		t.Fatalf("the other side moved: %+v", g.Nodes["left"])
	}
}

func TestAutoHideWholeColumnFoldsToOneStrip(t *testing.T) {
	w, err := NewDockWorkspace([]DockPanel{{ID: "a"}, {ID: "b"}, {ID: "c"}}, DockLayout{Version: 1, Root: &DockNode{ID: "root", Axis: DockHorizontal, Ratio: .25,
		First: &DockNode{ID: "column", Axis: DockVertical, Ratio: .5,
			First: &DockNode{ID: "top", Tabs: []string{"a"}, Active: "a", AutoHide: true}, Second: &DockNode{ID: "bottom", Tabs: []string{"b"}, Active: "b", AutoHide: true}},
		Second: &DockNode{ID: "main", Tabs: []string{"c"}, Active: "c"}}})
	if err != nil {
		t.Fatal(err)
	}
	g, _ := w.Geometry(autoHideView)
	top, bottom := g.Nodes["top"], g.Nodes["bottom"]
	if top.W != dockStripSize || bottom.W != dockStripSize || top.H+bottom.H != 800-dockDividerSize {
		t.Fatalf("column did not fold: %+v %+v", top, bottom)
	}
	if g.Strips["top"].Edge != DockLeft || g.Strips["bottom"].Edge != DockLeft || g.Strips["top"].split != "root" {
		t.Fatalf("strips: %+v", g.Strips)
	}
	if want := 800 - dockDividerSize; g.Strips["top"].Panel.W <= dockStripSize || top.H+bottom.H != want {
		t.Fatalf("panel: %+v", g.Strips["top"])
	}
	if m := g.Nodes["main"]; m.X != dockStripSize+dockDividerSize || m.X+m.W != 1200 {
		t.Fatalf("main did not take the column: %+v", m)
	}
}

func TestAutoHideEveryPanelLeavesEveryStripReachable(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files", "editor", "console")
	g, err := w.Geometry(autoHideView)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Strips) != 3 {
		t.Fatalf("strips: %+v", g.Strips)
	}
	for id := range g.Strips {
		b := g.Nodes[id]
		if b.W <= 0 || b.H <= 0 || !autoHideView.Contains(b.X, b.Y) || min(b.W, b.H) != dockStripSize {
			t.Fatalf("strip %s: %+v", id, b)
		}
		ui.PointerMove(stripPoint(w, ui, id))
		clock.wait(400 * time.Millisecond)
		if shownOf(w, id) != 1 {
			t.Fatalf("strip %s did not bring its panel out", id)
		}
		// Somewhere in the empty middle that this panel does not reach.
		away := 1000.
		if g.Strips[id].Panel.X > 100 {
			away = 60
		}
		ui.PointerMove(away, 400)
		clock.wait(time.Second)
		if shownOf(w, id) != 0 {
			t.Fatalf("panel %s stayed out", id)
		}
	}
}

func TestAutoHideLoneGroupKeepsItsPlace(t *testing.T) {
	w, err := NewDockWorkspace([]DockPanel{{ID: "a"}}, DockLayout{Version: 1, Root: &DockNode{ID: "only", Tabs: []string{"a"}, Active: "a", AutoHide: true}})
	if err != nil {
		t.Fatal(err)
	}
	g, _ := w.Geometry(autoHideView)
	if g.Nodes["only"] != autoHideView || len(g.Strips) != 0 {
		t.Fatalf("lone group folded: %+v", g)
	}
}

func TestAutoHideMaximizedGroupIsWhole(t *testing.T) {
	w, _, _ := hiddenDock(t, "files")
	if err := w.ToggleMaximize("tools"); err != nil {
		t.Fatal(err)
	}
	g, _ := w.Geometry(autoHideView)
	if g.Nodes["tools"] != autoHideView || len(g.Strips) != 0 {
		t.Fatalf("maximised group folded: %+v", g)
	}
	if err := w.ToggleMaximize("tools"); err != nil {
		t.Fatal(err)
	}
	g, _ = w.Geometry(autoHideView)
	if _, folded := g.Strips["tools"]; !folded {
		t.Fatal("group lost auto-hide through maximise")
	}
}

func TestAutoHideContentKeepsItsSizeAtRest(t *testing.T) {
	w := dockFixture(t)
	view := Rect{W: 1200, H: 800}
	before, _ := w.ContentBounds("files", view)
	if err := w.SetAutoHide("files", true); err != nil {
		t.Fatal(err)
	}
	after, _ := w.ContentBounds("files", view)
	if before != after {
		t.Fatalf("content would be laid out again: %+v, was %+v", after, before)
	}
}

func TestAutoHideHoverIntent(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	before := w.view.groups["documents"].Bounds
	ui.PointerMove(stripPoint(w, ui, "tools"))
	if !clock.wait(100 * time.Millisecond) {
		t.Fatal("the intent timer asked for no frames, so it would never run")
	}
	if shownOf(w, "tools") != 0 {
		t.Fatal("a pointer passing by opened the panel")
	}
	ui.PointerMove(600, 200)
	clock.wait(200 * time.Millisecond)
	if shownOf(w, "tools") != 0 {
		t.Fatal("a pointer that left opened the panel")
	}
	ui.PointerMove(stripPoint(w, ui, "tools"))
	clock.wait(120 * time.Millisecond)
	if shownOf(w, "tools") != 0 {
		t.Fatal("leaving did not reset the intent")
	}
	clock.wait(100 * time.Millisecond)
	if shownOf(w, "tools") <= 0 {
		t.Fatal("resting on the strip did not open the panel")
	}
	clock.wait(300 * time.Millisecond)
	if shownOf(w, "tools") != 1 {
		t.Fatal("panel did not finish coming out")
	}
	if w.view.groups["documents"].Bounds != before {
		t.Fatal("coming out reflowed a neighbour")
	}
}

func TestAutoHideIsPresentationOnly(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	events := 0
	w.OnEvent = func(DockEvent) { events++ }
	revision := w.revision
	saved, _ := w.SaveJSON()
	ui.PointerMove(stripPoint(w, ui, "tools"))
	clock.wait(500 * time.Millisecond)
	ui.PointerMove(600, 200)
	clock.wait(time.Second)
	after, _ := w.SaveJSON()
	if events != 0 || w.revision != revision || string(saved) != string(after) {
		t.Fatalf("hovering changed the layout: %d events", events)
	}
	if clock.wait(time.Second) {
		t.Fatal("a workspace at rest kept asking for frames")
	}
}

func TestAutoHideGraceDoesNotFlicker(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	ui.PointerMove(stripPoint(w, ui, "tools"))
	clock.wait(500 * time.Millisecond)
	inside := w.view.placed.Strips["tools"].Panel
	ui.PointerMove(inside.X+inside.W/2, 300)
	clock.wait(time.Second)
	if shownOf(w, "tools") != 1 {
		t.Fatal("panel left with the pointer in it")
	}
	ui.PointerMove(inside.X+inside.W+dockRevealSlack-1, 300)
	clock.wait(time.Second)
	if shownOf(w, "tools") != 1 {
		t.Fatal("the edge of the panel is not part of it")
	}
	ui.PointerMove(inside.X+inside.W+60, 300)
	clock.wait(200 * time.Millisecond)
	ui.PointerMove(inside.X+inside.W/2, 300)
	clock.wait(time.Second)
	if shownOf(w, "tools") != 1 {
		t.Fatal("returning inside the grace delay did not keep it out")
	}
	ui.PointerMove(inside.X+inside.W+60, 300)
	clock.wait(300 * time.Millisecond)
	if shownOf(w, "tools") != 1 {
		t.Fatal("panel left before its grace delay")
	}
	clock.wait(100 * time.Millisecond)
	if shownOf(w, "tools") >= 1 {
		t.Fatal("panel did not leave after its grace delay")
	}
	clock.wait(time.Second)
	if shownOf(w, "tools") != 0 {
		t.Fatal("panel did not finish leaving")
	}
}

func TestAutoHideSlideReversesWithoutJumping(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	ui.PointerMove(stripPoint(w, ui, "tools"))
	clock.wait(200 * time.Millisecond)
	ui.PointerMove(600, 400)
	clock.wait(390 * time.Millisecond)
	shown := shownOf(w, "tools")
	if shown <= 0 || shown >= 1 {
		t.Fatalf("not mid-slide: %v", shown)
	}
	ui.PointerMove(stripPoint(w, ui, "tools"))
	clock.wait(8 * time.Millisecond)
	if got := shownOf(w, "tools"); got < shown-.2 || got > shown+.2 {
		t.Fatalf("reversing jumped from %v to %v", shown, got)
	}
	clock.wait(time.Second)
	if shownOf(w, "tools") != 1 {
		t.Fatal("reversal did not finish")
	}
}

func TestAutoHideReducedMotionIsImmediate(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	ui.ReducedMotion = true
	ui.PointerMove(stripPoint(w, ui, "tools"))
	clock.wait(160 * time.Millisecond)
	if shownOf(w, "tools") != 1 {
		t.Fatalf("reduced motion slid: %v", shownOf(w, "tools"))
	}
}

func TestAutoHidePanelIsAboveNeighboursAndKeepsItsWidgets(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	root := w.view.groups["tools"]
	panel := w.view.placed.Strips["tools"].Panel
	if root.Bounds != panel {
		t.Fatalf("panel at rest moved: %+v", root.Bounds)
	}
	x, y := panel.X+panel.W-20, panel.Y+200
	if hit := ui.hit(x, y); hit != nil && ui.descendant(hit, root.ID) {
		t.Fatalf("panel at rest took input: %s", hit.ID)
	}
	ui.PointerMove(stripPoint(w, ui, "tools"))
	clock.wait(500 * time.Millisecond)
	if root.Bounds != panel {
		t.Fatalf("panel out is not at its place: %+v", root.Bounds)
	}
	if root.Flex.Order <= 0 {
		t.Fatal("panel out is not above its neighbours")
	}
	if tab := w.view.panels["files"].trigger; !ui.pointVisible(tab, 10, 10) {
		t.Fatal("panel out cannot be hit")
	}
}

// shadowGPU records each shadow with the clip it was drawn in.
type shadowGPU struct {
	*recordingGPU
	shadows []Rect
	clips   []Rect
}

func (g *shadowGPU) Shadow(b Rect, _, _ float64, _ color.Color) {
	g.shadows = append(g.shadows, b)
	clip := Rect{}
	if n := len(g.recordingGPU.clips); n > 0 {
		clip = g.recordingGPU.clips[n-1]
	}
	g.clips = append(g.clips, clip)
}

func (g *shadowGPU) shadowOf(b Rect) int { return slices.Index(g.shadows, b) }

func TestAutoHidePanelOutCastsAShadowOnItsNeighbours(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	draw := func() *shadowGPU {
		t.Helper()
		g := &shadowGPU{recordingGPU: &recordingGPU{width: 1200, height: 800, scale: 1}}
		r, err := newGPURenderer(1200, 800, 1, NeutralLight(), g)
		if err != nil {
			t.Fatal(err)
		}
		ui.DrawViewport(r, autoHideView)
		return g
	}
	panel := w.view.placed.Strips["tools"].Panel
	if g := draw(); g.shadowOf(panel) >= 0 {
		t.Fatalf("a panel at rest cast a shadow: %+v", g.shadows)
	}
	ui.PointerMove(stripPoint(w, ui, "tools"))
	clock.wait(500 * time.Millisecond)
	g := draw()
	at := g.shadowOf(panel)
	if at < 0 {
		t.Fatalf("no shadow on %+v: %+v", panel, g.shadows)
	}
	if clip := g.clips[at]; clip.X+clip.W < panel.X+panel.W+dockCardBlur {
		t.Fatalf("the clip cuts the shadow off the neighbours: %+v of %+v", clip, panel)
	}
}

func TestAutoHideStripIsDeadBehindAModal(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	dialog := idNewDialog("autohide-dialog", DialogProps{Title: "Hold on"})
	dialog.Widget.Dialog.StayOpen = true
	if err := ui.AddTree(dialog); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenOverlay("autohide-dialog"); err != nil {
		t.Fatal(err)
	}
	x, y := stripPoint(w, ui, "tools")
	ui.PointerMove(x, y)
	clock.wait(500 * time.Millisecond)
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	clock.wait(500 * time.Millisecond)
	if shownOf(w, "tools") != 0 {
		t.Fatal("a strip opened behind a modal")
	}
}

func TestAutoHideUndockingFromThePanelMakesAnOrdinaryFloat(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	ui.PointerMove(stripPoint(w, ui, "tools"))
	clock.wait(500 * time.Millisecond)
	if err := w.FloatGroup("tools", Rect{X: .3, Y: .2, W: .4, H: .5}); err != nil {
		t.Fatal(err)
	}
	clock.wait(time.Second)
	root := w.view.groups["tools"]
	if root.component.clipArea != nil || !w.view.strips["tools"].Hidden {
		t.Fatal("a float kept what it had as a strip")
	}
	b := ui.worldBounds(root)
	if b.W < 400 || !ui.pointVisible(w.view.panels["files"].trigger, b.X+10, b.Y+10) {
		t.Fatalf("float: %+v", b)
	}
	if err := w.Redock("files"); err != nil {
		t.Fatal(err)
	}
	clock.wait(time.Second)
	if g, _ := w.Geometry(autoHideView); g.Nodes["tools"].W != dockStripSize {
		t.Fatalf("redocked group is not a strip: %+v", g.Nodes["tools"])
	}
}

func TestAutoHideEdgeResizesWithoutMovingNeighbours(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	ui.PointerMove(stripPoint(w, ui, "tools"))
	clock.wait(500 * time.Millisecond)
	neighbour := w.view.groups["documents"].Bounds
	panel := w.view.placed.Strips["tools"].Panel
	edge := ui.byID[w.view.controlID("tools", "edge")]
	if edge.Hidden {
		t.Fatal("panel out has no edge to drag")
	}
	b := ui.worldBounds(edge)
	x, y := b.X+b.W/2, b.Y+b.H/2
	ui.PointerDown(x, y)
	ui.PointerMove(x+40, y)
	ui.PointerMove(x+80, y)
	ui.PointerUp(x+80, y)
	clock.wait(50 * time.Millisecond)
	if w.view.geometryDrag != nil {
		t.Fatal("edge drag did not end")
	}
	got := w.view.placed.Strips["tools"].Panel
	if got.W != panel.W+80 || got.X != panel.X {
		t.Fatalf("edge drag: %+v, was %+v", got, panel)
	}
	if w.view.groups["documents"].Bounds != neighbour {
		t.Fatal("resizing moved a neighbour")
	}
	if err := w.SetAutoHide("files", false); err != nil {
		t.Fatal(err)
	}
	g, _ := w.Geometry(autoHideView)
	if g.Nodes["tools"].W != panel.W+80 {
		t.Fatalf("the size did not stay: %+v", g.Nodes["tools"])
	}
}

func TestAutoHideEdgeResizeFromRightAndBottom(t *testing.T) {
	w, ui, clock := hiddenDock(t, "console")
	ui.PointerMove(stripPoint(w, ui, "terminal"))
	clock.wait(500 * time.Millisecond)
	panel := w.view.placed.Strips["terminal"].Panel
	b := ui.worldBounds(ui.byID[w.view.controlID("terminal", "edge")])
	x, y := b.X+b.W/2, b.Y+b.H/2
	ui.PointerDown(x, y)
	ui.PointerMove(x, y-30)
	ui.PointerMove(x, y-60)
	ui.PointerUp(x, y-60)
	clock.wait(50 * time.Millisecond)
	got := w.view.placed.Strips["terminal"].Panel
	if got.H != panel.H+60 || got.Y+got.H != panel.Y+panel.H {
		t.Fatalf("bottom panel edge drag: %+v, was %+v", got, panel)
	}
}

func TestAutoHideFocusBringsItOutAndEscapePutsItAway(t *testing.T) {
	w, ui, clock := hiddenDock(t, "editor")
	if err := ui.Focus("editor-text"); err != nil {
		t.Fatalf("a shortcut could not reach the panel: %v", err)
	}
	clock.wait(400 * time.Millisecond)
	if shownOf(w, "documents") != 1 {
		t.Fatal("focus did not bring the panel out")
	}
	ui.PointerMove(1100, 780)
	clock.wait(time.Second)
	if shownOf(w, "documents") != 1 {
		t.Fatal("panel left while a text field in it had focus")
	}
	ui.KeyDown(KeyEscape, false)
	clock.wait(400 * time.Millisecond)
	if shownOf(w, "documents") != 0 {
		t.Fatal("Escape did not put the panel away")
	}
	if focused := ui.byID[ui.focused]; focused != nil && ui.descendant(focused, w.view.groups["documents"].ID) {
		t.Fatalf("focus stayed in what went away: %s", ui.focused)
	}
}

func TestAutoHideTabReachesThePanel(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	trigger := w.view.panels["files"].trigger
	for range 40 {
		ui.KeyDown(KeyTab, false)
		if ui.focused == trigger.ID {
			break
		}
	}
	if ui.focused != trigger.ID {
		t.Fatalf("Tab never reached the panel: %s", ui.focused)
	}
	clock.wait(400 * time.Millisecond)
	if shownOf(w, "tools") != 1 {
		t.Fatal("tabbing in did not bring the panel out")
	}
	ui.KeyDown(KeyEscape, false)
	clock.wait(400 * time.Millisecond)
	if shownOf(w, "tools") != 0 {
		t.Fatal("Escape did not put it away")
	}
}

func TestAutoHideEscapeStaysAwayUntilThePointerLeaves(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	ui.PointerMove(stripPoint(w, ui, "tools"))
	clock.wait(500 * time.Millisecond)
	ui.KeyDown(KeyEscape, false)
	clock.wait(time.Second)
	if shownOf(w, "tools") != 0 {
		t.Fatal("Escape did not win over the pointer")
	}
	ui.PointerMove(600, 400)
	clock.wait(100 * time.Millisecond)
	ui.PointerMove(stripPoint(w, ui, "tools"))
	clock.wait(500 * time.Millisecond)
	if shownOf(w, "tools") != 1 {
		t.Fatal("the strip stopped working after Escape")
	}
}

func TestAutoHideStaysOutForAPanelMenu(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	dots := ui.worldBounds(ui.byID[w.view.controlID("tools", "dots")])
	x, y := dots.X+dots.W/2, dots.Y+dots.H/2
	ui.PointerMove(x, y)
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if ui.selectMenu == nil {
		t.Fatal("the dots did not open the menu")
	}
	clock.wait(50 * time.Millisecond)
	if shownOf(w, "tools") <= 0 {
		t.Fatal("pressing the dots waited for the intent delay")
	}
	ui.PointerMove(900, 500)
	clock.wait(time.Second)
	if shownOf(w, "tools") != 1 {
		t.Fatal("panel left with its menu open")
	}
	labels := []string{}
	for _, option := range ui.byID[w.view.tabMenuID()].Options {
		labels = append(labels, option.Label)
	}
	all := strings.Join(labels, ",")
	if !strings.Contains(all, "Auto-hide") || !strings.Contains(all, "Keep open") {
		t.Fatalf("menu: %s", all)
	}
	ui.CloseSelect()
	clock.wait(time.Second)
	if shownOf(w, "tools") != 0 {
		t.Fatal("panel stayed after its menu closed")
	}
}

func menuAction(t *testing.T, w *DockWorkspace, label string) func() error {
	t.Helper()
	for _, option := range w.view.ui.byID[w.view.tabMenuID()].Options {
		if option.Label == label {
			return w.view.windowMenuActions[option.Value]
		}
	}
	t.Fatalf("no %q in the menu", label)
	return nil
}

func TestAutoHideKeepOpenThroughTheMenu(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	w.view.stripMenu("tools")
	if err := menuAction(t, w, "Keep open")(); err != nil {
		t.Fatal(err)
	}
	ui.CloseSelect()
	ui.PointerMove(900, 500)
	clock.wait(2 * time.Second)
	if shownOf(w, "tools") != 1 {
		t.Fatal("Keep open did not keep it open")
	}
	ui.KeyDown(KeyEscape, false)
	clock.wait(time.Second)
	if shownOf(w, "tools") != 0 {
		t.Fatal("Escape did not end Keep open")
	}
}

func TestAutoHideTurnedOffThroughTheMenu(t *testing.T) {
	w, _, clock := hiddenDock(t, "files")
	w.view.stripMenu("tools")
	if err := menuAction(t, w, "Auto-hide")(); err != nil {
		t.Fatal(err)
	}
	clock.wait(time.Second)
	if w.AutoHide("files") {
		t.Fatal("still auto-hidden")
	}
	g, _ := w.Geometry(autoHideView)
	if w.view.groups["tools"].Bounds != g.Nodes["tools"] || !w.view.strips["tools"].Hidden {
		t.Fatalf("group did not return: %+v", w.view.groups["tools"].Bounds)
	}
	if w.view.groups["tools"].component.clipArea != nil {
		t.Fatal("group kept its clip")
	}
}

func TestAutoHideMenuOffersItOnlyWhereItMeansSomething(t *testing.T) {
	w, _ := mountedDockFixture(t)
	find := func(id string) *dockCommand {
		group := dockGroup(&w.layout, id)
		for _, command := range w.view.commands(group) {
			if command.action.ID == DockActionAutoHide {
				return &command
			}
		}
		return nil
	}
	if command := find("tools"); command == nil || command.disabled {
		t.Fatal("a docked group has no Auto-hide")
	}
	if err := w.ToggleMaximize("tools"); err != nil {
		t.Fatal(err)
	}
	if command := find("tools"); command == nil || !command.disabled {
		t.Fatal("a maximised group offers Auto-hide")
	}
	if err := w.ToggleMaximize("tools"); err != nil {
		t.Fatal(err)
	}
	if err := w.Float("files", Rect{X: .1, Y: .1, W: .4, H: .4}); err != nil {
		t.Fatal(err)
	}
	if find(dockLocate(&w.layout, "files").ID) != nil {
		t.Fatal("a float offers Auto-hide")
	}
	w, err := NewDockWorkspace([]DockPanel{{ID: "a"}}, DockLayout{Version: 1, Root: &DockNode{ID: "only", Tabs: []string{"a"}, Active: "a"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Mount(NewUI(), DockMountOptions{ID: "lone"}); err != nil {
		t.Fatal(err)
	}
	if command := find("only"); command == nil || !command.disabled {
		t.Fatal("a group on its own has Auto-hide to press")
	}
}

func TestAutoHidePersists(t *testing.T) {
	w, _, _ := hiddenDock(t, "files")
	data, err := w.SaveJSON()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"autoHide": true`) {
		t.Fatalf("not saved: %s", data)
	}
	fresh := dockFixture(t)
	if err := fresh.RestoreJSON(data); err != nil {
		t.Fatal(err)
	}
	if !fresh.AutoHide("files") || fresh.AutoHide("console") {
		t.Fatal("not restored")
	}
}

func TestAutoHideOldLayoutsLoadUnchanged(t *testing.T) {
	old := `{"version":1,"root":{"id":"root","axis":"horizontal","ratio":0.25,"first":{"id":"tools","tabs":["files"],"active":"files"},"second":{"id":"work","axis":"vertical","ratio":0.7,"first":{"id":"documents","tabs":["editor","preview"],"active":"editor"},"second":{"id":"terminal","tabs":["console"],"active":"console"}}}}`
	w := dockFixture(t)
	if err := w.RestoreJSON([]byte(old)); err != nil {
		t.Fatal(err)
	}
	g, _ := w.Geometry(autoHideView)
	if len(g.Strips) != 0 || len(g.Dividers) != 2 {
		t.Fatalf("old layout changed: %+v", g)
	}
	saved, _ := json.Marshal(w.layout)
	if strings.Contains(string(saved), "autoHide") {
		t.Fatalf("off is written down: %s", saved)
	}
}

func TestAutoHideRejectedOnASplit(t *testing.T) {
	w := dockFixture(t)
	layout := w.Layout()
	layout.Root.AutoHide = true
	if err := w.RestoreLayout(layout); err == nil {
		t.Fatal("a split took auto-hide")
	}
}

func TestAutoHideFollowsTheWholeGroupOnly(t *testing.T) {
	w := dockFixture(t)
	if err := w.SetAutoHide("editor", true); err != nil {
		t.Fatal(err)
	}
	if !w.AutoHide("preview") {
		t.Fatal("auto-hide is not the group's")
	}
	if err := w.Dock("preview", DockTarget{Node: "tools", Edge: DockBottom}); err != nil {
		t.Fatal(err)
	}
	if w.AutoHide("preview") {
		t.Fatal("a tab that left took auto-hide with it")
	}
	if !w.AutoHide("editor") {
		t.Fatal("the group lost auto-hide")
	}
	if err := w.DockGroup("documents", DockTarget{Node: "tools", Edge: DockRight}); err != nil {
		t.Fatal(err)
	}
	if !w.AutoHide("editor") {
		t.Fatal("moving the whole group lost auto-hide")
	}
}

func TestAutoHideSurvivesFloatAndCloseRoundTrips(t *testing.T) {
	w := dockFixture(t)
	if err := w.SetAutoHide("console", true); err != nil {
		t.Fatal(err)
	}
	if err := w.FloatGroup("terminal", Rect{}); err != nil {
		t.Fatal(err)
	}
	g, _ := w.Geometry(autoHideView)
	if _, folded := g.Strips["terminal"]; folded {
		t.Fatal("a float folded")
	}
	if b := g.Nodes["terminal"]; b.W < dockFloatLeast {
		t.Fatalf("a float is a strip: %+v", b)
	}
	if err := w.Redock("console"); err != nil {
		t.Fatal(err)
	}
	if !w.AutoHide("console") {
		t.Fatal("redocking lost auto-hide")
	}
	if err := w.Close("console"); err != nil {
		t.Fatal(err)
	}
	if err := w.Reopen("console"); err != nil {
		t.Fatal(err)
	}
	if !w.AutoHide("console") {
		t.Fatal("reopening lost auto-hide")
	}
}

func TestAutoHideFloatingFromTheStripSizesFromThePanel(t *testing.T) {
	w := dockFixture(t)
	if err := w.SetAutoHide("files", true); err != nil {
		t.Fatal(err)
	}
	layout := w.Layout()
	bounds := w.freeFloatBounds(&layout, dockFind(layout.Root, "tools"))
	if bounds.W*1000 < dockFloatLeast-1 {
		t.Fatalf("float started from the strip: %+v", bounds)
	}
}

func TestAutoHideStripAcceptsADropAsATab(t *testing.T) {
	w := dockFixture(t)
	if err := w.SetAutoHide("files", true); err != nil {
		t.Fatal(err)
	}
	g, _ := w.Geometry(autoHideView)
	b := g.Nodes["tools"]
	for _, x := range []float64{b.X + 2, b.X + b.W/2, b.X + b.W - 2} {
		target, _, valid := w.DropTarget(autoHideView, x, 400)
		if !valid || target.Node != "tools" || target.Edge != DockCenter {
			t.Fatalf("drop on a strip at %v: %+v %v", x, target, valid)
		}
	}
}

func TestAutoHideDragToTheStripJoinsTheGroup(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	source := ui.worldBounds(w.view.panels["console"].trigger)
	x, y := source.X+source.W/2, source.Y+source.H/2
	ui.PointerDown(x, y)
	sx, sy := stripPoint(w, ui, "tools")
	ui.PointerMove(x-40, y-40)
	ui.PointerMove(sx, sy)
	clock.wait(50 * time.Millisecond)
	ui.PointerUp(sx, sy)
	clock.wait(time.Second)
	if group := dockLocate(&w.layout, "console"); group == nil || group.ID != "tools" {
		t.Fatalf("console is in %+v", group)
	}
	if !w.AutoHide("console") {
		t.Fatal("what joined a hidden group is not hidden with it")
	}
}

func TestAutoHideDragRestingOnTheStripBringsThePanelOut(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	source := ui.worldBounds(w.view.panels["console"].trigger)
	x, y := source.X+source.W/2, source.Y+source.H/2
	ui.PointerMove(x, y)
	ui.PointerDown(x, y)
	sx, sy := stripPoint(w, ui, "tools")
	ui.PointerMove(x-40, y-40)
	ui.PointerMove(sx, sy)
	clock.wait(500 * time.Millisecond)
	if shownOf(w, "tools") != 1 {
		t.Fatal("the strip did not open for a drag resting on it")
	}
	panel := w.view.placed.Strips["tools"].Panel
	ui.PointerMove(panel.X+panel.W/2, 400)
	clock.wait(400 * time.Millisecond)
	ui.PointerUp(panel.X+panel.W/2, 400)
	clock.wait(time.Second)
	if group := dockLocate(&w.layout, "console"); group == nil || group.ID != "tools" {
		t.Fatalf("console is in %+v", group)
	}
}

func TestAutoHideStaysOutWhileDraggingFromIt(t *testing.T) {
	w, ui, clock := hiddenDock(t, "editor")
	ui.PointerMove(stripPoint(w, ui, "documents"))
	clock.wait(500 * time.Millisecond)
	trigger := w.view.panels["preview"].trigger
	b := ui.worldBounds(trigger)
	x, y := b.X+b.W/2, b.Y+b.H/2
	ui.PointerMove(x, y)
	ui.PointerDown(x, y)
	ui.PointerMove(x+30, y+60)
	ui.PointerMove(600, 700)
	clock.wait(time.Second)
	if w.view.drag == nil {
		t.Fatal("no drag under way")
	}
	if shownOf(w, "documents") != 1 {
		t.Fatal("panel left during a drag from it")
	}
	ui.KeyDown(KeyEscape, false)
	if w.view.drag != nil {
		t.Fatal("Escape did not cancel the drag")
	}
	clock.wait(time.Second)
	if shownOf(w, "documents") != 0 {
		t.Fatal("panel stayed after the drag")
	}
}

func TestAutoHideDropBackOnItsOwnPanelMovesNothing(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	ui.PointerMove(stripPoint(w, ui, "tools"))
	clock.wait(500 * time.Millisecond)
	before := w.Layout()
	panel := w.view.placed.Strips["tools"].Panel
	b := ui.worldBounds(w.view.panels["files"].trigger)
	x, y := b.X+b.W/2, b.Y+b.H/2
	ui.PointerMove(x, y)
	ui.PointerDown(x, y)
	ui.PointerMove(x+20, y+80)
	ui.PointerMove(panel.X+panel.W/2, 400)
	clock.wait(300 * time.Millisecond)
	ui.PointerUp(panel.X+panel.W/2, 400)
	clock.wait(time.Second)
	if !dockSameTree(before.Root, w.layout.Root) {
		t.Fatal("a drop on its own panel went to what is under it")
	}
}

func dockSameTree(a, b *DockNode) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

func TestAutoHideDividerStaysOnNeighbours(t *testing.T) {
	w, _, _ := hiddenDock(t, "files")
	if handle := w.view.dividers["root"]; !handle.Hidden {
		t.Fatal("a strip shows a divider")
	}
	if handle := w.view.dividers["work"]; handle.Hidden {
		t.Fatal("neighbours lost their divider")
	}
	if err := w.ResizeSplit("work", .4); err != nil {
		t.Fatal(err)
	}
}

func TestAutoHideStackedStripsNeedNoRoom(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files", "console")
	ui.PointerMove(stripPoint(w, ui, "tools"))
	clock.wait(500 * time.Millisecond)
	ui.PointerMove(stripPoint(w, ui, "terminal"))
	clock.wait(500 * time.Millisecond)
	if shownOf(w, "terminal") != 1 {
		t.Fatal("second panel did not come out")
	}
	if shownOf(w, "tools") != 0 {
		t.Fatal("first panel stayed out beside the second")
	}
}

func TestAutoHideRevealForTheApplication(t *testing.T) {
	w, _, clock := hiddenDock(t, "files")
	if err := w.Reveal("files"); err != nil {
		t.Fatal(err)
	}
	clock.wait(time.Second)
	if shownOf(w, "tools") != 1 {
		t.Fatal("Reveal did not bring it out for long enough to see")
	}
	clock.wait(2 * time.Second)
	if shownOf(w, "tools") != 0 {
		t.Fatal("Reveal left it out")
	}
	if err := w.Reveal("editor"); err != nil {
		t.Fatalf("a panel showing anyway: %v", err)
	}
}

func TestAutoHideAccessibilityReachesHiddenContent(t *testing.T) {
	w, ui, _ := hiddenDock(t, "files")
	trigger := w.view.panels["files"].trigger
	if !ui.available(trigger) {
		t.Fatal("the panel is out of reach at rest")
	}
	if trigger.Accessibility == nil || !strings.Contains(trigger.Accessibility.Description, "Escape") {
		t.Fatalf("the tab does not say what happens: %+v", trigger.Accessibility)
	}
	if dots := ui.byID[w.view.controlID("tools", "dots")]; ui.tabStop(dots) {
		t.Fatal("the strip's dots repeat the header's in the tab order")
	}
}

func TestAutoHideSurvivesARestoreWithoutIt(t *testing.T) {
	w, ui, clock := hiddenDock(t, "files")
	ui.PointerMove(stripPoint(w, ui, "tools"))
	clock.wait(500 * time.Millisecond)
	layout := w.Layout()
	dockFind(layout.Root, "tools").AutoHide = false
	if err := w.RestoreLayout(layout); err != nil {
		t.Fatal(err)
	}
	clock.wait(time.Second)
	g, _ := w.Geometry(autoHideView)
	if w.view.groups["tools"].Bounds != g.Nodes["tools"] || w.view.groups["tools"].Flex.Order != 0 {
		t.Fatalf("group: %+v", w.view.groups["tools"].Bounds)
	}
}

func TestAutoHideStripNamesItsPanel(t *testing.T) {
	w, ui, _ := hiddenDock(t, "files")
	strip, dots := w.view.strips["tools"], ui.byID[w.view.controlID("tools", "dots")]
	if strip.Tooltip != "files" || dots.Tooltip != "files menu" {
		t.Fatalf("strip says %q and its menu %q", strip.Tooltip, dots.Tooltip)
	}
}
