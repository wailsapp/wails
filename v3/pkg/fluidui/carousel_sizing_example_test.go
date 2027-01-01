package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func ExampleUI_CarouselSlidesInView() {
	app := fluidui.NewUI()
	_ = app.Add(&fluidui.Widget{ID: "photos", Kind: fluidui.CarouselKind,
		Bounds:   fluidui.Rect{X: 60, Y: 60, W: 320, H: 180},
		Carousel: &fluidui.CarouselOptions{Align: fluidui.CarouselStart}})
	for _, id := range []string{"first", "second", "third", "fourth", "fifth"} {
		_ = app.Add(&fluidui.Widget{ID: id, Parent: "photos", Kind: fluidui.FlexKind,
			Flex: &fluidui.FlexStyle{Basis: fluidui.Percent(50)}})
	}
	_ = app.Layout(fluidui.Rect{W: 500, H: 300})
	_ = app.SetCarouselIndex("photos", 1)
	visible, _ := app.CarouselSlidesInView("photos")
	state, _ := app.CarouselState("photos")
	fmt.Println(visible)
	fmt.Println(state.Index, state.Count)
	// Output:
	// [second third]
	// 1 4
}
