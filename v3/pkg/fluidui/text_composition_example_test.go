package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func ExampleUI_BeginTextInput() {
	app := fluidui.NewUI()
	field := fluidui.NewInput(fluidui.InputProps{Value: "Hello "}).ID("name").WithBounds(fluidui.Rect{W: 240, H: 36})
	if err := app.AddTree(field); err != nil {
		panic(err)
	}
	if err := app.Focus("name"); err != nil {
		panic(err)
	}
	if err := app.SetSelection("name", 6, 6); err != nil {
		panic(err)
	}
	session := app.BeginTextInput()
	context, ok := session.Context()
	if !ok {
		panic("no input context")
	}
	session.Update(fluidui.TextComposition{Text: "にほん", SelectionStart: 0, SelectionEnd: 3})
	fmt.Printf("%q\n", field.Widget.Text)
	session.Commit(fluidui.TextInputCommit{Before: context.Before, Text: "日本", After: context.After})
	fmt.Printf("%q\n", field.Widget.Text)
	app.Undo("name")
	fmt.Printf("%q\n", field.Widget.Text)
	// Output:
	// "Hello "
	// "Hello 日本"
	// "Hello "
}
