package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"time"
)

func ExampleTooltipTiming() {
	app := fluidui.NewUI()
	app.TooltipTiming = fluidui.TooltipTiming{
		OpenDelay: 700 * time.Millisecond,
		SkipDelay: 300 * time.Millisecond,
	}
	instant := time.Duration(0)
	err := app.Add(&fluidui.Widget{
		ID: "help", Kind: fluidui.ButtonKind,
		Bounds: fluidui.Rect{X: 40, Y: 80, W: 120, H: 36},
		Text:   "Help", Tooltip: "Move the pointer onto this text",
		TooltipOptions: &fluidui.TooltipOptions{OpenDelay: &instant},
	})
	fmt.Println(err)
	fmt.Println(app.TooltipTiming.OpenDelay, app.TooltipTiming.SkipDelay)
	// Output:
	// <nil>
	// 700ms 300ms
}

func ExampleTooltipOptions() {
	app := fluidui.NewUI()
	app.Viewport = fluidui.Rect{W: 320, H: 300}
	err := app.Add(&fluidui.Widget{
		ID: "help", Kind: fluidui.ButtonKind,
		Bounds: fluidui.Rect{X: 120, Y: 5, W: 80, H: 30},
		Text:   "Help", Tooltip: "More information",
		TooltipOptions: &fluidui.TooltipOptions{
			Side:             fluidui.TooltipTop,
			Align:            fluidui.TooltipStart,
			SideOffset:       4,
			CollisionPadding: 8,
		},
	})
	// Near the top edge, automatic placement flips below the trigger.
	fmt.Println(err)
	// Output: <nil>
}

func ExampleTooltipOptions_wrappedText() {
	app := fluidui.NewUI()
	app.Viewport = fluidui.Rect{W: 320, H: 400}
	err := app.Add(&fluidui.Widget{
		ID: "save", Kind: fluidui.ButtonKind,
		Bounds: fluidui.Rect{X: 20, Y: 200, W: 100, H: 32}, Text: "Save",
		Tooltip:        "Save your changes before switching to another workspace.",
		TooltipOptions: &fluidui.TooltipOptions{MaxWidth: 220, CollisionPadding: 8},
	})
	// Draw after viewport changes to reflow and update the tooltip's hit region.
	fmt.Println(err)
	// Output: <nil>
}
