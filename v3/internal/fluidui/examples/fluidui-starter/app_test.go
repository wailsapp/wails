// These tests are tutorial section 10. They never create a window or a GPU
// device. They exercise the retained
// widget tree, callbacks and layout directly, which is why app.go keeps the
// model independent of Ebitengine.
package main

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestStudioStateThemeAndLayout(t *testing.T) {
	s, err := newStudio(true)
	if err != nil {
		t.Fatalf("newStudio: %v", err)
	}
	if !s.dark || s.themeLabel.Text != "Dark" {
		t.Fatalf("initial theme: dark=%t label=%q", s.dark, s.themeLabel.Text)
	}

	var themes []bool
	s.onTheme = func(dark bool) { themes = append(themes, dark) }
	s.setDark(false)
	if s.dark || s.themeLabel.Text != "Light" {
		t.Fatalf("light theme not applied: dark=%t label=%q", s.dark, s.themeLabel.Text)
	}
	if len(themes) != 1 || themes[0] {
		t.Fatalf("onTheme calls=%v, want [false]", themes)
	}
	if s.status.Text != "Theme: Light" {
		t.Fatalf("status=%q", s.status.Text)
	}
	if w, _ := s.ui.Lookup("theme"); w == nil || w.Checked {
		t.Fatal("theme switch did not follow setDark(false)")
	}

	if err := s.ui.Layout(fluidui.Rect{W: 1280, H: 840}); err != nil {
		t.Fatalf("layout: %v", err)
	}
	app, ok := s.ui.Lookup("app")
	if !ok {
		t.Fatal("app root was not registered")
	}
	if app.Bounds.W != 1280 || app.Bounds.H != 840 {
		t.Fatalf("root bounds = %+v", app.Bounds)
	}
	canvas, ok := s.ui.Lookup("canvas")
	if !ok {
		t.Fatal("custom canvas was not registered")
	}
	if canvas.Bounds.W <= 0 || canvas.Bounds.H <= 0 {
		t.Fatalf("custom canvas bounds = %+v", canvas.Bounds)
	}
	if canvas.Bounds.W > 1280 || canvas.Bounds.H > 840 {
		t.Fatalf("canvas escaped the viewport: %+v", canvas.Bounds)
	}

	// The model must also lay out at the minimum window size.
	if err := s.ui.Layout(fluidui.Rect{W: 960, H: 700}); err != nil {
		t.Fatalf("narrow layout: %v", err)
	}
	canvas, _ = s.ui.Lookup("canvas")
	if canvas.Bounds.W <= 0 || canvas.Bounds.H <= 0 {
		t.Fatalf("narrow canvas bounds = %+v", canvas.Bounds)
	}
}

func TestStudioDialogsResetAndNavigation(t *testing.T) {
	s, err := newStudio(false)
	if err != nil {
		t.Fatalf("newStudio: %v", err)
	}

	if err := s.ui.OpenOverlay("export-dialog"); err != nil {
		t.Fatalf("open dialog: %v", err)
	}
	if dialog, ok := s.ui.Lookup("export-dialog"); !ok || !dialog.Open {
		t.Fatalf("export dialog did not open: %+v", dialog)
	}
	if err := s.ui.CloseOverlay("export-dialog"); err != nil {
		t.Fatalf("close dialog: %v", err)
	}
	if dialog, _ := s.ui.Lookup("export-dialog"); dialog.Open {
		t.Fatal("export dialog did not close")
	}

	s.exposure, s.showGrid, s.highQuality = 92, false, false
	setValue(s.ui, "exposure", 92)
	if w, _ := s.ui.Lookup("show-grid"); w != nil {
		w.Checked = false
	}
	if w, _ := s.ui.Lookup("quality"); w != nil {
		w.Checked = false
	}
	s.reset()
	if s.exposure != defaultExposure || s.saturation != defaultSaturation || s.glow != defaultGlow || !s.showGrid || !s.highQuality {
		t.Fatalf("reset state = exposure %.0f saturation %.0f glow %.0f grid %t quality %t",
			s.exposure, s.saturation, s.glow, s.showGrid, s.highQuality)
	}
	if w, _ := s.ui.Lookup("exposure"); w == nil || w.Value != defaultExposure {
		t.Fatalf("exposure widget was not reset: %+v", w)
	}
	if s.status.Text != "Adjustments reset" {
		t.Fatalf("reset status=%q", s.status.Text)
	}

	s.setGrid(false)
	if w, _ := s.ui.Lookup("grid-toggle"); w == nil || w.Checked {
		t.Fatal("panel grid toggle did not follow setGrid(false)")
	}
	if w, _ := s.ui.Lookup("show-grid"); w == nil || w.Checked {
		t.Fatal("inspector grid switch did not follow setGrid(false)")
	}
	s.setGrid(true)
	if w, _ := s.ui.Lookup("grid-toggle"); w == nil || !w.Checked {
		t.Fatal("panel grid toggle did not follow setGrid(true)")
	}
	if w, _ := s.ui.Lookup("show-grid"); w == nil || !w.Checked {
		t.Fatal("inspector grid switch did not follow setGrid(true)")
	}

	s.selectSection("layers", "Layers")
	if s.active != "layers" {
		t.Fatalf("active section=%q", s.active)
	}
	if w, _ := s.ui.Lookup("nav-canvas"); w == nil {
		t.Fatal("canvas nav was not registered")
	} else if w.Variant != fluidui.Ghost {
		t.Fatalf("canvas nav variant=%v", w.Variant)
	}
	if w, _ := s.ui.Lookup("nav-layers"); w == nil {
		t.Fatal("layers nav was not registered")
	} else if w.Variant != fluidui.Secondary {
		t.Fatalf("layers nav variant=%v", w.Variant)
	}
	if s.status.Text != "Layers workspace" {
		t.Fatalf("nav status=%q", s.status.Text)
	}
}
