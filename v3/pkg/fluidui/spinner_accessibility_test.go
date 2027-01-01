package fluidui

import "testing"

func spinnerNode(t *testing.T, ui *UI, id string) (AccessibilityNode, bool) {
	t.Helper()
	if err := ui.Layout(Rect{W: 200, H: 100}); err != nil {
		t.Fatal(err)
	}
	for _, node := range ui.AccessibilityTree() {
		if node.WidgetID == id {
			return node, true
		}
	}
	return AccessibilityNode{}, false
}

// A spinner is the only sign that something is loading, so a screen reader must
// be told of it.
func TestSpinnerIsAnnouncedAsBusyProgress(t *testing.T) {
	ui := NewUI()
	if err := ui.AddTree(NewSpinner().ID("wait")); err != nil {
		t.Fatal(err)
	}
	node, ok := spinnerNode(t, ui, "wait")
	if !ok {
		t.Fatal("the spinner is not in the accessibility tree")
	}
	if node.Role != AccessibilityProgress || node.Name != "Loading" || !node.Busy {
		t.Fatalf("role %q, name %q, busy %v", node.Role, node.Name, node.Busy)
	}
	if node.Range != nil || node.Actions&(AccessibilityFocus|AccessibilityActivate) != 0 {
		t.Fatalf("range %v, actions %v: a spinner has no value and takes no input", node.Range, node.Actions)
	}
}

func TestSpinnerNameFollowsTheLocaleAndTheCaller(t *testing.T) {
	for lang, want := range map[string]string{"fr-FR": "Chargement", "de-DE": "Wird geladen", "es-ES": "Cargando", "ja-JP": "読み込み中"} {
		ui := NewUI()
		locale, err := NewLocale(lang)
		if err != nil {
			t.Fatal(err)
		}
		ui.SetLocale(locale)
		if err := ui.AddTree(NewSpinner().ID("wait")); err != nil {
			t.Fatal(err)
		}
		if node, _ := spinnerNode(t, ui, "wait"); node.Name != want {
			t.Errorf("%s: name %q, want %q", lang, node.Name, want)
		}
	}

	ui := NewUI()
	if err := ui.AddTree(NewSpinner().ID("wait")); err != nil {
		t.Fatal(err)
	}
	label := "Sending message"
	ui.byID["wait"].Accessibility = &AccessibilityOptions{Label: &label}
	if node, _ := spinnerNode(t, ui, "wait"); node.Name != label {
		t.Errorf("name %q, want the caller's %q", node.Name, label)
	}
}

// A spinner that only decorates something already announced can be left out.
func TestPresentationSpinnerIsLeftOut(t *testing.T) {
	ui := NewUI()
	if err := ui.AddTree(NewSpinner().ID("wait")); err != nil {
		t.Fatal(err)
	}
	ui.byID["wait"].Accessibility = &AccessibilityOptions{Role: AccessibilityPresentation}
	if _, ok := spinnerNode(t, ui, "wait"); ok {
		t.Fatal("a presentation spinner was announced")
	}
}
