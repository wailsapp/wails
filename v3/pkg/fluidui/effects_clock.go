package fluidui

import (
	"math"
	"unicode/utf8"
)

// Time-driven decorations have no tween target. Keep repainting only while
// their pixels can be visible; clipped/offscreen loading indicators stay idle.
func (ui *UI) stepClockEffects() bool {
	changed := ui.effectsStarted && ui.effectsReduced != ui.ReducedMotion
	ui.effectsStarted, ui.effectsReduced = true, ui.ReducedMotion
	caret := false
	for _, w := range ui.widgets {
		loading := w.Loading != nil && w.Loading.Active
		spinner := w.Kind == SpinnerKind || indeterminateProgress(w)
		otp := w.Kind == InputOTPKind && ui.focused == w.ID && ui.enabled(w)
		if (!loading && !spinner && !otp) || !ui.effectOnscreen(w) {
			continue
		}
		if !ui.ReducedMotion && (loading || spinner) {
			changed = true
		}
		if otp {
			caret = inputOTPCaretAvailable(w) &&
				(ui.ReducedMotion || math.Mod(ui.AnimationTime, 1) < .5)
		}
	}
	changed = changed || caret != ui.effectsCaret
	ui.effectsCaret = caret
	return changed
}

func indeterminateProgress(w *Widget) bool { return w.Kind == ProgressKind && w.Indeterminate }

func inputOTPCaretAvailable(w *Widget) bool {
	start, end := selectionBounds(w)
	return start == end && start >= utf8.RuneCountInString(w.Text) && start < inputOTPMax(w)
}

func (ui *UI) clockEffectPending(w *Widget) bool {
	if ui.ReducedMotion {
		return false
	}
	pending := w.Loading != nil && w.Loading.Active || w.Kind == SpinnerKind || indeterminateProgress(w) ||
		w.Kind == InputOTPKind && ui.focused == w.ID && ui.enabled(w) && inputOTPCaretAvailable(w) ||
		w.Kind == ImageKind && ui.svgPlaying(w)
	return pending && ui.effectOnscreen(w)
}

func (ui *UI) effectOnscreen(w *Widget) bool {
	if !ui.visible(w) {
		return false
	}
	for p := w; p != nil; p = ui.byID[p.Parent] {
		if p.Opacity != nil && *p.Opacity <= 0 {
			return false
		}
		if p != w && p.Loading != nil && p.Loading.Active {
			return false
		}
	}
	return ui.inWindow(w)
}

// inWindow reports whether any of a visible widget is inside the window and the areas it
// scrolls in, whatever its opacity.
func (ui *UI) inWindow(w *Widget) bool {
	if !ui.visible(w) {
		return false
	}
	b := ui.dragViewport(w)
	v := ui.Viewport
	return b.W > 0 && b.H > 0 && (v.W <= 0 || v.H <= 0 ||
		b.X < v.X+v.W && b.Y < v.Y+v.H && b.X+b.W > v.X && b.Y+b.H > v.Y)
}
