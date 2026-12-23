package fluidui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

func TestTheHostHearsWhatTheUILeaves(t *testing.T) {
	view := mountTree(t, idInput("title"))
	var heard []Key
	bound := true
	view.SetHostKeys(uihost.Key{}, func(key Key, _ Modifiers) bool {
		heard = append(heard, key)
		return bound
	})
	view.OnKey = func(key Key, _ Modifiers) bool { return key == KeyF1 }
	if err := view.KeyDownWithModifiers(KeyF1, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if len(heard) != 0 {
		t.Fatal("OnKey comes first, and took that key")
	}
	if err := view.Focus("title"); err != nil {
		t.Fatal(err)
	}
	if err := view.KeyDownWithModifiers(KeyK, Modifiers{Control: true}); err != nil {
		t.Fatal(err)
	}
	if err := view.KeyDownWithModifiers(KeyF2, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if len(heard) != 2 {
		t.Fatalf("a shortcut works in a text field: heard %v", heard)
	}
	if err := view.KeyDownWithModifiers(KeyK, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if err := view.KeyDownWithModifiers(KeySpace, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if len(heard) != 2 {
		t.Fatalf("a letter typed into a field is not a shortcut: heard %v", heard)
	}
}

func TestAFieldDoesItsOwnEditsBeforeTheHostHears(t *testing.T) {
	view := mountTree(t, idInput("title"))
	var heard []Key
	view.SetHostKeys(uihost.Key{}, func(key Key, _ Modifiers) bool {
		heard = append(heard, key)
		return true
	})
	if err := view.Focus("title"); err != nil {
		t.Fatal(err)
	}
	view.TextInput("old")
	heard = nil

	// The host's menu would run this later, after the next key.
	if err := view.KeyDownWithModifiers(KeyA, Modifiers{Control: true}); err != nil {
		t.Fatal(err)
	}
	view.TextInput("new")
	if got := view.byID["title"].Text; got != "new" {
		t.Fatalf("typing after Select All gave %q", got)
	}
	if len(heard) != 0 {
		t.Fatalf("the host heard %v", heard)
	}

	// What the field cannot do still reaches the menu: this field has nothing to redo.
	if err := view.KeyDownWithModifiers(KeyY, Modifiers{Control: true}); err != nil {
		t.Fatal(err)
	}
	if err := view.KeyDownWithModifiers(KeyK, Modifiers{Control: true}); err != nil {
		t.Fatal(err)
	}
	if len(heard) != 2 {
		t.Fatalf("the host should hear what the field leaves: %v", heard)
	}
}
