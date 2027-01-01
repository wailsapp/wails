package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// liveCornersView fills the page to its edges with a colour no frame has. The button is
// there to be chosen: a chosen page draws a square outline over its own corners.
const liveCornersView = `{
  "version": 1,
  "name": "Corners",
  "theme": {"family": "borealis", "mode": %q},
  "windows": [{
    "id": "main", "name": "Corners", "title": "Corners", "width": 560, "height": 420,
    "root": {"id": "content", "type": "page", "props": {"padding": "0px", "gap": "0px", "scroll": false}, "style": {"background": "#e01078"}, "children": [
      {"id": "band", "type": "column", "style": {"height": "420px", "background": "#10d0c0", "padding": "40px"}, "children": [
        {"id": "last", "type": "button", "name": "Last", "props": {"label": "Done"}}
      ]}
    ]}
  }]
}`

func cornerInk(c color.Color) bool {
	r, g, b, _ := c.RGBA()
	return r>>8 < 70 && g>>8 > 170 && b>>8 > 150
}

// TestLiveCanvasFrameCorners shows a design that fills its page in each desktop frame:
// at the page's bottom corners it stops at the window's, and along its edges it does not.
func TestLiveCanvasFrameCorners(t *testing.T) {
	frames := []struct {
		key, label string
		platform   fluidui.FramePlatform
	}{{"macos", "macOS", fluidui.FrameMacOS}, {"windows", "Windows", fluidui.FrameWindows}, {"linux", "Linux", fluidui.FrameLinux}}
	for _, mode := range []string{"light", "dark"} {
		t.Run(mode, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "views")
			if err := os.Mkdir(directory, 0o755); err != nil {
				t.Fatal(err)
			}
			view := filepath.Join(directory, "corners.view.json")
			if err := os.WriteFile(view, fmt.Appendf(nil, liveCornersView, mode), 0o644); err != nil {
				t.Fatal(err)
			}
			app := &liveZoom{launchProject(t, view, "--width=1024", "--height=768", "--appearance="+mode), 560}
			app.settled()
			for _, frame := range frames {
				app.chooseFrame(frame.label)
				app.click(app.widget(app.inspect(), "design-hit:last"))
				app.waitFor(func(s []fluidui.WidgetInfo) bool {
					return findConstructorWidget(s, "inspector:type").Text == "button · last"
				})
				state := app.settled()
				name := "corners-" + frame.key + "-" + mode + ".png"
				app.screenshot(name)
				file, err := os.Open(filepath.Join(app.directory, name))
				if err != nil {
					t.Fatal(err)
				}
				picture, err := png.Decode(file)
				file.Close()
				if err != nil {
					t.Fatal(err)
				}
				window := 0.
				for _, w := range state {
					window = max(window, w.Bounds.X+w.Bounds.W)
				}
				// (a widget can reach past the window, and a display's scale is whole)
				scale := math.Round(float64(picture.Bounds().Dx()) / window)
				page := app.widget(state, "design:content").Bounds
				radius := fluidui.WindowFrame{Platform: frame.platform}.Outline(1).Radius * page.W / 560
				at := func(x, y float64) color.Color { return pixelAt(picture, x*scale, y*scale) }
				bottom, right := page.Y+page.H, page.X+page.W
				for corner, c := range map[string]color.Color{"left": at(page.X+.5, bottom-.5), "right": at(right-.5, bottom-.5)} {
					if cornerInk(c) {
						t.Fatalf("%s: the design reaches the %s corner: %v", frame.key, corner, c)
					}
				}
				for edge, c := range map[string]color.Color{"bottom": at(page.X+page.W/2, bottom-2.5), "left": at(page.X+2.5, bottom-radius-8), "inside": at(page.X+radius, bottom-radius)} {
					if !cornerInk(c) {
						t.Fatalf("%s: the design stops short of its %s: %v", frame.key, edge, c)
					}
				}
			}
		})
	}
}

func pixelAt(picture image.Image, x, y float64) color.Color {
	return picture.At(picture.Bounds().Min.X+int(x), picture.Bounds().Min.Y+int(y))
}
