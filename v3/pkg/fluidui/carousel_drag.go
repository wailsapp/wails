package fluidui

import "math"

type carouselDrag struct {
	owner                                      string
	startX, startY                             float64
	offset                                     float64
	active                                     bool
	childCapture                               *Widget
	motion                                     *carouselMotion
	startPoint, lastPoint, startTime, lastTime float64
	vertical, loop, rtl                        bool
	gap                                        float64
	align                                      CarouselAlign
	frames                                     []carouselDragFrame
	slides                                     []*Widget
	sizes                                      []float64
	childParent                                string
}

// Keep layout targets separate from animated presentation bounds: layout
// interpolation does not invalidate a gesture, but a reflow or reparent does.
// A changing scroll offset moves the pointer's origin and cancels the gesture,
// including offsets advanced by smooth scrolling.
type carouselDragFrame struct {
	widget *Widget
	parent string
	bounds Rect
	scroll ScrollOffset
}

func (ui *UI) newCarouselDrag(w *Widget, x, y float64) *carouselDrag {
	drag := &carouselDrag{owner: w.ID, startX: x, startY: y,
		vertical: w.Carousel.Vertical, rtl: ui.carouselRTL(w), loop: w.Carousel.Loop, gap: carouselGap(w), align: w.Carousel.Align, slides: ui.carouselSlides(w)}
	for _, slide := range drag.slides {
		drag.sizes = append(drag.sizes, carouselSlotSize(w, slide))
	}
	for ancestor, depth := w, 0; ancestor != nil && depth <= len(ui.widgets); ancestor, depth = ui.byID[ancestor.Parent], depth+1 {
		drag.frames = append(drag.frames, carouselDragFrame{ancestor, ancestor.Parent, ancestor.Bounds, ScrollOffset{ancestor.ScrollX, ancestor.ScrollY}})
		if isModalPanel(ancestor) || ancestor.Kind == HoverCardKind {
			break
		}
	}
	return drag
}

func (ui *UI) carouselDragMatches(w *Widget, drag *carouselDrag) bool {
	if child := drag.childCapture; child != nil && (ui.byID[child.ID] != child || child.Parent != drag.childParent || !ui.focusAvailable(child)) {
		return false
	}
	if ui.carouselRTL(w) != drag.rtl || w.Carousel.Vertical != drag.vertical || w.Carousel.Loop != drag.loop || carouselGap(w) != drag.gap || w.Carousel.Align != drag.align {
		return false
	}
	for _, frame := range drag.frames {
		current := ui.byID[frame.widget.ID]
		if current != frame.widget || current.Parent != frame.parent || current.Bounds != frame.bounds ||
			current.ScrollX != frame.scroll.X || current.ScrollY != frame.scroll.Y {
			return false
		}
	}
	// Direct slides follow widget order. Compare without rebuilding a slice on
	// each pointer move; only pointer-down retains the original slide sequence.
	count := 0
	for _, child := range ui.widgets {
		if child.Parent != w.ID || child.Hidden || ui.carouselControl(child) {
			continue
		}
		if count >= len(drag.slides) || child != drag.slides[count] || carouselSlotSize(w, child) != drag.sizes[count] {
			return false
		}
		count++
	}
	return count == len(drag.slides)
}

// Only the carousel background and ordinary slide buttons delegate their mouse
// gesture. Editors, application pointer handlers and drag-and-drop keep capture.
func (ui *UI) carouselDragOwner(hit *Widget) *Widget {
	if hit == nil || hit.Kind != CarouselKind && hit.Kind != ButtonKind || ui.carouselControl(hit) {
		return nil
	}
	var owner *Widget
	for w, depth := hit, 0; w != nil && depth <= len(ui.widgets); w, depth = ui.byID[w.Parent], depth+1 {
		// Pointer callbacks may own capture above the carousel boundary.
		if w.Draggable || w.OnPointer != nil {
			return nil
		}
		if owner == nil {
			if isOverlay(w) {
				return nil
			}
			if w.Kind == CarouselKind {
				owner = w
			}
		}
	}
	return owner
}

func (ui *UI) carouselPointerPosition(w *Widget, x, y float64) float64 {
	if w.Carousel.Vertical {
		return y
	}
	if ui.carouselRTL(w) {
		return -x
	}
	return x
}

