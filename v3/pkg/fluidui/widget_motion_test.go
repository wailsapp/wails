package fluidui

import (
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

type motionRecordingGPU struct {
	recordingGPU
	compositions  []Composition
	textStyles    map[int]Transform
	textOpacities map[int]float64
}

func (g *motionRecordingGPU) Compose(_ Rect, options Composition, draw func()) {
	g.compositions = append(g.compositions, options)
	draw()
}

func (g *motionRecordingGPU) TextWithEffect(_ Rect, label string, _ float64, _ int, _ color.Color, _ bool, _ float64, effect TextEffect) {
	g.texts++
	if g.textStyles == nil {
		g.textStyles = map[int]Transform{}
		g.textOpacities = map[int]float64{}
	}
	for offset := range len(label) {
		if transform, opacity, ok := effect.TextUnitStyle(label, offset); ok {
			g.textStyles[offset] = transform
			g.textOpacities[offset] = opacity
		}
	}
}

func motionTestRenderer(t *testing.T) (*Renderer, *motionRecordingGPU) {
	t.Helper()
	backend := &motionRecordingGPU{recordingGPU: recordingGPU{width: 400, height: 300, scale: 1, opacity: 1}}
	r, err := newGPURenderer(400, 300, 1, NeutralDark(), backend)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	return r, backend
}

func addMotionWidget(t *testing.T, ui *UI, w *Widget) {
	t.Helper()
	if err := ui.Add(w); err != nil {
		t.Fatal(err)
	}
}

func TestMotionSpecEntranceAndSettle(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "card", Kind: CardKind, Bounds: Rect{X: 20, Y: 20, W: 180, H: 90}, Motion: &MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(20).WithScale(.9),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.TweenTransition(.2, animations.Linear),
	}}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	if !ui.StepEffects() {
		t.Fatal("first step must report an entrance change")
	}
	if transform, ok := ui.presentationMotion(w); !ok || math.Abs(transform.Y-20) > 1e-9 || math.Abs(transform.ScaleX-.9) > 1e-9 {
		t.Fatalf("initial transform = %+v ok=%v", transform, ok)
	}
	if opacity, ok := ui.motionOpacity(w); !ok || opacity != 0 {
		t.Fatalf("initial opacity = %v ok=%v", opacity, ok)
	}

	ui.AnimationTime = .1
	if !ui.StepEffects() {
		t.Fatal("mid animation must repaint")
	}
	if transform, _ := ui.presentationMotion(w); math.Abs(transform.Y-10) > 1e-6 {
		t.Fatalf("mid Y = %v", transform.Y)
	}
	if opacity, _ := ui.motionOpacity(w); math.Abs(opacity-.5) > 1e-6 {
		t.Fatalf("mid opacity = %v", opacity)
	}

	ui.AnimationTime = .2
	ui.StepEffects()
	if transform, _ := ui.presentationMotion(w); transform.Y != 0 || transform.ScaleX != 1 {
		t.Fatalf("settled transform = %+v", transform)
	}
	if opacity, _ := ui.motionOpacity(w); opacity != 1 {
		t.Fatalf("settled opacity = %v", opacity)
	}
	ui.AnimationTime = .3
	if ui.StepEffects() {
		t.Fatal("settled declarative motion must become idle")
	}
}

func TestMotionSpecSpringAndReducedMotion(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "panel", Kind: CardKind, Bounds: Rect{W: 100, H: 100}, Motion: &MotionSpec{
		Initial:    animations.NewProps().WithX(-40),
		Animate:    animations.NewProps().WithX(0),
		Transition: animations.SpringTransition(animations.SpringStiff()),
	}}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	ui.StepEffects()
	ui.AnimationTime = .05
	ui.StepEffects()
	if transform, _ := ui.presentationMotion(w); transform.X <= -40 || transform.X >= 0 {
		t.Fatalf("spring mid X = %v", transform.X)
	}
	ui.ReducedMotion = true
	ui.AnimationTime = .06
	if !ui.StepEffects() {
		t.Fatal("reduced motion must settle in one step")
	}
	if transform, _ := ui.presentationMotion(w); transform.X != 0 {
		t.Fatalf("reduced motion X = %v", transform.X)
	}
	ui.AnimationTime = .07
	if ui.StepEffects() {
		t.Fatal("reduced motion should then be idle")
	}
	ui.ReducedMotion = false
	ui.AnimationTime = .08
	if !ui.StepEffects() {
		t.Fatal("removing reduced motion must restore the target")
	}
}

