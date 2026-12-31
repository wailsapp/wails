package fluidui

import "math"

func (ui *UI) accessibilityActions(w *Widget) AccessibilityAction {
	if !ui.focusAvailable(w) {
		return 0
	}
	var actions AccessibilityAction
	if ui.tabStop(w) || ui.explicitTabFocusAvailable(w) {
		actions |= AccessibilityFocus
	}
	if w.number != nil && ui.available(w) {
		actions |= AccessibilityIncrement | AccessibilityDecrement | AccessibilitySetValue
	}
	switch w.Kind {
	case FlexKind:
		// A row that triggers a collapsible activates as a button does.
		if (w.Trigger != "" || w.pressableContainer()) && ui.available(w) {
			actions |= AccessibilityActivate
		}
	case ItemKind:
		if w.pressableItem() && ui.available(w) {
			actions |= AccessibilityActivate
		}
	case SliderKind:
		if accessibilitySliderValid(w) {
			actions |= AccessibilityIncrement | AccessibilityDecrement | AccessibilitySetValue
		}
	case ButtonKind, InputGroupButtonKind, dialogCloseKind, CheckboxKind, SwitchKind, ToggleKind, ToggleGroupKind, RadioKind, TabKind, AccordionKind, DropdownKind, SelectKind, DatePickerKind, BreadcrumbKind, PaginationKind:
		if ui.available(w) {
			actions |= AccessibilityActivate
		}
	}
	return actions
}

// PerformAccessibilityAction revalidates the current incarnation, visibility,
// modal scope and enabled state. Removed/replaced targets, combined masks and
// unsupported requests return false. Activation uses ordinary widget events;
// it does not synthesize pointer input or silently move keyboard focus.
func (ui *UI) PerformAccessibilityAction(id AccessibilityID, action AccessibilityAction) bool {
	if action == AccessibilityActivate {
		return ui.completeAccessibilityInvocation(id, func() bool { return ui.performAccessibilityAction(id, action) })
	}
	return ui.performAccessibilityAction(id, action)
}
func (ui *UI) performAccessibilityAction(id AccessibilityID, action AccessibilityAction) bool {
	if id == 0 || action == 0 || action&(action-1) != 0 {
		return false
	}
	if handled, accepted := ui.performAccessibilityChildRequest(AccessibilityRequest{ID: id, Action: action}); handled {
		return accepted
	}
	switch action {
	case AccessibilitySelect, AccessibilityDeselect, AccessibilityExpand, AccessibilityCollapse, AccessibilityScrollIntoView:
		return ui.PerformAccessibilityRequest(AccessibilityRequest{ID: id, Action: action})
	case AccessibilityFocus, AccessibilityActivate, AccessibilityIncrement, AccessibilityDecrement:
	default:
		return false
	}
	for _, w := range ui.widgets {
		if w.accessibilityID != id {
			continue
		}
		if !ui.accessibilityVisible(w) {
			return false
		}
		node, ok := ui.accessibilityNode(w)
		if !ok || node.Actions&action == 0 {
			return false
		}
		if action == AccessibilityFocus {
			return ui.FocusWidget(w.ID)
		}
		if w.Kind == resizableHandleKind {
			return ui.resizableAccessibilityRequest(w, AccessibilityRequest{ID: id, Action: action})
		}
		if w.custom != nil {
			return ui.customAccessibilityAction(w, action)
		}
		if w.number != nil {
			if action == AccessibilityIncrement {
				w.number.nudge(1)
			} else {
				w.number.nudge(-1)
			}
			return true
		}
		switch action {
		case AccessibilityIncrement:
			ui.sliderKey(w, KeyUp)
		case AccessibilityDecrement:
			ui.sliderKey(w, KeyDown)
		default:
			ui.activate(w)
		}
		return true
	}
	return false
}

// Mutable widget fields may have changed since Add; do not publish or act on
// invalid numeric ranges. Focus remains available to discover the control.
func accessibilitySliderValid(w *Widget) bool {
	for _, value := range []float64{w.Min, w.Max, w.Step, w.Value} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return w.Min < w.Max && w.Step > 0 && w.Value >= w.Min && w.Value <= w.Max
}
