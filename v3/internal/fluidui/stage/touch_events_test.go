package stage

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func touchFixture(t *testing.T) (*fluidui.UI, *touchInput, *int) {
	t.Helper()
	app := fluidui.NewUI()
	clicks := new(int)
	if err := app.AddTree(fluidui.Button("Tap").ID("button").OnClick(func() { *clicks++ }).WithBounds(fluidui.Rect{X: 10, Y: 10, W: 100, H: 40}), fluidui.Input().ID("input").WithBounds(fluidui.Rect{X: 10, Y: 70, W: 200, H: 32})); err != nil {
		t.Fatal(err)
	}
	return app, &touchInput{}, clicks
}

func touchEvent(phase, contacts int, x, y float64) gpu.TouchEvent {
	return gpu.TouchEvent{ID: 1, Phase: phase, Contacts: contacts, X: x, Y: y}
}

func TestTouchEdgesWithinOneFrameActivateAndFocus(t *testing.T) {
	app, touch, clicks := touchFixture(t)
	touch.dispatchEvents(app, []gpu.TouchEvent{touchEvent(gpu.TouchStart, 1, 30, 30), touchEvent(gpu.TouchEnd, 0, 30, 30)}, true)
	if *clicks != 1 || touch.active {
		t.Fatalf("lost tap: clicks=%d active=%t", *clicks, touch.active)
	}
	touch.dispatchEvents(app, []gpu.TouchEvent{touchEvent(gpu.TouchStart, 1, 30, 80), touchEvent(gpu.TouchEnd, 0, 30, 80)}, true)
	if app.Focused() != "input" {
		t.Fatal("short editor tap lost focus")
	}
}

func TestTouchReleaseUsesFinalCoordinates(t *testing.T) {
	app, touch, clicks := touchFixture(t)
	touch.dispatchEvents(app, []gpu.TouchEvent{touchEvent(gpu.TouchStart, 1, 30, 30), touchEvent(gpu.TouchEnd, 0, 300, 30)}, true)
	if *clicks != 0 || touch.active {
		t.Fatalf("release outside clicked: %d", *clicks)
	}
}

func TestTouchCancelMultitouchAndFocusLossDoNotClick(t *testing.T) {
	for _, scenario := range []string{"cancel", "multiple", "focus"} {
		t.Run(scenario, func(t *testing.T) {
			app, touch, clicks := touchFixture(t)
			touch.dispatchEvents(app, []gpu.TouchEvent{touchEvent(gpu.TouchStart, 1, 30, 30)}, true)
			switch scenario {
			case "cancel":
				touch.dispatchEvents(app, []gpu.TouchEvent{touchEvent(gpu.TouchCancel, 0, 30, 30)}, true)
			case "multiple":
				second := touchEvent(gpu.TouchStart, 2, 40, 30)
				second.ID = 2
				touch.dispatchEvents(app, []gpu.TouchEvent{second, touchEvent(gpu.TouchEnd, 1, 30, 30)}, true)
				if !touch.blocked {
					t.Fatal("remaining contact unblocked early")
				}
			case "focus":
				touch.dispatchEvents(app, nil, false)
			}
			touch.dispatchEvents(app, []gpu.TouchEvent{touchEvent(gpu.TouchEnd, 0, 30, 30)}, true)
			if *clicks != 0 || touch.active || touch.blocked {
				t.Fatalf("cancel clicked or stuck: %d %+v", *clicks, touch)
			}
			touch.dispatchEvents(app, []gpu.TouchEvent{touchEvent(gpu.TouchStart, 1, 30, 30), touchEvent(gpu.TouchEnd, 0, 30, 30)}, true)
			if *clicks != 1 {
				t.Fatal("new gesture did not recover")
			}
		})
	}
}

func TestTouchQueuedDragKeepsSliderCaptureAcrossFrames(t *testing.T) {
	app := fluidui.NewUI()
	slider := &fluidui.Widget{ID: "slider", Kind: fluidui.SliderKind, Bounds: fluidui.Rect{X: 10, Y: 10, W: 180, H: 30}, Min: 0, Max: 100, Step: 1, Value: 30}
	if err := app.Add(slider); err != nil {
		t.Fatal(err)
	}
	touch := &touchInput{}
	touch.dispatchEvents(app, []gpu.TouchEvent{touchEvent(gpu.TouchStart, 1, 30, 20)}, true)
	for _, x := range []float64{60, 100, 130} {
		touch.dispatchEvents(app, []gpu.TouchEvent{touchEvent(gpu.TouchMove, 1, x, 20)}, true)
	}
	touch.dispatchEvents(app, []gpu.TouchEvent{touchEvent(gpu.TouchEnd, 0, 150, 20)}, true)
	if slider.Value < 70 || touch.active {
		t.Fatalf("drag lost final value: %g", slider.Value)
	}
}

func TestTouchOutAndBackScrollDoesNotActivateButton(t *testing.T) {
	app := fluidui.NewUI()
	app.ReducedMotion = true
	scroll := &fluidui.Widget{ID: "scroll", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 240, H: 180}, ContentHeight: 800}
	if err := app.Add(scroll); err != nil {
		t.Fatal(err)
	}
	clicks := 0
	button := fluidui.Button("Tap").ID("button").OnClick(func() { clicks++ }).WithBounds(fluidui.Rect{X: 10, Y: 80, W: 100, H: 40})
	button.Widget.Parent = "scroll"
	if err := app.AddTree(button); err != nil {
		t.Fatal(err)
	}
	touch := &touchInput{}
	touch.dispatchEvents(app, []gpu.TouchEvent{
		touchEvent(gpu.TouchStart, 1, 30, 100), touchEvent(gpu.TouchMove, 1, 30, 40), touchEvent(gpu.TouchMove, 1, 30, 100), touchEvent(gpu.TouchEnd, 0, 30, 100),
	}, true)
	if clicks != 0 || touch.active {
		t.Fatalf("out-and-back scroll clicked button: %d", clicks)
	}
}

func TestTouchCompletedGestureReleasesOwner(t *testing.T) {
	for _, cancel := range []bool{false, true} {
		app, touch, _ := touchFixture(t)
		end := touchEvent(gpu.TouchEnd, 0, 30, 30)
		if cancel {
			end.Phase = gpu.TouchCancel
		}
		touch.dispatchEvents(app, []gpu.TouchEvent{touchEvent(gpu.TouchStart, 1, 30, 30), end}, true)
		if touch.active || touch.owner != nil {
			t.Fatalf("completed gesture retained owner: cancel=%v", cancel)
		}
		replacement, _, _ := touchFixture(t)
		touch.dispatchEvents(replacement, nil, true)
		if touch.owner != nil || touch.deliveredOwner != nil {
			t.Fatal("empty drain retained prior UI")
		}
	}
}

func TestTouchFocusCancellationReleasesOwner(t *testing.T) {
	app, touch, _ := touchFixture(t)
	touch.dispatchEvents(app, []gpu.TouchEvent{touchEvent(gpu.TouchStart, 1, 30, 30)}, true)
	touch.dispatchEvents(app, nil, false)
	if touch.active || touch.owner != nil {
		t.Fatal("focus cancellation retained owner")
	}
}
