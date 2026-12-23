package fluidui

// HandleScroll routes logical pixel deltas (positive right/down). Precise input
// follows the finger directly; other input eases. Explicit gestures retain their
// original target through release and native momentum, even outside its bounds.
// It returns whether a control consumed the event. All platforms use this path.
func (ui *UI) HandleScroll(in ScrollInput) bool {
	before := ui.repaint.surfaceHits
	handled := ui.handleScroll(in)
	if ui.repaint.surfaceHits != before {
		ui.repaint.surfaceWheels++
	} else {
		ui.repaint.otherWheels++
	}
	return handled
}

func (ui *UI) handleScroll(in ScrollInput) bool {
	if !finite(in.X) || !finite(in.Y) || !finite(in.DeltaX) || !finite(in.DeltaY) || in.Phase > ScrollCancel {
		return false
	}
	moving := in.DeltaX != 0 || in.DeltaY != 0
	if in.Phase != ScrollDelta || moving {
		ui.suppressTooltips()
	}
	ui.wheelPrecise, ui.wheelModifiers = in.Precise, in.Modifiers
	if in.Phase == ScrollCancel {
		handled := ui.scrollGesture != nil
		ui.CancelScroll()
		return handled
	}
	// A cancelled/programmatic scroll must not be revived by an orphaned OS tail.
	if in.Momentum && (ui.scrollGesture == nil || ui.scrollCancelled) {
		return false
	}
	if in.Phase == ScrollBegin && !in.Momentum {
		ui.CancelScroll()
		ui.scrollCancelled = false
		ui.scrollGesture = &scrollGesture{x: in.X, y: in.Y}
	}
	g := ui.scrollGesture
	if in.Phase == ScrollDelta {
		if !moving {
			return false
		}
		if g == nil || !g.unphased || in.X != g.x || in.Y != g.y {
			ui.interruptWheelBurst()
			g = &scrollGesture{x: in.X, y: in.Y, unphased: true}
			ui.scrollGesture, ui.scrollCancelled = g, false
		}
		g.idle = scrollWheelIdle
	} else if g == nil {
		if ui.scrollCancelled || in.Phase == ScrollEnd {
			return ui.scrollCancelled
		}
		// A host may attach after the native begin event. Only an explicitly
		// cancelled stream rejects such an initial update.
		g = &scrollGesture{x: in.X, y: in.Y}
		ui.scrollGesture = g
	}
	in.X, in.Y = g.x, g.y
	if g.blocked {
		return true
	}
	if g.target != nil && (ui.byID[g.owner] != g.target || !ui.available(g.target)) {
		g.blocked = true
		return true
	}
	if g.control != nil {
		if !ui.scrollControlAvailable(g.control) {
			g.blocked = true
			return true
		}
		if moving && g.control.keepsAxis() {
			in = g.keepAxis(in)
		}
		if !moving || ui.applyControlWheel(g.control, in) || !g.unphased {
			return true
		}
		if ui.scrollGesture != g || g.blocked || g.control == nil || !ui.scrollControlAvailable(g.control) {
			g.blocked = true
			return true
		}
		// A control at its boundary may hand off only to an ancestor. Never
		// choose a new control which scrolling brought beneath the pointer.
		start := g.target
		if start.Kind != ScrollAreaKind {
			start = ui.byID[start.Parent]
		}
		w := ui.scrollAncestor(start, in)
		if w == nil {
			return true
		}
		g.owner, g.target, g.control = w.ID, w, nil
	}
	if g.target == nil && moving {
		if control := ui.scrollControlAt(in.X, in.Y); control != nil && ui.scrollControlAvailable(control) {
			if control.keepsAxis() {
				in = g.keepAxis(in)
			}
			handled := ui.applyControlWheel(control, in)
			if ui.scrollGesture != g || g.blocked {
				return true
			}
			if handled {
				g.owner, g.target, g.control = control.widget.ID, control.widget, control
				return true
			}
			if !ui.scrollControlAvailable(control) {
				g.blocked = true
				return true
			}
		}
		if w := ui.scrollTarget(in); w != nil {
			g.owner, g.target = w.ID, w
		}
	}
	w := g.target
	if w == nil {
		return false
	}
	// Before the hand-off below, so that a stray sideways sample cannot pass an edge to an
	// ancestor that happens to scroll sideways.
	if moving && ui.scrollKeepsAxis(g, w) {
		in = g.keepAxis(in)
		moving = in.DeltaX != 0 || in.DeltaY != 0
	}
	if g.unphased && moving && !ui.scrollCanMove(w, in) {
		if parent := ui.scrollAncestor(ui.byID[w.Parent], in); parent != nil {
			ui.releaseScroll(w, false)
			if ui.scrollGesture != g || g.blocked || ui.byID[parent.ID] != parent || !ui.available(parent) || !ui.childScrollAllowed(parent) {
				return true
			}
			g.owner, g.target, w = parent.ID, parent, parent
		}
	}
	m := w.scrollAnimation()
	if moving && !m.refreshing && !(in.Momentum && m.momentumBlocked) {
		ui.applyScroll(w, in)
	}
	if in.Phase == ScrollEnd {
		ui.releaseScroll(w, !in.Momentum)
	} else if in.Momentum && (m.x.over != 0 || m.y.over != 0) {
		// Consume the OS's momentum once. At an edge, spring back and discard its
		// remaining outward tail rather than repeatedly pumping the rubber band.
		ui.releaseScroll(w, false)
	}
	return true
}

