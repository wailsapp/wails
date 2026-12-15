package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// doubleClick presses twice as one input, so the presses arrive close together.
func (a *constructorLive) doubleClick(w fluidui.WidgetInfo) {
	a.t.Helper()
	x, y := w.Bounds.X+w.Bounds.W/2, w.Bounds.Y+w.Bounds.H/2
	click := automation.InputEvent{Type: "click", X: x, Y: y}
	a.input(click, click)
}

// hold drags from one place to another and stops short of letting go.
func (a *constructorLive) hold(from fluidui.Rect, x, y float64) {
	a.t.Helper()
	sx, sy := from.X+from.W/2, from.Y+from.H/2
	a.input(automation.InputEvent{Type: "move", X: sx, Y: sy}, automation.InputEvent{Type: "down", X: sx, Y: sy}, automation.InputEvent{Type: "move", X: sx + 12, Y: sy, DurationMS: 100}, automation.InputEvent{Type: "move", X: x, Y: y, DurationMS: 300})
}

func (a *constructorLive) searchLibrary(text string) []fluidui.WidgetInfo {
	a.t.Helper()
	a.typeInto(a.widget(a.inspect(), "editor:search"), text)
	return a.waitFor(func(s []fluidui.WidgetInfo) bool {
		w := findConstructorWidget(s, "palette:"+text)
		return w.ID != "" && w.Bounds.Y < 400
	})
}

// waitShown waits for a whole control to be inside the canvas.
func (a *constructorLive) waitShown(id string) []fluidui.WidgetInfo {
	a.t.Helper()
	return a.waitFor(func(s []fluidui.WidgetInfo) bool {
		design, hit, view := findConstructorWidget(s, "design:"+id), findConstructorWidget(s, "design-hit:"+id), findConstructorWidget(s, "editor:canvas-scroll")
		return design.ID != "" && !hit.Hidden && hit.Bounds.H >= design.Bounds.H-1 && hit.Bounds.Y >= view.Bounds.Y && hit.Bounds.Y+hit.Bounds.H <= view.Bounds.Y+view.Bounds.H
	})
}

// TestLiveCanvasFriction builds part of a notes screen with no Inspector scrolling
// and no Row added by hand, through the public input device.
func TestLiveCanvasFriction(t *testing.T) {
	for _, tc := range []struct{ family, mode string }{{"borealis", "light"}, {"australis", "dark"}} {
		name := tc.family + "-" + tc.mode
		t.Run(name, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "views")
			if err := os.Mkdir(directory, 0o755); err != nil {
				t.Fatal(err)
			}
			view := filepath.Join(directory, "notes.view.json")
			if err := os.WriteFile(view, fmt.Appendf(nil, liveQuickView, tc.family, tc.mode), 0o644); err != nil {
				t.Fatal(err)
			}
			app := launchProject(t, view, "--width=1440", "--height=900")

			// A drop on the empty canvas lands, selected and in view.
			state := app.searchLibrary("button")
			page := app.widget(state, "design-hit:content")
			app.drag(app.widget(state, "palette:button").Bounds, page.Bounds.X+page.Bounds.W/2, page.Bounds.Y+page.Bounds.H+40)
			state = app.waitShown("button_1")
			if got := app.widget(state, "inspector:type").Text; got != "button · button_1" {
				t.Fatalf("the drop did not select the new button: %q", got)
			}
			app.settled()
			app.screenshot(name + "-dropped.png")

			// Double-click, type, Enter.
			app.doubleClick(app.widget(app.inspect(), "design-hit:button_1"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:inline").Focused })
			app.settled()
			app.screenshot(name + "-inline.png")
			app.input(automation.InputEvent{Type: "text", Text: "Delete"}, automation.InputEvent{Type: "key", Key: "enter"})
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return findConstructorWidget(s, "editor:inline").ID == "" && findConstructorWidget(s, "design:button_1").Text == "Delete"
			})

			// Layers says which one it is, and the Library search stays behind.
			app.click(app.widget(app.inspect(), "editor:tab:Layers"))
			state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "layers:tree") })
			app.clickLayer(state, 2)
			state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return findConstructorWidget(s, "inspector:type").Text == "button · button_1"
			})
			if got := app.widget(state, "editor:search").Text; got != "" {
				t.Fatalf("the Layers search shows %q", got)
			}
			app.settled()
			app.screenshot(name + "-layers.png")
			app.click(app.widget(app.inspect(), "editor:tab:Components"))
			state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "palette:button").ID != "" })

			// Side by side: the indicator shows, then the drop makes a Row.
			delete := app.widget(state, "design-hit:button_1")
			x, y := delete.Bounds.X+delete.Bounds.W+24, delete.Bounds.Y+delete.Bounds.H/2
			app.hold(app.widget(state, "palette:button").Bounds, x, y)
			app.settled()
			app.screenshot(name + "-beside.png")
			app.input(automation.InputEvent{Type: "up", X: x, Y: y})
			state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design:row_1").ID != "" })
			state = app.settled()
			first, second := app.widget(state, "design:button_1"), app.widget(state, "design:button_2")
			if first.Bounds.Y != second.Bounds.Y || first.Bounds.X+first.Bounds.W > second.Bounds.X {
				t.Fatalf("not side by side: %+v and %+v", first.Bounds, second.Bounds)
			}
			app.screenshot(name + "-row.png")

			// A selectable list keeps its rows at the start.
			app.searchLibrary("list")
			state = app.settled()
			page = app.widget(state, "design-hit:content")
			app.drag(app.widget(state, "palette:list").Bounds, page.Bounds.X+page.Bounds.W/2, page.Bounds.Y+page.Bounds.H-14)
			state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design:list_1").ID != "" })
			app.click(app.visibleInInspector(state, "property:selectable"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return findConstructorWidget(s, "design:list_1::item0").Kind == fluidui.ButtonKind
			})
			app.settled()
			app.screenshot(name + "-list.png")

			// The menu of a list, with its bindings told apart.
			app.rightClick("design-hit:list_1")
			app.screenshot(name + "-menu.png")
		})
	}
}