func TestMotionSpecGestureTargets(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "button", Kind: ButtonKind, Bounds: Rect{X: 10, Y: 10, W: 120, H: 32}, Text: "Action", Motion: &MotionSpec{
		Initial:    animations.NewProps().WithOpacity(1),
		Animate:    animations.NewProps().WithOpacity(1),
		WhileHover: animations.NewProps().WithScale(1.1),
		WhileTap:   animations.NewProps().WithScale(.9),
		Transition: animations.TweenTransition(.05, animations.Linear),
	}}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	ui.StepEffects()

	ui.PointerMove(50, 20)
	ui.AnimationTime = .1
	ui.StepEffects() // retarget starts from the displayed scale
	ui.AnimationTime = .15
	ui.StepEffects()
	if transform, _ := ui.presentationMotion(w); transform.ScaleX <= 1 {
		t.Fatalf("hover scale = %v", transform.ScaleX)
	}

	ui.PointerDown(50, 20)
	ui.AnimationTime = .2
	ui.StepEffects()
	ui.AnimationTime = .25
	ui.StepEffects()
	if transform, _ := ui.presentationMotion(w); transform.ScaleX >= .99 {
		t.Fatalf("tap scale = %v", transform.ScaleX)
	}
	ui.PointerUp(50, 20)
	ui.AnimationTime = .3
	ui.StepEffects()
	ui.AnimationTime = .35
	ui.StepEffects()
	if transform, _ := ui.presentationMotion(w); transform.ScaleX <= 1 {
		t.Fatalf("released scale = %v", transform.ScaleX)
	}
}

func TestMotionWipeReachesSharedComposition(t *testing.T) {
	ui := NewUI()
	r, backend := motionTestRenderer(t)
	w := &Widget{ID: "panel", Kind: CardKind, Bounds: Rect{X: 10, Y: 10, W: 120, H: 80}, Motion: &MotionSpec{
		Initial:    animations.NewProps().WithWipe(animations.Wipe{Shape: animations.WipeRect, Progress: 0}),
		Animate:    animations.NewProps().WithWipe(animations.Wipe{Shape: animations.WipeRect, Progress: 1}),
		Transition: animations.TweenTransition(.2, animations.Linear),
	}}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	ui.StepEffects()
	ui.AnimationTime = .1
	ui.StepEffects()
	ui.Draw(r)
	if len(backend.compositions) == 0 {
		t.Fatal("wipe did not reach the shared composition")
	}
	last := backend.compositions[len(backend.compositions)-1]
	if last.Wipe == nil || math.Abs(last.Wipe.Progress-.5) > 1e-6 {
		t.Fatalf("wipe composition = %+v", last.Wipe)
	}
}

func TestTextMotionSamplesUnitsAndStagger(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "title", Kind: LabelKind, Bounds: Rect{W: 260, H: 40}, Text: "abc", Motion: &MotionSpec{
		Animate: animations.NewProps(),
		Text: &TextMotion{
			From:       animations.NewProps().WithOpacity(0).WithY(12),
			To:         animations.NewProps(),
			Transition: animations.TweenTransition(.1, animations.Linear),
			Stagger:    .05,
		},
	}}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	if !ui.StepEffects() {
		t.Fatal("text motion did not start")
	}
	effect := ui.textEffect(w)
	if effect == nil {
		t.Fatal("missing text effect")
	}
	if transform, opacity, ok := effect.TextUnitStyle("abc", 0); !ok || opacity != 0 || transform.Y != 12 {
		t.Fatalf("first unit at start = %+v %v ok=%v", transform, opacity, ok)
	}
	if _, opacity, _ := effect.TextUnitStyle("abc", 2); opacity != 0 {
		t.Fatalf("staggered unit started early: %v", opacity)
	}
	ui.AnimationTime = .05
	ui.StepEffects()
	if _, opacity, _ := effect.TextUnitStyle("abc", 0); math.Abs(opacity-.5) > 1e-6 {
		t.Fatalf("first unit mid = %v", opacity)
	}
	if _, opacity, _ := effect.TextUnitStyle("abc", 1); opacity != 0 {
		t.Fatalf("second unit should still be waiting: %v", opacity)
	}
	ui.AnimationTime = .3
	ui.StepEffects()
	for i := range 3 {
		if transform, opacity, _ := effect.TextUnitStyle("abc", i); opacity != 1 || transform.Y != 0 {
			t.Fatalf("unit %d settled = %+v %v", i, transform, opacity)
		}
	}
	ui.AnimationTime = .4
	if ui.StepEffects() {
		t.Fatal("settled text motion must stop repainting")
	}
	if effect := ui.textEffect(w); effect != nil && !ui.ReducedMotion {
		// The effect remains usable for a host-driven repaint; it is idle.
		if _, opacity, _ := effect.TextUnitStyle("abc", 0); opacity != 1 {
			t.Fatalf("idle text opacity = %v", opacity)
		}
	}
}

