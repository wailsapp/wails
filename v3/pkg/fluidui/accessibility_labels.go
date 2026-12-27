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
	if w.Kind == dialogCloseKind && name == "" {
		name = ui.Locale().Text("close")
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
