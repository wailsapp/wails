package main

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestLiveResizeOnTheCanvas pulls a handle with the real pointer in each skin, stopping
// partway to see the size, and then reads the result where the Inspector edits it.
func TestLiveResizeOnTheCanvas(t *testing.T) {
	for name, tc := range map[string]struct{ family, mode string }{
		"borealis-light": {"borealis", "light"},
		"australis-dark": {"australis", "dark"},
	} {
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
			app.settled()
			app.click(app.widget(app.inspect(), "design-hit:title"))
			state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "design-resize:e") })
			start := app.widget(state, "design:title").Bounds
			handle := app.widget(state, "design-resize:e").Bounds
			x, y := handle.X+handle.W/2, handle.Y+handle.H/2

			app.input(automation.InputEvent{Type: "move", X: x, Y: y}, automation.InputEvent{Type: "down", X: x, Y: y},
				automation.InputEvent{Type: "move", X: x - 90, Y: y, DurationMS: 200})
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "design-resize:size") })
			app.settled()
			app.screenshot(name + "-resizing.png")
			app.input(automation.InputEvent{Type: "up", X: x - 90, Y: y})

			state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return !hasWidget(s, "design-resize:size") && math.Abs(findConstructorWidget(s, "design:title").Bounds.W-(start.W-90)) < 2
			})
			app.click(app.widget(state, "inspector:tab:Style"))
			state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return findConstructorWidget(s, "style:width::input").Text != ""
			})
			app.screenshot(name + "-resized.png")
			// Only the real font can say whether a colour's row fits its panel.
			inspector := app.widget(state, "editor:inspector").Bounds
			for _, id := range []string{"style:background:hex", "style:background:clear"} {
				if b := app.widget(state, id).Bounds; b.X+b.W > inspector.X+inspector.W {
					t.Errorf("%s ends at %v, past the Inspector at %v", id, b.X+b.W, inspector.X+inspector.W)
				}
			}

			app.input(automation.InputEvent{Type: "key", Key: "z", Meta: true})
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return math.Abs(findConstructorWidget(s, "design:title").Bounds.W-start.W) < 2
			})

			// The empty board has dots in Design and is plain in Preview.
			app.settled()
			if inks := app.boardInks(name + "-board.png"); inks < 2 {
				t.Fatalf("no dots on the board: %d colours", inks)
			}
			app.click(app.widget(app.inspect(), "editor:preview"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return !hasWidget(s, "design-hit:title") })
			app.settled()
			if inks := app.boardInks(name + "-preview.png"); inks != 1 {
				t.Fatalf("Preview has dots: %d colours", inks)
			}
		})
	}
}

// boardInks counts the colours in empty board, to the right of the page. The page's
// shadow reaches about thirty pixels from it, so the count starts beyond that.
func (a *constructorLive) boardInks(name string) int {
	a.t.Helper()
	a.screenshot(name)
	data, err := os.ReadFile(filepath.Join(a.directory, name))
	if err != nil {
		a.t.Fatal(err)
	}
	pixels, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		a.t.Fatal(err)
	}
	state := a.inspect()
	page, board := a.widget(state, "design:content").Bounds, a.widget(state, "editor:canvas-scroll").Bounds
	scale := float64(pixels.Bounds().Dx()) / a.widget(state, "editor:chrome").Bounds.W
	counts := map[color.RGBA]int{}
	for y := int(page.Y * scale); y < int((page.Y+page.H)*scale); y++ {
		for x := int((page.X + page.W + 48) * scale); x < int((board.X+board.W-24)*scale); x++ {
			counts[color.RGBAModel.Convert(pixels.At(x, y)).(color.RGBA)]++
		}
	}
	// The page's shadow fades by a level or two a step, far out, which is no dot: a dot
	// is a clearly different colour from the board's own.
	var ground color.RGBA
	for c, n := range counts {
		if n > counts[ground] {
			ground = c
		}
	}
	near := func(a, b uint8) bool { return a < b+5 && b < a+5 }
	inks := 1
	seen := []color.RGBA{}
	for c := range counts {
		if near(c.R, ground.R) && near(c.G, ground.G) && near(c.B, ground.B) || slices.ContainsFunc(seen, func(o color.RGBA) bool { return near(c.R, o.R) && near(c.G, o.G) && near(c.B, o.B) }) {
			continue
		}
		seen = append(seen, c)
		inks++
	}
	return inks
}

