package workspaces_test

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func ExampleWorkspace() {
	app := fluidui.NewUI()
	app.Viewport = fluidui.Rect{W: 1200, H: 800}
	workspace, err := workspaces.New(app, "editor", []workspaces.Panel{
		{ID: "library", Title: "Library", Side: workspaces.Left},
		{ID: "design", Title: "Design", Side: workspaces.Center},
		{ID: "inspector", Title: "Inspector", Side: workspaces.Right},
	})
	if err != nil {
		panic(err)
	}
	app.OnEvent = func(event fluidui.Event) {
		if workspace.HandleEvent(event) {
			return
		}
		// Handle application-specific component events here.
	}
	err = app.Add(&fluidui.Widget{ID: "search", Parent: workspace.ContentID("library"), Kind: fluidui.InputKind, Placeholder: "Find a component", Bounds: fluidui.Rect{X: 12, Y: 12, W: 180, H: 36}})
	if err != nil {
		panic(err)
	}
	if err = workspace.Layout(fluidui.Rect{Y: 60, W: 1200, H: 740}); err != nil {
		panic(err)
	}
	// Attach OnChange to application persistence. Snapshot's fields have JSON
	// tags; Restore validates decoded state before modifying mounted content.
	workspace.OnChange = func(state workspaces.State) { _ = state }
	if err = workspace.Move("library", workspaces.Right); err != nil {
		panic(err)
	}
	// Output:
}
