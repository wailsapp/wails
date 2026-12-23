package gallery

import (
	"testing"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestChoiceGalleryReanchorsPopupAndPreservesSelection(t *testing.T) {
	for _, width := range []float64{360, 420, 772} {
		app, _ := FlexGallery(NeutralDark())
		if err := app.Layout(Rect{W: width, H: 636}); err != nil {
			t.Fatal(err)
		}
		input := byID(app, "choice-framework::input")
		focusWidget(app, input, true)
		if err := app.SetComboboxSelection("choice-framework", "svelte"); err != nil {
			t.Fatal(err)
		}
		if err := app.OpenCombobox("choice-framework"); err != nil {
			t.Fatal(err)
		}
		popup := byID(app, "choice-framework::popover")
		for _, nextWidth := range []float64{width, 900, width} {
			if err := app.Layout(Rect{W: nextWidth, H: 636}); err != nil {
				t.Fatal(err)
			}
			state, err := app.ComboboxState("choice-framework")
			if err != nil || state.Value != "svelte" || state.Query != "SvelteKit" || !state.Open {
				t.Fatalf("after resize to %g: state=%+v err=%v", nextWidth, state, err)
			}
			b := worldBounds(app, popup)
			if b.W <= 0 || b.H <= 0 || b.X < 0 || b.Y < 0 || b.X+b.W > nextWidth || b.Y+b.H > 636 {
				t.Fatalf("popup escaped %gpx viewport: %+v", nextWidth, b)
			}
			if app.Focused() != input.ID {
				t.Fatalf("resize moved editing focus to %q", app.Focused())
			}
		}
		_ = app.CloseCombobox("choice-framework")
		focusWidget(app, byID(app, "choice-context"), true)
		app.KeyDown(KeyF10, true)
		if !app.SelectOpen("choice-context") {
			t.Fatal("Shift+F10 did not open the context target inside the scrolled card")
		}
		app.KeyDown(KeyEnd, false)
		app.KeyDown(KeyEnter, false)
		if !byID(app, "choice-context").Options[3].Checked {
			t.Fatal("keyboard context action did not toggle the last enabled item")
		}
		if value, _ := app.ComboboxState("choice-framework"); value.Value != "svelte" {
			t.Fatal("context interaction changed the independent combobox selection")
		}
	}
}
