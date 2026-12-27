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
		"heading":            "Release notes",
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
