package fluidui

import "fmt"

// CollapsibleKind is a flex container whose Open state controls its direct
// CollapsibleContentKind children. A button's Trigger can name the container.
// Content retains values when closed but leaves layout, focus and hit testing.
func isFlexKind(kind Kind) bool {
	return kind == TabsKind || kind == TabsListKind || kind == TabsContentKind || kind == FlexKind || kind == CollapsibleKind || kind == CollapsibleContentKind || kind == ButtonGroupKind || kind == InputGroupKind || kind == InputGroupAddonKind || kind == tooltipContentKind
}

// isFlexContainer is isFlexKind for a widget. A context menu region places its
// children by Bounds unless it was given a flex style.
func isFlexContainer(w *Widget) bool {
	return isFlexKind(w.Kind) || w.Kind == ContextMenuKind && w.Flex != nil
}

func (ui *UI) collapsedContent(w *Widget) bool {
	return w != nil && w.Kind == CollapsibleContentKind && !ui.byID[w.Parent].Open
}

func (ui *UI) skipLayout(w *Widget) bool {
	return w.Hidden || w.foldedOut() || ui.collapsedContent(w) || ui.inactiveTabsContent(w)
}

func (ui *UI) validateCollapsible(w *Widget) error {
	if w.Kind == CollapsibleContentKind {
		parent := ui.byID[w.Parent]
		if parent == nil || parent.Kind != CollapsibleKind {
			return fmt.Errorf("collapsible content requires a collapsible parent")
		}
	}
	return nil
}

// SetCollapsibleOpen changes visibility without replacing child state. Focus in
// closing content returns to the first available trigger; unrelated focus stays.
func (ui *UI) SetCollapsibleOpen(id string, open bool) error {
	w := ui.byID[id]
	if w == nil || w.Kind != CollapsibleKind {
		return fmt.Errorf("%q is not a collapsible", id)
	}
	if w.Open == open {
		return nil
	}
	w.Open = open
	if !open {
		ui.dismissCollapsedContent(w)
	}
	if ui.Viewport.W > 0 && ui.Viewport.H > 0 {
		if err := ui.Layout(ui.Viewport); err != nil {
			return err
		}
	}
	if w.Open == open {
		ui.emit(w, OpenChange, open)
	}
	return nil
}

// ToggleCollapsible is an activation and respects inherited disabled/hidden state.
func (ui *UI) ToggleCollapsible(id string) error {
	w := ui.byID[id]
	if w == nil || w.Kind != CollapsibleKind || !ui.available(w) {
		return fmt.Errorf("collapsible %q is unavailable", id)
	}
	return ui.SetCollapsibleOpen(id, !w.Open)
}

func (ui *UI) inCollapsedContent(w, owner *Widget) bool {
	// Portal ownership follows its return-focus chain as well as parent ancestry.
	// This includes root-level popovers opened by a trigger inside the content.
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		if ui.descendant(w, owner.ID) && !ui.visible(w) {
			return true
		}
		if w.returnFocus != "" {
			w = ui.byID[w.returnFocus]
		} else {
			w = ui.byID[w.Parent]
		}
	}
	return false
}

func (ui *UI) dismissCollapsedContent(owner *Widget) {
	keyboard := ui.focusVisible
	restore := ui.inCollapsedContent(ui.byID[ui.focused], owner)
	closing := append([]string(nil), ui.overlays...)
	if ui.collapsedCapture(owner) {
		ui.CancelPointer()
	}
	if owner.Open {
		return
	}
	if ui.drag != nil && (ui.inCollapsedContent(ui.byID[ui.drag.event.Source], owner) || ui.inCollapsedContent(ui.byID[ui.drag.event.Target], owner)) {
		ui.CancelDrag()
	}
	if owner.Open {
		return
	}
	if ui.selectMenu != nil && ui.inCollapsedContent(ui.byID[ui.selectMenu.owner], owner) {
		ui.CloseSelect()
	}
	for i := len(closing) - 1; i >= 0 && !owner.Open; i-- {
		if popup := ui.byID[closing[i]]; ui.inCollapsedContent(popup, owner) {
			_ = ui.CloseOverlay(popup.ID)
		}
	}
	if !restore || owner.Open {
		return
	}
	// Callbacks may deliberately focus or open something else. Restore only
	// when focus is still unavailable after closing this content's portals.
	if focused := ui.byID[ui.focused]; focused != nil && ui.available(focused) {
		return
	}
	for _, trigger := range ui.focusOrder() {
		if trigger.Trigger == owner.ID && ui.available(trigger) {
			ui.setFocus(trigger, keyboard)
			return
		}
	}
	ui.setFocus(nil, keyboard)
}

func (ui *UI) collapsedCapture(owner *Widget) bool {
	ids := []string{ui.captured, ui.textSelecting}
	if ui.scrollDrag != nil {
		ids = append(ids, ui.scrollDrag.owner)
	}
	if ui.carouselDrag != nil {
		ids = append(ids, ui.carouselDrag.owner)
	}
	if ui.resizableDrag != nil {
		ids = append(ids, ui.resizableDrag.owner)
	}
	for _, id := range ids {
		if ui.inCollapsedContent(ui.byID[id], owner) {
			return true
		}
	}
	return false
}
