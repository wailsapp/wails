package fluidui

import "math"

// CustomAccessibility contains dynamic semantics for a custom primitive. Set
// its role/name/description through Widget.Accessibility or constructor options.
// Identity, visibility, bounds, disabled state and focus remain native-owned.
// Empty boolean fields mean unsupported. Range is copied into each snapshot.
type CustomAccessibility struct {
	Checked, Pressed, Expanded    AccessibilityBoolean
	Selected                      AccessibilityBoolean
	Level, PositionInSet, SetSize int
	Range                         *AccessibilityRange
	ValueText                     string
	Actions                       AccessibilityAction
}

// CustomElementAccessibility is optional. Accessibility must be pure and return
// current state; action handling must implement every advertised action. Focus
// is managed by the UI, never delegated. Native snapshots are not by themselves
// an operating-system screen reader bridge.
type CustomElementAccessibility interface {
	Accessibility() CustomAccessibility
	PerformAccessibilityAction(CustomElementContext, AccessibilityAction) bool
}

// CustomElementAccessibilityRequest adds parameterised requests such as values
// and text ranges. It runs on the UI goroutine with the same live-target checks.
type CustomElementAccessibilityRequest interface {
	PerformAccessibilityRequest(CustomElementContext, AccessibilityRequest) bool
}

func (ui *UI) customAccessibility(w *Widget, n *AccessibilityNode) {
	provider, ok := w.custom.element.(CustomElementAccessibility)
	if !ok {
		return
	}
	a := provider.Accessibility()
	n.Selected = customBoolean(a.Selected)
	n.Level, n.PositionInSet, n.SetSize = a.Level, a.PositionInSet, a.SetSize
	n.Checked, n.Pressed, n.Expanded = customBoolean(a.Checked), customBoolean(a.Pressed), customBoolean(a.Expanded)
	if n.Role == AccessibilityCheckbox && a.Checked == AccessibilityMixed {
		n.Checked = AccessibilityMixed
	}
	if r := a.Range; r != nil && customRangeValid(*r) {
		copy := *r
		n.Range = &copy
	}
	n.ValueText = a.ValueText
	if ui.focusAvailable(w) {
		actions := a.Actions & (AccessibilityActivate | AccessibilityIncrement | AccessibilityDecrement | AccessibilitySelect | AccessibilityExpand | AccessibilityCollapse | AccessibilityScrollIntoView)
		if n.Role == AccessibilitySlider && n.Range == nil {
			actions &^= AccessibilityIncrement | AccessibilityDecrement
		}
		if _, ok := w.custom.element.(CustomElementAccessibilityRequest); ok {
			actions |= a.Actions & (AccessibilitySetText | AccessibilitySetSelection | AccessibilityReplaceText | AccessibilitySetValue)
		}
		n.Actions |= actions
	}
}
func customBoolean(value AccessibilityBoolean) AccessibilityBoolean {
	if value == AccessibilityTrue || value == AccessibilityFalse {
		return value
	}
	return ""
}
func customRangeValid(r AccessibilityRange) bool {
	for _, value := range [...]float64{r.Min, r.Max, r.Value} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return r.Min < r.Max && r.Value >= r.Min && r.Value <= r.Max
}
func (ui *UI) customAccessibilityAction(w *Widget, action AccessibilityAction) bool {
	provider, ok := w.custom.element.(CustomElementAccessibility)
	if !ok {
		return false
	}
	handled := provider.PerformAccessibilityAction(ui.customContext(w), action)
	if handled && ui.byID[w.ID] == w {
		w.custom.dirty = true
	}
	return handled
}

func (ui *UI) customAccessibilityRequest(w *Widget, r AccessibilityRequest) bool {
	handled := false
	if provider, ok := w.custom.element.(CustomElementAccessibilityRequest); ok {
		handled = provider.PerformAccessibilityRequest(ui.customContext(w), r)
	} else if r.Action&(AccessibilitySelect|AccessibilityExpand|AccessibilityCollapse|AccessibilityScrollIntoView) != 0 {
		return ui.customAccessibilityAction(w, r.Action)
	}
	if handled && ui.byID[w.ID] == w {
		w.custom.dirty = true
	}
	return handled
}
