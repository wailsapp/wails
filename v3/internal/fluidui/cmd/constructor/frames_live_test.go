package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// chooseFrame picks a platform in the canvas's selector, as a person does.
func (a *liveZoom) chooseFrame(label string) {
	a.t.Helper()
	a.click(a.widget(a.inspect(), "editor:frame"))
	state := a.waitFor(func(s []fluidui.WidgetInfo) bool { return menuRow(s, label).ID != "" })
	a.click(menuRow(state, label))
	a.settled()
}

// TestLiveCanvasFrames shows the page in every frame, in each appearance, at the small
// window: fitted, then at 50% and 200% moved off centre. At each, a click on a control has
// to reach it, and one on the chrome has to reach nothing.
func TestLiveCanvasFrames(t *testing.T) {
	frames := []struct {
		key, label string
		width      float64
		platform   fluidui.FramePlatform
	}{
		{"macos", "macOS", 560, fluidui.FrameMacOS},
		{"windows", "Windows", 560, fluidui.FrameWindows},
		{"linux", "Linux", 560, fluidui.FrameLinux},
		{"ios", "iOS", 390, fluidui.FrameIOS},
		{"android", "Android", 412, fluidui.FrameAndroid},
		{"none", "No frame", 560, fluidui.FrameNone},
	}
	for _, mode := range []string{"light", "dark"} {
		t.Run(mode, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "views")
			if err := os.Mkdir(directory, 0o755); err != nil {
				t.Fatal(err)
			}
			view := filepath.Join(directory, "notes.view.json")
			if err := os.WriteFile(view, fmt.Appendf(nil, liveLayersView, "borealis", mode), 0o644); err != nil {
				t.Fatal(err)
			}
			app := &liveZoom{launchProject(t, view, "--width=1024", "--height=768", "--appearance="+mode), 560}
			app.settled()
			for _, frame := range frames {
				name := "frame-" + frame.key + "-" + mode
				app.pageWidth = frame.width
				app.chooseFrame(frame.label)
				app.input(automation.InputEvent{Type: "key", Key: "0", Meta: true})
				state := app.settled()

				// Fitted, none of the frame is cut off.
				board := app.widget(state, "editor:canvas-scroll").Bounds
				page := app.widget(state, "design:content").Bounds
				zoom := page.W / frame.width
				outer := fluidui.WindowFrame{Platform: frame.platform}.Around(page, zoom)
				if outer.X < board.X || outer.Y < board.Y || outer.X+outer.W > board.X+board.W || outer.Y+outer.H > board.Y+board.H {
					t.Fatalf("%s: frame %+v clipped by %+v", frame.key, outer, board)
				}
				app.screenshot(name + "-fit.png")

				// The chrome takes no click: the page stays selected, with nothing changed.
				if frame.platform != fluidui.FrameNone {
					app.click(app.widget(app.inspect(), "design-hit:content"))
					app.waitFor(func(s []fluidui.WidgetInfo) bool {
						return findConstructorWidget(s, "inspector:type").Text == "page · content"
					})
					x, y := page.X+page.W/2, (outer.Y+page.Y)/2
					app.input(automation.InputEvent{Type: "move", X: x, Y: y}, automation.InputEvent{Type: "click", X: x, Y: y})
					state = app.settled()
					if got := findConstructorWidget(state, "inspector:type").Text; got != "page · content" {
						t.Fatalf("%s: a click on the chrome chose %q", frame.key, got)
					}
					if !app.widget(state, "editor:undo").Disabled {
						t.Fatalf("%s: a click on the chrome edited the design", frame.key)
					}
				}

				for _, level := range []string{"50%", "200%"} {
					app.input(automation.InputEvent{Type: "key", Key: "0", Meta: true})
					app.settled()
					app.zoomTo(level)

					// Move the canvas so that the page's corner is in view, then click a control.
					state = app.settled()
					page = app.widget(state, "design:content").Bounds
					dx, dy := page.X-(board.X+36), page.Y-(board.Y+90)
					app.input(automation.InputEvent{Type: "scroll", X: board.X + 40, Y: board.Y + 300, DeltaX: dx, DeltaY: dy})
					app.waitFor(func(s []fluidui.WidgetInfo) bool {
						return math.Abs(findConstructorWidget(s, "design:content").Bounds.X-(page.X-dx)) < 1
					})
					state = app.settled()
					app.click(app.widget(state, "design-hit:last"))
					state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
						return findConstructorWidget(s, "inspector:type").Text == "button · last"
					})
					app.settled()
					app.screenshot(fmt.Sprintf("%s-%s.png", name, level[:len(level)-1]))
					// On the page's own padding, at its left edge: its middle can be where the
					// selected control's pins have their mark, which a press there takes.
					content := app.widget(state, "design-hit:content").Bounds
					app.input(automation.InputEvent{Type: "click", X: content.X + 8, Y: content.Y + content.H/2})
					app.waitFor(func(s []fluidui.WidgetInfo) bool {
						return findConstructorWidget(s, "inspector:type").Text == "page · content"
					})
				}
			}

			// In a desktop frame the page keeps its handles, and the frame follows them.
			app.pageWidth = 560
			app.chooseFrame("macOS")
			app.input(automation.InputEvent{Type: "key", Key: "0", Meta: true})
			app.settled()
			app.click(app.widget(app.inspect(), "design-hit:content"))
			state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "design-resize:e") })
			app.settled()
			page := app.widget(state, "design:content").Bounds
			handle := app.widget(app.inspect(), "design-resize:e").Bounds
			x, y := handle.X+handle.W/2, handle.Y+handle.H/2
			app.input(automation.InputEvent{Type: "move", X: x, Y: y}, automation.InputEvent{Type: "down", X: x, Y: y},
				automation.InputEvent{Type: "move", X: x + 50, Y: y, DurationMS: 120})
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return findConstructorWidget(s, "design:content").Bounds.W > page.W+30
			})
			app.settled()
			app.screenshot("frame-resizing-" + mode + ".png")
			app.input(automation.InputEvent{Type: "up", X: x + 50, Y: y})
			app.settled()

			// On a device the design keeps its size, so the page has no handles.
			app.pageWidth = 390
			app.chooseFrame("iOS")
			app.click(app.widget(app.inspect(), "design-hit:content"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return findConstructorWidget(s, "inspector:type").Text == "page · content"
			})
			if state := app.settled(); hasWidget(state, "design-resize:e") && !findConstructorWidget(state, "design-resize:e").Hidden {
				t.Fatal("the page has handles on a device")
			}
		})
	}
}
