package fluidui

import (
	"math"
	"testing"
)

func TestAnimationPresetBridge(t *testing.T) {
	if len(AnimationPresetNames()) != 97 {
		t.Fatalf("AnimationPresetNames = %d", len(AnimationPresetNames()))
	}
	if len(AnimationPresetCategories()) < 10 {
		t.Fatalf("AnimationPresetCategories = %v", AnimationPresetCategories())
	}
	if _, ok := AnimationPreset("not-a-preset"); ok {
		t.Fatal("unknown preset was accepted")
	}
	spec, ok := AnimationPreset("bounce")
	if !ok || spec == nil || len(spec.Keyframes) < 8 || spec.Transition.Duration != 1 {
		t.Fatalf("bounce spec = %+v ok=%v", spec, ok)
	}

	ui := NewUI()
	w := &Widget{ID: "bounce", Kind: CardKind, Bounds: Rect{X: 10, Y: 10, W: 120, H: 60}, Motion: spec}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	if !ui.StepEffects() {
		t.Fatal("Animate.css preset did not start")
	}
	ui.AnimationTime = .4
	ui.StepEffects()
	if transform, ok := ui.presentationMotion(w); !ok || transform.Y >= 0 {
		t.Fatalf("bounce 40%% transform = %+v ok=%v", transform, ok)
	}
	ui.AnimationTime = 1
	ui.StepEffects()
	if transform, _ := ui.presentationMotion(w); math.Abs(transform.Y) > 1e-6 {
		t.Fatalf("bounce end Y = %v", transform.Y)
	}
}

func TestAnimationPresetPercentTranslation(t *testing.T) {
	spec, ok := AnimationPreset("slideInLeft")
	if !ok {
		t.Fatal("slideInLeft missing")
	}
	ui := NewUI()
	w := &Widget{ID: "slide", Kind: CardKind, Bounds: Rect{X: 20, Y: 20, W: 200, H: 80}, Motion: spec}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	ui.StepEffects()
	if transform, _ := ui.presentationMotion(w); math.Abs(transform.X+200) > 1e-6 {
		t.Fatalf("percent translation = %+v, want -200", transform)
	}
	ui.AnimationTime = 1
	ui.StepEffects()
	if transform, _ := ui.presentationMotion(w); math.Abs(transform.X) > 1e-6 {
		t.Fatalf("settled percent translation = %+v", transform)
	}
}

func TestAnimationPresetExitPresetAndOverrides(t *testing.T) {
	spec, ok := AnimationPresetWith("fadeOut", AnimationPresetOptions{Duration: .2, Delay: .1})
	if !ok || spec.Transition.Duration != .2 || spec.Transition.Delay != .1 {
		t.Fatalf("fadeOut spec = %+v ok=%v", spec, ok)
	}
	ui := NewUI()
	w := &Widget{ID: "fade", Kind: CardKind, Bounds: Rect{W: 80, H: 40}, Motion: spec}
	addMotionWidget(t, ui, w)
	ui.AnimationTime = 0
	ui.StepEffects()
	ui.AnimationTime = .2
	ui.StepEffects()
	ui.AnimationTime = .3
	ui.StepEffects()
	if opacity, ok := ui.motionOpacity(w); !ok || opacity != 0 {
		t.Fatalf("fadeOut opacity = %v ok=%v", opacity, ok)
	}
	infinite, _ := AnimationPresetWith("pulse", AnimationPresetOptions{Infinite: true})
	if infinite.Transition.Repeat != -1 {
		t.Fatalf("infinite repeat = %d", infinite.Transition.Repeat)
	}
}
