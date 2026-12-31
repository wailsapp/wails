package viewdoc

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A running window tells a screen reader what each control is called: a field by
// the label drawn beside it, and an icon button by its title.
func TestControlsAreNamedAsTheyAreShown(t *testing.T) {
	window := &Window{ID: "main", Width: 480, Height: 360, Root: &Node{ID: "page", Type: "page", Children: []*Node{
		{ID: "name", Type: "input", Props: map[string]any{"label": "Name"}},
		{ID: "agree", Type: "checkbox", Props: map[string]any{"label": "I agree"}},
		{ID: "more", Type: "iconbutton", Props: map[string]any{"icon": "ellipsis", "title": "More"}},
		{ID: "save", Type: "button", Props: map[string]any{"label": "Save"}},
	}}}
	widgets, _, err := BuildWidgets(window, "", false)
	if err != nil {
		t.Fatal(err)
	}
	ui := fluidui.NewUI()
	for _, w := range widgets {
		if err := ui.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	names := map[string]string{}
	for _, n := range ui.AccessibilityTree() {
		names[n.WidgetID] = n.Name
	}
	for id, want := range map[string]string{
		WidgetID("name") + "::control": "Name", WidgetID("agree") + "::control": "I agree", WidgetID("more"): "More", WidgetID("save"): "Save",
	} {
		if names[id] != want {
			t.Fatalf("%s is called %q, want %q (all: %v)", id, names[id], want, names)
		}
	}
}
