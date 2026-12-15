package gallery

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestGalleryNavigationReachesEverySection(t *testing.T) {
	d, err := New(false)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	d.UI.ReducedMotion = true
	for _, size := range []fluidui.Rect{{W: 1440, H: 960}, {W: 680, H: 420}} {
		if err := d.UI.Layout(size); err != nil {
			t.Fatal(err)
		}
		viewport, _ := d.UI.Bounds("gallery")
		for _, group := range galleryNavigation {
			for _, item := range group.items {
				// Navigate from another scroll position, including nested sections.
				if err := d.UI.ScrollTo("gallery", 0, 1000); err != nil {
					t.Fatal(err)
				}
				studyActivate(t, d, "nav-"+item.id)
				target, ok := d.UI.Bounds(item.id)
				if !ok || target.Y < viewport.Y-.01 || target.Y >= viewport.Y+viewport.H || target.W <= 0 {
					t.Fatalf("%s unreachable at %gx%g: target=%+v viewport=%+v", item.id, size.W, size.H, target, viewport)
				}
				before := studyWidget(t, d, "gallery").ScrollY
				studyActivate(t, d, "nav-"+item.id)
				if after := studyWidget(t, d, "gallery").ScrollY; math.Abs(after-before) > .01 {
					t.Fatalf("repeated navigation to %s moved from %g to %g", item.id, before, after)
				}
			}
		}
	}
}

func TestGallerySpecializedComponentsAreDiscoverable(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, id := range []string{"maps", "inspectors", "dock-workspace", "states", "sliders", "menus", "terminal", "icons", "progress"} {
		studyWidget(t, d, id)
		studyWidget(t, d, "nav-"+id)
	}
	if d.mapView == nil || d.inspector == nil || d.Workspace == nil {
		t.Fatal("specialized components must be live, not navigation placeholders")
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1440, H: 960}); err != nil {
		t.Fatal(err)
	}
	studyActivate(t, d, "icon-grid-toggle")
	if studyWidget(t, d, "icon-grid-toggle").Checked || d.message.Text != "Show grid: false" {
		t.Fatal("icon toggle did not update its state and callback")
	}
}

func TestGalleryResizeKeepsReadingSection(t *testing.T) {
	for _, dark := range []bool{false, true} {
		d, err := New(dark)
		if err != nil {
			t.Fatal(err)
		}
		d.UI.ReducedMotion = true
		if err = d.UI.Layout(fluidui.Rect{W: 1280, H: 800}); err != nil {
			t.Fatal(err)
		}
		if err = d.ShowGallerySection("shared-controls"); err != nil {
			t.Fatal(err)
		}
		before, _ := d.UI.Bounds("shared-controls")
		for _, size := range []fluidui.Rect{{W: 680, H: 600}, {W: 1280, H: 800}} {
			if err = d.UI.Layout(size); err != nil {
				t.Fatal(err)
			}
			got, _ := d.UI.Bounds("shared-controls")
			if math.Abs(got.Y-before.Y) > .01 {
				t.Fatalf("dark=%t size=%+v section moved from %g to %g", dark, size, before.Y, got.Y)
			}
		}
		d.Close()
	}
}
