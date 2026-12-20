//go:build cef && !server && linux

package application

/*
#cgo pkg-config: gtk4

#include <stdlib.h>
#include "cef_shim_linux.h"
*/
import "C"

import (
	"strings"
	"sync"
	"unsafe"
)

// Menus in a CEF build are GTK4 menus, the same kind the default Linux build
// uses: a GMenu model whose items activate actions, with the widgets built
// from the model rather than assembled by hand. None of the default build's
// menu code is reachable from here - it is tagged !cef - so this walks the
// Wails menu tree and builds the model through the shim.

var (
	cefMenuLock sync.Mutex
	// cefRadioGroups numbers the radio groups. A group is a run of adjacent
	// radio items, which is how the default Linux build reads them too.
	cefRadioGroupCounter uint
)

// --- menuImpl -------------------------------------------------------------

func newMenuImpl(menu *Menu) menuImpl {
	return &cefMenu{menu: menu}
}

type cefMenu struct {
	menu *Menu
	// model is the GMenu this menu was last built into. It is rebuilt rather
	// than patched on update, because a GMenu model cannot be edited in place
	// in any way that reaches the widgets already built from it.
	model unsafe.Pointer
}

func (m *cefMenu) update() {
	defer refreshSystemTrayMenus(m.menu)

	m.rebuild()
	// A menu already on screen has to be re-attached: the menu bar widget was
	// built from the model that has just been thrown away.
	cefReapplyMenus()
}

// rebuild throws the old model away and builds a new one from the menu tree.
func (m *cefMenu) rebuild() {
	if m.model != nil {
		C.wails_cef_menu_unref(m.model)
		m.model = nil
	}
	m.model = cefBuildMenuModel(m.menu)
}

// model returns the GMenu for a menu, building it if it has not been built.
func cefMenuModel(menu *Menu) unsafe.Pointer {
	if menu == nil {
		return nil
	}
	if menu.impl == nil {
		menu.impl = newMenuImpl(menu)
	}
	impl, ok := menu.impl.(*cefMenu)
	if !ok {
		return nil
	}
	if impl.model == nil {
		impl.rebuild()
	}
	return impl.model
}

// cefBuildMenuModel walks a Wails menu and produces the GMenu it describes.
//
// Separators are not items in a GMenu: they are the boundaries between
// sections, so a menu containing them is built as a run of sections instead of
// a flat list.
func cefBuildMenuModel(menu *Menu) unsafe.Pointer {
	model := C.wails_cef_menu_new()
	if menu == nil {
		return model
	}

	// The radio group linking Menu.Update() would normally do. It is done here
	// rather than by calling Update, because Update delegates straight back to
	// impl.update() and this is reached from there.
	menu.processRadioGroups()

	hasSeparators := false
	for _, item := range menu.items {
		if item.itemType == separator {
			hasSeparators = true
			break
		}
	}

	target := model
	var section unsafe.Pointer
	sectionHasItems := false
	if hasSeparators {
		section = C.wails_cef_menu_new()
		target = section
	}

	var radioGroup uint
	for _, item := range menu.items {
		if item.itemType != radio {
			radioGroup = 0
		}
		if item.hidden {
			continue
		}

		switch item.itemType {
		case separator:
			if hasSeparators && sectionHasItems {
				C.wails_cef_menu_append_section(model, section)
				C.wails_cef_menu_unref(section)
				section = C.wails_cef_menu_new()
				target = section
				sectionHasItems = false
			}
			continue

		case submenu:
			label := cstr(item.label)
			sub := cefBuildMenuModel(item.submenu)
			C.wails_cef_menu_append_submenu(target, label, sub)
			C.wails_cef_menu_unref(sub)
			freeStr(label)

		case checkbox:
			label := cstr(item.label)
			accel := cstr(cefAcceleratorLabel(item.accelerator))
			C.wails_cef_menu_append_check(target, label, C.uint(item.id),
				cefBool(item.checked), accel, cefBool(!item.disabled))
			freeStr(label)
			freeStr(accel)

		case radio:
			if radioGroup == 0 {
				cefMenuLock.Lock()
				cefRadioGroupCounter++
				radioGroup = cefRadioGroupCounter
				cefMenuLock.Unlock()
			}
			label := cstr(item.label)
			accel := cstr(cefAcceleratorLabel(item.accelerator))
			C.wails_cef_menu_append_radio(target, label, C.uint(item.id),
				C.uint(radioGroup), cefBool(item.checked), accel,
				cefBool(!item.disabled))
			freeStr(label)
			freeStr(accel)

		default: // text, and anything a role expanded into
			label := cstr(item.label)
			accel := cstr(cefAcceleratorLabel(item.accelerator))
			C.wails_cef_menu_append_item(target, label, C.uint(item.id), accel,
				cefBool(!item.disabled))
			freeStr(label)
			freeStr(accel)
		}

		if item.impl == nil {
			item.impl = &cefMenuItem{item: item}
		}
		sectionHasItems = true
	}

	if hasSeparators {
		if sectionHasItems {
			C.wails_cef_menu_append_section(model, section)
		}
		C.wails_cef_menu_unref(section)
	}

	return model
}

