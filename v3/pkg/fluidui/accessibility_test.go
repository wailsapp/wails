package fluidui

import (
	"reflect"
	"slices"
	"testing"
)

func accessibleNode(t *testing.T, ui *UI, id string) AccessibilityNode {
	t.Helper()
	tree := ui.AccessibilityTree()
	index := slices.IndexFunc(tree, func(node AccessibilityNode) bool { return node.WidgetID == id })
	if index < 0 {
		t.Fatalf("no accessible node for %s", id)
	}
	return tree[index]
}

func TestAccessibilityReadingOrderAndDetachedNames(t *testing.T) {
	ui := NewUI()
	label := "Play track"
	addWidget(t, ui, &Widget{ID: "group", Kind: FlexKind, Text: "Player"})
	addWidget(t, ui, &Widget{ID: "after", Kind: TextKind, Text: "Next"})
	button := &Widget{ID: "play", Parent: "group", Kind: ButtonKind, Tooltip: "Wrong name", Accessibility: &AccessibilityOptions{Label: &label, Description: "Starts playback"}}
	addWidget(t, ui, button)
	addWidget(t, ui, &Widget{ID: "wrapper", Parent: "group", Kind: FlexKind, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}})
	addWidget(t, ui, &Widget{ID: "caption", Parent: "wrapper", Kind: TextKind, Text: "Song"})
	tree := ui.AccessibilityTree()
	var order []string
	for _, n := range tree {
		order = append(order, n.WidgetID)
	}
	if !reflect.DeepEqual(order, []string{"group", "play", "caption", "after"}) || tree[2].Parent != tree[0].ID {
		t.Fatalf("logical reading order/flattened parent: %+v", tree)
	}
	label = ""
	if tree[1].Name != "Play track" || tree[1].Description != "Starts playback" || accessibleNode(t, ui, "play").Name != "" {
		t.Fatal("snapshot aliases live names or empty override was ignored")
	}
	button.Accessibility = nil
	if accessibleNode(t, ui, "play").Name != "" {
		t.Fatal("tooltip was substituted for a label")
	}
}

func TestAccessibilityStatesAndProviderActions(t *testing.T) {
	ui := NewUI()
	var provider AccessibilityProvider = ui
	for _, kind := range []Kind{ButtonKind, CheckboxKind, SwitchKind, ToggleKind} {
		w := &Widget{ID: string(kind), Kind: kind, Text: "Control", Bounds: Rect{0, 0, 100, 30}}
		addWidget(t, ui, w)
		n := accessibleNode(t, ui, w.ID)
		var events []EventType
		w.OnEvent = func(e Event) { events = append(events, e.Type) }
		if !provider.PerformAccessibilityAction(n.ID, AccessibilityActivate) {
			t.Fatalf("activation rejected for %s", kind)
		}
		want := []EventType{Click}
		if kind != ButtonKind {
			want = []EventType{Change, Click}
			if !w.Checked {
				t.Fatal("activation did not update retained state")
			}
		}
		if !reflect.DeepEqual(events, want) {
			t.Fatalf("events: %v, want %v", events, want)
		}
		after := accessibleNode(t, ui, w.ID)
		if after.ID != n.ID || (kind == ToggleKind && after.Pressed != AccessibilityTrue) || (kind == CheckboxKind && after.Checked != AccessibilityTrue) {
			t.Fatalf("identity or state not retained: %+v", after)
		}
		if !provider.PerformAccessibilityAction(n.ID, AccessibilityFocus) || !accessibleNode(t, ui, w.ID).Focused {
			t.Fatal("focus was not dispatched")
		}
		if provider.PerformAccessibilityAction(n.ID, AccessibilityFocus|AccessibilityActivate) {
			t.Fatal("combined action mask was accepted")
		}
	}
}

func TestAccessibilityUnavailableTargets(t *testing.T) {
	ui := NewUI()
	parent := &Widget{ID: "parent", Kind: FlexKind}
	button := &Widget{ID: "button", Parent: parent.ID, Kind: ButtonKind}
	addWidget(t, ui, parent)
	addWidget(t, ui, button)
	id := accessibleNode(t, ui, button.ID).ID
	parent.Disabled = true
	n := accessibleNode(t, ui, button.ID)
	if !n.Disabled || n.Actions != 0 || ui.PerformAccessibilityAction(id, AccessibilityActivate) {
		t.Fatal("disabled descendants became active or undiscoverable")
	}
	parent.Disabled = false
	for _, hide := range []func(){func() { parent.Hidden = true }, func() { parent.Inert = true }, func() { parent.Accessibility = &AccessibilityOptions{Hidden: true} }} {
		hide()
		if len(ui.AccessibilityTree()) != 0 || ui.PerformAccessibilityAction(id, AccessibilityActivate) {
			t.Fatal("hidden/inert semantic subtree remained available")
		}
		parent.Hidden, parent.Inert, parent.Accessibility = false, false, nil
	}
}

