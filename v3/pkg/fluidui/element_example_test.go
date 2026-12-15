package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"time"
)

func ExampleUI_AddTree() {
	app := fluidui.NewUI()
	form := fluidui.NewCard("profile", fluidui.CardProps{},
		fluidui.NewLabel("name-label", "Display name"),
		fluidui.NewInput("name", fluidui.InputProps{
			Placeholder: "Enter a name",
			OnChange:    func(value string) { fmt.Println("Name:", value) },
		}),
		fluidui.NewButton("save", "Save", fluidui.ButtonProps{OnClick: func() { fmt.Println("Saved") }}),
	).WithBounds(fluidui.Rect{W: 320, H: 220})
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
	help := fluidui.NewButton("help", "Help", fluidui.ButtonProps{}).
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
	save := fluidui.NewButton("save", "Save", fluidui.ButtonProps{}).
		WithTooltipOptions(fluidui.TooltipOptions{MaxWidth: 240, CollisionPadding: 8}).
		WithTooltipContent(
			fluidui.NewText("save-title", "Save your changes", fluidui.TextProps{Size: 12, Weight: 600}),
			fluidui.NewFlex("save-shortcut", fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, AlignItems: fluidui.AlignCenter},
				fluidui.NewText("save-label", "Shortcut", fluidui.TextProps{Size: 12}),
				fluidui.NewKbd("save-key", "Ctrl+S")),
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
