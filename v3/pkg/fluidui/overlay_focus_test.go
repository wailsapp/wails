package fluidui

import (
	"reflect"
	"testing"
)

func popoverFocusFixture(t *testing.T) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "outside", Kind: ButtonKind, Bounds: Rect{10, 10, 80, 36}})
	popup := &Widget{ID: "popup", Kind: PopoverKind, Bounds: Rect{100, 50, 250, 180}}
	addWidget(t, ui, popup)
	addWidget(t, ui, &Widget{ID: "first", Parent: popup.ID, Kind: InputKind, Bounds: Rect{16, 16, 180, 36}})
	addWidget(t, ui, &Widget{ID: "disabled", Parent: popup.ID, Kind: ButtonKind, Disabled: true, Bounds: Rect{16, 58, 180, 36}})
	addWidget(t, ui, &Widget{ID: "last", Parent: popup.ID, Kind: InputKind, Bounds: Rect{16, 100, 180, 36}})
	if err := ui.Focus("outside"); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenOverlay(popup.ID); err != nil {
		t.Fatal(err)
	}
	return ui, popup
}

func TestPopoverOutsideFocusDismissal(t *testing.T) {
	ui, popup := popoverFocusFixture(t)
	var changes []bool
	popup.OnEvent = func(e Event) {
		if e.Type == OpenChange {
			changes = append(changes, e.Value.(bool))
		}
	}
	if err := ui.Focus("last"); err != nil {
		t.Fatal(err)
	}
	if !popup.Open || len(changes) != 0 {
		t.Fatal("focus within the popup dismissed it")
	}
	if err := ui.Focus("outside"); err != nil {
		t.Fatal(err)
	}
	if popup.Open || ui.Focused() != "outside" || len(ui.overlays) != 0 || !reflect.DeepEqual(changes, []bool{false}) {
		t.Fatalf("outside focus: open=%v focus=%s overlays=%v changes=%v", popup.Open, ui.Focused(), ui.overlays, changes)
	}
}

func TestPopoverTabCyclesWithinContent(t *testing.T) {
	ui, popup := popoverFocusFixture(t)
	for _, step := range []struct {
		reverse bool
		want    string
	}{{false, "last"}, {false, "first"}, {true, "last"}, {true, "first"}} {
		ui.KeyDown(KeyTab, step.reverse)
		if !popup.Open || ui.Focused() != step.want {
			t.Fatalf("reverse=%v open=%v focus=%s want=%s", step.reverse, popup.Open, ui.Focused(), step.want)
		}
	}
	ui.KeyDown(KeyEscape, false)
	if popup.Open || ui.Focused() != "outside" {
		t.Fatal("Escape did not dismiss and restore focus")
	}
}

func TestPopoverWithoutTabStopsRetainsFocus(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "outside", Kind: ButtonKind, Bounds: Rect{0, 0, 80, 36}})
	popup := &Widget{ID: "empty", Kind: PopoverKind, Bounds: Rect{100, 50, 200, 80}}
	addWidget(t, ui, popup)
	if err := ui.OpenOverlay(popup.ID); err != nil {
		t.Fatal(err)
	}
	for _, reverse := range []bool{false, true} {
		ui.KeyDown(KeyTab, reverse)
		if ui.Focused() != popup.ID || !popup.Open {
			t.Fatal("Tab escaped an empty popover")
		}
	}
}

func TestPopoverNestedFocusScopes(t *testing.T) {
	ui, popup := popoverFocusFixture(t)
	child := &Widget{ID: "nested", Parent: popup.ID, Kind: PopoverKind, Bounds: Rect{200, 20, 160, 80}}
	addWidget(t, ui, child)
	addWidget(t, ui, &Widget{ID: "menu", Parent: child.ID, Kind: DropdownKind, Bounds: Rect{10, 10, 120, 36}, Options: []SelectOption{{Value: "checked", Kind: MenuCheckbox, Label: "Checked"}}})
	if err := ui.OpenOverlay(child.ID); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyTab, false)
	if ui.Focused() != "menu" || !child.Open || !popup.Open {
		t.Fatal("nested Tab scope escaped into its parent")
	}
	if err := ui.OpenMenu("menu"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeySpace, false)
	if ui.selectMenu == nil || !child.Open || !popup.Open {
		t.Fatal("menu virtual focus dismissed its popover ancestors")
	}
	if err := ui.Focus("last"); err != nil {
		t.Fatal(err)
	}
	if child.Open || !popup.Open || ui.selectMenu != nil || ui.Focused() != "last" {
		t.Fatal("leaving the nested scope did not close only its popup and menu")
	}
}

