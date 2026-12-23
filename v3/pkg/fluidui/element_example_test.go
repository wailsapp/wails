package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"time"
)

func ExampleUI_AddTree() {
	app := fluidui.NewUI()
	form := fluidui.NewCard(fluidui.CardProps{},
		fluidui.NewLabel("Display name").ID("name-label"),
		fluidui.NewInput(fluidui.InputProps{
			Placeholder: "Enter a name",
			OnChange:    func(value string) { fmt.Println("Name:", value) },
		}).ID("name"),
		fluidui.NewButton("Save", fluidui.ButtonProps{OnClick: func() { fmt.Println("Saved") }}).ID("save"),
	).ID("profile").WithBounds(fluidui.Rect{W: 320, H: 220})
	if err := app.AddTree(form); err != nil {
		panic(err)
	}
	if err := app.Layout(fluidui.Rect{W: 640, H: 480}); err != nil {
		panic(err)
	}
	if err := app.Focus("name"); err != nil {
		panic(err)
	}
	app.TextInput("Ada")
	// Output: Name: Ada
}

func ExampleElement_WithTooltipOptions() {
	app := fluidui.NewUI()
	app.TooltipTiming = fluidui.TooltipTiming{
		OpenDelay: 400 * time.Millisecond,
		SkipDelay: 300 * time.Millisecond,
	}
	instant := time.Duration(0)
	help := fluidui.NewButton("Help", fluidui.ButtonProps{}).ID("help").
		WithTooltip("Open the project guide").
		WithTooltipOptions(fluidui.TooltipOptions{
			Side:      fluidui.TooltipRight,
			OpenDelay: &instant,
		})
	if err := app.AddTree(help); err != nil {
		panic(err)
	}
	fmt.Println(help.Widget.Tooltip)
	// Output: Open the project guide
}

func ExampleElement_WithTooltipContent() {
	app := fluidui.NewUI()
	save := fluidui.NewButton("Save", fluidui.ButtonProps{}).ID("save").
		WithTooltipOptions(fluidui.TooltipOptions{MaxWidth: 240, CollisionPadding: 8}).
		WithTooltipContent(
			fluidui.NewText("Save your changes", fluidui.TextProps{Size: 12, Weight: 600}).ID("save-title"),
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, AlignItems: fluidui.AlignCenter},
				fluidui.NewText("Shortcut", fluidui.TextProps{Size: 12}).ID("save-label"),
				fluidui.NewKbd("Ctrl+S").ID("save-key")).ID("save-shortcut"),
		)
	if err := app.AddTree(save); err != nil {
		panic(err)
	}
	if err := app.Focus("save"); err != nil {
		panic(err)
	}
	fmt.Println(app.Focused())
	// Output: save
}
