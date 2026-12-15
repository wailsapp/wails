package gallery

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestCompactGalleryPreservesNavigationAndLiveControls(t *testing.T) {
	for _, dark := range []bool{false, true} {
		d, err := New(dark)
		if err != nil {
			t.Fatal(err)
		}
		d.UI.ReducedMotion = true
		field := studyWidget(t, d, "shared-name")
		field.Text = "Retained mobile edit"
		for _, width := range []float64{1280, 412, 320, 640, 412, 1280} {
			if err := d.UI.Layout(fluidui.Rect{W: width, H: 783}); err != nil {
				t.Fatal(err)
			}
			compact := width < galleryCompactWidth
			if studyWidget(t, d, "sidebar").Hidden != compact || studyWidget(t, d, "compact-navigation").Hidden == compact {
				t.Fatalf("incorrect navigation at width %g", width)
			}
			gallery, _ := d.UI.Bounds("gallery")
			if compact && (gallery.X != 0 || gallery.W != width) {
				t.Fatalf("compact content not full width: %+v", gallery)
			}
			for _, id := range []string{"brand-lockup", "gallery-motion", "theme", "footer-status-dot", "status"} {
				b, _ := d.UI.Bounds(id)
				if b.X < 0 || b.X+b.W > width+.01 {
					t.Fatalf("%s overflows at %g: %+v", id, width, b)
				}
			}
			if compact {
				if err := d.ShowGallerySection("shared-controls"); err != nil {
					t.Fatal(err)
				}
				b, _ := d.UI.Bounds("shared-name")
				if b.W < 200 || b.X < 0 || b.X+b.W > width {
					t.Fatalf("input squeezed at %g: %+v", width, b)
				}
				left, _ := d.UI.Bounds("shared-source")
				right, _ := d.UI.Bounds("shared-destination")
				if right.Y < left.Y+left.H {
					t.Fatalf("shared panels not stacked: %+v %+v", left, right)
				}
				picker := studyWidget(t, d, "gallery-section-picker")
				count := 0
				for _, g := range galleryNavigation {
					count += len(g.items)
				}
				if len(picker.Combobox.Options) != count {
					t.Fatal("compact navigation lost sections")
				}
				for _, g := range galleryNavigation {
					for _, item := range g.items {
						if err := d.ShowGallerySection(item.id); err != nil {
							t.Fatal(err)
						}
						b, _ := d.UI.Bounds(item.id)
						if b.Y < gallery.Y-.01 || b.Y >= gallery.Y+gallery.H {
							t.Fatalf("unreachable compact section %s: %+v", item.id, b)
						}
					}
				}
			}
			if studyWidget(t, d, "shared-name") != field || field.Text != "Retained mobile edit" {
				t.Fatal("responsive layout replaced live editor")
			}
		}
		d.Close()
	}
}

func TestGalleryToolbarSharesMotionPreference(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.UI.Layout(fluidui.Rect{W: 1280, H: 800}); err != nil {
		t.Fatal(err)
	}
	policy := d.UI.Motion
	for _, id := range []string{"gallery-motion", "dynamic-motion"} {
		if err := d.UI.Focus(id); err != nil {
			t.Fatal(err)
		}
		before := d.UI.ReducedMotion
		d.UI.KeyDown(fluidui.KeyEnter, false)
		d.UI.KeyUp(fluidui.KeyEnter, false)
		if d.UI.ReducedMotion == before {
			t.Fatal("motion switch did not change the preference", id)
		}
		if err := d.UI.Layout(fluidui.Rect{W: 412, H: 783}); err != nil {
			t.Fatal(err)
		}
		for _, control := range []string{"gallery-motion", "dynamic-motion"} {
			if studyWidget(t, d, control).Checked == d.UI.ReducedMotion {
				t.Fatal("motion controls disagree with the shared preference", control)
			}
		}
		if d.UI.Motion != policy {
			t.Fatal("toolbar replaced the shared motion policy")
		}
	}
	// A host preference change must also update both controls without replacing
	// a live editor or waiting for a demonstration animation to run.
	field := studyWidget(t, d, "shared-name")
	field.Text = "Keep this edit"
	d.UI.ReducedMotion = true
	if err := d.UI.Layout(fluidui.Rect{W: 1280, H: 800}); err != nil {
		t.Fatal(err)
	}
	if studyWidget(t, d, "gallery-motion").Checked || studyWidget(t, d, "dynamic-motion").Checked || studyWidget(t, d, "shared-name") != field || field.Text != "Keep this edit" {
		t.Fatal("host motion preference lost synchronization or editor state")
	}
}

func TestGalleryFeatureRailFitsItsLivePanels(t *testing.T) {
	d, err := New(false)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, width := range []float64{1536, 1440, 680, 412} {
		if err := d.UI.Layout(fluidui.Rect{W: width, H: 960}); err != nil {
			t.Fatal(err)
		}
		rail, _ := d.UI.Bounds("feature-rail")
		previousBottom := rail.Y
		for id, height := range map[string]float64{"shell": galleryShellHeight, "colors": galleryColorHeight, "states": galleryStatesHeight} {
			panel, _ := d.UI.Bounds(id)
			if panel.H != height || panel.Y < rail.Y || panel.Y+panel.H > rail.Y+rail.H+.01 {
				t.Fatalf("%s exceeds feature rail at width%g: panel=%+v rail=%+v", id, width, panel, rail)
			}
			previousBottom = max(previousBottom, panel.Y+panel.H)
		}
		buttons, _ := d.UI.Bounds("buttons")
		if buttons.Y < previousBottom {
			t.Fatalf("feature panels overpaint following controls at width%g: bottom=%g buttons=%+v", width, previousBottom, buttons)
		}
	}
}

func TestCompactGalleryTransfersNavigationFocus(t *testing.T) {
	d, err := New(false)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err = d.UI.Layout(fluidui.Rect{W: 1280, H: 800}); err != nil {
		t.Fatal(err)
	}
	if err = d.UI.Focus("catalogue-search"); err != nil {
		t.Fatal(err)
	}
	if err = d.UI.Layout(fluidui.Rect{W: 412, H: 783}); err != nil {
		t.Fatal(err)
	}
	if d.UI.Focused() != "gallery-section-picker::input" {
		t.Fatalf("focus left hidden: %s", d.UI.Focused())
	}
	if err = d.UI.OpenCombobox("gallery-section-picker"); err != nil {
		t.Fatal(err)
	}
	if err = d.UI.Layout(fluidui.Rect{W: 1280, H: 800}); err != nil {
		t.Fatal(err)
	}
	if d.UI.Focused() != "nav-dash-top" {
		t.Fatalf("focus left compact navigation: %s", d.UI.Focused())
	}
	state, err := d.UI.ComboboxState("gallery-section-picker")
	if err != nil {
		t.Fatal(err)
	}
	if state.Open {
		t.Fatal("hidden compact menu remained open")
	}
}
