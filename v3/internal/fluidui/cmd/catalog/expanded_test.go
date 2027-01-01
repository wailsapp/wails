package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestExpandedExamplesUseValidNativeControls(t *testing.T) {
	catalog, err := gallery.NewComponentCatalog(fluidui.NeutralDark())
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range gallery.Components() {
		if err := catalog.Select(entry.ID); err != nil {
			t.Fatalf("%s: %v", entry.ID, err)
		}
		if err := catalog.UI.Layout(fluidui.Rect{W: 1200, H: 800}); err != nil {
			t.Fatal(err)
		}
		if err := expandExample(catalog); err != nil {
			t.Fatalf("%s: %v", entry.ID, err)
		}
		if entry.ID == "dialog" || entry.ID == "sheet" || entry.ID == "alert-dialog" || entry.ID == "popover" {
			w, ok := catalog.UI.Lookup("demo-overlay")
			if !ok || !w.Open {
				t.Fatalf("%s did not open", entry.ID)
			}
		}
	}
}