func TestTextMotionWordsAndLines(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "copy", Kind: TextKind, Bounds: Rect{W: 400, H: 60}, Text: "one two three", Motion: &MotionSpec{
		Animate: animations.NewProps(),
		Text: &TextMotion{
			Split:      animations.SplitWords,
			From:       animations.NewProps().WithOpacity(0),
			To:         animations.NewProps().WithOpacity(1),
			Transition: animations.TweenTransition(.1, animations.Linear),
			Stagger:    .1,
		},
	}}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	ui.StepEffects()
	effect := ui.textEffect(w)
	if transform, opacity, ok := effect.TextUnitStyle("one two three", 5); !ok || opacity != 0 {
		t.Fatalf("second word at start = %+v %v ok=%v", transform, opacity, ok)
	}
	ui.AnimationTime = .15
	ui.StepEffects()
	if _, opacity, _ := effect.TextUnitStyle("one two three", 5); math.Abs(opacity-.5) > 1e-6 {
		t.Fatalf("second word mid = %v", opacity)
	}
}

func TestMotionSpecRemovalRestoresPlainWidget(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "card", Kind: CardKind, Bounds: Rect{W: 100, H: 40}, Motion: &MotionSpec{
		Initial: animations.NewProps().WithX(30),
		Animate: animations.NewProps().WithX(30),
	}}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	ui.StepEffects()
	if transform, _ := ui.presentationMotion(w); transform.X != 30 {
		t.Fatalf("motion transform = %+v", transform)
	}
	w.Motion = nil
	ui.AnimationTime = .1
	if !ui.StepEffects() {
		t.Fatal("removing motion must request one repaint")
	}
	if _, ok := ui.presentationMotion(w); ok {
		t.Fatal("removed motion still affects presentation")
	}
}

func TestRemoveAnimatedKeepsPaintingThenDetaches(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 400, H: 300}
	w := &Widget{ID: "toast", Kind: CardKind, Bounds: Rect{X: 20, Y: 20, W: 180, H: 48}, Text: "Saved", Motion: &MotionSpec{
		Initial:    animations.NewProps().WithOpacity(1),
		Animate:    animations.NewProps().WithOpacity(1),
		Exit:       animations.NewProps().WithOpacity(0).WithY(-8),
		Transition: animations.TweenTransition(.2, animations.Linear),
	}}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	ui.StepEffects()
	if err := ui.RemoveAnimated(w.ID); err != nil {
		t.Fatal(err)
	}
	if got, ok := ui.Lookup(w.ID); !ok || got != w {
		t.Fatal("exit removed the widget immediately")
	}
	if !w.Inert {
		t.Fatal("exiting widget still accepts input")
	}
	if ui.hit(50, 30) == w {
		t.Fatal("exiting widget is still hit-testable")
	}
	ui.AnimationTime = .1
	ui.StepEffects()
	if _, ok := ui.Lookup(w.ID); !ok {
		t.Fatal("exit finished too early")
	}
	if opacity, _ := ui.motionOpacity(w); math.Abs(opacity-.5) > 1e-6 {
		t.Fatalf("exit mid opacity = %v", opacity)
	}
	ui.AnimationTime = .2
	ui.StepEffects()
	if _, ok := ui.Lookup(w.ID); ok {
		t.Fatal("settled exit did not detach the widget")
	}
}

