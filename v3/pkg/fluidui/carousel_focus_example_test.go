package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func ExampleUI_FocusWidget_carousel() {
	app := fluidui.NewUI()
	if err := app.Add(&fluidui.Widget{
		ID: "profile", Kind: fluidui.CarouselKind,
		Bounds: fluidui.Rect{X: 60, Y: 60, W: 320, H: 180},
	}); err != nil {
		panic(err)
	}
	for _, id := range []string{"name", "email", "notes"} {
		if err := app.Add(&fluidui.Widget{
			ID: id, Parent: "profile", Kind: fluidui.InputKind,
		}); err != nil {
			panic(err)
		}
	}
	if err := app.Layout(fluidui.Rect{W: 500, H: 300}); err != nil {
		panic(err)
	}
	// The offscreen field is revealed before focus is delivered. Tab and
	// Shift+Tab do the same while following the logical slide order.
	fmt.Println(app.FocusWidget("notes"))
	state, _ := app.CarouselState("profile")
	fmt.Println(state.Index)
	// Focus can also be placed on the carousel itself for arrow navigation.
	fmt.Println(app.FocusWidget("profile"))
	app.KeyDown(fluidui.KeyLeft, false)
	state, _ = app.CarouselState("profile")
	fmt.Println(state.Index)
	// Output:
	// true
	// 2
	// true
	// 1
}
