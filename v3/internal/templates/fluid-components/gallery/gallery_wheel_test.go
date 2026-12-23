package gallery

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func wheelGallery(t *testing.T) *Demo {
	t.Helper()
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	d.UI.ReducedMotion = true
	d.UI.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return float64(len(w.Text))*7 + 24, 32 }
	if err := d.UI.Layout(fluidui.Rect{W: 1440, H: 960}); err != nil {
		t.Fatal(err)
	}
	return d
}

func galleryWheelAt(t *testing.T, d *Demo, id string, delta float64) {
	t.Helper()
	b, ok := d.UI.Bounds(id)
	if !ok || b.W <= 0 || b.H <= 0 {
		t.Fatalf("wheel target %q has no bounds: %+v", id, b)
	}
	d.UI.Wheel(b.X+b.W/2, b.Y+b.H/2, 0, delta)
}

func TestGalleryWheelRequiresDeliberateCanvasActivation(t *testing.T) {
	for _, tc := range []struct {
		section, widget string
		zoom            func(*Demo) float64
	}{
		{"maps", "map-canvas", func(d *Demo) float64 { return d.mapView.view.Camera().Zoom }},
		{"graph", "relationship-graph", func(d *Demo) float64 { return d.graph.State().Zoom }},
		{"workflow", "workflow-canvas", func(d *Demo) float64 { return d.workflow.Viewport().Zoom }},
	} {
		t.Run(tc.section, func(t *testing.T) {
			d := wheelGallery(t)
			if err := d.ShowGallerySection(tc.section); err != nil {
				t.Fatal(err)
			}
			page := studyWidget(t, d, "gallery")
			before, zoom := page.ScrollY, tc.zoom(d)
			galleryWheelAt(t, d, tc.widget, 40)
			if page.ScrollY <= before || tc.zoom(d) != zoom {
				t.Fatalf("hover stole page wheel: page %g → %g, zoom %g → %g", before, page.ScrollY, zoom, tc.zoom(d))
			}
			// Tab/programmatic focus must enable the component immediately,
			// including while the page's preceding wheel burst is still active.
			if !d.UI.FocusWidget(tc.widget) {
				t.Fatal("canvas did not accept focus")
			}
			before = page.ScrollY
			galleryWheelAt(t, d, tc.widget, 40)
			if page.ScrollY != before || tc.zoom(d) == zoom {
				t.Fatalf("focused canvas did not own wheel: page %g → %g, zoom %g → %g", before, page.ScrollY, zoom, tc.zoom(d))
			}
		})
	}
}

func TestGalleryWheelDoesNotEditHoveredTime(t *testing.T) {
	d := wheelGallery(t)
	if err := d.ShowGallerySection("date-time"); err != nil {
		t.Fatal(err)
	}
	page := studyWidget(t, d, "gallery")
	before := page.ScrollY
	value, err := d.UI.TimePickerValue("demo-time-12")
	if err != nil {
		t.Fatal(err)
	}
	galleryWheelAt(t, d, "demo-time-12", 40)
	after, _ := d.UI.TimePickerValue("demo-time-12")
	if value != after || page.ScrollY <= before {
		t.Fatalf("hovered time field consumed wheel or changed: %v → %v, page %g → %g", value, after, before, page.ScrollY)
	}
	if !d.UI.FocusWidget("demo-time-12") {
		t.Fatal("time picker did not accept focus")
	}
	before = page.ScrollY
	galleryWheelAt(t, d, "demo-time-12", 40)
	after, _ = d.UI.TimePickerValue("demo-time-12")
	if value == after || page.ScrollY != before {
		t.Fatalf("focused time picker did not own wheel: %v → %v, page %g → %g", value, after, before, page.ScrollY)
	}
}

func TestGalleryNestedScrollActivationAndBoundaryHandoff(t *testing.T) {
	for _, tc := range []struct{ section, widget string }{
		{"virtual-grid", "asset-grid"},
		{"markdown", "markdown-viewer"},
		{"terminal", "fluidui-terminal"},
	} {
		t.Run(tc.section, func(t *testing.T) {
			d := wheelGallery(t)
			if err := d.ShowGallerySection(tc.section); err != nil {
				t.Fatal(err)
			}
			page, child := studyWidget(t, d, "gallery"), studyWidget(t, d, tc.widget)
			if err := d.UI.ScrollTo(child.ID, 0, 0); err != nil {
				t.Fatal(err)
			}
			before := page.ScrollY
			galleryWheelAt(t, d, child.ID, 40)
			if page.ScrollY <= before || child.ScrollY != 0 {
				t.Fatalf("unfocused child stole wheel: page %g → %g, child=%g", before, page.ScrollY, child.ScrollY)
			}
			if !d.UI.FocusWidget(child.ID) {
				t.Fatal("nested component did not accept focus")
			}
			before = page.ScrollY
			galleryWheelAt(t, d, child.ID, 40)
			if child.ScrollY <= 0 || page.ScrollY != before {
				t.Fatalf("focused child did not scroll: page %g → %g, child=%g", before, page.ScrollY, child.ScrollY)
			}
			galleryWheelAt(t, d, child.ID, 1e6)
			before, bottom := page.ScrollY, child.ScrollY
			galleryWheelAt(t, d, child.ID, 40)
			if page.ScrollY <= before || child.ScrollY != bottom {
				t.Fatalf("child boundary trapped wheel: page %g → %g, child %g → %g", before, page.ScrollY, bottom, child.ScrollY)
			}
		})
	}
}

func TestGalleryFocusedTextareaHandsWheelBackAtBoundary(t *testing.T) {
	d := wheelGallery(t)
	field := studyWidget(t, d, "landscape-notes")
	field.Text = strings.Repeat("A retained document line.\n", 60)
	if err := d.ShowGallerySection("shell"); err != nil {
		t.Fatal(err)
	}
	if !d.UI.FocusWidget(field.ID) {
		t.Fatal("textarea did not accept focus")
	}
	page := studyWidget(t, d, "gallery")
	before := page.ScrollY
	galleryWheelAt(t, d, field.ID, 40)
	if page.ScrollY != before {
		t.Fatal("focused textarea passed usable scroll to the page")
	}
	galleryWheelAt(t, d, field.ID, 1e6)
	galleryWheelAt(t, d, field.ID, 40)
	if page.ScrollY <= before {
		t.Fatal("textarea kept wheel input after reaching its end")
	}
}
