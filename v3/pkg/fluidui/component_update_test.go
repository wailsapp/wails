package fluidui

import (
	"strings"
	"testing"
)

func updateTestUI(t *testing.T) *UI {
	t.Helper()
	app := NewUI()
	app.MeasureWidget = func(w *Widget) (float64, float64) { return 10 * float64(len(w.Text)), 20 }
	if err := app.AddWidgets(
		&Widget{ID: "root", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Width: Px(400), Height: Px(300), AlignItems: AlignStart}},
		&Widget{ID: "title", Parent: "root", Kind: TextKind, Text: "one"},
		&Widget{ID: "save", Parent: "root", Kind: ButtonKind, Text: "Save"},
		&Widget{ID: "kind", Parent: "root", Kind: SelectKind, Options: []SelectOption{{Label: "A", Value: "a"}}},
	); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	return app
}

// An update changes the widgets it is given, where they are, and leaves every other
// widget as it was: the same widget, with what it holds.
func TestUpdateWidgetsChangesOnlyTheWidgetsItIsGiven(t *testing.T) {
	app := updateTestUI(t)
	title, save := app.byID["title"], app.byID["save"]
	identity, place := title.accessibilityID, title.Bounds
	save.Text = "Kept" // as an application changes a widget it looked up
	if err := app.Focus("save"); err != nil {
		t.Fatal(err)
	}
	if err := app.UpdateWidgets(&Widget{ID: "title", Parent: "root", Kind: TextKind, Text: "three!!"}); err != nil {
		t.Fatal(err)
	}
	if app.byID["title"] != title || app.byID["save"] != save {
		t.Fatal("an update replaced a widget")
	}
	if title.Text != "three!!" || save.Text != "Kept" {
		t.Fatalf("texts are %q and %q", title.Text, save.Text)
	}
	if title.accessibilityID != identity || app.Focused() != "save" {
		t.Fatal("an update lost the widget's identity or the focus")
	}
	if title.Bounds != place {
		t.Fatalf("before a layout the title is at %+v, not where it was, %+v", title.Bounds, place)
	}
	if err := app.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	if title.Bounds.W != 70 {
		t.Fatalf("the new text is laid out %v wide", title.Bounds.W)
	}
	if title.parent != app.byID["root"] {
		t.Fatal("the updated widget lost its parent")
	}
}

// A refused update changes nothing, whichever of its definitions is refused.
func TestARefusedUpdateChangesNothing(t *testing.T) {
	for _, bad := range []struct {
		name       string
		definition *Widget
		message    string
	}{
		{"an unknown widget", &Widget{ID: "gone", Parent: "root", Kind: TextKind}, "unknown widget"},
		{"another kind", &Widget{ID: "save", Parent: "root", Kind: LabelKind}, "can't make it"},
		{"another parent", &Widget{ID: "save", Parent: "title", Kind: ButtonKind}, "can't move it"},
		{"a kind that sets up more than itself", &Widget{ID: "kind", Parent: "root", Kind: SelectKind}, "can't be updated in place"},
		{"an invalid style", &Widget{ID: "save", Parent: "root", Kind: ButtonKind, Flex: &FlexStyle{Gap: -1}}, "nonnegative"},
		{"the same widget twice", &Widget{ID: "title", Parent: "root", Kind: TextKind}, "twice"},
	} {
		t.Run(bad.name, func(t *testing.T) {
			app := updateTestUI(t)
			title := app.byID["title"]
			err := app.UpdateWidgets(&Widget{ID: "title", Parent: "root", Kind: TextKind, Text: "changed"}, bad.definition)
			if err == nil || !strings.Contains(err.Error(), bad.message) {
				t.Fatalf("got %v, want an error about %q", err, bad.message)
			}
			if title.Text != "one" || app.byID["save"].Text != "Save" || app.byID["save"].Flex != nil {
				t.Fatal("a refused update changed a widget")
			}
		})
	}
}

// A text field being typed in keeps its caret and its text: an update leaves it to
// Replace, which knows how to give a field back.
func TestAnUpdateLeavesAFieldBeingTypedIn(t *testing.T) {
	app := NewUI()
	if err := app.AddWidgets(
		&Widget{ID: "root", Kind: FlexKind, Flex: &FlexStyle{Direction: Column}},
		&Widget{ID: "name", Parent: "root", Kind: InputKind, Text: "first"},
	); err != nil {
		t.Fatal(err)
	}
	if err := app.Focus("name"); err != nil {
		t.Fatal(err)
	}
	if err := app.UpdateWidgets(&Widget{ID: "name", Parent: "root", Kind: InputKind, Text: "second"}); err == nil || app.byID["name"].Text != "first" {
		t.Fatalf("an update of the focused field: %v, text %q", err, app.byID["name"].Text)
	}
}