// scrollKeepsAxis reports whether a gesture over scroll area w keeps to one axis. Content
// that scrolls both ways is usually read along one, as AppKit's scroll views assume by
// default. An area with one axis has nothing to keep to. Controls that take the wheel
// themselves, PanZoom, Flow and maps among them, get the gesture as it is.
func (ui *UI) scrollKeepsAxis(g *scrollGesture, w *Widget) bool {
	if scrollOptions(w).FreeAxes {
		return false
	}
	limits := ui.scrollLimits(w)
	return g.latched || limits.X > 0 && limits.Y > 0
}

// A popup is already explicitly activated and contains its own wheel input.
// Other controls respect the policy of any enclosing scroll area.
// wheelPans reports whether the scroll being routed moves a canvas rather than zooming
// it, for Flow and PanZoom alike. A trackpad's two fingers move what is under them, as
// they do in any scroll area, and its pinch zooms; a mouse wheel has only the one use, so
// it zooms. Control or Meta zooms with either. A device that cannot say it is precise,
// which is every one on Windows and Linux today, counts as a mouse wheel.
func (ui *UI) wheelPans() bool {
	return ui.wheelPrecise && !ui.wheelModifiers.Control && !ui.wheelModifiers.Meta
}

// wheelSurface finds a surface that takes the wheel whatever is over it, widgets laid
// over it included. Anything floating above it still has the wheel to itself.
func (ui *UI) wheelSurface(top *Widget, x, y float64) *Widget {
	for p, depth := top, 0; p != nil && depth <= len(ui.widgets); p, depth = ui.byID[p.Parent], depth+1 {
		if isOverlay(p) {
			return nil
		}
	}
	for _, w := range ui.widgets {
		if c := w.component; c != nil && c.capturesWheel != nil && c.capturesWheel() && ui.available(w) && !ui.inert(w) &&
			ui.containsPoint(w, x, y) && ui.pointVisible(w, x, y) && !ui.inOwnScroll(top, w) {
			return w
		}
	}
	return nil
}

// inOwnScroll reports a widget inside a scrolling area of its own, laid over surface
// rather than in it: a floating panel's list, which scrolls, or holds the wheel at its
// end, but does not hand it to the canvas underneath.
func (ui *UI) inOwnScroll(top, surface *Widget) bool {
	for p, depth := top, 0; p != nil && depth <= len(ui.widgets); p, depth = ui.byID[p.Parent], depth+1 {
		if p == surface {
			return false
		}
		// One that holds the surface too is what both are in, not something over it.
		if p.Kind == ScrollAreaKind && !ui.descendant(p, surface.ID) && !ui.descendant(surface, p.ID) {
			return true
		}
	}
	return false
}

func (ui *UI) scrollControlAt(x, y float64) *scrollControl {
	if menu := ui.selectMenu; menu != nil {
		depth, _ := ui.menuHit(x, y)
		control := &scrollControl{widget: ui.byID[menu.owner], menu: menu, menuDepth: depth}
		for i := 0; i < depth; i++ {
			control.menuTriggers = append(control.menuTriggers, menu.levels[i].trigger)
		}
		return control
	}
	w := ui.hit(x, y)
	if surface := ui.wheelSurface(w, x, y); surface != nil {
		return &scrollControl{widget: surface}
	}
	if combo := ui.comboboxOwner(w); combo != nil && combo.Open {
		popup := ui.byID[combo.ID+"::popover"]
		if popup != nil && popup.Open && ui.containsPoint(popup, x, y) {
			return &scrollControl{widget: combo, popup: popup}
		}
	}
	if command := ui.commandOwner(w); command != nil {
		lx, ly := ui.inputPoint(command, x, y)
		if ui.commandListBounds(command).Contains(lx, ly) {
			w = command
		} else if w == command {
			return nil
		}
	}
	if w == nil || !ui.childScrollAllowed(w) {
		return nil
	}
	if isTextEditor(w) && w.Kind != InputOTPKind || w.Kind == CommandKind ||
		w.Kind == ForceGraphKind || w.Kind == MapKind || w.Kind == FlowKind ||
		w.component != nil && w.component.wheel != nil {
		return &scrollControl{widget: w}
	}
	return nil
}

