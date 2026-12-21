package fluidui_test

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

// The tree a window shows, without a window: this is what the content function
// of window.Content returns.
func Example() {
	var toasts *fluidui.Toaster
	screen := fluidui.FlexColumn(
		fluidui.Text("Notes").ID("title").FontSize(24).Weight(600),
		fluidui.Textarea().ID("note").Placeholder("Write something").Fluid().Grow(1),
		fluidui.Button("Save").ID("save").OnClick(func() {
			if _, err := toasts.Add(fluidui.ToastOptions{Title: "Saved"}); err != nil {
				fmt.Println(err)
			}
		}),
		fluidui.NewToaster(fluidui.ToasterOptions{}).ID("toasts").Into(&toasts),
	).ID("root").Padding(24).Gap(12).Size(640, 480)

	app := fluidui.NewUI()
	if err := app.AddTree(screen); err != nil {
		panic(err)
	}
	if err := app.Layout(fluidui.Rect{W: 640, H: 480}); err != nil {
		panic(err)
	}
	if err := app.Focus("save"); err != nil {
		panic(err)
	}
	app.KeyDown(fluidui.KeyEnter, false)
	fmt.Println(toasts.State()[0].Title)
	// Output: Saved
}

// A controller changes a widget after it is on screen.
func ExampleElement_Into() {
	var table *fluidui.DataTable
	columns := []fluidui.DataTableColumn{{ID: "name"}}
	orders := fluidui.NewDataTable(fluidui.DataTableOptions{Columns: columns}).ID("orders").Into(&table)

	app := fluidui.NewUI()
	if err := app.AddTree(orders); err != nil {
		panic(err)
	}
	if err := table.SetRows([]fluidui.DataTableRow{{ID: "a", Cells: map[string]string{"name": "Ada"}}}); err != nil {
		panic(err)
	}
	fmt.Println(table.State().TotalRows)
	// Output: 1
}

// Highlighting takes a language from pkg/fluidui/syntax.
func ExampleNewTextView() {
	source := fluidui.NewTextView(fluidui.TextViewOptions{Text: "package main\n", Language: syntax.Go, LineNumbers: true}).ID("source").Size(400, 200)
	fmt.Println(source.Err())
	// Output: <nil>
}
