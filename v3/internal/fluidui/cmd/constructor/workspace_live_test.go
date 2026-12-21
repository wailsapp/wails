package main

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Uses the real native event/render loop. This catches integration failures
// such as mounted but obscured controls which model-only docking tests miss.
func TestLiveConstructorWorkspace(t *testing.T) {
	app := launchConstructor(t)
	app.click(app.widget(app.inspect(), "design-hit:role"))
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "property:options:row:0:cell:0").ID != ""
	})
	app.typeInto(app.widget(state, "property:options:row:0:cell:0"), "Design systems")
	app.click(app.widget(app.inspect(), "property:options:row:0:down"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "property:options:row:1:cell:0").Text == "Design systems"
	})
	app.click(app.visibleInInspector(app.settled(), "property:options:add"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "property:options:row:3:cell:0").Focused
	})
	app.screenshot("list-editor.png")
	app.click(app.widget(app.inspect(), "editor:undo"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "property:options:row:3:cell:0").ID == ""
	})

	state = app.inspect()
	library := app.tab(state, "library")
	inspector := app.tab(state, "inspector")
	app.drag(library.Bounds, inspector.Bounds.X+inspector.Bounds.W/2, inspector.Bounds.Y+inspector.Bounds.H/2)
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "workspace::content:inspector").Hidden && !findConstructorWidget(s, "workspace::content:library").Hidden
	})
	app.screenshot("tabs-merged.png")
	app.click(app.tab(app.inspect(), "inspector"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return !findConstructorWidget(s, "workspace::content:inspector").Hidden
	})
	if got := app.widget(state, "property:options:row:1:cell:0").Text; got != "Design systems" {
		t.Fatalf("tab switch lost edited list: %q", got)
	}

	// Split the retained Library beneath the canvas by dragging to its edge.
	canvas := app.widget(state, "workspace::content:canvas")
	app.drag(app.tab(state, "library").Bounds, canvas.Bounds.X+canvas.Bounds.W/2, canvas.Bounds.Y+canvas.Bounds.H-18)
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
		a := findConstructorWidget(s, "workspace::content:canvas")
		b := findConstructorWidget(s, "workspace::content:library")
		return !b.Hidden && b.Bounds.Y >= a.Bounds.Y+a.Bounds.H && b.Bounds.H > 100
	})
	app.screenshot("nested-split.png")
	// The split animates, and the wait above passes partway through it.
	state = app.settled()
	before := app.widget(state, "workspace::content:library").Bounds
	header := app.tab(state, "library")
	app.click(header)
	app.click(header)
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		b := findConstructorWidget(s, "workspace::content:library").Bounds
		return b.W > before.W+100 && b.H > before.H+100
	})
	app.screenshot("workspace-zoom.png")
	app.input(automation.InputEvent{Type: "key", Key: "escape"})
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		b := findConstructorWidget(s, "workspace::content:library").Bounds
		return math.Abs(b.Y-before.Y) < 1 && math.Abs(b.H-before.H) < 1
	})
	app.click(app.widget(app.inspect(), "editor:more"))
	app.settled()
	app.input(automation.InputEvent{Type: "key", Key: "down"}, automation.InputEvent{Type: "key", Key: "down"}, automation.InputEvent{Type: "key", Key: "enter"})
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "workspace::content:library").Bounds.X < 20
	})
	app.screenshot("workspace-restored.png")
	t.Log("Native MCP verified list edit/reorder/add/undo, tab merge with retained values, edge split, group zoom and Escape restoration")
}

// tab finds a panel's tab, wherever the dock has put it.
func (a *constructorLive) tab(state []fluidui.WidgetInfo, panel string) fluidui.WidgetInfo {
	a.t.Helper()
	for _, w := range state {
		if strings.HasSuffix(w.ID, "::tab:"+panel) {
			if w.Bounds.W < 1 {
				return a.stripGrip(state, w)
			}
			return w
		}
	}
	a.t.Fatalf("no tab for %s", panel)
	return fluidui.WidgetInfo{}
}