func (ui *UI) carouselDragInstant(w *Widget) bool {
	return ui.ReducedMotion || w.Carousel.ReducedMotion || !finite(ui.AnimationTime)
}

func (ui *UI) carouselPointerDown(x, y float64) bool {
	ui.cancelCarouselPointer()
	hit := ui.hit(x, y)
	w := ui.carouselDragOwner(hit)
	if w == nil {
		return false
	}
	child := hit != w
	if !child {
		ui.setFocus(w, false)
		if ui.byID[w.ID] != w || !ui.available(w) {
			return true
		}
		ui.captured = ""
	}
	x, y = ui.inputPoint(w, x, y)
	if !finite(x) || !finite(y) {
		return true
	}
	g := ui.carouselGeometry(w)
	offset := ui.carouselOffset(w, g)
	m := w.carouselMotion
	now := ui.AnimationTime
	if !finite(now) {
		now = 0
	}
	if m == nil {
		m = newCarouselMotion(w, g, offset, now)
	}
	// Preserve the interpolated painted position on press. The next fixed step
	// may finish the in-flight physics interval, matching Embla's grab behaviour.
	m.target, m.duration, m.friction = m.location, 0, 0
	drag := ui.newCarouselDrag(w, x, y)
	point := ui.carouselPointerPosition(w, x, y)
	drag.motion = m
	drag.startPoint, drag.lastPoint, drag.startTime, drag.lastTime = point, point, now, now
	if child {
		drag.childCapture, drag.childParent = hit, hit.Parent
	}
	ui.carouselDrag = drag
	return !child
}

func (ui *UI) carouselPointerMove(x, y float64) bool {
	drag := ui.carouselDrag
	if drag == nil {
		return false
	}
	w := ui.byID[drag.owner]
	if w == nil || !ui.available(w) || !ui.carouselDragMatches(w, drag) || !finite(x) || !finite(y) {
		ui.cancelCarouselPointer()
		return true
	}
	x, y = ui.inputPoint(w, x, y)
	if !finite(x) || !finite(y) {
		ui.cancelCarouselPointer()
		return true
	}
	point := ui.carouselPointerPosition(w, x, y)
	delta := point - drag.lastPoint
	cross := y - drag.startY
	if w.Carousel.Vertical {
		cross = x - drag.startX
	}
	if !drag.active && math.Abs(cross) > 6 && math.Abs(cross) > math.Abs(point-ui.carouselPointerPosition(w, drag.startX, drag.startY)) {
		ui.cancelCarouselPointer()
		return true
	}
	if delta == 0 {
		return drag.active || drag.childCapture == nil
	}
	drag.recordPoint(point, ui.AnimationTime)
	drag.offset += delta
	if !drag.active && math.Abs(drag.offset) > 10 {
		drag.active = true
		ui.cancelCarouselChildCapture(drag)
		if ui.carouselDrag != drag || ui.byID[w.ID] != w {
			return true
		}
	}
	m := drag.motion
	m.target += delta
	m.duration, m.friction = .75, .3
	if ui.carouselDragInstant(w) {
		m.location, m.previous, m.painted = m.target, m.target, m.target
		w.carouselMotion = nil
	} else {
		if w.carouselMotion == nil {
			m.last = ui.AnimationTime
			m.seek()
		}
		w.carouselMotion = m
	}
	ui.layoutCarousel(w)
	return drag.active || drag.childCapture == nil
}

func (drag *carouselDrag) recordPoint(point, now float64) {
	if !finite(now) || !finite(drag.lastTime) || now < drag.lastTime || now-drag.startTime > .17 {
		drag.startPoint, drag.startTime = point, now
	}
	drag.lastPoint, drag.lastTime = point, now
}

func (drag *carouselDrag) force(now float64) float64 {
	elapsed := now - drag.startTime
	if !finite(now) || !finite(elapsed) || elapsed <= 0 || now < drag.lastTime || now-drag.lastTime > .17 {
		return 0
	}
	velocity := (drag.lastPoint - drag.startPoint) / (elapsed * 1000)
	if math.Abs(velocity) <= .1 {
		return 0
	}
	return velocity * 300
}

