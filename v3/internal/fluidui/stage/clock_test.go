package stage

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
	"time"
)

func TestUIClockControlsTimersBeforeScriptedInput(t *testing.T) {
	app := fluidui.NewUI()
	toaster, err := app.AddToaster(fluidui.ToasterOptions{ID: "notifications"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := toaster.Add(fluidui.ToastOptions{Title: "Saved", Duration: time.Second}); err != nil {
		t.Fatal(err)
	}
	elapsed := time.Duration(0)
	game := &Stage{UI: app, animationStart: time.Now().Add(-time.Minute),
		UIClock: func() time.Duration { return elapsed }, ScriptedInput: func(*fluidui.UI) error { return nil }, hostInput: hostInput{clipboardBound: true}}
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if state := toaster.State(); len(state) != 1 || state[0].Remaining != time.Second {
		t.Fatalf("wall time expired a frozen notification: %+v", state)
	}
	elapsed = time.Second
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if len(toaster.State()) != 0 {
		t.Fatal("explicit clock advancement did not expire the notification")
	}
}

func TestCarouselMotionInvalidatesRetainedFrames(t *testing.T) {
	app := fluidui.NewUI()
	if err := app.AddTree(fluidui.NewCarousel(fluidui.CarouselProps{},
		fluidui.NewFlex(fluidui.FlexStyle{}).ID("one"), fluidui.NewFlex(fluidui.FlexStyle{}).ID("two")).ID("carousel").WithBounds(fluidui.Rect{X: 60, Y: 60, W: 320, H: 180})); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(fluidui.Rect{W: 500, H: 400}); err != nil {
		t.Fatal(err)
	}
	elapsed := time.Duration(0)
	g := &Stage{UI: app, UIClock: func() time.Duration { return elapsed }}
	if err := app.CarouselNext("carousel"); err != nil {
		t.Fatal(err)
	}
	before := g.invalidations
	elapsed = 100 * time.Millisecond
	g.updateComponents()
	if g.invalidations == before {
		t.Fatal("animation did not invalidate retained frame")
	}
	elapsed = 5 * time.Second
	g.updateComponents()
	before = g.invalidations
	elapsed = 6 * time.Second
	g.updateComponents()
	if g.invalidations != before {
		t.Fatal("idle carousel kept invalidating retained frame")
	}
}
