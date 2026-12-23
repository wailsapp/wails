package fluidui

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

func TestSpringTransitionSettlesMonotonically(t *testing.T) {
	timing := DefaultMotion().Selection
	if timing.Spring == nil {
		t.Fatal("selection timing should be a spring from the animations package")
	}
	var tw tween
	tw.step(0, 0, timing)
	tw.step(1, 0, timing)
	prev := 0.
	for i := 1; i <= 120; i++ {
		tw.step(1, float64(i)/60, timing)
		if tw.value < prev-1e-9 || tw.value > 1+1e-9 {
			t.Fatalf("frame %d: %g not monotonic in [0,1] (previous %g)", i, tw.value, prev)
		}
		prev = tw.value
		if i == 4 && (tw.value <= 0 || tw.value >= 1) {
			t.Fatalf("not mid-flight after 4 frames: %g", tw.value)
		}
	}
	if tw.value != 1 || tw.step(1, 3, timing) {
		t.Fatalf("did not settle exactly at the target: %g", tw.value)
	}
}

func TestSpringRetargetKeepsVelocity(t *testing.T) {
	timing := DefaultMotion().Selection
	var tw tween
	tw.step(0, 0, timing)
	tw.step(1, 0, timing)
	for i := 1; i <= 6; i++ { // 0.1 s: moving fast towards 1
		tw.step(1, float64(i)/60, timing)
	}
	at, speed := tw.value, tw.velocity
	if speed <= 0 {
		t.Fatalf("expected positive velocity, got %g", speed)
	}
	tw.step(0, .1, timing) // reverse mid-flight
	if math.Abs(tw.value-at) > 1e-9 {
		t.Fatalf("retarget jumped from %g to %g", at, tw.value)
	}
	tw.step(0, .1+1.0/60, timing)
	if tw.value <= at {
		t.Fatalf("momentum was discarded: %g did not carry past %g before reversing", tw.value, at)
	}
}

func TestSwitchThumbAnimatesAndReducedMotionSnaps(t *testing.T) {
	ui := NewUI()
	ui.Motion = DefaultMotion()
	w := &Widget{ID: "sw", Kind: SwitchKind, Bounds: Rect{W: 36, H: 20}}
	addWidget(t, ui, w)
	ui.StepEffects()
	w.Checked = true
	ui.StepEffects()
	var samples []float64
	for i := 1; i <= 12; i++ {
		ui.AnimationTime = float64(i) / 60
		ui.StepEffects()
		samples = append(samples, w.effects.progress.Checked)
	}
	if samples[0] <= 0 || samples[0] >= 1 {
		t.Fatalf("thumb should be mid-flight on the first frame: %v", samples)
	}
	for i := 1; i < len(samples); i++ {
		if samples[i] < samples[i-1] {
			t.Fatalf("thumb moved backwards: %v", samples)
		}
	}
	ui.AnimationTime = 2
	ui.StepEffects()
	if w.effects.progress.Checked != 1 {
		t.Fatalf("thumb did not arrive: %g", w.effects.progress.Checked)
	}

	ui.ReducedMotion = true
	w.Checked = false
	ui.AnimationTime = 2.001
	ui.StepEffects()
	if w.effects.progress.Checked != 0 {
		t.Fatalf("reduced motion should snap: %g", w.effects.progress.Checked)
	}
}

func TestWidgetTransitionOverridesSelectionSpring(t *testing.T) {
	ui := NewUI()
	ui.Motion = DefaultMotion()
	override := Transition{Duration: 1, Easing: EaseLinear}
	w := &Widget{ID: "sw", Kind: SwitchKind, Bounds: Rect{W: 36, H: 20}, Transition: &override}
	addWidget(t, ui, w)
	ui.StepEffects()
	w.Checked = true
	ui.StepEffects()
	ui.AnimationTime = .5
	ui.StepEffects()
	if got := w.effects.progress.Checked; math.Abs(got-.5) > 1e-9 {
		t.Fatalf("a widget's own timing should win over the theme's spring: %g", got)
	}
	if err := validateTransition(&Transition{Spring: &animations.Spring{Stiffness: math.NaN()}}); err == nil {
		t.Fatal("a non-finite spring must be rejected")
	}
}

func TestSpringValidationChecksEachFieldNotValues(t *testing.T) {
	// Stiffness equal to a negative velocity must still be rejected.
	if err := validateTransition(&Transition{Spring: &animations.Spring{Stiffness: -3, Velocity: -3}}); err == nil {
		t.Fatal("a negative stiffness slipped past validation")
	}
	if err := validateTransition(&Transition{Spring: &animations.Spring{Stiffness: 100, Velocity: -50}}); err != nil {
		t.Fatalf("a negative initial velocity is legitimate: %v", err)
	}
}

func TestVerticalTabsKeepTheirOwnIndicator(t *testing.T) {
	ui := NewUI()
	ui.Motion = DefaultMotion()
	root := idNewTabs("vt", TabsProps{Orientation: TabsVertical, Value: "a", Items: []TabItem{{Value: "a", Text: "A"}, {Value: "b", Text: "B"}}})
	if err := ui.AddTree(root); err != nil {
		t.Fatal(err)
	}
	a := ui.byID["vt::tab:a"]
	if _, shared := ui.selectionGroup(a); shared {
		t.Fatal("vertical tabs must not use the shared horizontal highlight")
	}
	horizontal := idNewTabs("ht", TabsProps{Value: "a", Items: []TabItem{{Value: "a", Text: "A"}, {Value: "b", Text: "B"}}})
	if err := ui.AddTree(horizontal); err != nil {
		t.Fatal(err)
	}
	if _, shared := ui.selectionGroup(ui.byID["ht::tab:a"]); !shared {
		t.Fatal("horizontal tabs should share one sliding highlight")
	}
}
