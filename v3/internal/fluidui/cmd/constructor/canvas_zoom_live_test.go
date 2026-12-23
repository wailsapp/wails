package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// liveZoom is a Constructor showing a page of a known width.
type liveZoom struct {
	*constructorLive
	pageWidth float64
}

// zoomTo chooses a zoom in the navbar, as a person does.
func (a *liveZoom) zoomTo(choice string) {
	a.t.Helper()
	a.click(a.widget(a.inspect(), "editor:zoom"))
	state := a.waitFor(func(s []fluidui.WidgetInfo) bool {
		for _, w := range s {
			if w.Kind == fluidui.MenuRowKind && w.Text == choice {
				return true
			}
		}
		return false
	})
	for _, w := range state {
		if w.Kind == fluidui.MenuRowKind && w.Text == choice {
			a.click(w)
			break
		}
	}
	percent, err := strconv.ParseFloat(strings.TrimSuffix(choice, "%"), 64)
	if err != nil {
		a.t.Fatal(err)
	}
	a.waitFor(func(s []fluidui.WidgetInfo) bool {
		return math.Abs(findConstructorWidget(s, "design:content").Bounds.W-a.pageWidth*percent/100) < 2
	})
	a.settled()
}

// TestLiveCanvasAtEveryZoom does what a person does on the canvas at 50%, 100% and 200%:
// select, drop from the Library, edit text in place and resize, then pan. Everything laid
// over the design has to stay on it.
func TestLiveCanvasAtEveryZoom(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "views")
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(directory, "notes.view.json")
	if err := os.WriteFile(view, fmt.Appendf(nil, liveQuickView, "borealis", "light"), 0o644); err != nil {
		t.Fatal(err)
	}
	app := &liveZoom{launchProject(t, view, "--width=1440", "--height=900"), 560}
	app.settled()
	for i, zoom := range []string{"50%", "100%", "200%"} {
		name := "canvas-" + strings.TrimSuffix(zoom, "%")
		button := fmt.Sprintf("button_%d", i+1)
		app.input(automation.InputEvent{Type: "key", Key: "0", Meta: true}) // from the whole page, not where the last round left it
		app.settled()
		app.zoomTo(zoom)

		// A drop from the Library lands on the page and is selected.
		state := app.searchLibrary("button")
		page := app.widget(state, "design:content").Bounds
		app.drag(app.widget(state, "palette:button").Bounds, page.X+page.W/2, page.Y+page.H/4)
		app.waitFor(func(s []fluidui.WidgetInfo) bool {
			return findConstructorWidget(s, "inspector:type").Text == "button · "+button
		})
		app.settled()

		// The handles sit on the control's corners.
		state = app.inspect()
		design := app.widget(state, "design:"+button).Bounds
		corner := app.widget(state, "design-resize:se").Bounds
		if math.Abs(corner.X+corner.W/2-(design.X+design.W)) > 2 || math.Abs(corner.Y+corner.H/2-(design.Y+design.H)) > 2 {
			t.Fatalf("%s: the handle is at %+v for %+v", zoom, corner, design)
		}

		// A press selects what is under it.
		app.click(app.widget(state, "design-hit:title"))
		app.waitFor(func(s []fluidui.WidgetInfo) bool {
			return strings.HasSuffix(findConstructorWidget(s, "inspector:type").Text, " · title")
		})

		// Text edits in place, over the control.
		app.doubleClick(app.widget(app.inspect(), "design-hit:"+button))
		state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:inline").Focused })
		field, shown := app.widget(state, "editor:inline").Bounds, app.widget(state, "design:"+button).Bounds
		if field.X > shown.X+shown.W || field.X+field.W < shown.X || field.Y > shown.Y+shown.H || field.Y+field.H < shown.Y {
			t.Fatalf("%s: the field %+v is away from the control %+v", zoom, field, shown)
		}
		label := "Go " + zoom
		app.input(automation.InputEvent{Type: "text", Text: label}, automation.InputEvent{Type: "key", Key: "enter"})
		app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design:"+button).Text == label })

		// A pull of 60 on screen is 60 divided by the zoom on the design, with the size shown.
		app.settled()
		app.click(app.widget(app.inspect(), "design-hit:"+button))
		state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "design-resize:e") })
		app.settled()
		state = app.inspect()
		before := app.widget(state, "design:"+button).Bounds
		handle := app.widget(state, "design-resize:e").Bounds
		x, y := handle.X+handle.W/2, handle.Y+handle.H/2
		app.input(automation.InputEvent{Type: "move", X: x, Y: y}, automation.InputEvent{Type: "down", X: x, Y: y},
			automation.InputEvent{Type: "move", X: x + 60, Y: y, DurationMS: 120})
		app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "design-resize:size") })
		app.settled()
		app.screenshot(name + "-resizing.png")
		app.input(automation.InputEvent{Type: "up", X: x + 60, Y: y})
		app.waitFor(func(s []fluidui.WidgetInfo) bool {
			return math.Abs(findConstructorWidget(s, "design:"+button).Bounds.W-(before.W+60)) < 3
		})

		// Dragging empty space moves the page and what is over it, where there is any.
		app.settled()
		state = app.inspect()
		canvas, moved := app.widget(state, "editor:canvas-scroll").Bounds, app.widget(state, "design:content").Bounds
		ex, ey := canvas.X+canvas.W-30, canvas.Y+canvas.H-30
		if !moved.Contains(ex, ey) {
			app.input(automation.InputEvent{Type: "move", X: ex, Y: ey}, automation.InputEvent{Type: "down", X: ex, Y: ey},
				automation.InputEvent{Type: "move", X: ex - 40, Y: ey - 25, DurationMS: 120}, automation.InputEvent{Type: "up", X: ex - 40, Y: ey - 25})
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return math.Abs(findConstructorWidget(s, "design:content").Bounds.X-(moved.X-40)) < 3
			})
			app.settled()
			moved = app.widget(app.inspect(), "design:content").Bounds
		}

		// Space and a drag move it from anywhere, over a control too.
		app.click(app.widget(app.inspect(), "design-hit:"+button))
		app.settled()
		state = app.inspect()
		over := app.widget(state, "design-hit:"+button).Bounds
		moved = app.widget(state, "design:content").Bounds // selecting scrolls a clipped control into view
		ex, ey = over.X+over.W/2, over.Y+over.H/2
		app.input(automation.InputEvent{Type: "key", Key: "space"},
			automation.InputEvent{Type: "move", X: ex, Y: ey}, automation.InputEvent{Type: "down", X: ex, Y: ey},
			automation.InputEvent{Type: "move", X: ex + 30, Y: ey + 20, DurationMS: 120}, automation.InputEvent{Type: "up", X: ex + 30, Y: ey + 20},
			automation.InputEvent{Type: "key_up", Key: "space"})
		app.waitFor(func(s []fluidui.WidgetInfo) bool {
			return math.Abs(findConstructorWidget(s, "design:content").Bounds.X-(moved.X+30)) < 3
		})
		app.settled()
		state = app.inspect()
		if hit, shown := app.widget(state, "design-hit:title").Bounds, app.widget(state, "design:title").Bounds; math.Abs(hit.X-shown.X) > 2 || math.Abs(hit.Y-shown.Y) > 2 {
			t.Fatalf("%s: after a pan the hit is at %+v, the control at %+v", zoom, hit, shown)
		}
		app.screenshot(name + ".png")
	}

	// The page's own handles change the window, and its label.
	app.input(automation.InputEvent{Type: "key", Key: "0", Meta: true})
	app.settled()
	app.click(app.widget(app.inspect(), "design-hit:content"))
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "design-resize:e") })
	handle := app.widget(state, "design-resize:s").Bounds
	x, y := handle.X+handle.W/2, handle.Y+handle.H/2
	before := app.widget(state, "design:content").Bounds
	app.input(automation.InputEvent{Type: "move", X: x, Y: y}, automation.InputEvent{Type: "down", X: x, Y: y},
		automation.InputEvent{Type: "move", X: x, Y: y - 40, DurationMS: 120})
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "design-resize:size") })
	app.settled()
	app.screenshot("page-resizing.png")
	app.input(automation.InputEvent{Type: "up", X: x, Y: y - 40})
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return math.Abs(findConstructorWidget(s, "design:content").Bounds.H-(before.H-40)) < 3
	})

	// Two fingers on a trackpad move the canvas, and do not zoom it.
	state = app.settled()
	page := app.widget(state, "design:content").Bounds
	px, py := page.X+page.W/4, page.Y+page.H/4
	app.input(automation.InputEvent{Type: "move", X: px, Y: py}, automation.InputEvent{Type: "scroll", X: px, Y: py, DeltaX: 30, DeltaY: 40})
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		b := findConstructorWidget(s, "design:content").Bounds
		return math.Abs(b.X-(page.X-30)) < 1 && math.Abs(b.Y-(page.Y-40)) < 1 && math.Abs(b.W-page.W) < .01
	})

	// Command, on the same fingers, zooms.
	page = app.widget(app.settled(), "design:content").Bounds
	app.input(automation.InputEvent{Type: "scroll", X: px, Y: py, DeltaY: -60, Meta: true})
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "design:content").Bounds.W > page.W*1.02
	})

	// A mouse wheel zooms about the pointer.
	state = app.settled()
	page = app.widget(state, "design:content").Bounds
	px, py = page.X+page.W/4, page.Y+page.H/4
	app.input(automation.InputEvent{Type: "move", X: px, Y: py}, automation.InputEvent{Type: "scroll", X: px, Y: py, DeltaY: -180, Wheel: true})
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "design:content").Bounds.W > page.W*1.1
	})
	app.settled()
	grown := app.widget(app.inspect(), "design:content").Bounds
	if at := (px - grown.X) / grown.W; math.Abs(at-.25) > .01 {
		t.Fatalf("the page moved under the pointer: %v across it", at)
	}
	app.screenshot("canvas-wheel.png")
}
