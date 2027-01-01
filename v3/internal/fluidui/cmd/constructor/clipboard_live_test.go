package main

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestLiveCopyPasteAndArrows copies, pastes, cuts and moves components in the real
// application with the keys and the menu a person uses.
func TestLiveCopyPasteAndArrows(t *testing.T) {
	app := launchProject(t, reorderProject(t))
	row := []string{"small", "large", "mid"}
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "design-hit:small") })
	expectOrder(t, "at first", across(t, state, row...), row...)
	key := func(name string, meta bool) {
		t.Helper()
		app.input(automation.InputEvent{Type: "key", Key: name, Meta: meta})
	}
	appears := func(id string) {
		t.Helper()
		app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "design-hit:"+id) })
	}

	// Copy and Paste: a second one, beside the first, and selected.
	app.click(app.widget(state, "design-hit:small"))
	key("c", true)
	if canUndo(t, app.at()) {
		t.Fatal("Copy changed the document")
	}
	key("v", true)
	appears("button_1")
	row = []string{"small", "button_1", "large", "mid"}
	state = app.at()
	expectOrder(t, "after Copy and Paste", across(t, state, row...), row...)
	if first, copy := findConstructorWidget(state, "design:small").Bounds, findConstructorWidget(state, "design:button_1").Bounds; math.Abs(copy.W-first.W) > .5 || math.Abs(copy.H-first.H) > .5 {
		t.Fatalf("the copy is %v by %v, and the first %v by %v", copy.W, copy.H, first.W, first.H)
	}
	app.screenshot("clipboard-pasted.png")

	// The arrows move what was pasted along its Row, and not across it.
	key("right", false)
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "design:button_1").Bounds.X > findConstructorWidget(s, "design:large").Bounds.X
	})
	expectOrder(t, "after Right", across(t, app.at(), row...), "small", "large", "button_1", "mid")
	key("up", false)
	key("down", false)
	expectOrder(t, "after Up and Down in a Row", across(t, app.at(), row...), "small", "large", "button_1", "mid")
	key("left", false)
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "design:button_1").Bounds.X < findConstructorWidget(s, "design:large").Bounds.X
	})

	// In a Column it is Up and Down.
	column := []string{"c0", "c1", "c2"}
	app.click(app.widget(app.at(), "design-hit:c1"))
	key("left", false)
	expectOrder(t, "after Left in a Column", across(t, app.at(), column...), column...)
	key("up", false)
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "design:c1").Bounds.Y < findConstructorWidget(s, "design:c0").Bounds.Y
	})
	expectOrder(t, "after Up", across(t, app.at(), column...), "c1", "c0", "c2")

	// Cut takes it out in one step, and Paste puts it at the end of the layout Cut left selected.
	key("x", true)
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return !hasWidget(s, "design-hit:c1") })
	key("z", true)
	appears("c1")
	expectOrder(t, "after Cut and Undo", across(t, app.at(), column...), "c1", "c0", "c2")
	key("x", true)
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return !hasWidget(s, "design-hit:c1") })
	key("v", true)
	appears("button_2")
	expectOrder(t, "after Cut and Paste", across(t, app.at(), "c0", "c2", "button_2"), "c0", "c2", "button_2")

	// The component's own menu pastes too, after the one it was opened on.
	mid := app.widget(app.at(), "design-hit:mid").Bounds
	app.input(automation.InputEvent{Type: "click", Button: "right", X: mid.X + mid.W/2, Y: mid.Y + mid.H/2})
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return menuRow(s, "Paste").ID != "" })
	for _, label := range []string{"Cut", "Copy", "Paste"} {
		if menuRow(state, label).Disabled {
			t.Fatalf("%s is off in the menu of a component, with something to paste", label)
		}
	}
	app.screenshot("clipboard-menu.png")
	app.menuChoose("Paste")
	appears("button_3")
	row = []string{"small", "button_1", "large", "mid", "button_3"}
	expectOrder(t, "after the menu's Paste", across(t, app.at(), row...), row...)
}
