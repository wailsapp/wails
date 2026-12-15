package fluidui

import "math"

// shimmerPeriod is how long one sweep of a shimmer takes, in seconds. A sweep
// moves in shimmerSteps steps, about fourteen repaints a second, which reads
// as smooth for a soft highlight and spares the GPU a repaint every frame.
const (
	shimmerPeriod = 2.2
	shimmerSteps  = 30
)

// shimmerPhase is the step of the sweep at time t, from 0 up to 1.
func shimmerPhase(t float64) float64 {
	return math.Floor(math.Mod(t, shimmerPeriod)/shimmerPeriod*shimmerSteps) / shimmerSteps
}

// Shimmer sweeps a soft highlight across the element's text, from the start
// of the line to its end, to show that work is under way: "Thinking…" while a
// model reasons, or the latest step of a running agent. The text is dimmed a
// little and the highlight brings each part back to full strength as it
// passes.
//
// It asks for frames only while it is on, on screen and motion is allowed.
// With reduced motion the text is drawn plainly. Shimmer(false) turns it off.
//
//	fluidui.NewText("status", "Thinking…", fluidui.TextProps{}).Muted().Shimmer(true)
func (e Element) Shimmer(on bool) Element {
	if e.Widget != nil {
		e.Widget.shimmer = on
	}
	return e
}

// setShimmer turns a widget's shimmer on or off after it is built, for
// components that show progress in their own text.
func (w *Widget) setShimmer(on bool) { w.shimmer = on }

// shimmerPending reports whether a widget's shimmer needs frames: it is on,
// on screen, and motion is allowed.
func (ui *UI) shimmerPending(w *Widget) bool {
	return w.shimmer && !ui.ReducedMotion && ui.effectOnscreen(w)
}

// stepShimmer reports whether the shimmer moved on to its next step since it
// was last painted, so that it repaints about fourteen times a second.
func (ui *UI) stepShimmer(w *Widget) bool {
	if !ui.shimmerPending(w) {
		return false
	}
	phase := shimmerPhase(ui.AnimationTime)
	moved := phase != w.shimmerPhase
	w.shimmerPhase = phase
	return moved
}

// shimmerEffect is the TextEffect of a shimmer at one moment: phase runs from
// 0 to 1 over a sweep.
type shimmerEffect struct{ phase float64 }

func (ui *UI) shimmerEffect(w *Widget) TextEffect {
	if w == nil || !w.shimmer || ui.ReducedMotion {
		return nil
	}
	return shimmerEffect{phase: shimmerPhase(ui.AnimationTime)}
}

// TextUnitStyle dims each cluster of the text and lifts those near the moving
// highlight back to full strength.
func (s shimmerEffect) TextUnitStyle(label string, byteOffset int) (Transform, float64, bool) {
	if len(label) == 0 || byteOffset < 0 {
		return Transform{}, 1, false
	}
	return Transform{ScaleX: 1, ScaleY: 1}, shimmerOpacity(float64(byteOffset)/float64(len(label)), s.phase), true
}

// shimmerOpacity is the strength of text at position x (0 at the start of the
// line, 1 at its end) when the sweep is at phase. The highlight starts before
// the text and ends after it, so each sweep enters and leaves smoothly.
func shimmerOpacity(x, phase float64) float64 {
	const base, band = .45, .16
	centre := -.3 + phase*1.6
	d := (x - centre) / band
	return base + (1-base)*math.Exp(-d*d)
}
