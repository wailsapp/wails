package fluidui

import (
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

func TestPressedFeedbackReversesWhenPointerLeaves(t *testing.T) {
	ui := NewUI()
	ui.Motion = DefaultMotion()
	w := &Widget{ID: "press", Kind: ButtonKind, Bounds: Rect{W: 100, H: 40}}
	addWidget(t, ui, w)
	ui.StepEffects()
	ui.PointerMove(20, 20)
	ui.PointerDown(20, 20)
	ui.StepEffects()
	ui.AnimationTime = .07
	ui.StepEffects()
	pressed := w.effects.progress.Pressed
	if pressed <= 0 || pressed >= 1 {
		t.Fatal("press did not interpolate")
	}
	r := &Renderer{}
	bg, fg := color.NRGBA{A: 255}, color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	if r.pressedFill(bg, fg, State{Progress: &w.effects.progress}) == bg {
		t.Fatal("pressed progress has no visible feedback")
	}
	if r.pressedFill(bg, fg, State{Disabled: true, Progress: &w.effects.progress}) != bg {
		t.Fatal("disabled control shows press feedback")
	}
	ui.PointerMove(200, 200)
	ui.StepEffects()
	if w.effects.progress.Pressed != pressed {
		t.Fatal("leaving a captured control jumped instead of reversing")
	}
	ui.AnimationTime = .14
	ui.StepEffects()
	if got := w.effects.progress.Pressed; got <= 0 || got >= pressed {
		t.Fatal("press did not reverse outside the control")
	}
	ui.PointerUp(200, 200)
	ui.AnimationTime = 1
	ui.StepEffects()
	if w.effects.progress.Pressed != 0 || ui.StepEffects() {
		t.Fatal("released press did not settle")
	}
}

func TestTransitionRetargetAndSettle(t *testing.T) {
	ui := NewUI()
	ui.Motion = DefaultMotion()
	w := &Widget{ID: "button", Kind: ButtonKind, Bounds: Rect{W: 100, H: 36}}
	if err := ui.Add(w); err != nil {
		t.Fatal(err)
	}
	ui.StepEffects()
	ui.PointerMove(10, 10)
	ui.StepEffects()
	ui.AnimationTime = .07
	ui.StepEffects()
	if got := w.effects.progress.Hover; got < .8 || got > .9 {
		t.Fatalf("hover interpolation %g", got)
	}
	before := w.effects.progress.Hover
	ui.PointerMove(200, 200)
	ui.StepEffects()
	if w.effects.progress.Hover != before {
		t.Fatal("retarget jumped")
	}
	ui.AnimationTime = .14
	ui.StepEffects()
	if got := w.effects.progress.Hover; got <= 0 || got >= before {
		t.Fatalf("reverse failed %g", got)
	}
	ui.AnimationTime = 1
	if !ui.StepEffects() || w.effects.progress.Hover != 0 {
		t.Fatal("missing final frame")
	}
	if ui.StepEffects() {
		t.Fatal("settled effects still repaint")
	}
}

func TestReducedMotionSnapsActiveTransition(t *testing.T) {
	ui := NewUI()
	ui.Motion = DefaultMotion()
	w := &Widget{ID: "switch", Kind: SwitchKind, Bounds: Rect{W: 32, H: 18}}
	if err := ui.Add(w); err != nil {
		t.Fatal(err)
	}
	ui.StepEffects()
	w.Checked = true
	ui.StepEffects()
	ui.AnimationTime = .05
	ui.StepEffects()
	if w.effects.progress.Checked <= 0 || w.effects.progress.Checked >= 1 {
		t.Fatal("no checked transition")
	}
	ui.ReducedMotion = true
	if !ui.StepEffects() || w.effects.progress.Checked != 1 {
		t.Fatal("reduced motion did not settle")
	}
	if ui.StepEffects() {
		t.Fatal("reduced motion keeps repainting")
	}
}

func TestTransitionFrameRateIndependence(t *testing.T) {
	for _, hz := range []int{30, 60, 120} {
		var tween tween
		timing := Transition{Duration: 1, Easing: EaseInOut}
		tween.step(0, 0, timing)
		tween.step(1, 0, timing)
		for i := 1; i <= hz/2; i++ {
			tween.step(1, float64(i)/float64(hz), timing)
		}
		if math.Abs(tween.value-.5) > 1e-12 {
			t.Fatalf("%d Hz: %g", hz, tween.value)
		}
	}
}

func TestSelectionIndicatorMovesAndSnapsWithReducedMotion(t *testing.T) {
	ui := NewUI()
	ui.Motion = DefaultMotion()
	a := &Widget{ID: "a", Kind: TabKind, Group: "tabs", Checked: true, Bounds: Rect{W: 80, H: 32}}
	b := &Widget{ID: "b", Kind: TabKind, Group: "tabs", Bounds: Rect{X: 90, W: 110, H: 32}}
	for _, w := range []*Widget{a, b} {
		if err := ui.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	ui.StepEffects()
	a.Checked, b.Checked = false, true
	ui.StepEffects()
	ui.AnimationTime = .07
	ui.StepEffects()
	key, _ := ui.selectionGroup(b)
	indicator := ui.selections[key].rect.bounds()
	if indicator.X <= 0 || indicator.X >= 90 || indicator.W <= 80 || indicator.W >= 110 {
		t.Fatalf("indicator did not interpolate: %+v", indicator)
	}
	ui.ReducedMotion = true
	ui.StepEffects()
	if ui.selections[key].rect.bounds() != b.Bounds {
		t.Fatal("reduced motion did not snap indicator")
	}
	if ui.StepEffects() {
		t.Fatal("settled indicator requested repaint")
	}
}

func TestLoadingAnimationStopsWhenHiddenOrReduced(t *testing.T) {
	ui := NewUI()
	ui.Motion = DefaultMotion()
	w := &Widget{ID: "loading", Kind: CustomKind, Bounds: Rect{W: 100, H: 40}, Loading: &LoadingOptions{Active: true}}
	if err := ui.Add(w); err != nil {
		t.Fatal(err)
	}
	if !ui.StepEffects() {
		t.Fatal("visible shimmer did not schedule repaint")
	}
	w.Hidden = true
	if ui.StepEffects() {
		t.Fatal("hidden shimmer requested repaint")
	}
	w.Hidden = false
	ui.ReducedMotion = true
	if !ui.StepEffects() || ui.StepEffects() {
		t.Fatal("reduced-motion change must repaint once, then settle")
	}
	ui.ReducedMotion = false
	w.Loading.Active = false
	ui.StepEffects()
	ui.AnimationTime = .07
	ui.StepEffects()
	if w.effects.loading.value <= 0 || w.effects.loading.value >= 1 {
		t.Fatal("loading did not fade")
	}
	ui.AnimationTime = 1
	ui.StepEffects()
	if ui.StepEffects() {
		t.Fatal("finished loading requested repaint")
	}
}

func TestLoadingContentCannotReceivePointerOrKeyboardFocus(t *testing.T) {
	ui := NewUI()
	parent := &Widget{ID: "content", Kind: FlexKind, Bounds: Rect{W: 100, H: 100}, Loading: &LoadingOptions{Active: true}}
	button := &Widget{ID: "action", Parent: "content", Kind: ButtonKind, Bounds: Rect{W: 80, H: 30}}
	for _, w := range []*Widget{parent, button} {
		if err := ui.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	if ui.hit(10, 10) != nil || ui.available(button) {
		t.Fatal("loading skeleton exposes hidden controls")
	}
	parent.Loading.Active = false
	if ui.hit(10, 10) != button || !ui.available(button) {
		t.Fatal("loaded control remains unavailable")
	}
}

func TestLiveTransitionTimingEditsKeepPresentedValue(t *testing.T) {
	var value tween
	timing := Transition{Duration: 1, Easing: EaseLinear}
	value.step(0, 0, timing)
	value.step(100, 0, timing)
	value.step(100, .25, timing)
	if value.value != 25 {
		t.Fatal(value.value)
	}
	for _, next := range []Transition{
		{Duration: .8, Easing: EaseOut},
		{Spring: &animations.Spring{Stiffness: 200, Damping: 25, Mass: 1}},
		{Duration: .3, Easing: EaseInOut},
	} {
		before := value.value
		value.step(100, .25, next)
		if math.Abs(value.value-before) > 1e-10 {
			t.Fatalf("timing edit jumped: %g -> %g", before, value.value)
		}
	}
	value.step(100, .4, Transition{Duration: .3, Easing: EaseInOut})
	if value.value <= 25 || value.value >= 100 {
		t.Fatal("edited transition did not progress")
	}
	value.step(100, .4, Transition{})
	if value.value != 100 || value.pending() {
		t.Fatal("gate did not snap")
	}
}

func TestLiveSpringSettingsPreservePositionAndVelocity(t *testing.T) {
	var value tween
	spring := animations.Spring{Stiffness: 200, Damping: 25, Mass: 1}
	timing := Transition{Spring: &spring}
	value.step(0, 0, timing)
	value.step(100, 0, timing)
	value.step(100, .1, timing)
	position, velocity := value.value, value.velocity
	spring.Stiffness = 300
	value.step(100, .1, timing)
	if math.Abs(value.value-position) > 1e-10 || math.Abs(value.velocity-velocity) > 1e-10 {
		t.Fatal("spring edit jumped")
	}
	value.step(100, 10, timing)
	if value.pending() || value.value != 100 {
		t.Fatal("edited spring did not settle")
	}
}

func TestStationaryTweenRetainsTimingForNextChange(t *testing.T) {
	var value tween
	timing := Transition{Duration: 1, Easing: EaseLinear}
	value.step(5, 0, timing)
	timing.Duration = 2
	if value.step(5, 1, timing) || value.pending() || !sameTransition(value.timing, timing) {
		t.Fatal("a timing edit on a stationary tween must be recorded without starting motion")
	}
	if !value.step(9, 2, timing) || !value.step(9, 3, timing) || value.value != 7 {
		t.Fatalf("next motion ignored the new timing: %+v", value)
	}
}
