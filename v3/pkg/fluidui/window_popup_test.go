package fluidui_test

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Clicking off an open menu closes it, on a window handle as anywhere: while one is
// open, the handle does not take the press to move the window.
func TestAWindowHandleLetsAPressCloseAnOpenMenu(t *testing.T) {
	app := fluidui.NewUI()
	for _, w := range []*fluidui.Widget{
		{ID: "bar", Kind: fluidui.CustomKind, WindowDrag: true, Bounds: fluidui.Rect{W: 400, H: 50}},
		{ID: "menu", Kind: fluidui.DropdownKind, Text: "Menu", Bounds: fluidui.Rect{X: 4, Y: 8, W: 32, H: 34}, Options: []fluidui.SelectOption{{Value: "a", Label: "A"}}},
	} {
		if err := app.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	if err := app.Layout(fluidui.Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	if !app.WindowDragAt(uihost.Key{}, 200, 20) {
		t.Fatal("the bar does not move the window")
	}
	if err := app.OpenMenu("menu"); err != nil {
		t.Fatal(err)
	}
	app.Update(0)
	if app.WindowDragAt(uihost.Key{}, 200, 20) {
		t.Fatal("with the menu open, a press on the bar moves the window")
	}
	app.PointerDown(200, 20)
	app.PointerUp(200, 20)
	if app.SelectOpen("menu") {
		t.Fatal("the press did not close the menu")
	}
	if !app.WindowDragAt(uihost.Key{}, 200, 20) {
		t.Fatal("the bar no longer moves the window")
	}
}
