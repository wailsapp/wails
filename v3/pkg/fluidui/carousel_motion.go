package fluidui

import (
	"fmt"
	"math"
	"slices"
)

const carouselTimeStep = 1.0 / 60

// Based on Embla v8.6.0 (MIT); see assets/embla-LICENSE.txt.
// The fixed-step spring follows the pinned Embla ScrollBody: attraction 1/25,
// friction .68, and interpolation between the preceding two physics positions.
type carouselMotion struct {
	geometry                                      carouselGeometry
	width, height                                 float64
	vertical                                      bool
	location, previous, painted, target, velocity float64
	duration, friction                            float64
	last, accumulated                             float64
}

// ScrollCarouselTo animates to a snap, taking the shortest path when looping.
// Selection changes immediately. UI.StepEffects advances the visible motion.
// SetCarouselIndex and keyboard focus reveal jump directly to their snap.
func (ui *UI) ScrollCarouselTo(id string, index int) error {
	return ui.scrollCarouselTo(id, index, 0)
}

func (ui *UI) scrollCarouselTo(id string, index, direction int) error {
	w := ui.byID[id]
	if w == nil || w.Kind != CarouselKind {
		return fmt.Errorf("%q is not a carousel", id)
	}
	if ui.carouselGestureWithin(w) {
		drag := ui.carouselDrag
		if drag.owner == id {
			// Transfer the painted drag before notifying capture cancellation. A
			// callback may deliberately replace its motion, geometry or owner.
			if w.carouselMotion == nil {
				w.carouselMotion = drag.motion
			}
			ui.discardCarouselDrag(drag)
		} else {
			ui.cancelCarouselPointer()
		}
		if ui.byID[id] != w {
			return nil
		}
	}
	if ui.ReducedMotion || w.Carousel.ReducedMotion || !finite(ui.AnimationTime) {
		return ui.SetCarouselIndex(id, index)
	}
	g := ui.carouselGeometry(w)
	if len(g.snaps) == 0 {
		return ui.SetCarouselIndex(id, index)
	}
	start := ui.carouselOffset(w, g)
	old := w.Carousel.Index
	w.Carousel.Index = carouselIndex(index, len(g.snaps), g.loop)
	m := w.carouselMotion
	if m == nil {
		m = newCarouselMotion(w, g, start, ui.AnimationTime)
	}
	distance := g.shortcut(g.snaps[w.Carousel.Index]-m.target, direction)
	m.target += distance
	m.duration, m.friction = 25, .68
	if distance != 0 {
		if w.carouselMotion == nil {
			m.seek()
		}
		w.carouselMotion = m
	}
	ui.layoutCarousel(w)
	ui.finishCarouselNavigation(w, old)
	return nil
}

func newCarouselMotion(w *Widget, g carouselGeometry, start, now float64) *carouselMotion {
	return &carouselMotion{geometry: g, width: w.Bounds.W, height: w.Bounds.H, vertical: w.Carousel.Vertical, location: start, previous: start, painted: start, target: start, duration: 25, friction: .68, last: now}
}

func (g carouselGeometry) shortcut(distance float64, direction int) float64 {
	if !g.loop {
		return distance
	}
	best, found := distance, false
	for _, candidate := range []float64{distance, distance + g.length, distance - g.length} {
		if direction != 0 && math.Signbit(candidate) != (direction < 0) || direction != 0 && candidate == 0 {
			continue
		}
		if !found || math.Abs(candidate) < math.Abs(best) {
			best, found = candidate, true
		}
	}
	if !found {
		return distance - 2*g.length
	}
	return best
}

func (m *carouselMotion) matches(w *Widget, g carouselGeometry) bool {
	old := m.geometry
	return m.width == w.Bounds.W && m.height == w.Bounds.H && m.vertical == w.Carousel.Vertical && old.gap == g.gap && old.rtl == g.rtl && old.loop == g.loop && old.length == g.length && slices.Equal(old.slides, g.slides) && slices.Equal(old.starts, g.starts) && slices.Equal(old.sizes, g.sizes) && slices.Equal(old.snaps, g.snaps)
}

