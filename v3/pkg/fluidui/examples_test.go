package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func ExampleUI_AddSidebar() {
	app := fluidui.NewUI()
	sidebar, err := app.AddSidebar(fluidui.SidebarOptions{
		ID: "navigation",
		Items: []fluidui.SidebarItem{
			{Value: "home", Text: "Home"},
			{Value: "projects", Text: "Projects"},
		},
		Header: []fluidui.Element{fluidui.NewLabel("brand", "Workspace")},
	})
	if err != nil {
		panic(err)
	}
	if err := app.Layout(fluidui.Rect{W: 1200, H: 800}); err != nil {
		panic(err)
	}
	if err := sidebar.SetActive("projects"); err != nil {
		panic(err)
	}
	if err := sidebar.SetCollapsed(true); err != nil {
		panic(err)
	}
	fmt.Println(sidebar.State().Active, sidebar.State().Collapsed)
	// Output: projects true
}

func ExampleNewDirection() {
	app := fluidui.NewUI()
	actions := fluidui.NewFlex("actions", fluidui.FlexStyle{Direction: fluidui.Row, Width: fluidui.Px(200), Height: fluidui.Px(40)},
		fluidui.NewButton("first", "First", fluidui.ButtonProps{}).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(80)}),
		fluidui.NewButton("second", "Second", fluidui.ButtonProps{}).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(80)}),
	)
	page := fluidui.NewDirection("page", fluidui.RightToLeft, actions)
	if err := app.AddTree(page); err != nil {
		panic(err)
	}
	if err := app.Layout(fluidui.Rect{W: 400, H: 200}); err != nil {
		panic(err)
	}
	first, _ := app.Bounds("first")
	second, _ := app.Bounds("second")
	fmt.Println(first.X > second.X)
	// Output: true
}
