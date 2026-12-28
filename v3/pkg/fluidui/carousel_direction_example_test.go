package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func ExampleDirection() {
	app := fluidui.NewUI()
	app.ReducedMotion = true
	root := &fluidui.Widget{ID: "root", Kind: fluidui.ScrollAreaKind,
		Bounds: fluidui.Rect{W: 500, H: 300}, Direction: fluidui.RightToLeft}
	carousel := &fluidui.Widget{ID: "photos", Parent: root.ID, Kind: fluidui.CarouselKind,
		Bounds: fluidui.Rect{X: 60, Y: 60, W: 320, H: 180}}
	for _, widget := range []*fluidui.Widget{root, carousel} {
		if err := app.Add(widget); err != nil {
			panic(err)
		}
	}
	for _, id := range []string{"first", "second", "third", "fourth"} {
		if err := app.Add(&fluidui.Widget{ID: id, Parent: carousel.ID, Kind: fluidui.FlexKind,
			Flex: &fluidui.FlexStyle{Basis: fluidui.Percent(50)}}); err != nil {
			panic(err)
		}
	}
	view := fluidui.Rect{W: 500, H: 300}
	if err := app.Layout(view); err != nil {
		panic(err)
	}
	first, _ := app.Bounds("first")
	second, _ := app.Bounds("second")
	fmt.Println("inherited RTL:", first.X > second.X)

	app.FocusWidget(carousel.ID)
	app.KeyDown(fluidui.KeyLeft, false)
	state, _ := app.CarouselState(carousel.ID)
	fmt.Println("Left Arrow selects:", state.Index)

	// A local value overrides the parent's direction. Mutate retained widgets
	// on the UI update goroutine, then lay out the resulting geometry.
	carousel.Direction = fluidui.LeftToRight
	if err := app.Layout(view); err != nil {
		panic(err)
	}
	first, _ = app.Bounds("first")
	second, _ = app.Bounds("second")
	fmt.Println("explicit LTR:", first.X < second.X)
	// Output:
	// inherited RTL: true
	// Left Arrow selects: 1
	// explicit LTR: true
}