func TestRemoveAnimatedWithoutExitIsImmediate(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "plain", Kind: CardKind, Bounds: Rect{W: 10, H: 10}}
	addMotionWidget(t, ui, w)
	if err := ui.RemoveAnimated(w.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok := ui.Lookup(w.ID); ok {
		t.Fatal("a widget without Exit should be removed immediately")
	}
}

func TestReducedMotionFinishesExistingExitAndRemovalOnce(t *testing.T) {
	for _, spring := range []bool{false, true} {
		name := "tween"
		transition := animations.TweenTransition(.2, animations.Linear)
		if spring {
			name = "spring"
			transition = animations.SpringTransition(animations.SpringStiff())
		}
		t.Run(name, func(t *testing.T) {
			ui := NewUI()
			w := &Widget{ID: "notice", Kind: FlexKind, Bounds: Rect{W: 180, H: 48}, Motion: &MotionSpec{
				Animate: animations.NewProps().WithOpacity(1), Exit: animations.NewProps().WithOpacity(0).WithY(-8), Transition: transition,
			}}
			child := &Widget{ID: "action", Parent: w.ID, Kind: ButtonKind, Bounds: Rect{W: 100, H: 32}}
			addMotionWidget(t, ui, w)
			addMotionWidget(t, ui, child)
			ui.StepEffects()
			if err := ui.Focus(child.ID); err != nil {
				t.Fatal(err)
			}
			removed, childRemoved := 0, 0
			replacement := &Widget{ID: w.ID, Kind: ButtonKind, Bounds: w.Bounds}
			if _, err := ui.OnRemove(w.ID, func() {
				removed++
				addMotionWidget(t, ui, replacement)
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := ui.OnRemove(child.ID, func() { childRemoved++ }); err != nil {
				t.Fatal(err)
			}
			if err := ui.RemoveAnimated(w.ID); err != nil {
				t.Fatal(err)
			}
			ui.AnimationTime = .05
			ui.StepEffects()
			if got, ok := ui.Lookup(w.ID); !ok || got != w || !w.Inert || ui.available(child) || !ui.HasPendingTimers() {
				t.Fatal("exit was not retained, inert, and scheduled before interruption")
			}
			ui.ReducedMotion = true
			// No elapsed time is required to honour the changed preference.
			if !ui.StepEffects() {
				t.Fatal("interrupting an exit did not request the removal frame")
			}
			if got, _ := ui.Lookup(w.ID); got != replacement || removed != 1 || childRemoved != 1 || ui.focused != "" {
				t.Fatal("exit did not remove its subtree and notify once before ID reuse")
			}
			if _, ok := ui.Lookup(child.ID); ok {
				t.Fatal("exit left its child mounted")
			}
			ui.AnimationTime = 1
			if ui.StepEffects() || ui.HasPendingTimers() || removed != 1 || childRemoved != 1 {
				t.Fatal("completed exit kept scheduling work or repeated removal")
			}
			if got, _ := ui.Lookup(w.ID); got != replacement {
				t.Fatal("stale exit removed a new widget with the same ID")
			}
		})
	}
}

func TestMotionSpecKeyframes(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "shake", Kind: CardKind, Bounds: Rect{W: 100, H: 40}, Motion: &MotionSpec{
		Animate: animations.NewProps(),
		Keyframes: []animations.Keyframe{
			{At: 0, Props: animations.NewProps().WithX(0)},
			{At: .5, Props: animations.NewProps().WithX(10)},
			{At: 1, Props: animations.NewProps().WithX(0)},
		},
		Transition: animations.TweenTransition(1, animations.Linear),
	}}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	ui.StepEffects()
	ui.AnimationTime = .5
	ui.StepEffects()
	if transform, _ := ui.presentationMotion(w); math.Abs(transform.X-10) > 1e-6 {
		t.Fatalf("keyframe mid X = %v", transform.X)
	}
	ui.AnimationTime = 1
	ui.StepEffects()
	if transform, _ := ui.presentationMotion(w); transform.X != 0 {
		t.Fatalf("keyframe end X = %v", transform.X)
	}
}

func TestReplayMotionCancelsExit(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "notice", Kind: CardKind, Bounds: Rect{W: 100, H: 40}, Motion: &MotionSpec{
		Animate:    animations.NewProps().WithOpacity(1),
		Exit:       animations.NewProps().WithOpacity(0),
		Transition: animations.TweenTransition(.2, animations.Linear),
	}}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	ui.StepEffects()
	if err := ui.RemoveAnimated(w.ID); err != nil {
		t.Fatal(err)
	}
	if !w.Inert {
		t.Fatal("exit did not mark the widget inert")
	}
	if err := ui.ReplayMotion(w.ID); err != nil {
		t.Fatal(err)
	}
	if w.Inert {
		t.Fatal("replay did not restore the widget's inert state")
	}
	ui.AnimationTime = .4
	ui.StepEffects()
	if _, ok := ui.Lookup(w.ID); !ok {
		t.Fatal("replaying an exit removed the widget")
	}
}

