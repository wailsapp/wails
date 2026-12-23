package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func ExampleUI_ScrollCarouselTo() {
	app := fluidui.NewUI()
	if err := app.Add(&fluidui.Widget{
		ID: "photos", Kind: fluidui.CarouselKind,
		Bounds: fluidui.Rect{X: 60, Y: 60, W: 320, H: 180},
	}); err != nil {
		panic(err)
	}
	for _, id := range []string{"first", "second", "third"} {
		if err := app.Add(&fluidui.Widget{ID: id, Parent: "photos", Kind: fluidui.FlexKind}); err != nil {
			panic(err)
		}
	}
	if err := app.Layout(fluidui.Rect{W: 500, H: 300}); err != nil {
		panic(err)
	}
	if err := app.ScrollCarouselTo("photos", 2); err != nil {
		panic(err)
	}
	state, _ := app.CarouselState("photos")
	fmt.Println("selected:", state.Index)

	// Native adapters advance this clock and repaint automatically. Custom
	// hosts supply elapsed seconds and repaint whenever StepEffects is true.
	app.AnimationTime = .1
	fmt.Println("repaint:", app.StepEffects())

	// An explicit jump cancels any remaining animation, even at the same index.
	if err := app.SetCarouselIndex("photos", 2); err != nil {
		panic(err)
	}
	third, _ := app.Bounds("third")
	fmt.Println("at snap:", third.X == 60)
	// Output:
	// selected: 2
	// repaint: true
	// at snap: true
}
