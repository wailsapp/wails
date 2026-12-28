package fluidui

import "testing"

// A dialog or sheet whose content is named with ContentID, and which is itself named
// with ID afterwards, lays that content out inside itself under its title.
func TestNamedDialogContentIsLaidOutInside(t *testing.T) {
	for _, tc := range []struct {
		name  string
		build func() Element
	}{
		{"dialog", func() Element {
			return NewDialog(DialogProps{Title: "Edit profile", Description: "Make changes.", Options: DialogOptions{ContentID: "body"}},
				NewFlex(FlexStyle{Direction: Column, Gap: 12, Width: Px(280)},
					NewInput(InputProps{Placeholder: "Your name"}).ID("name"),
					NewButton("Done", ButtonProps{CloseTarget: "panel"})).ID("body")).ID("panel")
		}},
		{"sheet", func() Element {
			return NewSheet(SheetProps{Title: "Settings", Description: "Change things.", Options: SheetOptions{ContentID: "body"}},
				NewFlex(FlexStyle{Direction: Column, Gap: 12},
					NewInput(InputProps{Placeholder: "Display name"}).ID("name"),
					NewButton("Save", ButtonProps{CloseTarget: "panel"})).ID("body")).ID("panel")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := NewUI()
			r, err := newTestRenderer(600, 400, 1, NeutralLight())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(r.Close)
			app.MeasureWidget = r.MeasureWidget
			if err := app.AddTree(tc.build()); err != nil {
				t.Fatal(err)
			}
			if err := app.OpenOverlay("panel"); err != nil {
				t.Fatal(err)
			}
			if err := app.Layout(Rect{W: 600, H: 400}); err != nil {
				t.Fatal(err)
			}
			panel, name := app.screenBounds(app.byID["panel"]), app.screenBounds(app.byID["name"])
			if name.X < panel.X || name.Y < panel.Y+40 || name.X+name.W > panel.X+panel.W+0.5 || name.Y+name.H > panel.Y+panel.H+0.5 {
				t.Fatalf("the input %+v is not inside the %s %+v under its title", name, tc.name, panel)
			}
		})
	}
}
