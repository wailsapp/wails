package fluidui

// FocusWidget moves keyboard focus to a control, revealing its carousel slides
// and ancestor scroll areas. It is useful after an application replaces a form.
// In addition to available tab stops, every enabled tab, carousel roots, calendar
// grids and calendar month arrows allow explicit focus. Tabs retain their
// automatic or manual activation policy. Arrows at a month limit retain focus but
// cannot navigate; carousel roots stay outside sequential Tab order.
// Missing, hidden, disabled and inert targets leave the current focus unchanged.
// An empty ID clears focus. Call on the application's update goroutine.
// Scroll reveal reserves four local logical pixels for built-in focus indicators,
// subject to content limits. Tight viewports prioritize the control body. Repeating
// a request reveals the target again without emitting a duplicate Focus event.
func (ui *UI) FocusWidget(id string) bool { return ui.focusWidget(id, true) }

// RestoreFocus returns focus to a control that was rebuilt, shown as it was: focus
// the pointer gave comes back without a ring or a tooltip, and a tooltip already
// dismissed stays dismissed. FocusWidget moves focus.
func (ui *UI) RestoreFocus(id string) bool {
	dismissed := id != "" && ui.dismissedTooltip == id
	restored := ui.focusWidget(id, ui.focusVisible)
	if restored && dismissed {
		ui.dismissTooltip(ui.byID[id])
	}
	return restored
}

func (ui *UI) focusWidget(id string, keyboard bool) bool {
	if id == "" {
		ui.setFocus(nil, keyboard)
		return true
	}
	w := ui.byID[id]
	owner, _ := ui.calendarNavigation(w)
	if w == nil || !(ui.tabStop(w) || ui.explicitTabFocusAvailable(w) || (w.Kind == CarouselKind || w.Kind == CalendarKind || owner != nil) && ui.focusAvailable(w) && !ui.inHoverCard(w)) {
		return false
	}
	if !ui.prepareCarouselFocus(w) {
		return false
	}
	// An explicit focus request interrupts navigation even when focus is already
	// on this target. Internal focus restoration leaves an active spring alone.
	if w.Kind == CarouselKind {
		ui.moveCarousel(w, w.Carousel.Index)
	}
	if ui.focused == id {
		changed := ui.revealCarouselFocus(w)
		ui.setFocus(w, keyboard)
		// The user may have scrolled the focused control out of view since the
		// previous request. Re-reveal without emitting duplicate Focus events.
		ui.scrollIntoView(w)
		ui.publishCarouselFocus(changed)
	} else {
		ui.setFocus(w, keyboard)
	}
	return ui.focused == id
}

// SetWindowFocused reports native application activation to the currently
// focused widget. Native hosts should call it on the UI update goroutine when
// their window gains or loses OS focus.
func (ui *UI) SetWindowFocused(focused bool) {
	if ui == nil || ui.windowFocusKnown && ui.windowFocused == focused {
		return
	}
	ui.windowFocusKnown, ui.windowFocused = true, focused
	if w := ui.byID[ui.focused]; w != nil {
		ui.emit(w, WindowFocus, focused)
	}
}