func (ui *UI) carouselOffset(w *Widget, g carouselGeometry) float64 {
	if m := w.carouselMotion; m != nil {
		if m.matches(w, g) && !ui.ReducedMotion && !w.Carousel.ReducedMotion {
			return m.painted
		}
		// A resize, changed slide basis, orientation, direction or reduced-motion preference
		// invalidates the old trajectory. Reflow at the selected snap immediately.
		w.carouselMotion = nil
	}
	return g.offset(w.Carousel.Index, 0)
}

func (m *carouselMotion) seek() {
	if m.duration == 0 {
		m.velocity = 0
		m.previous, m.location = m.target, m.target
		return
	}
	m.previous = m.location
	m.velocity = (m.velocity + (m.target-m.location)/m.duration) * m.friction
	m.location += m.velocity
}

func (m *carouselMotion) advance(now float64, dragging bool) bool {
	delta := now - m.last
	m.last = now
	if delta < 0 {
		m.accumulated = 0
		return false
	}
	if delta > 1 {
		return true
	}
	m.accumulated += delta
	for m.accumulated+1e-9 >= carouselTimeStep {
		m.constrain(dragging)
		m.seek()
		m.accumulated = max(0, m.accumulated-carouselTimeStep)
	}
	settled := math.Abs(m.target-m.painted) < .001 && !dragging
	alpha := m.accumulated / carouselTimeStep
	m.painted = m.location*alpha + m.previous*(1-alpha)
	m.wrap()
	return settled
}

func (m *carouselMotion) constrain(dragging bool) {
	g := m.geometry
	if g.loop || len(g.snaps) == 0 {
		return
	}
	low, high := g.snaps[len(g.snaps)-1], g.snaps[0]
	if m.target >= low && m.target <= high || m.painted >= low && m.painted <= high {
		return
	}
	edge := high
	if m.painted < low {
		edge = low
	}
	// Embla constrains against the interpolated, painted position rather than
	// its physics location; using the latter adds resistance one frame early.
	diff := m.target - m.painted
	friction := clamp(math.Abs(edge-m.painted)/(g.view*.5), .1, .99)
	m.target -= diff * friction
	if !dragging && math.Abs(diff) < g.view*.1 {
		m.target = clamp(m.target, low, high)
		m.duration, m.friction = 25, .68
	}
}

func (m *carouselMotion) wrap() {
	g := m.geometry
	if !g.loop {
		return
	}
	shift := 0.
	if m.velocity > 0 && m.painted > g.snaps[0]+.1 {
		shift = -g.length
	}
	if m.velocity < 0 && m.painted < g.snaps[0]-g.length+.1 {
		shift = g.length
	}
	m.location += shift
	m.previous += shift
	m.painted += shift
	m.target += shift
}

// Callbacks may remove or replace later entries in this captured widget slice.
// Ordinary widget effects run afterwards over the resulting current tree.
func (ui *UI) stepCarouselMotions() bool {
	changed := false
	for _, w := range append([]*Widget(nil), ui.widgets...) {
		if ui.byID[w.ID] == w && ui.stepCarouselMotion(w) {
			changed = true
		}
	}
	return changed
}

func (ui *UI) stepCarouselMotion(w *Widget) bool {
	m := w.carouselMotion
	if m == nil {
		return false
	}
	dragging := ui.carouselDrag != nil && ui.carouselDrag.owner == w.ID
	before := m.painted
	if m.advance(ui.AnimationTime, dragging) {
		if dragging {
			ui.cancelCarouselPointer()
			return true
		}
		w.carouselMotion = nil
	}
	ui.layoutCarousel(w)
	ui.reconcileCarouselFocus(w)
	return !dragging || m.painted != before || w.carouselMotion != m || ui.carouselDrag == nil
}

func (ui *UI) reconcileCarouselFocus(w *Widget) {
	if ui.byID[w.ID] != w {
		return
	}
	ui.dismissCarouselPopups(w)
	if ui.byID[w.ID] != w {
		return
	}
	if focused := ui.byID[ui.focused]; focused != nil && ui.descendant(focused, w.ID) && !ui.available(focused) && ui.available(w) {
		ui.setFocus(w, ui.focusVisible)
	}
}

func (ui *UI) finishCarouselNavigation(w *Widget, previous int) {
	if ui.byID[w.ID] != w {
		return
	}
	state := ui.carouselState(w)
	ui.reconcileCarouselFocus(w)
	if previous != state.Index && ui.byID[w.ID] == w && ui.carouselState(w) == state {
		ui.emit(w, Change, state)
	}
}
