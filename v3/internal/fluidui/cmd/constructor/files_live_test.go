package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

const liveFilesView = `{
  "version": 1,
  "name": "Stats",
  "theme": {"family": %q, "mode": "system"},
  "windows": [{
    "id": "main", "name": "Stats", "title": "Stats", "width": 560, "height": 480,
    "root": {"id": "content", "type": "page", "props": {"padding": "24px", "gap": "16px"}, "children": [
      {"id": "title", "type": "heading", "props": {"text": %q, "level": 2}},
      {"id": "total", "type": "stat-tile", "props": {"caption": "Revenue", "value": "4,210"},
       "children": [{"id": "inside", "type": "button", "props": {"label": "In the slot"}}]}
    ]}
  }]
}`

const liveFilesComponent = `{
  "version": 1,
  "description": "A number with a caption",
  "props": [{"name": "caption", "default": "Total"}, {"name": "value"}],
  "root": {"id": "tile", "type": "card", "children": [
    {"id": "caption", "type": "text", "props": {"text": "{caption}", "muted": true}},
    {"id": "value", "type": "heading", "props": {"text": "{value}", "level": 3}},
    {"type": "slot"}
  ]}
}`

// TestLiveFollowsFiles writes files beside a running editor, as another tool
// would, in each skin. It uses the real pointer, keyboard and file system. Set
// FLUIDUI_CONSTRUCTOR_LIVE to a built binary; FLUIDUI_CONSTRUCTOR_ARTIFACTS retains
// the screenshots.
func TestLiveFollowsFiles(t *testing.T) {
	for _, family := range []string{skins.Borealis, skins.Australis} {
		t.Run(family, func(t *testing.T) {
			directory := t.TempDir()
			project := filepath.Join(directory, "stats"+viewdoc.ViewFileSuffix)
			write := func(name, content string) {
				t.Helper()
				path := filepath.Join(directory, name)
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
			}
			view := func(title string) string { return fmt.Sprintf(liveFilesView, family, title) }
			write("stats"+viewdoc.ViewFileSuffix, view("Before"))
			write("components/stat-tile"+viewdoc.ComponentExtension, liveFilesComponent)
			app := launchProject(t, project, "--width=1440", "--height=900")
			has := func(id string) func([]fluidui.WidgetInfo) bool {
				return func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, id).ID != "" }
			}
			selected := func(id string) func([]fluidui.WidgetInfo) bool {
				return func(s []fluidui.WidgetInfo) bool {
					return strings.HasSuffix(findConstructorWidget(s, "inspector:type").Text, " · "+id)
				}
			}

			state := app.waitFor(has("palette:stat-tile"))
			if app.widget(state, "editor:run-app").Hidden {
				t.Fatal("a view file has no Run")
			}
			app.screenshot(family + "-opened.png")

			// A click inside the component selects it; one in its slot selects that.
			app.settled()
			app.click(app.widget(app.inspect(), "design:total/value"))
			app.waitFor(selected("total"))
			app.settled() // a selection can move the canvas, and bounds read before that are stale
			app.click(app.widget(app.inspect(), "design:inside"))
			app.waitFor(selected("inside"))
			app.settled()
			app.click(app.widget(app.inspect(), "design:total/value"))
			state = app.waitFor(selected("total"))
			app.widget(state, "property:caption")

			// Other tools change the project.
			write("components/score-chip"+viewdoc.ComponentExtension, `{"version":1,"root":{"id":"chip","type":"text","props":{"text":"Chip"}}}`)
			app.waitFor(has("palette:score-chip"))
			write("components/stat-tile"+viewdoc.ComponentExtension, strings.Replace(liveFilesComponent, `"{value}"`, `"Now {value}"`, 1))
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return findConstructorWidget(s, "design:total/value").Text == "Now 4,210"
			})
			write("stats"+viewdoc.ViewFileSuffix, view("After"))
			state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design:title").Text == "After" })
			if !selected("total")(state) {
				t.Fatal("the reload lost the selection")
			}
			app.screenshot(family + "-reloaded.png")

			// Saving is not mistaken for someone else's change.
			app.typeInto(app.widget(app.inspect(), "property:caption"), "Mine")
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return findConstructorWidget(s, "design:total/caption").Text == "Mine"
			})
			app.click(app.widget(app.inspect(), "editor:save"))
			time.Sleep(1500 * time.Millisecond)
			if data, _ := os.ReadFile(project); !strings.Contains(string(data), "Mine") {
				t.Fatal("Save did not write the edit")
			}
			if findConstructorWidget(app.inspect(), "editor:undo").Disabled {
				t.Fatal("Constructor reloaded its own save, which clears Undo")
			}

			// Unsaved edits are safe, and Save asks.
			app.typeInto(app.widget(app.inspect(), "property:caption"), "Unsaved")
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return findConstructorWidget(s, "design:total/caption").Text == "Unsaved"
			})
			write("stats"+viewdoc.ViewFileSuffix, view("Theirs"))
			time.Sleep(1500 * time.Millisecond)
			state = app.inspect()
			if got := findConstructorWidget(state, "design:title").Text; got != "After" {
				t.Fatalf("a dirty document was reloaded: title %q", got)
			}
			app.screenshot(family + "-conflict.png")
			app.click(app.widget(state, "editor:save"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:disk-dialog").Open })
			time.Sleep(300 * time.Millisecond) // let the dialog finish opening for the capture
			app.screenshot(family + "-conflict-dialog.png")
			if data, _ := os.ReadFile(project); !strings.Contains(string(data), "Theirs") {
				t.Fatal("Save overwrote the other tool's change")
			}
			app.click(app.widget(app.inspect(), "editor:disk-load"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design:title").Text == "Theirs" })

			// Broken files leave the editor working.
			write("components/stat-tile"+viewdoc.ComponentExtension, `{"version":1,`)
			write("stats"+viewdoc.ViewFileSuffix, `{"version":`)
			time.Sleep(1500 * time.Millisecond)
			app.screenshot(family + "-broken.png")
			app.click(app.widget(app.inspect(), "design:total/value"))
			app.waitFor(selected("total"))
			write("components/stat-tile"+viewdoc.ComponentExtension, liveFilesComponent)
			write("stats"+viewdoc.ViewFileSuffix, view("Fixed"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design:title").Text == "Fixed" })

			app.checkThemeMorph(family)

			// The view chooses the other family.
			other := skins.Australis
			if family == other {
				other = skins.Borealis
			}
			write("stats"+viewdoc.ViewFileSuffix, fmt.Sprintf(liveFilesView, other, "Restyled"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design:title").Text == "Restyled" })
			time.Sleep(700 * time.Millisecond)
			app.screenshot(family + "-to-" + other + ".png")
		})
	}
}

// checkThemeMorph samples a card on the canvas while the theme changes. A snap
// would show only its two ends.
func (a *constructorLive) checkThemeMorph(family string) {
	a.t.Helper()
	state := a.inspect()
	card := a.widget(state, "design:total")
	// A screenshot gives the canvas's card and a corner of the header, which is chrome.
	sample := func(name string) (color.NRGBA, color.NRGBA) {
		a.t.Helper()
		a.screenshot(name)
		file, err := os.Open(filepath.Join(a.directory, name))
		if err != nil {
			a.t.Fatal(err)
		}
		defer file.Close()
		shot, err := png.Decode(file)
		if err != nil {
			a.t.Fatal(err)
		}
		pixel := func(x, y int) color.NRGBA { return color.NRGBAModel.Convert(shot.At(x, y)).(color.NRGBA) }
		return pixel(cardPixel(shot, card, float64(shot.Bounds().Dx())/a.widget(state, "editor:chrome").Bounds.W)), pixel(shot.Bounds().Min.X+8, shot.Bounds().Min.Y+8)
	}
	start, chromeStart := sample(family + "-morph-start.png")
	a.click(a.widget(state, "editor:theme"))
	var during []color.NRGBA
	for i := range 6 {
		_, chrome := sample(fmt.Sprintf("%s-morph-%d.png", family, i))
		during = append(during, chrome)
	}
	time.Sleep(700 * time.Millisecond)
	end, chromeEnd := sample(family + "-morph-end.png")
	if start == end {
		a.t.Fatalf("the card did not change colour: %v", start)
	}
	if chromeStart == chromeEnd {
		a.t.Fatalf("the chrome did not change colour: %v", chromeStart)
	}
	// As the application does, a system that cannot say counts as no.
	reduced, err := stage.SystemReducedMotion()
	reduced = reduced && err == nil
	for _, pixel := range during {
		if pixel != chromeStart && pixel != chromeEnd {
			if reduced {
				a.t.Fatalf("the theme eased through %v with reduced motion on: %v", pixel, during)
			}
			return
		}
	}
	if !reduced {
		a.t.Fatalf("no sample fell between %v and %v: %v", chromeStart, chromeEnd, during)
	}
}

// cardPixel is a point inside the card and clear of its text, in image pixels.
func cardPixel(shot image.Image, card fluidui.WidgetInfo, scale float64) (int, int) {
	return shot.Bounds().Min.X + int((card.Bounds.X+card.Bounds.W-24)*scale), shot.Bounds().Min.Y + int((card.Bounds.Y+card.Bounds.H/2)*scale)
}
