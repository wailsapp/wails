package fluidui

import "testing"

func TestAccessibilityDisclosureActivationAndFocus(t *testing.T) {
	app, owner, _ := testCollapsible(t)
	addWidget(t, app, &Widget{ID: "action", Parent: "content", Kind: ButtonKind, Text: "Nested action"})
	trigger := accessibleNode(t, app, "toggle")
	child := accessibleNode(t, app, "action")
	if trigger.Expanded != AccessibilityTrue || trigger.Role != AccessibilityButton {
		t.Fatalf("expanded trigger: %+v", trigger)
	}
	app.FocusWidget("action")
	if !app.PerformAccessibilityAction(trigger.ID, AccessibilityActivate) || owner.Open {
		t.Fatal("semantic activation did not collapse")
	}
	collapsed := accessibleNode(t, app, "toggle")
	if collapsed.Expanded != AccessibilityFalse || !collapsed.Focused || collapsed.ID != trigger.ID {
		t.Fatalf("collapsed trigger: %+v", collapsed)
	}
	for _, n := range app.AccessibilityTree() {
		if n.WidgetID == "content" || n.WidgetID == "action" {
			t.Fatal("collapsed content remained exposed")
		}
	}
	if app.PerformAccessibilityAction(child.ID, AccessibilityActivate) {
		t.Fatal("hidden child acted")
	}
	app.KeyDown(KeyEnter, false)
	if !owner.Open || accessibleNode(t, app, "action").ID != child.ID {
		t.Fatal("keyboard reopening lost child identity")
	}
	if trigger.Expanded != AccessibilityTrue {
		t.Fatal("old snapshot mutated")
	}
}

func TestAccessibilityDisclosureTargetChanges(t *testing.T) {
	app := NewUI()
	owner := &Widget{ID: "details", Kind: CollapsibleKind}
	addWidget(t, app, owner)
	button := &Widget{ID: "toggle", Kind: ButtonKind, Trigger: "details"}
	addWidget(t, app, button)
	if accessibleNode(t, app, button.ID).Expanded != AccessibilityFalse {
		t.Fatal("closed state missing")
	}
	if err := app.SetCollapsibleOpen(owner.ID, true); err != nil {
		t.Fatal(err)
	}
	if accessibleNode(t, app, button.ID).Expanded != AccessibilityTrue {
		t.Fatal("programmatic opening not reflected")
	}
	if err := app.SetCollapsibleOpen(owner.ID, false); err != nil {
		t.Fatal(err)
	}
	button.Disabled = true
	disabled := accessibleNode(t, app, button.ID)
	if disabled.Expanded != AccessibilityFalse || !disabled.Disabled || app.PerformAccessibilityAction(disabled.ID, AccessibilityActivate) {
		t.Fatal("disabled semantics changed")
	}
	button.Disabled = false
	if err := app.Remove(owner.ID); err != nil {
		t.Fatal(err)
	}
	if accessibleNode(t, app, button.ID).Expanded != "" {
		t.Fatal("removed target retained expanded state")
	}
	addWidget(t, app, &Widget{ID: "details", Kind: CollapsibleKind, Open: true})
	if accessibleNode(t, app, button.ID).Expanded != AccessibilityTrue {
		t.Fatal("replacement target ignored")
	}
	button.Trigger = ""
	if accessibleNode(t, app, button.ID).Expanded != "" {
		t.Fatal("ordinary button has expanded state")
	}
	button.Trigger = "details"
	button.Kind = ToggleKind
	if accessibleNode(t, app, button.ID).Expanded != "" {
		t.Fatal("non-button disclosure state inferred")
	}
}
