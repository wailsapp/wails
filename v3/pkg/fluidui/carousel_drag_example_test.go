package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func ExampleUI_PointerMove_carouselDrag() {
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

	// Native adapters supply the clock and input. A custom host advances elapsed
	// seconds before dispatching this frame's events, repainting as needed.
	app.PointerDown(300, 80)
	for frame := 1; frame <= 240; frame++ {
		app.AnimationTime = float64(frame) / 60
		app.StepEffects()
		switch frame {
		case 3:
			app.PointerMove(270, 80)
		case 6:
			app.PointerMove(230, 80)
		case 8:
			app.PointerUp(230, 80)
			state, _ := app.CarouselState("photos")
			fmt.Println("selected on release:", state.Index)
		}
	}
	second, _ := app.Bounds("second")
	fmt.Println("settled at snap:", second.X == 60)
	app.AnimationTime += 1.0 / 60
	fmt.Println("idle repaint:", app.StepEffects())
	// Output:
	// selected on release: 1
	// settled at snap: true
	// idle repaint: false
}