func TestMotionSpecNamedVariants(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "variant", Kind: CardKind, Bounds: Rect{W: 100, H: 40}, Motion: &MotionSpec{
		Variants: animations.Variants{
			"hidden": animations.NewProps().WithOpacity(0).WithY(12),
			"shown":  animations.NewProps().WithOpacity(1),
			"lifted": animations.NewProps().WithOpacity(1).WithY(-4),
		},
		InitialVariant: "hidden",
		AnimateVariant: "shown",
		Transition:     animations.TweenTransition(.2, animations.Linear),
	}}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	ui.StepEffects()
	if opacity, _ := ui.motionOpacity(w); opacity != 0 {
		t.Fatalf("initial variant opacity = %v", opacity)
	}
	ui.AnimationTime = .2
	ui.StepEffects()
	if opacity, _ := ui.motionOpacity(w); opacity != 1 {
		t.Fatalf("animate variant opacity = %v", opacity)
	}
	if err := ui.SetMotionVariant(w.ID, "lifted"); err != nil {
		t.Fatal(err)
	}
	ui.AnimationTime = .3
	ui.StepEffects()
	ui.AnimationTime = .5
	ui.StepEffects()
	if transform, _ := ui.presentationMotion(w); math.Abs(transform.Y+4) > 1e-6 {
		t.Fatalf("lifted variant Y = %v", transform.Y)
	}
	if err := ui.SetMotionVariant(w.ID, "missing"); err == nil {
		t.Fatal("unknown variant was accepted")
	}
}

func TestMotionSpecWhileInView(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 400, H: 300}
	scroll := &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{X: 0, Y: 0, W: 200, H: 300}, ContentHeight: 900}
	addMotionWidget(t, ui, scroll)
	child := &Widget{ID: "item", Kind: CardKind, Parent: scroll.ID, Bounds: Rect{X: 10, Y: 500, W: 120, H: 60}, Motion: &MotionSpec{
		Initial:     animations.NewProps().WithOpacity(0),
		Animate:     animations.NewProps().WithOpacity(1),
		WhileInView: animations.NewProps().WithOpacity(1).WithX(20),
		Transition:  animations.TweenTransition(.1, animations.Linear),
	}}
	addMotionWidget(t, ui, child)
	ui.AnimationTime = 0
	ui.StepEffects()
	if ui.InView(child.ID) {
		t.Fatal("offscreen item reported in view")
	}
	ui.AnimationTime = .2
	ui.StepEffects()
	if transform, _ := ui.presentationMotion(child); transform.X != 0 {
		t.Fatalf("offscreen WhileInView applied: %+v", transform)
	}
	_ = scroll
	scroll.ScrollY = 400
	ui.AnimationTime = .3
	ui.StepEffects()
	if !ui.InView(child.ID) {
		t.Fatal("scrolled item did not enter view")
	}
	ui.AnimationTime = .4
	ui.StepEffects()
	if transform, _ := ui.presentationMotion(child); transform.X != 20 {
		t.Fatalf("in-view style = %+v", transform)
	}
}