// stripGrip stands in for the tab of a panel alone in its group that is named by a
// drop-down in its header, which has no tab to take hold of. A person takes hold of the
// empty strip beside the drop-down, which is what moves the group, so this is that part
// of the strip: from the end of the drop-down to the group's menu.
func (a *constructorLive) stripGrip(state []fluidui.WidgetInfo, tab fluidui.WidgetInfo) fluidui.WidgetInfo {
	a.t.Helper()
	group, panel, _ := strings.Cut(tab.ID, "::tab:")
	if !hasWidget(state, "panel-view:"+panel) {
		return tab // named by its own header, which the tests do not need the place of
	}
	view := a.widget(state, "panel-view:"+panel)
	menu := a.widget(state, group+"::menu")
	if menu.Bounds.X-(view.Bounds.X+view.Bounds.W) < 8 {
		a.t.Fatalf("no strip beside the %s header to take hold of", panel)
	}
	tab.Bounds = fluidui.Rect{X: view.Bounds.X + view.Bounds.W, Y: view.Bounds.Y, W: menu.Bounds.X - (view.Bounds.X + view.Bounds.W), H: view.Bounds.H}
	return tab
}

// headerControl finds a control in the header of the group holding a panel.
func (a *constructorLive) headerControl(state []fluidui.WidgetInfo, panel, kind string) fluidui.WidgetInfo {
	a.t.Helper()
	group, _, ok := strings.Cut(a.tab(state, panel).ID, "::tab:")
	if !ok {
		a.t.Fatalf("no group for %s", panel)
	}
	return a.widget(state, group+"::"+kind)
}

func (a *constructorLive) menuEntry(state []fluidui.WidgetInfo, label string) fluidui.WidgetInfo {
	a.t.Helper()
	for _, w := range state {
		if w.Kind == fluidui.MenuRowKind && strings.HasPrefix(w.Text, label) {
			return w
		}
	}
	a.t.Fatalf("no menu row %q", label)
	return fluidui.WidgetInfo{}
}

// TestLivePanelHeaders walks the header menu, a drag and a float through the real
// window, at the narrow width the panels have to work at.
func TestLivePanelHeaders(t *testing.T) {
	app := launchProject(t, t.TempDir()+"/constructor.json", "--width=1024", "--height=720")
	state := app.settled()
	app.screenshot("panels-rest.png")
	home := app.widget(state, "workspace::content:library").Bounds

	app.click(app.headerControl(state, "canvas", "menu"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
		for _, w := range s {
			if w.Kind == fluidui.MenuRowKind {
				return true
			}
		}
		return false
	})
	app.settled()
	app.screenshot("panels-menu.png")
	app.input(automation.InputEvent{Type: "key", Key: "escape"})
	app.settled()

	// Lift the Library, carry it over the Canvas and rest there, then cancel.
	state = app.inspect()
	from := app.tab(state, "library").Bounds
	canvas := app.widget(state, "workspace::content:canvas").Bounds
	sx, sy := from.X+from.W/2, from.Y+from.H/2
	cx, cy := canvas.X+canvas.W/2, canvas.Y+canvas.H/2
	app.input(automation.InputEvent{Type: "move", X: sx, Y: sy}, automation.InputEvent{Type: "down", X: sx, Y: sy}, automation.InputEvent{Type: "move", X: sx + 12, Y: sy + 12, DurationMS: 100}, automation.InputEvent{Type: "move", X: cx, Y: cy, DurationMS: 300})
	time.Sleep(700 * time.Millisecond)
	app.screenshot("panels-add-as-tab.png")
	app.input(automation.InputEvent{Type: "move", X: canvas.X + 24, Y: cy, DurationMS: 120})
	time.Sleep(700 * time.Millisecond)
	app.screenshot("panels-slot.png")
	app.input(automation.InputEvent{Type: "key", Key: "escape"})
	app.input(automation.InputEvent{Type: "up", X: canvas.X + 24, Y: cy})
	state = app.settled()
	if got := app.widget(state, "workspace::content:library").Bounds; got != home {
		t.Fatalf("Escape left the Library at %+v, not %+v", got, home)
	}

	// Float the Inspector from its menu, then double-click its header to redock.
	inspector := app.widget(state, "workspace::content:inspector").Bounds
	app.click(app.headerControl(state, "inspector", "menu"))
	state = app.settled()
	app.click(app.menuEntry(state, "Float"))
	state = app.settled()
	time.Sleep(500 * time.Millisecond)
	app.screenshot("panels-float.png")
	floated := app.widget(state, "workspace::content:inspector").Bounds
	if floated == inspector {
		t.Fatal("the Inspector did not float")
	}
	tab := app.tab(state, "inspector")
	x, y := tab.Bounds.X+tab.Bounds.W+40, tab.Bounds.Y+tab.Bounds.H/2
	app.input(automation.InputEvent{Type: "click", X: x, Y: y}, automation.InputEvent{Type: "click", X: x, Y: y})
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "workspace::content:inspector").Bounds == inspector
	})
	t.Log("Native MCP verified the header menu, a settled drag, Escape, a float and a double-click redock")
}
