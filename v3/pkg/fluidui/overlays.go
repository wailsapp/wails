package fluidui

import "fmt"

func (ui *UI) topOverlay() *Widget {
	for i := len(ui.overlays) - 1; i >= 0; i-- {
		if w := ui.byID[ui.overlays[i]]; ui.visible(w) && !ui.raised[w.ID] {
			return w
		}
	}
	return nil
}

func (ui *UI) topModal() *Widget {
	for i := len(ui.overlays) - 1; i >= 0; i-- {
		if w := ui.byID[ui.overlays[i]]; isModal(w) && ui.visible(w) {
			return w
		}
	}
	return nil
}

func (ui *UI) focusedPopover() *Widget {
	for i := len(ui.overlays) - 1; i >= 0; i-- {
		w := ui.byID[ui.overlays[i]]
		if w != nil && w.Kind == PopoverKind && w.Open && ui.descendant(ui.byID[ui.focused], w.ID) {
			return w
		}
	}
	return nil
}

func (ui *UI) overlayHasFocus(id string) bool {
	for focus, depth := ui.byID[ui.focused], 0; focus != nil && depth <= len(ui.widgets); focus, depth = ui.portalOwner(focus), depth+1 {
		if ui.descendant(focus, id) {
			return true
		}
	}
	return false
}

// Root-level portals belong to the control that opened them. Ordinary children
// follow Parent; following both links also reaches owners through nested portals.
func (ui *UI) portalOwner(w *Widget) *Widget {
	if isOverlay(w) {
		return ui.byID[w.returnFocus]
	}
	return ui.byID[w.Parent]
}

func (ui *UI) popoverFocusChanged() {
	// Closing runs callbacks that may remove or reopen overlays. Traverse a
	// snapshot, checking the current focus again after each dismissal.
	stack := append([]string(nil), ui.overlays...)
	for i := len(stack) - 1; i >= 0; i-- {
		w := ui.byID[stack[i]]
		if w == nil || w.Kind != PopoverKind || !w.Open {
			continue
		}
		// A combobox keeps virtual focus in its external input and owns its
		// dismissal through comboboxFocusChanged.
		if parent := ui.byID[w.Parent]; parent != nil && parent.Kind == ComboboxKind {
			continue
		}
		if !ui.overlayHasFocus(w.ID) {
			_ = ui.CloseOverlay(w.ID)
		}
	}
}

// OpenOverlay shows a dialog or popover, emits OpenChange, and focuses its first
// enabled child. Closing restores the previous focus. Dialogs trap keyboard focus.
func (ui *UI) OpenOverlay(id string) error {
	w := ui.byID[id]
	if !isOverlay(w) {
		return fmt.Errorf("unknown overlay %q", id)
	}
	if w.Kind == tooltipContentKind {
		return fmt.Errorf("tooltip content visibility follows its trigger")
	}
	if w.Kind == HoverCardKind {
		return ui.OpenHoverCard(id)
	}
	if w.Disabled || w.Hidden || (w.Parent != "" && !ui.available(ui.byID[w.Parent])) {
		return fmt.Errorf("overlay %q is unavailable", id)
	}
	if w.Open {
		return nil
	}
	if isModalPanel(w) {
		ui.layoutModalPanel(w, ui.modalArea(w))
	}
	if anchoredPopover(w) {
		if !ui.popoverAnchorAvailable(w) {
			return fmt.Errorf("popover %q anchor is unavailable", id)
		}
		ui.layoutPopover(w)
	}
	w.returnFocus = ui.focused
	ui.targetPresence(w, true)
	w.Open = true
	ui.overlays = append(ui.overlays, id)
	ui.CancelPointer()
	ui.CloseSelect()
	ui.emit(w, OpenChange, true)
	// Callbacks can close this overlay or open another one. Respect the state
	// they leave behind instead of focusing a closed or covered subtree.
	if !w.Open || ui.topOverlay() != w {
		return nil
	}
	if !ui.visible(w) || !ui.enabled(w) || !ui.carouselAvailable(w) || anchoredPopover(w) && !ui.popoverAnchorAvailable(w) {
		return ui.CloseOverlay(id)
	}
	// Opening moves focus by code: with QuietProgrammaticFocus the first
	// control gets the focus ring, not its tooltip.
	quiet := ui.quietFocusTooltip
	ui.quietFocusTooltip = quiet || ui.QuietProgrammaticFocus
	defer func() { ui.quietFocusTooltip = quiet }()
	if ui.focusModalPanel(w) {
		return nil
	}
	for _, child := range ui.focusOrder() {
		if ui.descendant(child, id) && ui.inTabOrder(child) {
			ui.setFocus(child, true)
			return nil
		}
	}
	ui.setFocus(w, true)
	return nil
}