func TestMotionSpecDragSnapsBack(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 400, H: 300}
	w := &Widget{ID: "drag", Kind: CardKind, Bounds: Rect{X: 20, Y: 20, W: 100, H: 50}, Motion: &MotionSpec{
		Animate:    animations.NewProps(),
		WhileDrag:  animations.NewProps().WithScale(1.04),
		Transition: animations.TweenTransition(.1, animations.Linear),
		Drag: &DragMotion{
			Constraints: &DragConstraints{Left: -30, Right: 60, Top: -20, Bottom: 40},
			Elastic:     .25,
			SnapBack:    true,
			Momentum:    false,
		},
	}}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	ui.StepEffects()
	ui.PointerDown(50, 40)
	ui.PointerMove(80, 60)
	ui.AnimationTime = .1
	ui.StepEffects()
	transform, _ := ui.presentationMotion(w)
	if math.Abs(transform.X-30) > 1e-6 || math.Abs(transform.Y-20) > 1e-6 || transform.ScaleX <= 1 {
		t.Fatalf("drag = %+v", transform)
	}
	// The drag obeys its constraint (right=60) with 25% elastic overshoot.
	ui.PointerMove(140, 40)
	ui.AnimationTime = .2
	ui.StepEffects()
	transform, _ = ui.presentationMotion(w)
	if transform.X < 60 || transform.X > 90 {
		t.Fatalf("elastic constraint X = %v", transform.X)
	}
	ui.PointerUp(140, 40)
	ui.AnimationTime = .3
	ui.StepEffects()
	ui.AnimationTime = .5
	ui.StepEffects()
	transform, _ = ui.presentationMotion(w)
	if math.Abs(transform.X) > 1e-6 || math.Abs(transform.Y) > 1e-6 || transform.ScaleX != 1 {
		t.Fatalf("snap-back = %+v", transform)
	}
}

func TestMotionFiltersReachSharedComposition(t *testing.T) {
	ui := NewUI()
	r, backend := motionTestRenderer(t)
	w := &Widget{ID: "filtered", Kind: CardKind, Bounds: Rect{X: 10, Y: 10, W: 100, H: 80}, Motion: &MotionSpec{
		Initial:    animations.NewProps().WithBlur(0),
		Animate:    animations.NewProps().WithBlur(8).WithSaturation(0).WithContrast(1.2),
		Transition: animations.TweenTransition(.2, animations.Linear),
	}}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	ui.StepEffects()
	ui.AnimationTime = .1
	ui.StepEffects()
	ui.Draw(r)
	if len(backend.compositions) == 0 {
		t.Fatal("filter did not reach the shared composition")
	}
	last := backend.compositions[len(backend.compositions)-1]
	if !last.Filter.Enabled || math.Abs(last.Filter.Blur-4) > 1e-6 || math.Abs(last.Filter.Saturation-.5) > 1e-6 {
		t.Fatalf("filter composition = %+v", last.Filter)
	}
}

func TestStaggerMotionVariants(t *testing.T) {
	ui := NewUI()
	ids := []string{"one", "two", "three"}
	for _, id := range ids {
		w := &Widget{ID: id, Kind: CardKind, Bounds: Rect{W: 60, H: 30}, Motion: &MotionSpec{
			Variants: animations.Variants{
				"hidden": animations.NewProps().WithOpacity(0),
				"shown":  animations.NewProps().WithOpacity(1),
			},
			InitialVariant: "hidden",
			AnimateVariant: "hidden",
			Transition:     animations.TweenTransition(.1, animations.Linear),
		}}
		addMotionWidget(t, ui, w)
	}
	ui.AnimationTime = 0
	ui.StepEffects()
	if err := ui.StaggerMotionVariants(ids, "shown", animations.Orchestration{StaggerChildren: .1}); err != nil {
		t.Fatal(err)
	}
	ui.AnimationTime = .05
	ui.StepEffects() // retarget starts at the displayed value
	ui.AnimationTime = .1
	ui.StepEffects()
	if opacity, _ := ui.motionOpacity(ui.byID["one"]); opacity <= 0 {
		t.Fatalf("first child did not start: %v", opacity)
	}
	if opacity, _ := ui.motionOpacity(ui.byID["two"]); opacity != 0 {
		t.Fatalf("second child ignored stagger delay: %v", opacity)
	}
	ui.AnimationTime = .25
	ui.StepEffects()
	ui.AnimationTime = .4
	ui.StepEffects()
	for _, id := range ids {
		if opacity, _ := ui.motionOpacity(ui.byID[id]); opacity != 1 {
			t.Fatalf("%s did not finish: %v", id, opacity)
		}
	}
}

