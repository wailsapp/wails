package fluidui

import "testing"

func TestShortcutMatchesWhatAMenuShows(t *testing.T) {
	for _, tc := range []struct {
		shortcut string
		key      Key
		mods     Modifiers
		want     bool
	}{
		{"Ctrl+N", KeyN, Modifiers{Control: true}, true},
		{"Ctrl+N", KeyN, Modifiers{Meta: true}, true},
		{"⌘⇧S", KeyS, Modifiers{Meta: true, Shift: true}, true},
		{"⌘⇧S", KeyS, Modifiers{Meta: true}, false},
		{"Alt+F4", KeyF4, Modifiers{Alt: true}, true},
		{"F2", KeyF2, Modifiers{}, true},
		{"Ctrl+-", KeyMinus, Modifiers{Control: true}, true},
		{"Ctrl+N", KeyN, Modifiers{}, false},
		{"Ctrl+Shift", KeyN, Modifiers{Control: true, Shift: true}, false},
		{"Shift+Del", KeyDelete, Modifiers{Shift: true}, true},
	} {
		if got := shortcutMatches(tc.shortcut, tc.key, tc.mods); got != tc.want {
			t.Errorf("%q against %s %+v = %v, want %v", tc.shortcut, tc.key, tc.mods, got, tc.want)
		}
	}
}

// While a menu is open, its item's shortcut chooses the item; a plain letter is left
// to typeahead, and a disabled item's shortcut does nothing.
func TestAnOpenMenuTakesItsItemsShortcuts(t *testing.T) {
	ui := NewUI()
	menu := &Widget{ID: "menu", Kind: SelectKind, Bounds: Rect{0, 0, 180, 32}, Options: []SelectOption{
		{Value: "new", Label: "New", Shortcut: "Ctrl+N"},
		{Value: "save", Label: "Save", Shortcut: "⌘S", Disabled: true},
		{Value: "rename", Label: "Rename", Shortcut: "F2"},
		{Value: "drop", Label: "Delete for good", Shortcut: "Shift+Delete"},
	}}
	addWidget(t, ui, menu)
	open := func() {
		t.Helper()
		if err := ui.OpenSelect("menu"); err != nil {
			t.Fatal(err)
		}
	}
	open()
	_ = ui.KeyDownWithModifiers(KeyS, Modifiers{Meta: true})
	if menu.Choice != "" || ui.selectMenu == nil {
		t.Fatalf("a disabled item's shortcut chose %q", menu.Choice)
	}
	_ = ui.KeyDownWithModifiers(KeyN, Modifiers{})
	if menu.Choice != "" {
		t.Fatalf("a plain N chose %q", menu.Choice)
	}
	_ = ui.KeyDownWithModifiers(KeyN, Modifiers{Control: true})
	if menu.Choice != "new" || ui.selectMenu != nil {
		t.Fatalf("Ctrl+N chose %q, the menu open %v", menu.Choice, ui.selectMenu != nil)
	}
	open()
	_ = ui.KeyDownWithModifiers(KeyF2, Modifiers{})
	if menu.Choice != "rename" {
		t.Fatalf("F2 chose %q", menu.Choice)
	}
	open()
	_ = ui.KeyDownWithModifiers(KeyDelete, Modifiers{Shift: true})
	if menu.Choice != "drop" {
		t.Fatalf("Shift+Delete chose %q", menu.Choice)
	}
}
