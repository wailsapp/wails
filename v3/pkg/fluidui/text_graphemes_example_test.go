package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func ExampleUI_SetSelection_graphemes() {
	app := fluidui.NewUI()
	field := &fluidui.Widget{ID: "name", Kind: fluidui.InputKind, Text: "ae\u0301z", Bounds: fluidui.Rect{W: 240, H: 36}}
	if err := app.Add(field); err != nil {
		panic(err)
	}
	app.KeyDown(fluidui.KeyTab, false)
	if err := app.SetSelection(field.ID, 1, 1); err != nil {
		panic(err)
	}
	// Right skips the complete e + combining acute accent.
	app.KeyDown(fluidui.KeyRight, false)
	anchor, caret, _ := app.Selection(field.ID)
	fmt.Println(anchor, caret)
	// Explicit rune ranges can still replace just the accent.
	if err := app.SetSelection(field.ID, 3, 2); err != nil {
		panic(err)
	}
	app.TextInput("\u0300")
	fmt.Println(field.Text == "ae\u0300z")
	app.Undo(field.ID)
	anchor, caret, _ = app.Selection(field.ID)
	fmt.Println(anchor, caret)
	// Output:
	// 3 3
	// true
	// 3 2
}
