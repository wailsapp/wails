package fluidui

import (
	"slices"
	"testing"
)

// A layer raised over an open dialog takes presses, focus and Escape above
// it, and the dialog stays open below it; lowered, the dialog blocks it
// again.
func TestRaisedLayerSitsAboveAnOpenDialog(t *testing.T) {
	ui := NewUI()
	clicks := map[string]int{}
	click := func(e Event) {
		if e.Type == Click {
			clicks[e.ID]++
		}
	}
	addWidget(t, ui, &Widget{ID: "behind", Kind: ButtonKind, Text: "Behind", Bounds: Rect{10, 10, 80, 30}, OnEvent: click})
	dialog := &Widget{ID: "dialog", Kind: DialogKind, Bounds: Rect{100, 100, 300, 200}}
	addWidget(t, ui, dialog)
	addWidget(t, ui, &Widget{ID: "inside", Kind: ButtonKind, Text: "Inside", Parent: "dialog", Bounds: Rect{20, 40, 100, 30}, OnEvent: click})
	addWidget(t, ui, &Widget{ID: "layer", Kind: FlexKind, Bounds: Rect{450, 100, 200, 150}})
	addWidget(t, ui, &Widget{ID: "panel-button", Kind: ButtonKind, Text: "Panel", Parent: "layer", Bounds: Rect{10, 10, 100, 30}, OnEvent: click})
	press := func(x, y float64) { ui.PointerDown(x, y); ui.PointerUp(x, y) }

	if err := ui.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	if ui.available(ui.byID["panel-button"]) {
		t.Fatal("a dialog open over the tree should block the layer")
	}
	if err := ui.RaiseLayer("layer"); err != nil {
		t.Fatal(err)
	}
	if !ui.RaisedLayer("layer") || !slices.Equal(ui.OverlayStack(), []string{"dialog", "layer"}) {
		t.Fatalf("stack %v, want the layer above the dialog", ui.OverlayStack())
	}
	if !ui.available(ui.byID["panel-button"]) || ui.available(ui.byID["behind"]) {
		t.Fatal("the raised layer should be available and the tree behind the dialog still blocked")
	}
	order := ui.paintOrder()
	if order[len(order)-1].ID != "panel-button" {
		t.Fatalf("paint order ends with %q, want the raised layer's button last", order[len(order)-1].ID)
	}
	press(460, 120) // on the layer's button
	if clicks["panel-button"] != 1 || !dialog.Open {
		t.Fatalf("press on the raised layer: clicks %v, dialog open %v; want the button clicked and the dialog still open", clicks, dialog.Open)
	}
	press(130, 150) // the dialog below stays usable
	if clicks["inside"] != 1 {
		t.Fatalf("clicks %v, want the dialog's button clicked under a raised layer", clicks)
	}
	// Escape goes to the application while the layer is on top.
	escapes := 0
	ui.OnKey = func(key Key, _ Modifiers) bool {
		if key == KeyEscape {
			escapes++
			return true
		}
		return false
	}
	_ = ui.Focus("panel-button")
	ui.KeyDown(KeyEscape, false)
	if escapes != 1 || !dialog.Open {
		t.Fatalf("Escape reached OnKey %d times, dialog open %v: want the layer's owner to take it", escapes, dialog.Open)
	}
	// A popover opened from inside the layer stays above it when the layer
	// is raised again.
	addWidget(t, ui, &Widget{ID: "pop", Kind: PopoverKind, Parent: "layer", Bounds: Rect{10, 50, 120, 60}})
	if err := ui.OpenOverlay("pop"); err != nil {
		t.Fatal(err)
	}
	if err := ui.RaiseLayer("layer"); err != nil {
		t.Fatal(err)
	}
	if got := ui.OverlayStack(); !slices.Equal(got, []string{"dialog", "layer", "pop"}) {
		t.Fatalf("stack %v after raising again, want the popover kept above its layer", got)
	}
	_ = ui.CloseOverlay("pop")
	ui.LowerLayer("layer")
	if ui.RaisedLayer("layer") || ui.available(ui.byID["panel-button"]) {
		t.Fatal("lowered, the layer should be back with the tree and blocked by the dialog")
	}
	press(460, 120) // outside the dialog: it closes, the layer's button isn't clicked
	if clicks["panel-button"] != 1 || dialog.Open {
		t.Fatalf("clicks %v, dialog open %v: a press outside the dialog should close it and go no further", clicks, dialog.Open)
	}
	// Focus in the dialog below a raised layer: Escape closes the dialog.
	_ = ui.OpenOverlay("dialog")
	_ = ui.RaiseLayer("layer")
	_ = ui.Focus("inside")
	ui.KeyDown(KeyEscape, false)
	if dialog.Open || escapes != 1 {
		t.Fatalf("dialog open %v, OnKey Escapes %d: Escape with focus in the dialog should close it", dialog.Open, escapes)
	}
	if err := ui.RaiseLayer("dialog"); err == nil {
		t.Fatal("raising an overlay should be refused")
	}
	_ = ui.RaiseLayer("layer")
	if err := ui.RemoveTree("layer"); err != nil {
		t.Fatal(err)
	}
	if len(ui.raised) != 0 || len(ui.OverlayStack()) != 0 {
		t.Fatalf("raised %v, stack %v after removing the raised layer", ui.raised, ui.OverlayStack())
	}
}
