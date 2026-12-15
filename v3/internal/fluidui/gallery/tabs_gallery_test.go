package gallery

import (
	"testing"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestTabsGalleryTriggerTextHasPadding(t *testing.T) {
	app, _ := TabsGallery(NeutralLight())
	r, _ := gpuRoutingRenderer(t, 772, 640, 1, NeutralLight())
	app.MeasureWidget = r.MeasureWidget
	if err := app.Layout(Rect{W: 772, H: 640}); err != nil {
		t.Fatal(err)
	}
	for _, w := range allWidgets(app) {
		if w.Kind != TabKind {
			continue
		}
		text, _ := r.Measure(w.Text, 14, 500)
		if w.Bounds.W < text+18-1.0/64 {
			t.Errorf("%s: %.3fpx label lacks padding in %.3fpx trigger", w.ID, text, w.Bounds.W)
		}
	}
}

func TestTabsGalleryCompositionAndOrientationLayout(t *testing.T) {
	app, _ := TabsGallery(NeutralLight())
	// Natural text measurement is supplied without creating a raster renderer.
	app.MeasureWidget = func(w *Widget) (float64, float64) {
		if w.Kind == TabKind {
			return float64(len(w.Text))*7 + 24, 29
		}
		return 120, 24
	}
	if err := app.Layout(Rect{W: 772, H: 640}); err != nil {
		t.Fatal(err)
	}
	account, password := byID(app, "profile-account"), byID(app, "profile-password")
	if account.Bounds.Y != password.Bounds.Y || password.Bounds.X <= account.Bounds.X {
		t.Fatal("horizontal list did not lay out horizontally")
	}
	overview, settings := byID(app, "manual-overview"), byID(app, "manual-settings")
	if overview.Bounds.X != settings.Bounds.X || settings.Bounds.Y <= overview.Bounds.Y {
		t.Fatal("vertical list did not lay out vertically")
	}
	if err := app.SetTabsValue("project-tabs", "history"); err != nil {
		t.Fatal(err)
	}
	if err := app.SetTabsValue("workspace-tabs", "team"); err != nil {
		t.Fatal(err)
	}
	if available(app, byID(app, "history-text")) || !available(app, byID(app, "team-input")) {
		t.Fatal("gallery nested panel lifecycle failed")
	}
	if err := app.SetTabsValue("workspace-tabs", "project"); err != nil {
		t.Fatal(err)
	}
	if !available(app, byID(app, "history-text")) || byID(app, "profile-tabs").Tabs.Value != "account" {
		t.Fatal("gallery roots failed to preserve independent values")
	}
	status := worldBounds(app, byID(app, "tabs-status"))
	if status.Y+status.H > 640 || status.W <= 0 {
		t.Fatalf("gallery status escaped standard viewport: %+v", status)
	}
}

func TestTabsGalleryNarrowWrapAndScroll(t *testing.T) {
	app, _ := TabsGallery(NeutralDark())
	r, _ := gpuRoutingRenderer(t, 1100, 636, 1, NeutralDark())
	app.MeasureWidget = r.MeasureWidget
	for _, width := range []float64{360, 420, 772, 1100} {
		if err := app.Layout(Rect{W: width, H: 636}); err != nil {
			t.Fatal(err)
		}
		profile := worldBounds(app, byID(app, "profile-tabs"))
		manual := worldBounds(app, byID(app, "manual-tabs"))
		if width < 640 && manual.Y <= profile.Y {
			t.Fatalf("%v: examples did not wrap", width)
		}
		if width >= 772 && manual.Y != profile.Y {
			t.Fatalf("%v: examples unexpectedly stacked", width)
		}
		for _, id := range []string{"profile-list", "manual-list", "account-name", "overview-help", "details-input", "project-list", "workspace-list", "tabs-status"} {
			b := worldBounds(app, byID(app, id))
			if b.X < 0 || b.X+b.W > width+.01 || b.W <= 0 {
				t.Fatalf("%v: %s escaped horizontal viewport: %+v", width, id, b)
			}
		}
		focusWidget(app, byID(app, "details-input"), true)
		b := worldBounds(app, byID(app, "details-input"))
		if b.Y < 0 || b.Y+b.H > 636 {
			t.Fatalf("%v: nested content cannot scroll into view: %+v", width, b)
		}
		if err := app.ScrollTo("tabs-scroll", 0, 0); err != nil {
			t.Fatal(err)
		}
		focusWidget(app, nil, false)
	}
	clickElement(t, app, "account::label")
	if app.Focused() != "account-name" {
		t.Fatal("gallery label did not focus its control")
	}
}
