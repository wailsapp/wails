package fluidui

import "testing"

func TestCommandAccessibilityDefaultSearchLabelAndLocale(t *testing.T) {
	app, w, _ := accessibleCommandFixture(t, 300)
	input := app.byID["commands::input"]
	input.Placeholder = "Custom application hint"
	if got := accessibleNode(t, app, input.ID).Name; got != "Search commands" {
		t.Fatalf("unnamed search or placeholder used as name: %q", got)
	}
	app.FocusWidget(input.ID)
	app.TextInput("prof")
	beforeAnchor, beforeCaret, _ := app.Selection(input.ID)
	for _, locale := range []struct{ tag, label string }{{"fr", "Rechercher des commandes"}, {"de", "Befehle suchen"}, {"es", "Buscar comandos"}, {"ja", "コマンドを検索"}} {
		l, err := NewLocale(locale.tag)
		if err != nil {
			t.Fatal(err)
		}
		app.SetLocale(l)
		n := accessibleNode(t, app, input.ID)
		anchor, caret, _ := app.Selection(input.ID)
		if n.Name != locale.label || n.Text == nil || n.Text.Value != "prof" || !n.Focused || w.Command.Selected != "profile" || anchor != beforeAnchor || caret != beforeCaret {
			t.Fatalf("locale changed editing state or lost label: %+v", n)
		}
	}
}

func TestCommandAccessibilitySearchLabelOverridesRemainOwnedByCaller(t *testing.T) {
	for _, override := range []string{"literal", "empty", "owned-literal", "owned-empty", "reference", "replace-options"} {
		t.Run(override, func(t *testing.T) {
			app, _, _ := accessibleCommandFixture(t, 300)
			input := app.byID["commands::input"]
			label, expected := "Find an action", "Find an action"
			switch override {
			case "literal":
				input.Accessibility.Label = &label
			case "empty":
				label = ""
				expected = ""
				input.Accessibility.Label = &label
			case "owned-literal":
				*input.Accessibility.Label = expected
			case "owned-empty":
				*input.Accessibility.Label = ""
				expected = ""
			case "reference":
				addWidget(t, app, &Widget{ID: "label", Kind: TextKind, Text: "Referenced search"})
				input.Accessibility.LabelledBy = []string{"label"}
				expected = "Referenced search"
			case "replace-options":
				input.Accessibility = &AccessibilityOptions{Role: AccessibilityTextArea, Label: &label, Description: "Application search"}
			}
			l, err := NewLocale("fr")
			if err != nil {
				t.Fatal(err)
			}
			app.SetLocale(l.WithTranslations(map[string]string{"command-search-label": "Translated component default"}))
			n := accessibleNode(t, app, input.ID)
			if n.Name != expected {
				t.Fatalf("caller label overwritten: got=%q want=%q", n.Name, expected)
			}
			if override == "replace-options" && (n.Role != AccessibilityTextArea || n.Description != "Application search") {
				t.Fatal("caller role/description overwritten")
			}
		})
	}
}

func TestCommandAccessibilitySearchLabelInstalledWithInitialLocale(t *testing.T) {
	app := NewUI()
	l, err := NewLocale("de")
	if err != nil {
		t.Fatal(err)
	}
	app.SetLocale(l.WithTranslations(map[string]string{"command-search-label": "Custom catalogue search"}))
	if err := app.AddTree(idNewCommand("command", CommandProps{Options: CommandOptions{Placeholder: "Project hint"}}).WithBounds(Rect{W: 200, H: 100})); err != nil {
		t.Fatal(err)
	}
	if n := accessibleNode(t, app, "command::input"); n.Name != "Custom catalogue search" {
		t.Fatalf("initial locale label lost: %+v", n)
	}
}
