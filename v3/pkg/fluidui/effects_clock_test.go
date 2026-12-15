package fluidui

import "testing"

func TestOTPCaretOnlyInvalidatesWhenVisiblePixelsChange(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "otp", Kind: InputOTPKind, InputOTP: &InputOTPOptions{}, Bounds: Rect{W: 240, H: 40}}
	addWidget(t, ui, w)
	ui.setFocus(w, true)
	if !ui.StepEffects() {
		t.Fatal("empty focused slot did not show its caret")
	}
	ui.AnimationTime = .1
	if ui.StepEffects() {
		t.Fatal("unchanged visible caret repainted")
	}
	ui.AnimationTime = .6
	if !ui.StepEffects() {
		t.Fatal("caret blink did not repaint")
	}
	if err := ui.SetInputOTPValue(w.ID, "123456"); err != nil {
		t.Fatal(err)
	}
	ui.AnimationTime = 1.1
	if ui.StepEffects() {
		t.Fatal("filled OTP scheduled invisible caret animation")
	}
}

func TestClockEffectsRespectClippingAndReducedMotion(t *testing.T) {
	ui, scroll := scrollFixture(t, nil)
	ui.Viewport = Rect{W: 240, H: 180}
	spinner := &Widget{ID: "spinner", Kind: SpinnerKind, Parent: scroll.ID, Bounds: Rect{20, 220, 20, 20}}
	addWidget(t, ui, spinner)
	if ui.StepEffects() {
		t.Fatal("offscreen spinner prevented idle")
	}
	_ = ui.ScrollTo(scroll.ID, 0, 100)
	if !ui.StepEffects() {
		t.Fatal("visible spinner did not animate without a motion theme")
	}
	ui.ReducedMotion = true
	if !ui.StepEffects() || ui.StepEffects() {
		t.Fatal("reduced-motion spinner did not repaint once and settle")
	}
	ui.ReducedMotion = false
	ui.StepEffects()
	zero := 0.
	scroll.Opacity = &zero
	if ui.StepEffects() {
		t.Fatal("transparent ancestor kept spinner running")
	}
	scroll.Opacity = nil
	spinner.Kind = CustomKind
	spinner.Loading = &LoadingOptions{Active: true}
	if !ui.StepEffects() {
		t.Fatal("visible loading shimmer did not animate")
	}
	_ = ui.ScrollTo(scroll.ID, 0, 0)
	if ui.StepEffects() {
		t.Fatal("clipped loading shimmer prevented idle")
	}
}

func TestOpeningCollapsibleHitTestingUsesAnimatedClip(t *testing.T) {
	ui, _, child := testCollapsible(t)
	content := ui.byID["content"]
	ui.Motion = DefaultMotion()
	ui.StepEffects()
	_ = ui.SetCollapsibleOpen("section", false)
	ui.ReducedMotion = true
	ui.StepEffects()
	ui.ReducedMotion = false
	_ = ui.SetCollapsibleOpen("section", true)
	ui.StepEffects()
	b := ui.worldBounds(child)
	if ui.pointVisible(child, b.X+1, b.Y+1) {
		t.Fatal("opening content accepted input beyond its zero-height clip")
	}
	ui.AnimationTime = 1
	ui.StepEffects()
	if ui.worldBounds(content).H <= 0 || !ui.pointVisible(child, b.X+1, b.Y+1) {
		t.Fatal("expanded content did not restore input")
	}
}
