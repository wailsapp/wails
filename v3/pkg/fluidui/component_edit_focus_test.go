package fluidui

import "testing"

func editedFieldFixture(t *testing.T, build func() []*Widget) *UI {
	t.Helper()
	app := NewUI()
	if err := app.AddWidgets(build()...); err != nil {
		t.Fatal(err)
	}
	app.Layout(Rect{W: 400, H: 300})
	if !app.FocusWidget("field") {
		t.Fatal("no focus")
	}
	if err := app.SetSelection("field", 0, 5); err != nil {
		t.Fatal(err)
	}
	return app
}

func TestReplaceKeepsTheFieldBeingEdited(t *testing.T) {
	form := func(text string, kind Kind) func() []*Widget {
		return func() []*Widget {
			return []*Widget{
				{ID: "form", Kind: FlexKind, Bounds: Rect{W: 200, H: 100}},
				{ID: "field", Parent: "form", Kind: kind, Text: text, Bounds: Rect{W: 200, H: 30}},
			}
		}
	}
	selection := func(app *UI) (int, int) {
		anchor, caret, _ := app.Selection("field")
		return anchor, caret
	}
	t.Run("the same text keeps the selection", func(t *testing.T) {
		app := editedFieldFixture(t, form("hello", InputKind))
		if err := app.Replace("form", form("hello", InputKind)()...); err != nil {
			t.Fatal(err)
		}
		if app.Focused() != "field" {
			t.Fatalf("focused %q", app.Focused())
		}
		if anchor, caret := selection(app); anchor != 0 || caret != 5 {
			t.Fatalf("selection %d to %d", anchor, caret)
		}
		app.TextInput("x")
		if text := app.byID["field"].Text; text != "x" {
			t.Fatalf("typing over the selection gave %q", text)
		}
	})
	t.Run("new text keeps focus and no selection", func(t *testing.T) {
		app := editedFieldFixture(t, form("hello", InputKind))
		if err := app.Replace("form", form("hi", InputKind)()...); err != nil {
			t.Fatal(err)
		}
		if app.Focused() != "field" {
			t.Fatalf("focused %q", app.Focused())
		}
		if anchor, caret := selection(app); anchor != 2 || caret != 2 {
			t.Fatalf("selection %d to %d", anchor, caret)
		}
	})
	t.Run("a field that did not come back loses focus", func(t *testing.T) {
		app := editedFieldFixture(t, form("hello", InputKind))
		if err := app.Replace("form", &Widget{Kind: FlexKind, Bounds: Rect{W: 200, H: 100}}); err != nil {
			t.Fatal(err)
		}
		if app.Focused() != "" {
			t.Fatalf("focused %q", app.Focused())
		}
	})
	t.Run("a different kind of widget loses focus", func(t *testing.T) {
		app := editedFieldFixture(t, form("hello", InputKind))
		if err := app.Replace("form", form("hello", ButtonKind)()...); err != nil {
			t.Fatal(err)
		}
		if app.Focused() != "" {
			t.Fatalf("focused %q", app.Focused())
		}
	})
}
