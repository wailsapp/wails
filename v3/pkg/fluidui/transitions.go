package fluidui

import (
	"context"
	"fmt"
	"image/color"
	"math"
	"runtime/trace"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

type Easing uint8

const (
	EaseOut Easing = iota
	EaseInOut
	EaseLinear
)

// curve is the animations easing for a named Easing.
func (e Easing) curve() animations.Easing {
	switch e {
	case EaseOut:
		return animations.PowerOut(3)
	case EaseInOut:
		return animations.SmoothStep
	}
	return animations.Linear
}

// Transition describes an interruptible animation. Duration is in seconds;
// zero changes state immediately. Retargeting starts at the displayed value.
// A non-nil Spring replaces Duration and Easing: the value follows a damped
// spring, and an interrupted spring keeps its velocity.
type Transition struct {
	Duration float64
	Easing   Easing
	Spring   *animations.Spring
}

// MotionTheme shares control, presence and layout transition timings.
// Nil UI.Motion keeps those transitions instant. ReducedMotion overrides both theme and widget transitions.
//
// Selection times checked states and the sliding highlight of tabs and toggle
// groups. Its zero value falls back to Control.
type MotionTheme struct {
	Control, Presence, Layout, Selection Transition
	// Theme times the morph between themes, such as light and dark.
	Theme Transition
	// Popup is the default entrance of dropdown, select and context menus.
	// Empty means PopupSlideFade.
	Popup PopupAnimation
}

// DefaultMotion times controls with a short ease, and selection (switch thumbs,
// tab highlights) with a critically damped spring from the animations package.
func DefaultMotion() *MotionTheme {
	spring := animations.Spring{Stiffness: 380, Damping: 34, Mass: .8, RestDelta: .001, RestSpeed: .01}
	return &MotionTheme{
		Control: Transition{Duration: .14}, Presence: Transition{Duration: .18},
		Layout: Transition{Duration: .2, Easing: EaseInOut}, Selection: Transition{Spring: &spring},
		Theme: Transition{Duration: .45, Easing: EaseInOut},
	}
}

// InteractionProgress can also be supplied to immediate-mode control rendering.
// Nil State.Progress uses its boolean fields, preserving existing callers.
// Checked includes an indeterminate checkbox's selected fill. The separate
// State.IndeterminateProgress distinguishes its mixed mark from a checkmark.
type InteractionProgress struct{ Hover, Focus, Checked, Pressed float64 }

type tween struct {
	from, value, target, started float64
	velocity                     float64
	solver                       *animations.SpringSolver
	initialized                  bool
	timing                       Transition
}

func (t *tween) step(target, now float64, transition Transition) bool {
	previous := t.value
	if !t.initialized {
		*t = tween{from: target, value: target, target: target, started: now, initialized: true}
		t.rememberTiming(transition)
		return false
	}
	// Live timing edits restart at the presented value, including changes
	// between easing and springs. Copy spring settings to detect in-place edits.
	if !sameTransition(t.timing, transition) {
		t.rememberTiming(transition)
		t.from, t.target, t.started = t.value, target, now
		t.solver = nil
		if transition.Spring != nil && (t.value != target || t.velocity != 0) {
			t.solver = animations.NewSpringSolver(*transition.Spring, t.value, target, t.velocity)
		}
	}
	if t.from == target && t.target == target && t.value == target && t.solver == nil && t.velocity == 0 {
		return false
	}
	if transition.Spring != nil {
		return t.stepSpring(target, now, transition.Spring, previous)
	}
	t.solver, t.velocity = nil, 0
	if transition.Duration <= 0 {
		if t.value != target || t.from != target || t.target != target {
			t.value, t.from, t.target, t.started = target, target, target, now
		}
		return previous != target
	}
	t.value = t.sample(now, transition)
	retargeted := t.target != target
	if retargeted {
		t.from, t.target, t.started = t.value, target, now
	}
	return previous != t.value || retargeted
}

func sameTransition(a, b Transition) bool {
	if a.Spring != nil && b.Spring != nil {
		return *a.Spring == *b.Spring
	}
	return a.Spring == b.Spring && a.Duration == b.Duration && a.Easing == b.Easing
}

func (t *tween) rememberTiming(timing Transition) {
	t.timing = timing
	if timing.Spring != nil {
		spring := *timing.Spring
		t.timing.Spring = &spring
	}
}

// stepSpring follows a damped spring towards target; retargeting starts a new
// spring at the displayed value with the previous spring's velocity.
func (t *tween) stepSpring(target, now float64, spring *animations.Spring, previous float64) bool {
	retargeted := t.target != target
	if retargeted {
		t.from, t.target, t.started = t.value, target, now
		t.solver = animations.NewSpringSolver(*spring, t.value, target, t.velocity)
	}
	if t.solver == nil {
		t.value, t.velocity = target, 0
		return previous != target
	}
	elapsed := now - t.started
	t.value, t.velocity = t.solver.Sample(elapsed)
	if t.solver.Settled(elapsed) {
		t.value, t.velocity, t.solver = t.target, 0, nil
	}
	return previous != t.value || retargeted
}

func (t *tween) sample(now float64, transition Transition) float64 {
	u := animations.Apply(transition.Easing.curve(), (now-t.started)/transition.Duration)
	return t.from + (t.target-t.from)*u
}

func (t *tween) pending() bool {
	return t.initialized && (t.solver != nil || t.value != t.target)
}

type widgetEffects struct {
	morphLayout                                                                *Transition
	transform                                                                  transformTween
	layout                                                                     rectTween
	expansion                                                                  tween
	hover, focus, checked, pressed, indeterminate, disabled, loading, presence tween
	progress                                                                   InteractionProgress
	motion                                                                     motionState
	laidOpen                                                                   bool // an overlay was open at the last layout step
}

// selectionTransition times checked states and the shared selection highlight:
// the theme's Selection timing, else its Control timing; a widget's own
// Transition overrides both. ReducedMotion makes it instant.
func (ui *UI) selectionTransition(w *Widget) Transition {
	if ui.ReducedMotion {
		return Transition{}
	}
	timing := ui.controlTransition(w)
	if w.Transition == nil && ui.Motion != nil && ui.Motion.Selection != (Transition{}) {
		timing = ui.Motion.Selection
		if validateTransition(&timing) != nil {
			return Transition{}
		}
	}
	return timing
}

func (ui *UI) controlTransition(w *Widget) Transition {
	var timing Transition
	if ui.Motion != nil {
		timing = ui.Motion.Control
	}
	if w.Transition != nil {
		timing = *w.Transition
	}
	if ui.ReducedMotion || validateTransition(&timing) != nil {
		return Transition{}
	}
	return timing
}

// StepEffects advances visual state using AnimationTime and reports changes,
// including the last settling frame. Hosts must repaint when it returns true.
// Ebitengine calls this automatically; custom hosts call it after input.
func (ui *UI) StepEffects() bool {
	if trace.IsEnabled() {
		defer trace.StartRegion(context.Background(), "fluidui.effects").End()
	}
	if !finite(ui.AnimationTime) {
		return false
	}
	changed := ui.stepClockEffects()
	if ui.stepScenes() {
		changed = true
	}
	if ui.stepCarouselMotions() {
		changed = true
	}
	for _, w := range append([]*Widget(nil), ui.widgets...) {
		if ui.byID[w.ID] != w {
			continue
		}
		if ui.stepComponentTransition(w) {
			changed = true
		}
		if w.effects == nil && w.Transform == nil && w.Motion == nil && w.Transition == nil && w.Presence == nil && w.LayoutTransition == nil && w.Loading == nil && ui.Motion == nil {
			continue
		}
		if ui.stepWidgetEffects(w) {
			changed = true
		}
	}
	if ui.stepLayoutEffects() {
		changed = true
	}
	if ui.stepDragPicture() {
		changed = true
	}
	if ui.stepDragSettle() {
		changed = true
	}
	if ui.stepMenuEffects() {
		changed = true
	}
	if ui.stepMotionExits() {
		changed = true
	}
	ui.cleanExits()
	if ui.stepSelections() {
		changed = true
	}
	return changed
}

func (ui *UI) stepWidgetEffects(w *Widget) bool {
	changed := false
	if w.effects == nil {
		w.effects = &widgetEffects{}
	}
	e := w.effects
	if ui.stepMotion(w) {
		changed = true
	}
	if ui.stepTransform(w) {
		changed = true
	}
	controlEnabled := ui.enabled(w)
	transition := ui.controlTransition(w)
	focused := ui.focused == w.ID && (ui.focusVisible || w.Kind == InputKind || w.Kind == TextareaKind || w.Kind == TimePickerKind)
	if w.Kind == InputGroupKind {
		focused = ui.inputGroupFocused(w)
	}
	// Visibility only affects a nonzero interaction target; hidden controls still
	// advance their existing tweens towards zero and retain disabled-state motion.
	hovered := ui.hover == w.ID
	enabled := controlEnabled && (hovered || focused) && ui.visible(w)
	targets := []struct {
		t     *tween
		value bool
	}{
		{&e.hover, enabled && hovered}, {&e.focus, enabled && focused},
		{&e.pressed, enabled && ui.pointerPressed && ui.captured == w.ID && ui.hover == w.ID},
	}
	for _, target := range targets {
		if target.t.step(boolFloat(target.value), ui.AnimationTime, transition) {
			changed = true
		}
	}
	if e.checked.step(boolFloat(w.Checked || w.Kind == CheckboxKind && w.Indeterminate), ui.AnimationTime, ui.selectionTransition(w)) {
		changed = true
	}
	if e.indeterminate.step(boolFloat(w.Kind == CheckboxKind && w.Indeterminate), ui.AnimationTime, ui.selectionTransition(w)) {
		changed = true
	}
	if e.disabled.step(boolFloat(!controlEnabled), ui.AnimationTime, transition) {
		changed = true
	}
	loading := w.Loading != nil && w.Loading.Active
	if e.loading.step(boolFloat(loading), ui.AnimationTime, transition) {
		changed = true
	}
	if ui.stepPresence(w) {
		changed = true
	}
	e.progress = InteractionProgress{Hover: e.hover.value, Focus: e.focus.value, Checked: e.checked.value, Pressed: e.pressed.value}
	return changed
}

// InteractionProgress reports a widget's current animated hover, focus, checked
// and pressed amounts (0 to 1). It is the same state painters receive as
// State.Progress, for hosts and tests that verify animation. ok is false for an
// unknown widget or before its first StepEffects.
func (ui *UI) InteractionProgress(id string) (progress InteractionProgress, ok bool) {
	w := ui.byID[id]
	if w == nil || w.effects == nil {
		return InteractionProgress{}, false
	}
	return w.effects.progress, true
}

func boolFloat(v bool) float64 {
	if v {
		return 1
	}
	return 0
}
func (s State) hoverAmount() float64 {
	if s.Progress != nil {
		return clamp(s.Progress.Hover, 0, 1)
	}
	return boolFloat(s.Hovered && !s.Disabled)
}
func (s State) focusAmount() float64 {
	if s.Disabled {
		return 0
	}
	if s.Progress != nil {
		return clamp(s.Progress.Focus, 0, 1)
	}
	return boolFloat(s.Focused)
}
func (s State) checkedAmount() float64 {
	if s.Progress != nil {
		return clamp(s.Progress.Checked, 0, 1)
	}
	return boolFloat(s.Checked || s.Indeterminate)
}

// Press feedback is opt-in with the shared transition API, preserving the
// reference renderer's existing zero-value State appearance.
func (r *Renderer) pressedFill(bg, fg color.Color, s State) color.Color {
	if s.Disabled || s.Progress == nil {
		return bg
	}
	return mixColor(bg, fg, .12*clamp(s.Progress.Pressed, 0, 1))
}

func mixColor(first, second color.Color, t float64) color.NRGBA {
	a, b := color.NRGBA{}, color.NRGBA{}
	if first != nil {
		a = color.NRGBAModel.Convert(first).(color.NRGBA)
	}
	if second != nil {
		b = color.NRGBAModel.Convert(second).(color.NRGBA)
	}
	t = clamp(t, 0, 1)
	aa, ba := float64(a.A)*(1-t), float64(b.A)*t
	al := aa + ba
	if al == 0 {
		return color.NRGBA{}
	}
	channel := func(x, y uint8) uint8 { return uint8(math.Round((float64(x)*aa + float64(y)*ba) / al)) }
	return color.NRGBA{channel(a.R, b.R), channel(a.G, b.G), channel(a.B, b.B), uint8(math.Round(al))}
}

func validateTransition(t *Transition) error {
	if t != nil && t.Spring != nil {
		sp := *t.Spring
		for _, v := range []float64{sp.Stiffness, sp.Damping, sp.Mass, sp.RestDelta, sp.RestSpeed} {
			if !finite(v) || v < 0 {
				return fmt.Errorf("transition spring requires finite, non-negative stiffness, damping, mass and rest thresholds")
			}
		}
		if !finite(sp.Velocity) { // velocity may be negative
			return fmt.Errorf("transition spring requires a finite velocity")
		}
		return nil
	}
	if t != nil && (!finite(t.Duration) || t.Duration < 0 || t.Duration > 60 || t.Easing > EaseLinear) {
		return fmt.Errorf("transition requires duration in [0,60] seconds and a supported easing")
	}
	return nil
}

// Only an enabled, visible input descendant contributes group focus. Querying
// the current focused control avoids collecting unrelated invalid/paint state.
func (ui *UI) inputGroupFocused(group *Widget) bool {
	focused := ui.byID[ui.focused]
	return focused != nil && focused.ID == ui.focused &&
		(focused.Kind == InputKind || focused.Kind == TextareaKind) &&
		ui.descendant(focused, group.ID) && ui.visible(focused) && ui.enabled(focused)
}
