package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func ExampleUI_AddTreeView() {
	app := fluidui.NewUI()
	tree, err := app.AddTreeView(fluidui.TreeViewOptions{
		ID: "files", Nodes: []fluidui.TreeNode{
			{ID: "src", Text: "Source", Branch: true},
			{ID: "main", Parent: "src", Text: "main.go"},
		}, OnSelect: func(id string) { fmt.Println("Selected:", id) },
	})
	if err != nil {
		panic(err)
	}
	if err = tree.SetExpanded("src", true); err != nil {
		panic(err)
	}
	if err = app.Focus("files"); err != nil {
		panic(err)
	}
	app.KeyDown(fluidui.KeyRight, false)
	fmt.Println(tree.State().Selected)
	// Output:
	// Selected: main
	// main
}
