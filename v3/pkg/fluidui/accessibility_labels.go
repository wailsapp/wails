package fluidui

import "strings"

// accessibilityLiteralName intentionally does not follow ID references. That
// makes self references and cycles finite and keeps editable values private.
func accessibilityLiteralName(w *Widget) string {
	if a := w.Accessibility; a != nil && a.Label != nil {
		return *a.Label
	}
	return accessibilityName(w)
}

func (ui *UI) accessibilityText(w *Widget) (name, description string) {
	name = accessibilityLiteralName(w)
	if w.pressableContainer() && name == "" && (w.Accessibility == nil || w.Accessibility.Label == nil) {
		name, _ = ui.containerContent(w)
	}
	if w.Kind == dialogCloseKind && name == "" {
		name = ui.Locale().Text("close")
	}
	if w.Kind == SpinnerKind && name == "" {
		name = ui.Locale().Text("loading")
	}
	if w.Kind == ChartKind && w.Chart != nil {
		if name == "" && (w.Accessibility == nil || w.Accessibility.Label == nil) {
			if name = w.Chart.Title; name == "" {
				name = ui.Locale().Text("chart")
			}
		}
		if w.Accessibility == nil || w.Accessibility.Description == "" {
			description = ui.chartAccessibilityDescription(w.Chart)
		}
	}
	// These draw a description under their title, so it is read with it.
	switch w.Kind {
	case AlertKind, EmptyKind, ItemKind:
		description = w.Content
	}
	a := w.Accessibility
	if a == nil {
		return name, description
	}
	if text, found := ui.accessibilityReferencedText(a.LabelledBy); found {
		name = text
	}
	if a.Description != "" {
		description = a.Description
	}
	if text, found := ui.accessibilityReferencedText(a.DescribedBy); found {
		description = text
	}
	return name, description
}

// containerContent reads what a pressable container shows: the text that names it,
// and whether it holds controls, whose text is theirs and not the container's.
// Content that is closed or not laid out counts for neither.
func (ui *UI) containerContent(root *Widget) (text string, controls bool) {
	ui.childIndexOn()
	defer ui.childIndexOff()
	var parts []string
	var walk func(*Widget, int)
	walk = func(parent *Widget, depth int) {
		if depth > len(ui.widgets) {
			return
		}
		for _, w := range ui.indexedChildrenOf(parent.ID) {
			if ui.skipLayout(w) || isOverlay(w) && !w.Open || w.Inert || w.Accessibility != nil && w.Accessibility.Hidden {
				continue
			}
			if w.acceptsInput() && !w.watchingContent() {
				controls = true
				continue
			}
			if part := strings.Join(strings.Fields(accessibilityLiteralName(w)), " "); part != "" {
				parts = append(parts, part)
			}
			walk(w, depth+1)
		}
	}
	walk(root, 0)
	return strings.Join(parts, " "), controls
}

// watchingContent reports whether a widget that takes input is still only text or
// a picture to read: one that watches the pointer or moves under it. It is not a
// control if it takes no keys, cannot be dragged and was given no control's role.
func (w *Widget) watchingContent() bool {
	switch w.Kind {
	case TextKind, LabelKind, BadgeKind, KbdKind, ImageKind, IconKind, AvatarKind:
	default:
		return false
	}
	if a := w.Accessibility; a != nil {
		switch a.Role {
		case "", AccessibilityText, AccessibilityHeading, AccessibilityImage, AccessibilityPresentation:
		default:
			return false
		}
	}
	return !w.customInteractive() && !w.Draggable && w.OnKey == nil &&
		(w.Motion == nil || w.Motion.Drag == nil)
}

// A found but empty label deliberately yields an empty result. If every ID is
// missing, fall back to the control's literal metadata. Explicit references may
// use hidden text without adding those source widgets to the semantic tree.
func (ui *UI) accessibilityReferencedText(ids []string) (string, bool) {
	seen := make(map[string]bool, len(ids))
	var parts []string
	found := false
	for _, id := range ids {
		source := ui.byID[id]
		if source == nil || seen[id] {
			continue
		}
		seen[id] = true
		found = true
		text := strings.Join(strings.Fields(accessibilityLiteralName(source)), " ")
		if text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " "), found
}
