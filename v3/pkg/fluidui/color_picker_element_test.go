package fluidui

import (
	"image/color"
	"testing"
)

// TestColorPickerAsAnElement: the picker goes in a tree like any other element, binds to
// the UI that tree joins, and its edits arrive as they do from Widgets.
func TestColorPickerAsAnElement(t *testing.T) {
	var got color.NRGBA
	picker := NewColorPicker(ColorPickerOptions{Color: RGB(0x3a7bff), OnChange: func(c color.NRGBA) { got = c }})
	view := testUI(t, idNewCard("card", CardProps{Title: "Colour"}, picker.Element("tint")))
	if _, ok := view.Lookup("tint:hex"); !ok {
		t.Fatal("the picker's fields are not in the tree")
	}
	if w, _ := view.Lookup("tint"); w.Parent != "card::body" {
		t.Fatalf("the picker is under %q, not the card's body", w.Parent)
	}
	enter(t, view, "tint:hex", "#112233")
	if got != RGB(0x112233) || picker.Color() != RGB(0x112233) {
		t.Fatalf("after typing a colour: callback %v, picker %v", got, picker.Color())
	}
}
