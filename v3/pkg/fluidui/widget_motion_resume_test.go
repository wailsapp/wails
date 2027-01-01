package fluidui

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

func TestRepeatingMotionResumesAfterReducedMotion(t *testing.T) {
	for _, kind := range []string{"tween", "delayed", "keyframes", "reverse"} {
		for _, startReduced := range []bool{false, true} {
			name := kind + "/toggle"
			if startReduced {
				name = kind + "/initially-reduced"
			}
			t.Run(name, func(t *testing.T) {
				tr := animations.TweenTransition(1, animations.Linear)
				tr.Repeat = -1
				spec := &MotionSpec{Initial: animations.NewProps().WithX(0), Animate: animations.NewProps().WithX(100), Transition: tr}
				switch kind {
				case "delayed":
					spec.Delay, spec.Transition.Delay, spec.Transition.RepeatDelay = .2, .4, .3
				case "keyframes":
					spec.Keyframes = []animations.Keyframe{
						{At: 0, Props: animations.NewProps().WithX(0)},
						{At: .5, Props: animations.NewProps().WithX(80)},
						{At: 1, Props: animations.NewProps().WithX(0)},
					}
				case "reverse":
					spec.Transition.RepeatType = animations.RepeatReverse
				}
				makeWidget := func(reduced bool) (*UI, *Widget) {
					app := NewUI()
					app.ReducedMotion = reduced
					w := &Widget{ID: "loop", Kind: CardKind, Bounds: Rect{W: 100, H: 40}, Motion: spec}
					addMotionWidget(t, app, w)
					app.StepEffects()
					return app, w
				}
				app, w := makeWidget(startReduced)
				reference, original := makeWidget(false)
				app.AnimationTime = .25
				app.StepEffects()
				app.ReducedMotion = true
				for _, now := range []float64{.25, .7, 1.1} {
					app.AnimationTime = now
					app.StepEffects()
					if got, _ := app.presentationMotion(w); got.X != 100 {
						t.Fatalf("reduced motion at %g: X=%g, want snapped target 100", now, got.X)
					}
					if app.HasPendingTimers() {
						t.Fatal("disabled loop must let the host sleep")
					}
				}
				app.ReducedMotion = false
				if !app.HasPendingTimers() {
					t.Fatal("re-enabled loop must request its next frame")
				}
				moving := false
				for _, now := range []float64{2.15, 2.45, 2.75} {
					app.AnimationTime, reference.AnimationTime = now, now
					app.StepEffects()
					reference.StepEffects()
					got, _ := app.presentationMotion(w)
					want, _ := reference.presentationMotion(original)
					if math.Abs(got.X-want.X) > 1e-8 {
						t.Fatalf("resumed X=%g at %g, uninterrupted timeline X=%g", got.X, now, want.X)
					}
					moving = moving || got.X != 100
				}
				if !moving {
					t.Fatal("loop remained at its reduced-motion target")
				}
			})
		}
	}
}

func TestFiniteMotionDoesNotReplayAfterReducedMotion(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "once", Kind: CardKind, Bounds: Rect{W: 100, H: 40}, Motion: &MotionSpec{
		Initial: animations.NewProps().WithX(0), Animate: animations.NewProps().WithX(100),
		Transition: animations.TweenTransition(1, animations.Linear),
	}}
	addMotionWidget(t, app, w)
	app.StepEffects()
	app.AnimationTime = .25
	app.StepEffects()
	app.ReducedMotion = true
	app.StepEffects()
	app.ReducedMotion = false
	app.AnimationTime = .5
	app.StepEffects()
	if got, _ := app.presentationMotion(w); got.X != 100 {
		t.Fatalf("settled one-shot restarted: X=%g", got.X)
	}
}
