package fluidui

import (
	"testing"
)

// readText is what a screen reader reads of a widget: its node's role and name.
func readText(view *UI, id string) (AccessibilityRole, string, bool) {
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID == id {
			return node.Role, node.Name, true
		}
	}
	return "", "", false
}

func TestTypographyIsReadByScreenReaders(t *testing.T) {
	custom := &Widget{ID: "custom", Kind: CustomKind, Text: "Measured by its owner"}
	custom.MeasureWrappedText(14, 400, 20, Edges{})
	view := testUI(t,
		idNewTypography("heading", "Release notes", TypographyProps{Style: Heading1}),
		idNewTypography("body", "Everything that changed.", TypographyProps{}),
		idNewBubble("bubble", "Are we still on?", BubbleProps{}),
		idNewMessage("message", "See you at noon", MessageProps{Author: "Ada"}),
		idNewField("field", FieldProps{Label: "Email", Description: "Never shared.", Error: "Email is required."}, idInput("email")),
		Element{Widget: custom},
	)
	for id, want := range map[string]string{
		"body":               "Everything that changed.",
		"bubble::text":       "Are we still on?",
		"message::author":    "Ada",
		"field::description": "Never shared.",
		"custom":             "Measured by its owner",
	} {
		role, name, ok := readText(view, id)
		if !ok || role != AccessibilityText || name != want {
			t.Errorf("%s: read as %q %q (in tree: %t), want text %q", id, role, name, ok, want)
		}
	}
	errorRead := false
	for _, node := range view.AccessibilityTree() {
		errorRead = errorRead || node.Role == AccessibilityText && node.Name == "Email is required."
	}
	if !errorRead {
		t.Error("the field's error message is not in the tree")
	}
}

func TestTypographyAccessibilityFollowsTheCaller(t *testing.T) {
	hidden := idNewTypography("hidden", "Decorative", TypographyProps{})
	hidden.Widget.Accessibility = &AccessibilityOptions{Hidden: true}
	presentation := idNewTypography("presentation", "Decorative", TypographyProps{})
	presentation.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityPresentation}
	label := "Three of five"
	labelled := idNewTypography("labelled", "3/5", TypographyProps{})
	labelled.Widget.Accessibility = &AccessibilityOptions{Label: &label}
	view := testUI(t, hidden, presentation, labelled, idNewTypography("blank", "", TypographyProps{}))
	for _, id := range []string{"hidden", "presentation", "blank"} {
		if role, name, ok := readText(view, id); ok {
			t.Errorf("%s: read as %q %q, want it left out", id, role, name)
		}
	}
	if _, name, _ := readText(view, "labelled"); name != label {
		t.Errorf("labelled: name %q, want %q", name, label)
	}
}

func TestTypographyHeadingsAreReadAsHeadings(t *testing.T) {
	override := idNewTypography("override", "Not a heading here", TypographyProps{Style: Heading2})
	override.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityText}
	view := testUI(t,
		idNewTypography("h1", "Release notes", TypographyProps{Style: Heading1}),
		idNewTypography("h2", "Fixes", TypographyProps{Style: Heading2}),
		idNewTypography("h3", "Linux", TypographyProps{Style: Heading3}),
		idNewTypography("h4", "Wayland", TypographyProps{Style: Heading4}),
		idNewTypography("lead", "A lead paragraph.", TypographyProps{Style: Lead}),
		override,
	)
	// A theme change clears what typography has wrapped; the level must survive.
	view.byID["h1"].component.state.(*typographyWrapCache).clear()
	nodes := map[string]AccessibilityNode{}
	for _, node := range view.AccessibilityTree() {
		nodes[node.WidgetID] = node
	}
	for id, level := range map[string]int{"h1": 1, "h2": 2, "h3": 3, "h4": 4} {
		if node := nodes[id]; node.Role != AccessibilityHeading || node.Level != level || node.Name == "" {
			t.Errorf("%s: read as %q %q at level %d, want a heading at level %d", id, node.Role, node.Name, node.Level, level)
		}
	}
	for _, id := range []string{"lead", "override"} {
		if node := nodes[id]; node.Role != AccessibilityText || node.Level != 0 {
			t.Errorf("%s: read as %q at level %d, want plain text", id, node.Role, node.Level)
		}
	}
	if found, err := view.InspectElement("h2"); err != nil || found.Role != AccessibilityHeading {
		t.Errorf("inspecting h2 gives role %q (%v), want heading", found.Role, err)
	}
}