// CloseOverlay dismisses an overlay and any nested overlays/selects without
// activating a control underneath it.
func (ui *UI) CloseOverlay(id string) error {
	w := ui.byID[id]
	if !isOverlay(w) {
		return fmt.Errorf("unknown overlay %q", id)
	}
	if w.Kind == tooltipContentKind {
		ui.dismissTooltip(ui.byID[w.Parent])
		return nil
	}
	if !w.Open {
		return nil
	}
	restoreFocus := ui.descendant(ui.byID[ui.focused], id)
	returnFocus := w.returnFocus
	var remaining []string
	var closed []*Widget
	for _, otherID := range ui.overlays {
		other := ui.byID[otherID]
		if ui.descendant(other, id) {
			ui.targetPresence(other, false)
			other.Open = false
			ui.hoverCardClosed(other)
			closed = append(closed, other)
		} else {
			remaining = append(remaining, otherID)
		}
	}
	// Publish the stack before callbacks. An OpenChange handler may reopen an
	// overlay; assigning the old stack afterwards would orphan that new popup.
	ui.overlays = remaining
	if ui.selectMenu != nil && ui.descendant(ui.byID[ui.selectMenu.owner], id) {
		ui.CloseSelect()
	}
	// A hover card is nonmodal: the press that dismisses it goes on to what it landed
	// on, so only a gesture inside the card ends with it.
	if w.Kind != HoverCardKind || ui.descendant(ui.byID[ui.captured], id) {
		ui.CancelPointer()
	}
	if restoreFocus {
		focus := ui.byID[returnFocus]
		if !ui.available(focus) {
			focus = nil
		}
		ui.setFocus(focus, true)
		// Focus came back rather than arrived: its ring shows where it is, and a
		// tooltip would only cover what the overlay just changed.
		ui.dismissTooltip(focus)
	}
	for i := len(closed) - 1; i >= 0; i-- {
		if !closed[i].Open {
			ui.emit(closed[i], OpenChange, false)
		}
	}

	return nil
}

func (ui *UI) overlayPointerDown(x, y float64) bool {
	w := ui.topOverlay()
	if w == nil || w.Kind == HoverCardKind || ui.containsPoint(w, x, y) || ui.comboboxAnchorContains(w, x, y) || ui.raisedTakesPress(w, x, y) {
		return false
	}
	if hit := ui.hit(x, y); hit != nil && ui.inGuide(hit) {
		return false // it is above the overlay, which goes on as it was
	}
	if overlayDismissesOutside(w) {
		_ = ui.CloseOverlay(w.ID)
	}
	ui.outsidePointer = true
	return true
}

func (ui *UI) overlayKey(key Key) bool {
	if key != KeyEscape {
		return false
	}
	if w := ui.tooltipOwner(); w != nil {
		ui.dismissTooltip(w)
		return true
	}
	if ui.raisedOnTop() {
		// A layer raised on top: its owner takes Escape (OnKey), unless
		// focus is in the overlay below it, which closes as usual.
		if top := ui.topOverlay(); top == nil || !ui.overlayHasFocus(top.ID) {
			return false
		}
	}
	if w := ui.topOverlay(); w != nil {
		_ = ui.CloseOverlay(w.ID)
		return true
	}
	return false
}

func (ui *UI) drawTooltip(r *Renderer) {
	ui.shownTooltip = ""
	if ui.selectMenu != nil {
		return
	}
	w := ui.tooltipOwner()
	if w == nil {
		return
	}
	previousTheme := r.Theme
	r.Theme = ui.widgetTheme(w, previousTheme)
	defer func() { r.Theme = previousTheme }()
	ui.shownTooltip = w.ID
	r.withWidgetText(w, func() {
		if content := ui.tooltipContent(w); content != nil {
			ui.drawTooltipContent(r, w, content)
			return
		}
		if w.TooltipBounds.W > 0 && w.TooltipBounds.H > 0 {
			r.portal(func() { r.Tooltip(w.TooltipBounds, w.Tooltip) })
			return
		}
		ui.drawTooltipText(r, w)
	})
}
