//go:build windows && !server

package application

import (
	"testing"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

type nativeMenuItemSnapshot struct {
	label   string
	id      uint32
	state   uint32
	submenu w32.HMENU
}

func TestWin32MenuHiddenAcceleratorBindings(t *testing.T) {
	for _, scope := range []string{"application", "window"} {
		t.Run(scope, func(t *testing.T) {
			previous := globalApplication
			app := &App{keyBindings: make(map[string]func(Window))}
			app.KeyBinding = newKeyBindingManager(app)
			globalApplication = app
			t.Cleanup(func() { globalApplication = previous })
			window := &WebviewWindow{menuBindings: make(map[string]*MenuItem)}
			menu := NewMenu()
			clicks := make(chan struct{}, 1)
			item := menu.Add("Action").SetAccelerator("Ctrl+M").SetHidden(true).
				OnClick(func(*Context) { clicks <- struct{}{} })
			var builder *Win32Menu
			if scope == "window" {
				builder = NewApplicationMenu(&windowsWebviewWindow{parent: window}, menu)
			} else {
				builder = NewPopupMenu(0, menu)
			}
			t.Cleanup(builder.Destroy)
			key := item.accelerator.String()
			if window.processKeyBinding(key) {
				t.Fatal("initially hidden menu shortcut was handled")
			}
			item.SetHidden(false)
			builder.Update()
			if !window.processKeyBinding(key) {
				t.Fatal("visible menu shortcut was not handled")
			}
			select {
			case <-clicks:
			case <-time.After(time.Second):
				t.Fatal("visible menu callback did not fire")
			}
			item.SetHidden(true)
			builder.Update()
			if window.processKeyBinding(key) {
				t.Fatal("hidden menu shortcut survived a rebuild")
			}
		})
	}
}

func snapshotNativeMenuItem(t *testing.T, menu w32.HMENU, position uint32) nativeMenuItemSnapshot {
	t.Helper()
	buffer := make([]uint16, 128)
	info := w32.MENUITEMINFO{
		CbSize:     uint32(unsafe.Sizeof(w32.MENUITEMINFO{})),
		FMask:      w32.MIIM_STRING | w32.MIIM_ID | w32.MIIM_STATE | w32.MIIM_SUBMENU,
		DwTypeData: &buffer[0],
		Cch:        uint32(len(buffer)),
	}
	if !w32.GetMenuItemInfo(menu, position, true, &info) {
		t.Fatalf("GetMenuItemInfo(position=%d) failed", position)
	}
	return nativeMenuItemSnapshot{
		label:   string(utf16.Decode(buffer[:info.Cch])),
		id:      info.WID,
		state:   info.FState,
		submenu: info.HSubMenu,
	}
}

func TestAssignCommandIDRejectsMenuWithoutItems(t *testing.T) {
	menu := w32.NewPopupMenu()
	if menu == 0 {
		t.Fatal("NewPopupMenu failed")
	}
	defer w32.DestroyMenu(menu)

	if err := assignCommandID(menu, 1); err == nil {
		t.Fatal("assignCommandID succeeded for an empty menu")
	}
}

func TestWindowsSubmenuParentRuntimeMutations(t *testing.T) {
	builders := []struct {
		name  string
		build func(*Menu) (w32.HMENU, func())
	}{
		{
			name: "windowsMenu",
			build: func(menu *Menu) (w32.HMENU, func()) {
				builder := newMenuImpl(menu)
				builder.update()
				return builder.hMenu, func() {
					builder.detachedSubmenus.destroyAll()
					w32.DestroyMenu(builder.hMenu)
				}
			},
		},
		{
			name: "Win32Menu",
			build: func(menu *Menu) (w32.HMENU, func()) {
				builder := NewPopupMenu(0, menu)
				return builder.menu, builder.Destroy
			},
		},
	}

	for _, builder := range builders {
		t.Run(builder.name, func(t *testing.T) {
			menu := NewMenu()
			submenu := menu.AddSubmenu("Parent")
			submenu.Add("Child")
			parentItem := menu.ItemAt(0)

			nativeMenu, cleanup := builder.build(menu)
			t.Cleanup(cleanup)

			before := snapshotNativeMenuItem(t, nativeMenu, 0)
			expectedID := uint32(parentItem.impl.(*windowsMenuItem).id)
			if before.id != expectedID {
				t.Fatalf("native submenu parent ID = %d, want %d", before.id, expectedID)
			}

			parentItem.SetLabel("Updated")
			parentItem.SetEnabled(false)
			parentItem.SetChecked(true)
			afterMutation := snapshotNativeMenuItem(t, nativeMenu, 0)
			if afterMutation.label != "Updated" {
				t.Errorf("label = %q, want Updated", afterMutation.label)
			}
			if afterMutation.state&w32.MFS_DISABLED == 0 {
				t.Error("submenu parent is not disabled")
			}
			if afterMutation.state&w32.MFS_CHECKED == 0 {
				t.Error("submenu parent is not checked")
			}

			parentItem.SetHidden(true)
			if count := w32.GetMenuItemCount(nativeMenu); count != 0 {
				t.Fatalf("menu item count after hide = %d, want 0", count)
			}
			parentItem.SetHidden(false)
			if count := w32.GetMenuItemCount(nativeMenu); count != 1 {
				t.Fatalf("menu item count after show = %d, want 1", count)
			}
			restored := snapshotNativeMenuItem(t, nativeMenu, 0)
			if restored.submenu != before.submenu {
				t.Errorf("restored submenu handle = %#x, want %#x", restored.submenu, before.submenu)
			}
		})
	}
}

func TestWindowsMenuBuildersReleaseDetachedSubmenus(t *testing.T) {
	builders := []struct {
		name  string
		build func(*Menu) (rebuild func(), destroy func())
	}{
		{
			name: "windowsMenu",
			build: func(menu *Menu) (func(), func()) {
				builder := newMenuImpl(menu)
				builder.update()
				return builder.update, func() {
					builder.detachedSubmenus.destroyAll()
					w32.DestroyMenu(builder.hMenu)
				}
			},
		},
		{
			name: "Win32Menu",
			build: func(menu *Menu) (func(), func()) {
				builder := NewPopupMenu(0, menu)
				return builder.Update, builder.Destroy
			},
		},
	}

	for _, builder := range builders {
		t.Run(builder.name+"/initially hidden", func(t *testing.T) {
			menu := NewMenu()
			submenu := menu.AddSubmenu("Parent")
			submenu.Add("Child")
			parentItem := menu.ItemAt(0).SetHidden(true)

			rebuild, destroy := builder.build(menu)
			t.Cleanup(destroy)
			detached := parentItem.impl.(*windowsMenuItem).submenu
			if count := w32.GetMenuItemCount(detached); count != 1 {
				t.Fatalf("detached submenu item count = %d, want 1", count)
			}

			rebuild()
			if count := w32.GetMenuItemCount(detached); count != -1 {
				t.Errorf("old detached submenu remains valid after rebuild: count=%d", count)
			}
		})

		t.Run(builder.name+"/hidden at runtime", func(t *testing.T) {
			menu := NewMenu()
			submenu := menu.AddSubmenu("Parent")
			submenu.Add("Child")
			parentItem := menu.ItemAt(0)

			rebuild, destroy := builder.build(menu)
			t.Cleanup(destroy)
			detached := parentItem.impl.(*windowsMenuItem).submenu
			parentItem.SetHidden(true)

			rebuild()
			if count := w32.GetMenuItemCount(detached); count != -1 {
				t.Errorf("runtime-detached submenu remains valid after rebuild: count=%d", count)
			}
		})
	}
}

func TestWin32MenuDestroyReleasesDetachedSubmenu(t *testing.T) {
	menu := NewMenu()
	submenu := menu.AddSubmenu("Parent")
	submenu.Add("Child")
	parentItem := menu.ItemAt(0).SetHidden(true)

	builder := NewPopupMenu(0, menu)
	detached := parentItem.impl.(*windowsMenuItem).submenu
	if count := w32.GetMenuItemCount(detached); count != 1 {
		t.Fatalf("detached submenu item count = %d, want 1", count)
	}

	builder.Destroy()
	if count := w32.GetMenuItemCount(detached); count != -1 {
		t.Errorf("detached submenu remains valid after destroy: count=%d", count)
	}
}

// TestWindowsSetMenuNilIsNoOp guards against a regression of
// https://github.com/wailsapp/wails/issues/6104: windowsWebviewWindow.setMenu
// used to dereference a nil *Menu via menu.Update() whenever the application
// was running, panicking instead of behaving like the macOS no-op.
func TestWindowsSetMenuNilIsNoOp(t *testing.T) {
	previous := globalApplication
	globalApplication = &App{running: true}
	t.Cleanup(func() { globalApplication = previous })

	w := &windowsWebviewWindow{parent: &WebviewWindow{}}

	w.setMenu(nil)

	if w.menu != nil {
		t.Errorf("setMenu(nil) should not create a native menu, got %#v", w.menu)
	}
}

// A tray popup updated while TrackPopupMenuEx is tracking it must keep its
// HMENU and command mapping until it closes (#4719).
func TestWin32MenuRequestUpdateDefersWhileShowing(t *testing.T) {
	menu := NewMenu()
	gen0 := menu.Add("Gen 0")
	popup := NewPopupMenu(0, menu)
	defer popup.Destroy()

	popup.isShowing.Store(true)
	hmenu := popup.menu
	menu.Clear()
	gen1 := menu.Add("Gen 1")
	popup.requestUpdate()

	if popup.menu != hmenu {
		t.Fatal("requestUpdate rebuilt the HMENU while the popup was showing")
	}
	if commandIDOf(popup, gen0) == 0 {
		t.Fatal("requestUpdate replaced the command mapping while the popup was showing")
	}
	if !popup.updatePending.Load() {
		t.Fatal("requestUpdate did not record the deferred rebuild")
	}

	popup.isShowing.Store(false)
	popup.updatePending.Store(false)
	popup.requestUpdate()
	if commandIDOf(popup, gen1) == 0 {
		t.Fatal("requestUpdate did not rebuild once the popup closed")
	}
}

// commandIDOf returns the command ID popup maps to item, or 0.
func commandIDOf(popup *Win32Menu, item *MenuItem) int {
	for id, mapped := range popup.menuMapping {
		if mapped == item {
			return id
		}
	}
	return 0
}

// A WM_COMMAND still queued from a build of a popup that was rebuilt since
// matches no row of the new build, rather than the row now at that position,
// as long as the counter has not gone round to its ID again.
func TestWin32MenuRebuildGivesNewCommandIDs(t *testing.T) {
	menu := NewMenu()
	old := menu.Add("Old")
	popup := NewPopupMenu(0, menu)
	defer popup.Destroy()
	oldID := commandIDOf(popup, old)
	if oldID == 0 {
		t.Fatal("no command ID for the first build's row")
	}

	menu.Clear()
	clicked := false
	menu.Add("New").OnClick(func(*Context) { clicked = true })
	popup.requestUpdate()

	if popup.ProcessCommand(oldID) {
		t.Fatal("a command of the previous build was taken by the rebuilt menu")
	}
	if clicked {
		t.Fatal("a command of the previous build ran a row of the rebuilt menu")
	}
}

// Two popups, such as a tray menu cleared and set again, do not share a
// command ID until the counter goes round, nor does a context menu with a
// window's menu.
func TestWin32MenuPopupsGetDistinctCommandIDs(t *testing.T) {
	first := NewMenu()
	a := first.Add("A")
	one := NewPopupMenu(0, first)
	defer one.Destroy()
	second := NewMenu()
	b := second.Add("B")
	two := NewPopupMenu(0, second)
	defer two.Destroy()

	idA, idB := commandIDOf(one, a), commandIDOf(two, b)
	if idA == 0 || idB == 0 || idA == idB {
		t.Fatalf("command IDs %d and %d: want two distinct ones", idA, idB)
	}
	if two.ProcessCommand(idA) {
		t.Fatal("the second popup took the first popup's command")
	}
}

// Command IDs stay above MenuItemMsgID and within WM_COMMAND's low word, and
// a block that would pass the last one starts again above MenuItemMsgID.
func TestReserveMenuCommandIDsGoesRound(t *testing.T) {
	saved := menuCommandID.Load()
	t.Cleanup(func() { menuCommandID.Store(saved) })

	reserve := func(count int) int {
		t.Helper()
		first, err := reserveMenuCommandIDs(count)
		if err != nil {
			t.Fatalf("reserveMenuCommandIDs(%d): %v", count, err)
		}
		return first
	}

	menuCommandID.Store(lastMenuCommandID - 1)
	if got := reserve(1); got != lastMenuCommandID {
		t.Fatalf("next = %#x, want %#x", got, lastMenuCommandID)
	}
	if got := reserve(1); got != MenuItemMsgID+1 {
		t.Fatalf("after the last ID next = %#x, want %#x", got, MenuItemMsgID+1)
	}
	menuCommandID.Store(0)
	if got := reserve(1); got != MenuItemMsgID+1 {
		t.Fatalf("first ID = %#x, want %#x", got, MenuItemMsgID+1)
	}

	menuCommandID.Store(lastMenuCommandID - 2)
	if got := reserve(3); got != MenuItemMsgID+1 {
		t.Fatalf("a block past the last ID starts at %#x, want %#x", got, MenuItemMsgID+1)
	}
	if got := reserve(2); got != MenuItemMsgID+4 {
		t.Fatalf("the block after it starts at %#x, want %#x", got, MenuItemMsgID+4)
	}

	for _, count := range []int{0, lastMenuCommandID - MenuItemMsgID + 1} {
		if _, err := reserveMenuCommandIDs(count); err == nil {
			t.Errorf("reserveMenuCommandIDs(%d) succeeded", count)
		}
	}
}

// A build that starts just below the last command ID still numbers each radio
// group in one ascending run, so checking one of its rows checks that row.
func TestWin32MenuRadioGroupAcrossTheLastCommandID(t *testing.T) {
	saved := menuCommandID.Load()
	t.Cleanup(func() { menuCommandID.Store(saved) })
	menuCommandID.Store(lastMenuCommandID - 2)

	menu := NewMenu()
	menu.Add("Before")
	radios := []*MenuItem{
		menu.AddRadio("A", true),
		menu.AddRadio("B", false),
		menu.AddRadio("C", false),
	}
	popup := NewPopupMenu(0, menu)
	defer popup.Destroy()

	ids := make([]int, len(radios))
	for i, radio := range radios {
		ids[i] = commandIDOf(popup, radio)
		if ids[i] <= MenuItemMsgID || ids[i] > lastMenuCommandID {
			t.Fatalf("radio %d command ID = %#x, outside (%#x, %#x]", i, ids[i], MenuItemMsgID, lastMenuCommandID)
		}
		if i > 0 && ids[i] != ids[i-1]+1 {
			t.Fatalf("radio group command IDs %#x are not one ascending run", ids)
		}
	}

	if !popup.ProcessCommand(ids[1]) {
		t.Fatal("the popup did not take the radio row's command")
	}
	for i := range radios {
		// Position 0 is "Before"; the radio rows follow it.
		state := snapshotNativeMenuItem(t, popup.menu, uint32(i+1)).state
		if checked := state&w32.MFS_CHECKED != 0; checked != (i == 1) {
			t.Errorf("radio %d checked = %v after selecting radio 1", i, checked)
		}
	}
}
