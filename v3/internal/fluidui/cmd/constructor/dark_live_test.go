package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestLiveDarkDesign is the rest of the live tests' light appearance turned dark, in each
// skin: the tree, a resize with its size showing, the board and a flat Preview.
func TestLiveDarkDesign(t *testing.T) {
	for _, family := range []string{"borealis", "australis"} {
		t.Run(family, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "views")
			if err := os.Mkdir(directory, 0o755); err != nil {
				t.Fatal(err)
			}
			view := filepath.Join(directory, "notes.view.json")
			if err := os.WriteFile(view, fmt.Appendf(nil, liveLayersView, family, "dark"), 0o644); err != nil {
				t.Fatal(err)
			}
			app := launchProject(t, view, "--width=1440", "--height=900", "--appearance=dark")
			app.settled()
			if inks := app.boardInks("dark-" + family + "-board.png"); inks < 2 {
				t.Fatalf("no dots on the dark board: %d colours", inks)
			}

			app.click(app.widget(app.inspect(), "editor:tab:Layers"))
			state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "layers:tree") })
			app.clickLayer(state, 5) // Last
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return findConstructorWidget(s, "inspector:type").Text == "button · last"
			})
			state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "design-resize:e") })
			app.settled()

			handle := app.widget(app.inspect(), "design-resize:e").Bounds
			x, y := handle.X+handle.W/2, handle.Y+handle.H/2
			app.input(automation.InputEvent{Type: "move", X: x, Y: y}, automation.InputEvent{Type: "down", X: x, Y: y},
				automation.InputEvent{Type: "move", X: x + 80, Y: y, DurationMS: 120})
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "design-resize:size") })
			app.settled()
			app.screenshot("dark-" + family + "-resizing.png")
			app.input(automation.InputEvent{Type: "up", X: x + 80, Y: y})
			app.settled()

			app.click(app.widget(app.inspect(), "editor:preview"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return !hasWidget(s, "design-hit:last") })
			app.settled()
			if inks := app.boardInks("dark-" + family + "-preview.png"); inks != 1 {
				t.Fatalf("Preview has dots in the dark: %d colours", inks)
			}
		})
	}
}