func TestAccessibilityModalScope(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "outside", Kind: ButtonKind})
	outside := accessibleNode(t, ui, "outside").ID
	addWidget(t, ui, &Widget{ID: "wrapper", Kind: FlexKind})
	addWidget(t, ui, &Widget{ID: "dialog", Parent: "wrapper", Kind: DialogKind, HideClose: true, Bounds: Rect{W: 200, H: 100}})
	addWidget(t, ui, &Widget{ID: "inside", Parent: "dialog", Kind: ButtonKind})
	if err := ui.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	tree := ui.AccessibilityTree()
	if len(tree) != 2 || tree[0].Role != AccessibilityDialog || !tree[0].Modal || tree[1].WidgetID != "inside" || tree[1].Parent != tree[0].ID || ui.PerformAccessibilityAction(outside, AccessibilityActivate) {
		t.Fatalf("modal traversal leaked background or lost nested children: %+v", tree)
	}
}

func TestAccessibilityIdentitySurvivesEditsButNotReplacement(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "button", Kind: ButtonKind}
	addWidget(t, ui, w)
	old := accessibleNode(t, ui, w.ID).ID
	if err := ui.AddWidgets(&Widget{ID: "bad", Parent: "missing", Kind: ButtonKind}); err == nil || accessibleNode(t, ui, w.ID).ID != old {
		t.Fatal("failed transaction changed semantic identity")
	}
	if err := ui.AddWidgets(&Widget{ID: "other", Kind: TextKind}); err != nil {
		t.Fatal(err)
	}
	if accessibleNode(t, ui, w.ID).ID != old {
		t.Fatal("unrelated edit changed retained identity")
	}
	if err := ui.Replace(w.ID, &Widget{Kind: ButtonKind}); err != nil {
		t.Fatal(err)
	}
	if ui.PerformAccessibilityAction(old, AccessibilityActivate) || accessibleNode(t, ui, w.ID).ID == old {
		t.Fatal("replacement reused a stale action target")
	}
	if err := ui.Remove(w.ID); err != nil {
		t.Fatal(err)
	}
	addWidget(t, ui, w) // Reinsert the very same original pointer.
	if ui.PerformAccessibilityAction(old, AccessibilityActivate) || accessibleNode(t, ui, w.ID).ID == old {
		t.Fatal("reinsertion revived a stale action target")
	}
	other := NewUI()
	addWidget(t, other, &Widget{ID: w.ID, Kind: ButtonKind})
	if other.PerformAccessibilityAction(accessibleNode(t, ui, w.ID).ID, AccessibilityActivate) {
		t.Fatal("another UI accepted this UI's identity")
	}
}

func TestAccessibilityBoundsScrollAndReveal(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 200, H: 120}
	scroll := &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{10, 10, 150, 80}, ContentHeight: 400}
	button := &Widget{ID: "button", Parent: "scroll", Kind: ButtonKind, Bounds: Rect{10, 200, 100, 30}, Transform: &Transform{X: 4}}
	addWidget(t, ui, scroll)
	addWidget(t, ui, button)
	n := accessibleNode(t, ui, button.ID)
	bounds, _ := ui.Bounds(button.ID)
	if !n.Offscreen || n.Bounds != bounds || n.Actions&AccessibilityFocus == 0 {
		t.Fatalf("offscreen node was lost or bounds diverged: %+v", n)
	}
	if !ui.PerformAccessibilityAction(n.ID, AccessibilityFocus) {
		t.Fatal("offscreen focus request failed")
	}
	after := accessibleNode(t, ui, button.ID)
	if after.Offscreen || !after.Focused || scroll.ScrollY == 0 || after.ID != n.ID {
		t.Fatalf("focus did not reveal retained node: %+v", after)
	}
}

func TestAccessibilityTreeEditCopiesOptions(t *testing.T) {
	ui := NewUI()
	label := "Original"
	w := &Widget{ID: "button", Kind: ButtonKind, Accessibility: &AccessibilityOptions{Label: &label}}
	if err := ui.AddWidgets(w); err != nil {
		t.Fatal(err)
	}
	label = "Changed"
	w.Accessibility.Hidden = true
	if n := accessibleNode(t, ui, w.ID); n.Name != "Original" {
		t.Fatal("tree edit retained caller-owned options")
	}
}

func TestAccessibilityDoesNotNameFieldsFromTheirValue(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "input", Kind: InputKind, Text: "private contents", Accessibility: &AccessibilityOptions{Role: AccessibilityText}})
	if n := accessibleNode(t, ui, "input"); n.Name != "" {
		t.Fatal("editable value leaked into inferred accessible name")
	}
}
