package fluidui

import (
	"reflect"
	"testing"
)

func selectFixture(t *testing.T) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	w := &Widget{ID: "language", Kind: SelectKind, Bounds: Rect{10, 10, 200, 36}, Choice: "go", Options: []SelectOption{
		{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust", Disabled: true},
		{Value: "ruby", Label: "Ruby"}, {Value: "ja", Label: "日本語"},
	}}
	addWidget(t, ui, w)
	return ui, w
}

func TestSelectKeyboardCommitAndEscape(t *testing.T) {
	ui, w := selectFixture(t)
	ui.KeyDown(KeyTab, false)
	var events []Event
	ui.OnEvent = func(e Event) {
		events = append(events, e)
		if e.Type == Change && (w.Choice != e.Value || ui.selectMenu != nil) {
			t.Fatal("change callback saw an uncommitted menu state")
		}
	}
	ui.KeyDown(KeyDown, false)
	ui.KeyDown(KeyDown, false) // Skip the disabled Rust option.
	ui.KeyDown(KeyEnter, false)
	if w.Choice != "ruby" || ui.focused != w.ID {
		t.Fatalf("choice %q, focus %q", w.Choice, ui.focused)
	}
	want := []Event{{Type: OpenChange, ID: w.ID, Value: true}, {Type: OpenChange, ID: w.ID, Value: false}, {Type: Change, ID: w.ID, Value: "ruby"}}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events: %#v", events)
	}
	ui.KeyDown(KeyEnter, false)
	ui.KeyDown(KeyEnd, false)
	ui.KeyDown(KeyEscape, false)
	if w.Choice != "ruby" || ui.selectMenu != nil {
		t.Fatal("Escape committed a tentative selection")
	}
}

func TestSelectPointerCaptureAndOutsideDismissal(t *testing.T) {
	ui, w := selectFixture(t)
	under := &Widget{ID: "under", Kind: CheckboxKind, Bounds: Rect{300, 10, 16, 16}}
	addWidget(t, ui, under)
	ui.PointerDown(20, 20)
	ui.PointerUp(20, 20)
	b := selectItemBounds(selectBounds(w), 2)
	ui.PointerDown(b.X+8, b.Y+8)
	ui.PointerUp(b.X+8, b.Y+8)
	if w.Choice != "ruby" || ui.selectMenu != nil {
		t.Fatal("pointer selection failed")
	}
	if err := ui.OpenSelect(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.PointerDown(308, 18)
	ui.PointerUp(308, 18)
	if under.Checked || ui.selectMenu != nil || ui.focused != w.ID {
		t.Fatal("outside dismissal activated an underlying control or lost trigger focus")
	}
	if err := ui.OpenSelect(w.ID); err != nil {
		t.Fatal(err)
	}
	b = selectItemBounds(selectBounds(w), 1)
	ui.PointerDown(b.X+8, b.Y+8)
	ui.PointerUp(b.X+8, b.Y+8)
	if w.Choice != "ruby" || ui.selectMenu == nil {
		t.Fatal("disabled option changed the selection")
	}
	ui.CloseSelect()
	if err := ui.OpenSelect(w.ID); err != nil {
		t.Fatal(err)
	}
	b = selectItemBounds(selectBounds(w), 3)
	ui.PointerDown(b.X+8, b.Y+8)
	ui.CancelPointer()
	ui.PointerUp(b.X+8, b.Y+8)
	if w.Choice != "ruby" {
		t.Fatal("cancelled option capture committed a value")
	}
}

func TestSelectTypeaheadAndTabTrap(t *testing.T) {
	ui, w := selectFixture(t)
	if err := ui.OpenSelect(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("日")
	ui.KeyDown(KeyTab, false)
	if ui.selectMenu == nil || ui.selectMenu.active != 3 || ui.focused != w.ID {
		t.Fatal("typeahead or menu focus trap failed")
	}
	ui.KeyDown(KeyEnter, false)
	if w.Choice != "ja" {
		t.Fatalf("Unicode typeahead selected %q", w.Choice)
	}
	w.Disabled = true
	if err := ui.OpenSelect(w.ID); err == nil {
		t.Fatal("opened a disabled select")
	}
}

func TestSelectValidation(t *testing.T) {
	for _, w := range []*Widget{
		{ID: "empty", Kind: SelectKind, Options: []SelectOption{{Value: ""}}},
		{ID: "duplicate", Kind: SelectKind, Options: []SelectOption{{Value: "go"}, {Value: "go"}}},
		{ID: "missing", Kind: SelectKind, Choice: "missing"},
	} {
		if err := NewUI().Add(w); err == nil {
			t.Fatalf("accepted invalid select %s", w.ID)
		}
	}
}

func TestDropdownCheckboxPointerKeyboardAndDismissal(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	w := &Widget{ID: "menu", Kind: DropdownKind, Bounds: Rect{20, 20, 100, 32}, Options: []SelectOption{
		{Value: "action", Label: "Action"},
		{Value: "check", Label: "Checkbox", Kind: MenuCheckbox},
	}}
	addWidget(t, ui, w)
	if err := ui.OpenMenu(w.ID); err != nil {
		t.Fatal(err)
	}
	menu := ui.selectMenu
	changes, clicks, closes := 0, 0, 0
	w.OnEvent = func(e Event) {
		switch e.Type {
		case Change:
			changes++
			change := e.Value.(MenuChange)
			if ui.selectMenu != menu || change.Checked != w.Options[1].Checked || change.Value != "check" {
				t.Fatal("callback did not see the committed checkbox state and open menu")
			}
		case Click:
			clicks++
		case OpenChange:
			closes++
		}
	}
	menuClick(t, ui, 0, 1)
	if !w.Options[1].Checked || ui.selectMenu != menu || menu.active != 1 {
		t.Fatal("pointer toggle lost its menu or active item")
	}
	ui.KeyDown(KeySpace, false)
	if w.Options[1].Checked || changes != 2 || clicks != 2 || closes != 0 {
		t.Fatalf("repeated toggle: checked=%v changes=%d clicks=%d closes=%d", w.Options[1].Checked, changes, clicks, closes)
	}
	ui.KeyDown(KeyEscape, false)
	if ui.selectMenu != nil || closes != 1 || ui.Focused() != w.ID {
		t.Fatal("Escape did not dismiss and retain trigger focus")
	}
	w.OnEvent = func(e Event) {
		if e.Type == Change {
			ui.CloseSelect()
		}
	}
	if err := ui.OpenMenu(w.ID); err != nil {
		t.Fatal(err)
	}
	menuClick(t, ui, 0, 1)
	if !w.Options[1].Checked || ui.selectMenu != nil {
		t.Fatal("checkbox activation did not preserve explicit callback dismissal")
	}
}

func TestSelectStationaryPointerDoesNotUndoKeyboardNavigation(t *testing.T) {
	ui, w := selectFixture(t)
	if err := ui.OpenSelect(w.ID); err != nil {
		t.Fatal(err)
	}
	b := selectItemBounds(selectBounds(w), 0)
	ui.PointerMove(b.X+8, b.Y+8)
	ui.KeyDown(KeyEnd, false)
	ui.PointerMove(b.X+8, b.Y+8) // Ebitengine reports the cursor each frame.
	if ui.selectMenu.active != 3 {
		t.Fatal("stationary pointer undid keyboard selection")
	}
	ui.PointerMove(b.X+9, b.Y+8)
	if ui.selectMenu.active != 0 {
		t.Fatal("a moved pointer did not select its hovered option")
	}
}