type textColorGPU struct {
	recordingGPU
	colors []color.Color
}

func (g *textColorGPU) Text(_ Rect, _ string, _ float64, _ int, c color.Color, _ bool, _ float64) {
	g.texts++
	g.colors = append(g.colors, c)
}

func TestMotionSpecAnimatesTextColor(t *testing.T) {
	backend := &textColorGPU{recordingGPU: recordingGPU{width: 320, height: 120, scale: 1, opacity: 1}}
	r, err := newGPURenderer(320, 120, 1, NeutralDark(), backend)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ui := NewUI()
	w := &Widget{ID: "colored", Kind: LabelKind, Bounds: Rect{X: 10, Y: 10, W: 220, H: 24}, Text: "color", Motion: &MotionSpec{
		Initial:    animations.NewProps().WithColor(animations.RGB(255, 0, 0)),
		Animate:    animations.NewProps().WithColor(animations.RGB(0, 0, 255)),
		Transition: animations.TweenTransition(.2, animations.Linear),
	}}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	ui.StepEffects()
	ui.Draw(r)
	if len(backend.colors) == 0 {
		t.Fatal("coloured label did not paint")
	}
	first := color.NRGBAModel.Convert(backend.colors[0]).(color.NRGBA)
	if first.R < 200 || first.B > 30 {
		t.Fatalf("initial text color = %+v", first)
	}
	backend.colors = nil
	ui.AnimationTime = .1
	ui.StepEffects()
	ui.Draw(r)
	mid := color.NRGBAModel.Convert(backend.colors[0]).(color.NRGBA)
	if mid.R < 80 || mid.B < 80 {
		t.Fatalf("mid text color = %+v", mid)
	}
	backend.colors = nil
	ui.AnimationTime = .2
	ui.StepEffects()
	ui.Draw(r)
	last := color.NRGBAModel.Convert(backend.colors[0]).(color.NRGBA)
	if last.B < 200 || last.R > 30 {
		t.Fatalf("final text color = %+v", last)
	}
}

func TestMotionDelayAfterReducedMotionInitialization(t *testing.T) {
	app := NewUI()
	app.ReducedMotion = true
	w := &Widget{ID: "delayed", Kind: CardKind, Bounds: Rect{W: 100, H: 40}, Motion: &MotionSpec{InitialVariant: "hidden", AnimateVariant: "hidden", Variants: animations.Variants{"hidden": animations.NewProps().WithOpacity(0), "shown": animations.NewProps().WithOpacity(1)}, Transition: animations.TweenTransition(.1, animations.Linear)}}
	addMotionWidget(t, app, w)
	app.StepEffects()
	app.ReducedMotion = false
	if err := app.SetMotionDelay(w.ID, .2); err != nil {
		t.Fatal(err)
	}
	if err := app.SetMotionVariant(w.ID, "shown"); err != nil {
		t.Fatal(err)
	}
	app.StepEffects()
	app.AnimationTime = .1
	app.StepEffects()
	if alpha, _ := app.motionOpacity(w); alpha != 0 {
		t.Fatalf("new runner ignored delay: %g", alpha)
	}
	app.AnimationTime = .25
	app.StepEffects()
	if alpha, _ := app.motionOpacity(w); alpha <= 0 || alpha >= 1 {
		t.Fatalf("delayed fade did not start: %g", alpha)
	}
	app.AnimationTime = .4
	app.StepEffects()
	if err := app.SetMotionVariant(w.ID, "hidden"); err != nil {
		t.Fatal(err)
	}
	app.StepEffects()
	app.AnimationTime = .45
	app.StepEffects()
	if alpha, _ := app.motionOpacity(w); alpha <= 0 || alpha >= 1 {
		t.Fatalf("one-shot delay was repeated: %g", alpha)
	}
}