func (ui *UI) carouselPointerUp(x, y float64) bool {
	drag := ui.carouselDrag
	if drag == nil {
		return false
	}
	ui.carouselPointerMove(x, y)
	if ui.carouselDrag != drag {
		return true
	}
	ui.carouselDrag = nil
	w := ui.byID[drag.owner]
	if w == nil || !ui.available(w) {
		ui.cancelCarouselChildCapture(drag)
		return true
	}
	g := ui.carouselGeometry(w)
	if len(g.snaps) == 0 {
		ui.cancelCarouselChildCapture(drag)
		return true
	}
	m := drag.motion
	raw := drag.force(ui.AnimationTime)
	index, target := g.releaseTarget(w.Carousel.Index, m.target, raw)
	force := target - m.target
	factor := 0.
	if raw != 0 && force != 0 && math.Abs(raw) > math.Abs(force) {
		factor = math.Abs((math.Abs(raw) - math.Abs(force)) / raw)
	}
	m.duration, m.friction = 25-10*factor, .68+factor/50
	m.target = target
	old := w.Carousel.Index
	w.Carousel.Index = index
	if ui.carouselDragInstant(w) {
		w.carouselMotion = nil
	} else {
		if w.carouselMotion == nil {
			m.last = ui.AnimationTime
			m.seek()
		}
		w.carouselMotion = m
	}
	ui.layoutCarousel(w)
	ui.finishCarouselNavigation(w, old)
	if !drag.active && drag.childCapture == nil && ui.byID[w.ID] == w {
		ui.emit(w, Click, nil)
	}
	return drag.active || drag.childCapture == nil
}

func (ui *UI) carouselDragOffset(w *Widget, drag *carouselDrag) float64 {
	if ui.carouselDragInstant(w) {
		m := drag.motion
		m.location, m.previous, m.painted = m.target, m.target, m.target
		w.carouselMotion = nil
	}
	return drag.motion.painted
}

// A cancelled pending button gesture must not leave ordinary click capture.
// Clear it before callbacks so a reentrant cancellation cannot deliver it twice.
func (ui *UI) cancelCarouselChildCapture(drag *carouselDrag) {
	if child := drag.childCapture; child != nil && ui.byID[child.ID] == child && ui.captured == child.ID {
		ui.cancelPointerHandlers()
	}
}

// Relayout of an ancestor carousel can invalidate a nested pointer origin too.
func (ui *UI) carouselGestureWithin(w *Widget) bool {
	drag := ui.carouselDrag
	return drag != nil && ui.descendant(ui.byID[drag.owner], w.ID)
}

func (ui *UI) discardCarouselDrag(drag *carouselDrag) {
	if ui.carouselDrag == drag {
		ui.carouselDrag = nil
	}
	ui.cancelCarouselChildCapture(drag)
}

func (ui *UI) cancelCarouselPointer() {
	if drag := ui.carouselDrag; drag != nil {
		w := ui.byID[drag.owner]
		// Clear the cancelled trajectory before PointerCancel can start another.
		if w != nil {
			w.carouselMotion = nil
		}
		ui.discardCarouselDrag(drag)
		if w != nil && ui.byID[w.ID] == w {
			ui.layoutCarousel(w)
		}
	}
}

func (g carouselGeometry) targetByDistance(start, distance float64) (int, float64) {
	target := start + distance
	position := clamp(target, g.snaps[len(g.snaps)-1], g.snaps[0])
	if g.loop {
		position = target - g.length*math.Ceil((target-g.snaps[0])/g.length)
	}
	index, nearest := 0, math.Inf(1)
	for i, snap := range g.snaps {
		if d := math.Abs(g.shortcut(snap-position, 0)); d < nearest {
			index, nearest = i, d
		}
	}
	if !g.loop && position != target {
		return index, target
	}
	return index, target + g.shortcut(g.snaps[index]-position, 0)
}

func (g carouselGeometry) releaseTarget(index int, start, force float64) (int, float64) {
	if math.Abs(force) < clamp(g.view*.2, 50, 225) {
		return g.targetByDistance(start, force)
	}
	next := index + 1
	if force > 0 {
		next = index - 1
	}
	next = carouselIndex(next, len(g.snaps), g.loop)
	return g.targetByDistance(start, g.shortcut(g.snaps[next]-start, 0))
}