// TestLiveCompletion runs the real gopls behind the real editor: a member of the
// project's own type, then one of the toolkit's, in text that has not been saved.
func TestLiveCompletion(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	if _, err := findGopls(); err != nil {
		t.Skip(err)
	}
	root := newLiveProject(t, wails3)
	source, err := os.ReadFile(filepath.Join(root, "views", "preferences.go"))
	if err != nil {
		t.Fatal(err)
	}
	app := launchProject(t, filepath.Join(root, "views", "preferences.view.json"), liveWindow(wails3)...)
	app.settled()
	app.showStage("code")
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return strings.HasPrefix(findConstructorWidget(s, "code:title").Text, "preferences.go")
	})
	app.click(app.widget(app.inspect(), "code:source"))
	app.input(automation.InputEvent{Type: "key", Key: "a", Meta: true})
	app.typeText(string(source) + "\nfunc use(p *Preferences) {\n\tp.Na")

	listed := func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "code:completions") }
	// The first answer waits for gopls to load the project, which takes longer with
	// a cold build cache, as straight after the unit tests.
	app.waitLonger(90*time.Second, listed)
	app.settled()
	app.screenshot("completion-own-type.png")
	app.input(automation.InputEvent{Type: "key", Key: "enter"})
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return strings.HasSuffix(findConstructorWidget(s, "code:source").Text, "p.Name")
	})
	if hasWidget(state, "code:completions") {
		t.Fatal("the list stayed after a choice")
	}

	app.typeText(".G")
	app.waitLonger(15*time.Second, listed)
	app.settled()
	app.screenshot("completion-toolkit.png")
	app.input(automation.InputEvent{Type: "key", Key: "enter"})
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return strings.HasSuffix(findConstructorWidget(s, "code:source").Text, "p.Name.Get")
	})
}

// layerPoint is the middle of a row of the tree. Rows are painted, so the test works
// from the tree's place and the height of a row, as a person's eye does.
func (a *constructorLive) layerPoint(state []fluidui.WidgetInfo, row int) (float64, float64) {
	a.t.Helper()
	tree := a.widget(state, "layers:tree").Bounds
	return tree.X + tree.W - 30, tree.Y + 28*float64(row) + 14
}

func (a *constructorLive) clickLayer(state []fluidui.WidgetInfo, row int) {
	a.t.Helper()
	x, y := a.layerPoint(state, row)
	a.input(automation.InputEvent{Type: "click", X: x, Y: y})
}

const liveLayersView = `{
  "version": 1,
  "name": "Notes",
  "theme": {"family": %q, "mode": %q},
  "windows": [{
    "id": "main", "name": "Notes", "title": "Notes", "width": 560, "height": 420,
    "root": {"id": "content", "type": "page", "props": {"padding": "32px", "gap": "16px"}, "children": [
      {"id": "box", "type": "column", "name": "Box", "children": [
        {"id": "one", "type": "text", "name": "One", "props": {"text": "First"}},
        {"id": "two", "type": "text", "name": "Two", "props": {"text": "Second"}, "hidden": true},
        {"id": "three", "type": "text", "name": "Three", "props": {"text": "Third"}, "locked": true}
      ]},
      {"id": "last", "type": "button", "name": "Last", "props": {"label": "Done"}}
    ]}
  }]
}`

// TestLiveLayersTree works the tree with the real pointer and keyboard in each skin.
func TestLiveLayersTree(t *testing.T) {
	for name, tc := range map[string]struct{ family, mode string }{
		"borealis-light": {"borealis", "light"},
		"australis-dark": {"australis", "dark"},
	} {
		t.Run(name, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "views")
			if err := os.Mkdir(directory, 0o755); err != nil {
				t.Fatal(err)
			}
			view := filepath.Join(directory, "notes.view.json")
			if err := os.WriteFile(view, fmt.Appendf(nil, liveLayersView, tc.family, tc.mode), 0o644); err != nil {
				t.Fatal(err)
			}
			app := launchProject(t, view, "--width=1440", "--height=900")
			app.settled()
			app.showLibrary("Layers")
			state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "layers:tree") })
			app.settled()
			app.screenshot("layers-" + name + ".png")

			// A row selects on the canvas, and the canvas selects a row.
			app.clickLayer(state, 2) // One
			selected := func(want string) {
				t.Helper()
				app.waitFor(func(s []fluidui.WidgetInfo) bool {
					return findConstructorWidget(s, "inspector:type").Text == want
				})
			}
			selected("text · one")
			app.input(automation.InputEvent{Type: "key", Key: "down"})
			selected("text · two")
			app.click(app.widget(app.inspect(), "design-hit:last"))
			selected("button · last")

			// A drag to the top half of a row puts it before that row.
			x, from := app.layerPoint(state, 5) // Last
			_, to := app.layerPoint(state, 2)   // One
			app.input(automation.InputEvent{Type: "move", X: x, Y: from}, automation.InputEvent{Type: "down", X: x, Y: from},
				automation.InputEvent{Type: "move", X: x, Y: from - 12, DurationMS: 80}, automation.InputEvent{Type: "move", X: x, Y: to - 8, DurationMS: 200})
			app.settled()
			app.screenshot("layers-drag-" + name + ".png")
			app.input(automation.InputEvent{Type: "up", X: x, Y: to - 8})
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				last, one := findConstructorWidget(s, "design:last"), findConstructorWidget(s, "design:one")
				return last.ID != "" && last.Bounds.Y < one.Bounds.Y
			})
		})
	}
}
