package stage

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

func pinchFixture(t *testing.T) (*fluidui.UI, *fluidui.PanZoom, *int) {
	t.Helper()
	app := fluidui.NewUI()
	surface, err := app.AddPanZoom(fluidui.PanZoomOptions{ID: "surface", Bounds: fluidui.Rect{X: 0, Y: 100, W: 400, H: 300}})
	if err != nil {
		t.Fatal(err)
	}
	clicks := new(int)
	if err := app.AddTree(fluidui.Button("Tap").ID("button").OnClick(func() { *clicks++ }).WithBounds(fluidui.Rect{X: 10, Y: 10, W: 200, H: 40})); err != nil {
		t.Fatal(err)
	}
	return app, surface, clicks
}

// at makes fingers from triples of id, x and y.
func at(values ...float64) []touchPoint {
	var fingers []touchPoint
	for i := 0; i < len(values); i += 3 {
		fingers = append(fingers, touchPoint{id: gpu.TouchID(values[i]), x: values[i+1], y: values[i+2]})
	}
	return fingers
}

func TestTwoFingersZoomAndMove(t *testing.T) {
	app, surface, _ := pinchFixture(t)
	touch := &touchInput{}
	touch.follow(app, at(1, 100, 200), true)
	touch.follow(app, at(1, 100, 200, 2, 200, 200), true)
	if surface.Viewport() != (flow.Viewport{Zoom: 1}) {
		t.Fatalf("the second finger moved it: %+v", surface.Viewport())
	}
	// The other way round, twice as far apart, and 30 to the right: what was in the
	// middle, at 150, 100 on the surface, is at 180, 100.
	touch.follow(app, at(2, 280, 200, 1, 80, 200), true)
	if got := surface.Viewport(); got.Zoom != 2 || math.Abs(got.X-(180-2*150)) > 1e-9 || math.Abs(got.Y-(100-2*100)) > 1e-9 {
		t.Fatalf("%+v", got)
	}
	// Off the surface, it is still what the fingers hold.
	touch.follow(app, at(1, 80, 20, 2, 280, 20), true)
	if got := surface.Viewport(); got.Zoom != 2 || math.Abs(got.Y-(-100-180)) > 1e-9 {
		t.Fatalf("%+v", got)
	}

	// The finger that stays does nothing.
	was := surface.Viewport()
	touch.follow(app, at(2, 280, 200), true)
	touch.follow(app, at(2, 100, 300), true)
	if surface.Viewport() != was {
		t.Fatalf("one finger went on: %+v", surface.Viewport())
	}
	touch.follow(app, nil, true)
	touch.follow(app, at(3, 200, 200), true)
	touch.follow(app, at(3, 210, 200), true)
	touch.follow(app, nil, true)
	if got := surface.Viewport(); got.X != was.X+10 || got.Zoom != 2 {
		t.Fatalf("the next finger does not pan: %+v, from %+v", got, was)
	}
}

func TestAPinchEndsWithOtherFingersOrFocus(t *testing.T) {
	for name, next := range map[string]struct {
		fingers []touchPoint
		focused bool
	}{
		"third":    {at(1, 0, 200, 2, 300, 200, 3, 50, 250), true},
		"replaced": {at(1, 0, 200, 3, 300, 200), true},
		"focus":    {at(1, 0, 200, 2, 300, 200), false},
	} {
		t.Run(name, func(t *testing.T) {
			app, surface, _ := pinchFixture(t)
			touch := &touchInput{}
			touch.follow(app, at(1, 100, 200, 2, 200, 200), true)
			touch.follow(app, next.fingers, next.focused)
			touch.follow(app, at(1, 100, 200, 2, 300, 200), true)
			if surface.Viewport().Zoom != 1 || !touch.blocked || touch.two.on {
				t.Fatalf("it went on: %+v, %+v", surface.Viewport(), touch)
			}
			touch.follow(app, nil, true)
			touch.follow(app, at(1, 100, 200, 2, 200, 200), true)
			touch.follow(app, at(1, 100, 200, 2, 300, 200), true)
			if surface.Viewport().Zoom != 2 {
				t.Fatal("the next pinch does nothing")
			}
		})
	}
}

func TestTwoFingersElsewhereStillCancel(t *testing.T) {
	app, surface, clicks := pinchFixture(t)
	touch := &touchInput{}
	touch.follow(app, at(1, 30, 30), true)
	touch.follow(app, at(1, 30, 30, 2, 90, 30), true)
	touch.follow(app, at(1, 30, 30), true)
	touch.follow(app, nil, true)
	if *clicks != 0 || touch.active || touch.blocked || surface.Viewport().Zoom != 1 {
		t.Fatalf("clicks %d, %+v", *clicks, touch)
	}
	touch.follow(app, at(1, 30, 30), true)
	touch.follow(app, nil, true)
	if *clicks != 1 {
		t.Fatal("a tap stopped working")
	}
}
