package templates

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The demos' dialogs take their content's height, so they set none, and what they
// hold sits inside them with nothing to scroll.
func TestTheDemoDialogsFitTheirContent(t *testing.T) {
	for _, tc := range []struct {
		file, dialog string
		slots        map[string]float64 // go-element heights, as their Go gives them
	}{
		{"demo-tasks/views/board.view.json", "add", nil},
		{"demo-gallery/views/gallery.view.json", "viewer", map[string]float64{"large": 500}},
	} {
		t.Run(tc.dialog, func(t *testing.T) {
			data, err := os.ReadFile(tc.file)
			if err != nil {
				t.Fatal(err)
			}
			var project viewdoc.Project
			if err := json.Unmarshal(data, &project); err != nil {
				t.Fatal(err)
			}
			window := project.Windows[0]
			found := false
			window.Root.Walk(func(n *viewdoc.Node) bool {
				if n.ID == tc.dialog {
					found = true
					if n.Style["height"] != "" {
						t.Errorf("%s still sets a height", tc.dialog)
					}
					n.Props["open"] = true
				}
				return true
			})
			if !found {
				t.Fatalf("no %s dialog", tc.dialog)
			}
			view := fluidui.NewUI()
			theme := fluidui.NeutralLight()
			r, err := testrender.New(window.Width, window.Height, 1, theme)
			if err != nil {
				t.Fatal(err)
			}
			view.MeasureWidget = r.MeasureWidget
			widgets, _, err := viewdoc.BuildWidgetsWithOptions(window, "", viewdoc.RenderOptions{Theme: &theme, UI: view})
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range widgets {
				for slot, height := range tc.slots {
					if w.ID == viewdoc.WidgetID(slot) {
						w.Flex.Height = fluidui.Px(height)
					}
				}
			}
			if err := view.AddWidgets(widgets...); err != nil {
				t.Fatal(err)
			}
			screen := fluidui.Rect{W: float64(window.Width), H: float64(window.Height)}
			if err := view.Layout(screen); err != nil {
				t.Fatal(err)
			}
			id := viewdoc.WidgetID(tc.dialog)
			panel, _ := view.Bounds(id)
			scroll, _ := view.Bounds(id + "::scroll")
			if panel.Y < 16 || panel.Y+panel.H > screen.H-16 {
				t.Fatalf("%+v does not fit the window", panel)
			}
			for _, w := range widgets {
				if w.Parent == "" || w.Hidden || w.ID == id+"::scroll" {
					continue
				}
				if !inside(view, w.ID, id+"::scroll") {
					continue
				}
				b, _ := view.Bounds(w.ID)
				if b.H > 0 && (b.Y < scroll.Y || b.Y+b.H > scroll.Y+scroll.H) {
					t.Errorf("%s at %+v is outside the content area %+v", w.ID, b, scroll)
				}
			}
		})
	}
}

func inside(view *fluidui.UI, id, ancestor string) bool {
	for range 64 {
		w, ok := view.Lookup(id)
		if !ok || w.Parent == "" {
			return false
		}
		if w.Parent == ancestor {
			return true
		}
		id = w.Parent
	}
	return false
}