// keepsAxis reports a control that asked for its wheel one axis at a time.
func (c *scrollControl) keepsAxis() bool {
	h := c.widget.component
	return h != nil && h.keepsWheelAxis
}

func (ui *UI) scrollControlAvailable(control *scrollControl) bool {
	w := control.widget
	if w == nil || ui.byID[w.ID] != w || !ui.available(w) {
		return false
	}
	if control.menu != nil {
		if ui.selectMenu != control.menu || len(control.menu.levels) < control.menuDepth {
			return false
		}
		for i, trigger := range control.menuTriggers {
			if control.menu.levels[i].trigger != trigger {
				return false
			}
		}
		return true
	}
	if control.popup != nil {
		return w.Open && ui.byID[control.popup.ID] == control.popup && control.popup.Open && ui.topOverlay() == control.popup
	}
	return ui.selectMenu == nil && ui.childScrollAllowed(w)
}

func (ui *UI) applyControlWheel(control *scrollControl, in ScrollInput) bool {
	w := control.widget
	if control.menu != nil {
		if control.menuDepth >= 0 {
			control.menu.hoverPending = false
			ui.scrollMenuPanel(control.menuDepth, in.DeltaY)
		}
		return true
	}
	if control.popup != nil {
		return ui.comboboxWheel(w, control.popup, in.DeltaX, in.DeltaY)
	}
	switch w.Kind {
	case CommandKind:
		return ui.commandWheel(w, in.DeltaX, in.DeltaY)
	case ForceGraphKind:
		return ui.graphWheel(w, in.X, in.Y, in.DeltaX, in.DeltaY)
	case MapKind:
		return ui.mapWheel(w, in.X, in.Y, in.DeltaX, in.DeltaY)
	case FlowKind:
		return ui.flowWheel(w, in.X, in.Y, in.DeltaX, in.DeltaY)
	}
	if isTextEditor(w) {
		if c := w.component; c != nil && c.wheel != nil && c.wheel(ui, w, in.X, in.Y, in.DeltaX, in.DeltaY) {
			return true
		}
		return ui.textWheel(w, in.DeltaX, in.DeltaY)
	}
	return w.component != nil && w.component.wheel != nil && w.component.wheel(ui, w, in.X, in.Y, in.DeltaX, in.DeltaY)
}

func (ui *UI) childScrollAllowed(w *Widget) bool {
	for p, depth := ui.byID[w.Parent], 0; p != nil && depth <= len(ui.widgets); p, depth = ui.byID[p.Parent], depth+1 {
		if p.Kind == ScrollAreaKind && scrollOptions(p).RequireChildScrollFocus && !ui.descendant(ui.byID[ui.focused], w.ID) {
			return false
		}
	}
	return true
}

func (ui *UI) scrollCanMove(w *Widget, in ScrollInput) bool {
	limits := ui.scrollLimits(w)
	dx, dy := ui.inputVector(w, in.DeltaX, in.DeltaY)
	x, y := w.ScrollX, w.ScrollY
	if m := w.scrollMotion; m != nil {
		x, y = m.x.target, m.y.target
	}
	return scrollOptions(w).PullToRefresh && y == 0 && dy < 0 ||
		dx < 0 && x > 0 || dx > 0 && x < limits.X || dy < 0 && y > 0 || dy > 0 && y < limits.Y
}

func (ui *UI) scrollAncestor(w *Widget, in ScrollInput) *Widget {
	for depth := 0; w != nil && depth <= len(ui.widgets); w, depth = ui.byID[w.Parent], depth+1 {
		if w.Kind == ScrollAreaKind && ui.available(w) && ui.childScrollAllowed(w) && ui.scrollCanMove(w, in) {
			return w
		}
	}
	return nil
}

func (ui *UI) scrollTarget(in ScrollInput) *Widget {
	var elastic, front *Widget
	order := ui.paintOrder()
	for i := len(order) - 1; i >= 0; i-- {
		w := order[i]
		if w.Kind != ScrollAreaKind || !ui.available(w) || !ui.pointVisible(w, in.X, in.Y) || !ui.containsPoint(w, in.X, in.Y) {
			continue
		}
		if front == nil {
			front = w
		} else if !ui.descendant(front, w.ID) {
			continue
		}
		if !ui.childScrollAllowed(w) {
			continue
		}
		if ui.scrollCanMove(w, in) {
			return w
		}
		limits := ui.scrollLimits(w)
		dx, dy := ui.inputVector(w, in.DeltaX, in.DeltaY)
		if elastic == nil && ((dx != 0 && scrollElastic(w, true, limits)) || (dy != 0 && scrollElastic(w, false, limits))) {
			elastic = w
		}
	}
	return elastic
}

