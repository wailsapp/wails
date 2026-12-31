package main

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestSceneKeepsPreviewAndControlsWithinTheirSurfaces(t *testing.T) {
	app, _, err := newDemoScene()
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(fluidui.Rect{W: 960, H: 680}); err != nil {
		t.Fatal(err)
	}
	want := map[string]fluidui.Rect{
		"demo-form":          {X: 40, Y: 120, W: 520, H: 400},
		"demo-form-labels":   {X: 40, Y: 120, W: 520, H: 400},
		"demo-preview":       {X: 596, Y: 120, W: 324, H: 400},
		"demo-art":           {X: 616, Y: 140, W: 284, H: 182},
		"demo-preview-title": {X: 616, Y: 327, W: 284, H: 24},
		"demo-name":          {X: 72, Y: 234, W: 456, H: 44},
	}
	for _, widget := range app.Inspect() {
		if bounds, ok := want[widget.ID]; ok {
			if widget.Bounds != bounds {
				t.Errorf("%s bounds = %+v, want %+v", widget.ID, widget.Bounds, bounds)
			}
			delete(want, widget.ID)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing widgets: %v", want)
	}
}
