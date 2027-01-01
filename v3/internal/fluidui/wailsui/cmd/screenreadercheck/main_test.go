package main

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestReaderFixtureUsesWindowViewport(t *testing.T) {
	model, err := newModel()
	if err != nil {
		t.Fatal(err)
	}
	for _, view := range []fluidui.Rect{{W: 840, H: 780}, {W: 1100, H: 900}} {
		if err := model.Layout(view); err != nil {
			t.Fatal(err)
		}
		page, _ := model.Lookup("page")
		content, _ := model.Lookup("content")
		if page.Bounds != view || content.Bounds.W != view.W {
			t.Fatalf("fixture clipped to default scroll size: page=%v content=%v viewport=%v", page.Bounds, content.Bounds, view)
		}
		name, _ := model.Bounds("name")
		if name.X < 0 || name.X+name.W > view.W || name.H < 24 {
			t.Fatalf("input outside usable viewport: %v", name)
		}
	}
}
