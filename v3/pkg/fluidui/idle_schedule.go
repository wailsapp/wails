package fluidui

// HasPendingTimers reports native work which can become visible without input
// after otherwise unchanged frames. Hosts may poll these controls while idle.
// Embedded surfaces own their deadlines; arbitrary custom update hooks remain
// conservative because their timers are not visible to the native scheduler. A
// custom element with no Update has no timers, and input wakes the host for it.
func (ui *UI) HasPendingTimers() bool {
	if g := ui.scrollGesture; g != nil && g.unphased && g.idle > 0 {
		return true
	}
	if ui.scenesMoving() {
		return true
	}
	if ui.pointerPressed || ui.textSelecting != "" || ui.tooltip.pending != "" ||
		ui.selectMenu != nil && ui.selectMenu.hoverPending {
		return true
	}
	for _, w := range ui.widgets {
		if w.OnStep != nil && (w.OnStepPending == nil || w.OnStepPending()) || w.custom != nil && w.custom.pending() {
			return true
		}
		if w.componentVisual != nil && w.componentVisual.progress.pending() || w.componentMorph != nil && w.componentMorph.progress.pending() {
			return true
		}
		if !ui.visible(w) {
			continue
		}
		if w.onFrame != nil && !ui.ReducedMotion || ui.shimmerPending(w) {
			return true
		}
		if e := w.effects; e != nil && (e.hover.pending() || e.focus.pending() || e.checked.pending() || e.pressed.pending() || e.indeterminate.pending() || e.disabled.pending()) {
			return true
		}
		if w.HoverCard != nil && (w.HoverCard.opening || w.HoverCard.closing) {
			return true
		}
		if ui.motionPending(w) || ui.clockEffectPending(w) || w.carouselMotion != nil {
			return true
		}
		if w.component != nil && w.component.step != nil && !w.component.surface {
			// Dock motion reports every active frame; it has no delayed timer.
			if _, dock := w.component.state.(*DockWorkspace); !dock &&
				(w.component.stepPending == nil || w.component.stepPending(ui, w)) {
				return true
			}
		}
		if scrollMoving(w) {
			return true
		}
	}
	return false
}

// HasPendingSurfaceUpdates conservatively keeps foreign renderers polling when
// they supplied an update callback. Integrations with their own document clock
// may instead use HasPendingTimers and schedule those deadlines themselves.
func (ui *UI) HasPendingSurfaceUpdates() bool {
	for _, w := range ui.widgets {
		if !ui.visible(w) || w.component == nil || !w.component.surface {
			continue
		}
		if surface, ok := w.component.state.(*embeddedSurface); ok && (surface.props.Update != nil || surface.props.UpdateAt != nil) {
			return true
		}
	}
	return false
}
