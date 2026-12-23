package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func ExampleNewDockWorkspace() {
	editor := fluidui.NewTextarea(fluidui.InputProps{Value: "Retained draft"}).ID("editor")
	workspace, err := fluidui.NewDockWorkspace([]fluidui.DockPanel{
		{ID: "editor", Title: "Editor", Content: editor, MinWidth: 240},
		{ID: "files", Title: "Files", Content: fluidui.NewText("main.go", fluidui.TextProps{}).ID("files")},
	}, fluidui.DockLayout{Version: 1, Root: &fluidui.DockNode{
		ID: "documents", Tabs: []string{"editor", "files"}, Active: "editor",
	}})
	if err != nil {
		panic(err)
	}
	app := fluidui.NewUI()
	if err := workspace.Mount(app, fluidui.DockMountOptions{ID: "workspace"}); err != nil {
		panic(err)
	}
	if err := app.Layout(fluidui.Rect{W: 1000, H: 700}); err != nil {
		panic(err)
	}
	if err := workspace.Float("editor", fluidui.Rect{X: .2, Y: .1, W: .6, H: .7}); err != nil {
		panic(err)
	}
	saved, err := workspace.SaveJSON()
	if err != nil {
		panic(err)
	}
	if err := workspace.RestoreJSON(saved); err != nil {
		panic(err)
	}
	fmt.Println(workspace.Layout().Root.Active, len(workspace.Layout().Floating), editor.Widget.Text)
	// Output: files 1 Retained draft
}
