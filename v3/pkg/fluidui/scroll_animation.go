package fluidui

import "fmt"

// ScrollToSmooth eases to a bounded content position. ScrollInstant uses ScrollTo.
// This interrupts gestures and refresh holds, as does an immediate ScrollTo.
func (ui *UI) ScrollToSmooth(id string, x, y float64) error {
	w := ui.byID[id]
	if w == nil || w.Kind != ScrollAreaKind {
		return fmt.Errorf("unknown scroll area %q", id)
	}
	if !finite(x) || !finite(y) {
		return fmt.Errorf("scroll offsets must be finite")
	}
	if ui.instantScroll(w) {
		return ui.ScrollTo(id, x, y)
	}
	ui.releaseScroll(w, false)
	m := w.scrollAnimation()
	m.refreshing = false
	m.x.overTarget, m.y.overTarget = 0, 0
	limits := ui.scrollLimits(w)
	m.x.target, m.y.target = clamp(x, 0, limits.X), clamp(y, 0, limits.Y)
	if ui.scrollGesture != nil && ui.scrollGesture.owner == id {
		ui.cancelScrollGesture()
	}
	ui.publishScroll(w, ScrollOffset{w.ScrollX, w.ScrollY})
	return nil
}

// FinishRefresh releases a pull-to-refresh hold. Call on the update goroutine
// after applying refreshed data, including on failure. Repeated calls are safe.
func (ui *UI) FinishRefresh(id string) error {
	w := ui.byID[id]
	if w == nil || w.Kind != ScrollAreaKind {
		return fmt.Errorf("unknown scroll area %q", id)
	}
	if m := w.scrollMotion; m != nil && m.refreshing {
		m.refreshing = false
		m.y.overTarget = 0
		if ui.instantScroll(w) {
			m.y.over, m.y.overVelocity = 0, 0
		}
		ui.publishScroll(w, ScrollOffset{w.ScrollX, w.ScrollY})
	}
	return nil
}

// StepScroll advances shared scroll physics by elapsed seconds. It returns true
// only when presentation changes, including the final settling frame. Native
// adapters call it automatically; custom loops must call it even without input.
func (ui *UI) StepScroll(elapsed float64) bool {
	if !finite(elapsed) || elapsed <= 0 {
		return false
	}
	elapsed = min(elapsed, 1)
	if g := ui.scrollGesture; g != nil && g.unphased {
		g.idle -= elapsed
		if g.idle <= 0 {
			ui.scrollGesture = nil
		}
	}
	changed := false
	for _, w := range append([]*Widget(nil), ui.widgets...) {
		if ui.byID[w.ID] != w || w.Kind != ScrollAreaKind || w.scrollMotion == nil || !scrollMoving(w) {
			continue
		}
		before := scrollVisualOffset(w)
		beforeOffset := ScrollOffset{w.ScrollX, w.ScrollY}
		pull := scrollPull(w)
		ui.clampScroll(w)
		m := w.scrollMotion
		if !ui.available(w) {
			_ = ui.ScrollTo(w.ID, w.ScrollX, w.ScrollY)
		} else {
			if m.idle > 0 {
				m.idle -= elapsed
				if m.idle <= 0 {
					ui.releaseScroll(w, true)
				}
			}
			previous := ScrollOffset{w.ScrollX, w.ScrollY}
			w.ScrollX, m.x.velocity = ui.advanceScroll(w, w.ScrollX, m.x.velocity, m.x.target, elapsed)
			w.ScrollY, m.y.velocity = ui.advanceScroll(w, w.ScrollY, m.y.velocity, m.y.target, elapsed)
			// A direction change can carry velocity briefly outside the logical range.
			limits := ui.scrollLimits(w)
			w.ScrollX, w.ScrollY = clamp(w.ScrollX, 0, limits.X), clamp(w.ScrollY, 0, limits.Y)
			if !m.touching {
				m.x.over, m.x.overVelocity = ui.advanceScroll(w, m.x.over, m.x.overVelocity, m.x.overTarget, elapsed)
				m.y.over, m.y.overVelocity = ui.advanceScroll(w, m.y.over, m.y.overVelocity, m.y.overTarget, elapsed)
			}
			ui.publishScroll(w, previous)
		}
		changed = changed || before != scrollVisualOffset(w) || beforeOffset != (ScrollOffset{w.ScrollX, w.ScrollY}) || pull != scrollPull(w)
	}
	return changed
}

// Layout must clamp without calling ScrollTo: reflow happens during animation and
// must not cancel its target, gesture, or an in-flight refresh.
func (ui *UI) clampScroll(w *Widget) {
	limits := ui.scrollLimits(w)
	previous := ScrollOffset{w.ScrollX, w.ScrollY}
	w.ScrollX, w.ScrollY = clamp(w.ScrollX, 0, limits.X), clamp(w.ScrollY, 0, limits.Y)
	if m := w.scrollMotion; m != nil {
		m.x.target, m.y.target = clamp(m.x.target, 0, limits.X), clamp(m.y.target, 0, limits.Y)
		if previous != (ScrollOffset{w.ScrollX, w.ScrollY}) {
			m.x.velocity, m.y.velocity = 0, 0
		}
	}
	ui.publishScroll(w, previous)
}

// User-driven dragging remains direct; only automatic easing and rebound snap.
func (ui *UI) instantScroll(w *Widget) bool {
	return ui.ReducedMotion || scrollOptions(w).Behavior == ScrollInstant
}

func (ui *UI) advanceScroll(w *Widget, value, velocity, target, elapsed float64) (float64, float64) {
	if ui.instantScroll(w) {
		return target, 0
	}
	return scrollSpring(value, velocity, target, elapsed)
}
