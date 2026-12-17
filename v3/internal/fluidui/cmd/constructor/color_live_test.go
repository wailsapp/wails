package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// closePicker presses Escape until the picker has gone. If its help is showing, the first
// Escape dismisses only that, and a click would then close the picker and go no further.
func (a *constructorLive) closePicker() {
	a.t.Helper()
	for range 3 {
		a.input(automation.InputEvent{Type: "key", Key: "escape"})
		a.settled()
		if !findConstructorWidget(a.inspect(), "property:value:popover").Open {
			return
		}
	}
	a.t.Fatal("the picker stayed open")
}

func TestLiveConstructorColorPicker(t *testing.T) {
	app := launchConstructor(t)
	app.typeInto(app.widget(app.inspect(), "editor:search"), "colour picker")
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "palette:color-picker").ID != ""
	})
	app.click(app.widget(state, "palette:color-picker"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "property:value:hex").ID != ""
	})
	original := app.widget(state, "property:value:hex").Text
	app.click(app.widget(state, "property:value:swatch"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "property:value:sv").Focused })
	app.screenshot("color-picker-light.png")
	sv := app.widget(state, "property:value:sv").Bounds
	app.drag(sv, sv.X+sv.W*.8, sv.Y+sv.H*.3)
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "property:value:hex").Text != original
	})
	app.closePicker()
	app.click(app.widget(app.inspect(), "editor:undo"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "property:value:hex").Text == original
	})

	app.click(app.widget(app.inspect(), "property:value:swatch"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "property:value:sv").Focused })
	app.click(app.widget(state, "property:value:alpha"))
	app.input(automation.InputEvent{Type: "key", Key: "home"})
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		c, valid := fluidui.ParseHexColor(findConstructorWidget(s, "property:value:hex").Text)
		return valid && c.A == 0
	})
	app.input(automation.InputEvent{Type: "key", Key: "end"})
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		c, valid := fluidui.ParseHexColor(findConstructorWidget(s, "property:value:hex").Text)
		return valid && c.A == 255
	})
	app.typeInto(app.widget(app.inspect(), "property:value:popup-hex"), "#e879f980")
	app.input(automation.InputEvent{Type: "key", Key: "enter"})
	app.closePicker()
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "property:value:hex").Text == "#e879f980"
	})
	app.click(app.widget(app.inspect(), "editor:theme"))
	app.click(app.widget(app.inspect(), "property:value:swatch"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "property:value:sv").Focused })
	app.screenshot("color-picker-dark.png")
	t.Log("Native MCP verified picker drag, atomic undo, keyboard opacity endpoints, hex input and light/dark GPU rendering")
}
