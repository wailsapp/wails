package stage

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
	"time"
)

func TestDemandPaintReusesSettledFramesAndInvalidates(t *testing.T) {
	g, paints := newPaintTestGame(t, true)
	g.PaintOnDemand = true
	g.Draw(nil)
	for i := 1; i < 120; i++ {
		g.frames = i
		g.UI.AnimationTime = float64(i) / 60
		g.stepAnimations()
		g.Draw(nil)
	}
	if *paints != 1 {
		t.Fatalf("idle scene painted %d times", *paints)
	}
	g.Invalidate()
	g.Draw(nil)
	if *paints != 2 {
		t.Fatal("external data invalidation was lost")
	}
	ticks := 0
	g.Tick = func() bool { ticks++; return ticks == 2 }
	g.stepAnimations()
	g.Draw(nil)
	g.stepAnimations()
	g.Draw(nil)
	if ticks != 2 || *paints != 3 {
		t.Fatal("application tick did not run during idle or invalidate")
	}
}

func TestDemandPaintFollowsTransitionThroughFinalFrame(t *testing.T) {
	app := fluidui.NewUI()
	app.Motion = fluidui.DefaultMotion()
	if err := app.Add(&fluidui.Widget{ID: "button", Kind: fluidui.ButtonKind, Bounds: fluidui.Rect{W: 100, H: 40}}); err != nil {
		t.Fatal(err)
	}
	g := &Stage{UI: app, PaintOnDemand: true, frameState: frameState{frameValid: true}}
	g.stepAnimations()
	app.PointerMove(20, 20)
	g.stepAnimations()
	if !g.needsRasterize() {
		t.Fatal("hover transition did not invalidate")
	}
	for _, now := range []float64{.07, .14} {
		g.frameValid = true
		app.AnimationTime = now
		g.stepAnimations()
		if !g.needsRasterize() {
			t.Fatalf("transition frame at %g did not invalidate", now)
		}
	}
	g.frameValid = true
	app.AnimationTime = .2
	g.stepAnimations()
	if g.needsRasterize() {
		t.Fatal("settled transition did not become idle")
	}
}

func TestDemandPaintWakesForDelayedHoverCardWithoutPointerMotion(t *testing.T) {
	app := fluidui.NewUI()
	delay := 100 * time.Millisecond
	var card *fluidui.Widget
	for _, w := range []*fluidui.Widget{
		{ID: "anchor", Kind: fluidui.ButtonKind, Bounds: fluidui.Rect{W: 100, H: 30}},
		{ID: "card", Kind: fluidui.HoverCardKind, HoverCard: &fluidui.HoverCardOptions{AnchorID: "anchor", OpenDelay: &delay}},
	} {
		card = w
		if err := app.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	app.PointerMove(20, 20)
	g := &Stage{UI: app, PaintOnDemand: true, frameState: frameState{frameValid: true}}
	g.stepAnimations()
	app.AnimationTime = .11
	g.frameValid = true
	g.stepAnimations()
	if !card.Open || !g.needsRasterize() {
		t.Fatal("delayed hover card did not wake idle renderer")
	}
}
