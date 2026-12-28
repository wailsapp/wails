package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func ExampleUI_KeyDown_backspace() {
	app := fluidui.NewUI()
	field := &fluidui.Widget{ID: "note", Kind: fluidui.InputKind, Text: "e\u0301👩🏽‍💻🇦🇺1️⃣", Bounds: fluidui.Rect{W: 280, H: 36}}
	if err := app.Add(field); err != nil {
		panic(err)
	}
	app.KeyDown(fluidui.KeyTab, false)
	// Remove the keycap, flag and joined emoji as complete sequences.
	for range 3 {
		app.KeyDown(fluidui.KeyBackspace, false)
	}
	fmt.Println(field.Text == "e\u0301")
	// The next Backspace removes only the combining accent.
	app.KeyDown(fluidui.KeyBackspace, false)
	fmt.Println(field.Text)
	app.Undo(field.ID)
	fmt.Println(field.Text == "e\u0301")
	// Output:
	// true
	// e
	// true
}