// cefAcceleratorLabel renders an accelerator the way GTK writes them, for
// display beside a menu item.
//
// It is only a label. The key that actually fires the item is matched by Wails'
// own key binding path, which the window's menuBindings feed - see
// processKeyBinding - so the two cannot disagree about what a shortcut does.
func cefAcceleratorLabel(acc *accelerator) string {
	if acc == nil {
		return ""
	}
	var out strings.Builder
	for _, mod := range acc.Modifiers {
		switch mod {
		case ShiftKey:
			out.WriteString("<Shift>")
		case ControlKey:
			out.WriteString("<Ctrl>")
		case OptionOrAltKey:
			out.WriteString("<Alt>")
		case SuperKey:
			out.WriteString("<Super>")
		}
	}
	out.WriteString(acc.Key)
	return out.String()
}

// --- menuItemImpl ---------------------------------------------------------

type cefMenuItem struct {
	item *MenuItem
}

// setLabel, setTooltip, setHidden and setBitmap cannot change a GMenu model in
// place in a way the built widgets would see. Menu.Update() rebuilds the model,
// which is how a changed label reaches the screen.
func (m *cefMenuItem) setLabel(s string)                       {}
func (m *cefMenuItem) setTooltip(s string)                     {}
func (m *cefMenuItem) setHidden(hidden bool)                   {}
func (m *cefMenuItem) setBitmap(bitmap []byte)                 {}
func (m *cefMenuItem) setAccelerator(accelerator *accelerator) {}

// Enabled and checked are held by the item's action rather than by the model,
// so these do reach the screen immediately.
func (m *cefMenuItem) setDisabled(disabled bool) {
	C.wails_cef_menu_set_enabled(C.uint(m.item.id), cefBool(!disabled))
}

func (m *cefMenuItem) setChecked(checked bool) {
	if m.item.itemType == radio {
		if checked {
			C.wails_cef_menu_set_radio(C.uint(cefRadioGroupCounter), C.uint(m.item.id))
		}
		return
	}
	C.wails_cef_menu_set_checked(C.uint(m.item.id), cefBool(checked))
}

func (m *cefMenuItem) destroy() {}

// --- clicks ---------------------------------------------------------------

//export goCefMenuItemClicked
func goCefMenuItemClicked(itemID C.uint) {
	item := getMenuItemByID(uint(itemID))
	if item == nil {
		return
	}
	// Deferred rather than run here: this is inside a GTK signal, and the
	// callback is free to open a dialog or touch the window, which would be
	// re-entering the toolkit from its own callback.
	InvokeAsync(func() {
		item.handleClick()
	})
}

// --- application menu -----------------------------------------------------

// DefaultApplicationMenu is the menu an application gets when it does not set
// one. It matches the default Linux build's, so that swapping backends does not
// swap the menu bar.
func DefaultApplicationMenu() *Menu {
	menu := NewMenu()
	menu.AddRole(AppMenu)
	menu.AddRole(FileMenu)
	menu.AddRole(EditMenu)
	menu.AddRole(ViewMenu)
	menu.AddRole(WindowMenu)
	menu.AddRole(HelpMenu)
	return menu
}

func (c *cefApp) setApplicationMenu(menu *Menu) {
	if menu == nil {
		menu = DefaultApplicationMenu()
	}
	c.app.applicationMenu = menu
	cefReapplyMenus()
}

// cefReapplyMenus puts the right menu back on every window. Windows created
// later resolve theirs for themselves, in run().
//
// This is reached from impl.update(), so it must not call Menu.Update() - that
// would come straight back here.
func cefReapplyMenus() {
	for _, w := range cefAllWindows() {
		w.attachMenu()
	}
}