func TestPopoverFocusCallbacksKeepNewerState(t *testing.T) {
	for _, action := range []string{"reopen", "remove", "redirect"} {
		t.Run(action, func(t *testing.T) {
			ui, popup := popoverFocusFixture(t)
			addWidget(t, ui, &Widget{ID: "destination", Kind: ButtonKind, Bounds: Rect{0, 220, 80, 36}})
			popup.OnEvent = func(e Event) {
				if e.Type != OpenChange || e.Value != false {
					return
				}
				var err error
				switch action {
				case "reopen":
					err = ui.OpenOverlay(popup.ID)
				case "remove":
					err = ui.Remove(popup.ID)
				case "redirect":
					err = ui.Focus("destination")
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := ui.Focus("outside"); err != nil {
				t.Fatal(err)
			}
			want := map[string]string{"reopen": "first", "remove": "outside", "redirect": "destination"}[action]
			if ui.Focused() != want || popup.Open != (action == "reopen") {
				t.Fatalf("callback state lost: open=%v focus=%s", popup.Open, ui.Focused())
			}
			if action == "remove" && ui.byID[popup.ID] != nil {
				t.Fatal("close callback did not remove the popup")
			}
		})
	}
}

func TestPopoverBlurCallbackRedirectsBeforeDismissal(t *testing.T) {
	ui, popup := popoverFocusFixture(t)
	ui.byID["first"].OnEvent = func(e Event) {
		if e.Type == Blur {
			if err := ui.Focus("last"); err != nil {
				t.Fatal(err)
			}
		}
	}
	outsideFocus := 0
	ui.byID["outside"].OnEvent = func(e Event) {
		if e.Type == Focus {
			outsideFocus++
		}
	}
	if err := ui.Focus("outside"); err != nil {
		t.Fatal(err)
	}
	if !popup.Open || ui.Focused() != "last" || outsideFocus != 0 {
		t.Fatalf("redirected focus: open=%v focus=%s stale events=%d", popup.Open, ui.Focused(), outsideFocus)
	}
}

func TestDatePickerOutsideFocusDismissesOwner(t *testing.T) {
	ui, picker := datePickerFixture(t, nil)
	addWidget(t, ui, &Widget{ID: "outside", Kind: InputKind, Bounds: Rect{400, 10, 100, 36}})
	if err := ui.OpenDatePicker(picker.ID); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus("outside"); err != nil {
		t.Fatal(err)
	}
	if picker.Open || len(ui.overlays) != 0 || ui.Focused() != "outside" {
		t.Fatal("date picker did not propagate its popup's focus dismissal")
	}
}

func TestPopoverContainsComboboxVirtualFocus(t *testing.T) {
	ui, popup := popoverFocusFixture(t)
	combo := &Widget{ID: "combo", Parent: popup.ID, Kind: ComboboxKind, Bounds: Rect{16, 140, 180, 36}, Combobox: &ComboboxOptions{
		Options: []ComboboxOption{{Value: "go", Text: "Go"}, {Value: "rust", Text: "Rust"}},
	}}
	addWidget(t, ui, combo)
	if err := ui.OpenCombobox(combo.ID); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("Go")
	if !popup.Open || !combo.Open || ui.Focused() != "combo::input" {
		t.Fatal("combobox virtual focus dismissed a popup")
	}
	ui.KeyDown(KeyTab, false)
	if !popup.Open || combo.Open || ui.Focused() != "first" {
		t.Fatalf("combobox Tab did not rejoin its containing popup: parent=%v combo=%v focus=%s", popup.Open, combo.Open, ui.Focused())
	}
}

func TestPopoverInsideModalKeepsModalFocusScope(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "outside", Kind: ButtonKind, Bounds: Rect{0, 0, 80, 36}})
	dialog := &Widget{ID: "dialog", Kind: DialogKind, HideClose: true, Bounds: Rect{100, 100, 300, 200}}
	addWidget(t, ui, dialog)
	addWidget(t, ui, &Widget{ID: "trigger", Parent: dialog.ID, Kind: ButtonKind, Bounds: Rect{10, 10, 100, 36}})
	popup := &Widget{ID: "popup", Parent: dialog.ID, Kind: PopoverKind, Bounds: Rect{20, 50, 220, 100}}
	addWidget(t, ui, popup)
	addWidget(t, ui, &Widget{ID: "field", Parent: popup.ID, Kind: InputKind, Bounds: Rect{10, 10, 180, 36}})
	for _, id := range []string{dialog.ID, popup.ID} {
		if err := ui.OpenOverlay(id); err != nil {
			t.Fatal(err)
		}
	}
	if err := ui.Focus("outside"); err == nil {
		t.Fatal("programmatic focus escaped the modal")
	}
	if err := ui.Focus("trigger"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyTab, false)
	if popup.Open || !dialog.Open || ui.Focused() != "trigger" {
		t.Fatal("popover dismissal changed its parent modal's focus trap")
	}
}
