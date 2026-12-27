package fluidui

import (
	"slices"
	"testing"
)

// SkipTab leaves a widget out of Tab and Shift+Tab, but it stays focusable.
func TestSkipTabLeavesTheTabOrderOnly(t *testing.T) {
	app := NewUI()
	for _, w := range []*Widget{
		{ID: "a", Kind: ButtonKind, Text: "A", Bounds: Rect{X: 0, W: 40, H: 20}},
		{ID: "b", Kind: ButtonKind, Text: "B", SkipTab: true, Bounds: Rect{X: 50, W: 40, H: 20}},
		{ID: "c", Kind: ButtonKind, Text: "C", Bounds: Rect{X: 100, W: 40, H: 20}},
	} {
		if err := app.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	if stops := app.TabStops(); !slices.Equal(stops, []string{"a", "c"}) {
		t.Fatalf("Tab stops %v", stops)
	}
	app.KeyDown(KeyTab, false)
	app.KeyDown(KeyTab, false)
	if got := app.Focused(); got != "c" {
		t.Fatalf("second Tab focused %q", got)
	}
	app.KeyDown(KeyTab, true)
	if got := app.Focused(); got != "a" {
		t.Fatalf("Shift+Tab focused %q", got)
	}
	if !app.FocusWidget("b") || app.Focused() != "b" {
		t.Fatal("a SkipTab widget could not be focused")
	}
}