func (ui *UI) applyScroll(w *Widget, in ScrollInput) {
	in.DeltaX, in.DeltaY = ui.inputVector(w, in.DeltaX, in.DeltaY)
	m := w.scrollAnimation()
	previous := ScrollOffset{w.ScrollX, w.ScrollY}
	limits, view := ui.scrollLimits(w), ui.scrollViewport(w)
	direct := in.Precise || ui.instantScroll(w)
	if !in.Momentum {
		m.touching = true
		m.momentumBlocked = false
		if in.Phase == ScrollDelta {
			m.idle = scrollWheelIdle
		}
	}
	w.ScrollX = applyScrollAxis(&m.x, w.ScrollX, in.DeltaX, limits.X, rubberLimit(w, view.W), scrollElastic(w, true, limits), direct)
	w.ScrollY = applyScrollAxis(&m.y, w.ScrollY, in.DeltaY, limits.Y, rubberLimit(w, view.H), scrollElastic(w, false, limits), direct)
	ui.publishScroll(w, previous)
}

func applyScrollAxis(a *scrollAxis, offset, delta, limit, rubber float64, elastic, direct bool) float64 {
	if delta == 0 {
		return offset
	}
	a.overTarget, a.overVelocity = 0, 0
	if a.raw == 0 && a.over != 0 {
		a.raw = rubberRaw(a.over, rubber)
	}
	if a.raw != 0 {
		next := a.raw + delta
		if (a.raw < 0 && next <= 0) || (a.raw > 0 && next >= 0) {
			a.raw, a.over = next, rubberDistance(next, rubber)
			return offset
		}
		delta, a.raw, a.over = next, 0, 0
	}
	base := a.target
	if direct {
		base = offset
		a.velocity = 0
	}
	next := base + delta
	a.target = clamp(next, 0, limit)
	if elastic && next != a.target {
		a.raw = next - a.target
		a.over = rubberDistance(a.raw, rubber)
	}
	if direct {
		return a.target
	}
	return offset
}

func (ui *UI) releaseScroll(w *Widget, allowRefresh bool) {
	m := w.scrollMotion
	if m == nil {
		return
	}
	armed := allowRefresh && scrollPull(w).Armed
	m.touching, m.idle = false, 0
	m.x.raw, m.y.raw = 0, 0
	m.x.overTarget, m.y.overTarget = 0, 0
	m.momentumBlocked = m.x.over != 0 || m.y.over != 0 || m.refreshing
	if armed {
		m.refreshing = true
	}
	if m.refreshing {
		m.y.overTarget = -refreshHold(w)
	}
	if ui.instantScroll(w) {
		m.x.over, m.y.over = m.x.overTarget, m.y.overTarget
		m.x.overVelocity, m.y.overVelocity = 0, 0
	}
	ui.publishScroll(w, ScrollOffset{w.ScrollX, w.ScrollY})
	if armed && m.refreshing {
		ui.emit(w, Refresh, scrollPull(w))
	}
}

// CancelScroll interrupts input and easing without triggering refresh. Existing
// refresh work keeps its hold until FinishRefresh. Focus loss calls this too.
func (ui *UI) CancelScroll() {
	ui.cancelScrollGesture()
	for _, w := range ui.widgets {
		if m := w.scrollMotion; m != nil {
			m.x.target, m.y.target = w.ScrollX, w.ScrollY
			m.x.velocity, m.y.velocity = 0, 0
			ui.releaseScroll(w, false)
			m.momentumBlocked = true
		}
	}
}

// Cancellation remembers an unphased stream long enough to discard its tail.
// A click, focus change, pointer move, idle interval or new native begin is a
// deliberate new target selection; layout and scrolling alone are not.
func (ui *UI) cancelScrollGesture() {
	ui.scrollCancelled = true
	if g := ui.scrollGesture; g != nil && g.unphased && (g.target != nil || g.blocked) {
		g.blocked = true
		g.owner, g.target, g.control = "", nil, nil
	} else {
		ui.scrollGesture = nil
	}
}

func (ui *UI) interruptWheelBurst() {
	if g := ui.scrollGesture; g != nil && g.unphased {
		ui.scrollGesture = nil
		if g.target != nil && g.control == nil && ui.byID[g.owner] == g.target {
			ui.releaseScroll(g.target, false)
		}
	}
}
