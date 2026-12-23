package fluidui

import "testing"

func TestPresentationBoundsFollowsCurrentFrameWithoutOwnTween(t *testing.T) {
	app := NewUI()
	app.Motion = DefaultMotion()
	target := &Widget{ID: "target", Kind: ButtonKind, Bounds: Rect{X: 20, Y: 20, W: 100, H: 40}, Inert: true}
	addWidget(t, app, target)
	var painted Rect
	proxy := &Widget{ID: "proxy", Kind: ContextMenuKind, Bounds: target.Bounds, LayoutTransition: &Transition{Duration: 3}, PresentationBounds: func() Rect { bounds, _ := app.Bounds("target"); return bounds }, Paint: func(_ *Renderer, b Rect) { painted = b }}
	addWidget(t, app, proxy)
	app.StepEffects()
	target.Bounds.X = 220
	app.StepEffects()
	r, _ := gpuRoutingRenderer(t, 500, 200, 1, NeutralLight())
	for _, now := range []float64{.02, .05, .1, .5} {
		app.AnimationTime = now
		app.StepEffects()
		want, _ := app.Bounds("target")
		got, _ := app.Bounds("proxy")
		app.Draw(r)
		if got != want || painted != want || app.hit(want.X+want.W/2, want.Y+want.H/2) != proxy {
			t.Fatalf("t=%v target=%+v proxy=%+v paint=%+v", now, want, got, painted)
		}
	}
	if proxy.Bounds.X != 20 {
		t.Fatal("presentation callback changed the layout target")
	}
}
