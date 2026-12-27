package fluidui

import (
	"reflect"
	"testing"
)

// TestContextMenuBuildsItsOptionsAsItOpens covers Widget.MenuOptions
// : the items are built when the menu opens, by pointer, keyboard or
// OpenContextMenu, and a set that would not validate leaves it closed.
func TestContextMenuBuildsItsOptionsAsItOpens(t *testing.T) {
	ui, w := contextFixture(t)
	w.Options = nil
	builds := 0
	w.MenuOptions = func() []SelectOption { builds++; return contextMenuExampleOptions() }
	ui.Layout(ui.Viewport)
	if builds != 0 || w.Options != nil {
		t.Fatalf("built %d times before opening", builds)
	}
	ui.SecondaryPointerDown(60, 120)
	if builds != 1 || !reflect.DeepEqual(w.Options, contextMenuExampleOptions()) || !menuOwnedBy(ui, w.ID) {
		t.Fatalf("pointer open: %d builds, open %v", builds, menuOwnedBy(ui, w.ID))
	}
	ui.CloseSelect()
	ui.FocusWidget(w.ID)
	if err := ui.KeyDownWithModifiers(KeyF10, Modifiers{Shift: true}); err != nil || builds != 2 || !menuOwnedBy(ui, w.ID) {
		t.Fatalf("keyboard open: %d builds", builds)
	}
	ui.CloseSelect()
	w.MenuOptions = func() []SelectOption { return []SelectOption{{Value: "a"}, {Value: "a"}} }
	if err := ui.OpenContextMenu(w.ID, 60, 120); err != nil || menuOwnedBy(ui, w.ID) {
		t.Fatalf("a menu with duplicate values opened (err %v)", err)
	}
}

// menuOwnedBy reports whether the open menu belongs to the widget id.
func menuOwnedBy(ui *UI, id string) bool {
	return ui.selectMenu != nil && ui.selectMenu.owner == id
}
