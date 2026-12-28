package fluidui

import "testing"

func testCollapsible(t *testing.T) (*UI, *Widget, *Widget) {
	t.Helper()
	ui := NewUI()
	root := &Widget{ID: "section", Kind: CollapsibleKind, Open: true, Flex: &FlexStyle{Direction: Column, Width: Px(300), Gap: 12}}
	addWidget(t, ui, root)
	addWidget(t, ui, &Widget{ID: "toggle", Parent: root.ID, Kind: ButtonKind, Trigger: root.ID, Text: "Details", Flex: &FlexStyle{Height: Px(36), NoShrink: true}})
	content := &Widget{ID: "content", Parent: root.ID, Kind: CollapsibleContentKind, Flex: &FlexStyle{Direction: Column, Gap: 8}}
	addWidget(t, ui, content)
	field := &Widget{ID: "field", Parent: content.ID, Kind: InputKind, Text: "preserve me", Flex: &FlexStyle{Height: Px(36), NoShrink: true}}
	addWidget(t, ui, field)
	addWidget(t, ui, &Widget{ID: "hidden", Parent: content.ID, Kind: ButtonKind, Hidden: true, Bounds: Rect{W: 100, H: 36}})
	if err := ui.Layout(Rect{W: 500, H: 400}); err != nil {
		t.Fatal(err)
	}
	return ui, root, field
}

func TestCollapsibleLeavesLayoutAndPreservesEditedChildren(t *testing.T) {
	ui, root, field := testCollapsible(t)
	// Measure intrinsic height independently from the root viewport stretch.
	_, before := ui.intrinsicFlex(root, 300, 400)
	ui.setFocus(field, true)
	ui.KeyDownWithModifiers(KeyA, Modifiers{Control: true})
	ui.TextInput("edited")
	if err := ui.SetCollapsibleOpen(root.ID, false); err != nil {
		t.Fatal(err)
	}
	_, after := ui.intrinsicFlex(root, 300, 400)
	if before-after != 48 {
		t.Fatalf("content/gap still contributes: before %v after %v", before, after)
	}
	if ui.visible(field) || ui.tabStop(field) || ui.focused != "toggle" {
		t.Fatal("closed content retained input or focus")
	}
	ui.KeyDown(KeyEnter, false)
	if !root.Open || field.Text != "edited" || !ui.byID["hidden"].Hidden {
		t.Fatal("reopening changed child state")
	}
	if _, caret, ok := ui.Selection(field.ID); !ok || caret != 6 {
		t.Fatal("reopening reset text selection")
	}
}

func TestCollapsibleClosesOwnedPortalsAndKeepsUnrelatedFocus(t *testing.T) {
	ui, root, field := testCollapsible(t)
	addWidget(t, ui, &Widget{ID: "outside", Kind: ButtonKind, Bounds: Rect{400, 20, 90, 36}})
	addWidget(t, ui, &Widget{ID: "popup", Kind: PopoverKind, Bounds: Rect{330, 100, 160, 100}})
	addWidget(t, ui, &Widget{ID: "popup-field", Parent: "popup", Kind: InputKind, Bounds: Rect{10, 10, 120, 36}})
	ui.setFocus(field, true)
	if err := ui.OpenOverlay("popup"); err != nil {
		t.Fatal(err)
	}
	if err := ui.SetCollapsibleOpen(root.ID, false); err != nil {
		t.Fatal(err)
	}
	if ui.byID["popup"].Open || ui.focused != "toggle" {
		t.Fatal("closing content left its portal active")
	}
	_ = ui.SetCollapsibleOpen(root.ID, true)
	ui.setFocus(ui.byID["outside"], true)
	_ = ui.SetCollapsibleOpen(root.ID, false)
	if ui.focused != "outside" {
		t.Fatal("collapse stole unrelated focus")
	}
}

func TestCollapsibleCancelsSelectionAndRespectsDisabledTriggers(t *testing.T) {
	ui, root, field := testCollapsible(t)
	b := ui.worldBounds(field)
	ui.PointerDown(b.X+15, b.Y+10)
	if ui.textSelecting != field.ID {
		t.Fatal("fixture did not start text selection")
	}
	_ = ui.SetCollapsibleOpen(root.ID, false)
	if ui.textSelecting != "" || ui.captured != "" {
		t.Fatal("closing content retained pointer capture")
	}
	root.Disabled = true
	if err := ui.ToggleCollapsible(root.ID); err == nil {
		t.Fatal("disabled container activated")
	}
	if root.Open {
		t.Fatal("disabled toggle opened content")
	}
	// Controlled state can still change while disabled.
	if err := ui.SetCollapsibleOpen(root.ID, true); err != nil {
		t.Fatal(err)
	}
	if ui.available(field) {
		t.Fatal("disabled ancestor did not disable child")
	}
}

func TestCollapsibleNestedStateAndValidation(t *testing.T) {
	ui, root, _ := testCollapsible(t)
	inner := &Widget{ID: "inner", Parent: "content", Kind: CollapsibleKind, Open: true}
	addWidget(t, ui, inner)
	addWidget(t, ui, &Widget{ID: "inner-content", Parent: inner.ID, Kind: CollapsibleContentKind})
	addWidget(t, ui, &Widget{ID: "inner-button", Parent: "inner-content", Kind: ButtonKind})
	_ = ui.SetCollapsibleOpen(root.ID, false)
	_ = ui.SetCollapsibleOpen(root.ID, true)
	if !inner.Open || !ui.visible(ui.byID["inner-button"]) {
		t.Fatal("outer collapse discarded nested state")
	}
	if err := ui.Add(&Widget{ID: "bad", Kind: CollapsibleContentKind, Parent: "content"}); err == nil {
		t.Fatal("accepted content with non-root parent")
	}
	if err := ui.SetCollapsibleOpen("missing", true); err == nil {
		t.Fatal("accepted unknown owner")
	}
}
