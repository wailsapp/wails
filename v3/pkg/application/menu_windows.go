//go:build windows && !server

package application

import (
	"fmt"
	"syscall"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

type windowsMenu struct {
	menu         *Menu
	parentWindow *windowsWebviewWindow

	hWnd          w32.HWND
	hMenu         w32.HMENU
	currentMenuID int
	menuMapping   map[int]*MenuItem
	checkboxItems []*Menu

	// bitmaps tracks HBITMAP handles allocated by SetMenuIcons during
	// processMenu so they can be released when the menu is rebuilt.
	bitmaps []w32.HBITMAP

	// detachedSubmenus owns submenu handles whose parent rows are hidden and
	// therefore are not part of the hMenu tree destroyed by DestroyMenu.
	detachedSubmenus detachedSubmenuSet
}

func (w *windowsMenu) freeBitmaps() {
	releaseMenuBitmaps(w.bitmaps, w.menuMapping)
	w.bitmaps = nil
}

func newMenuImpl(menu *Menu) *windowsMenu {
	result := &windowsMenu{
		menu:             menu,
		menuMapping:      make(map[int]*MenuItem),
		detachedSubmenus: make(detachedSubmenuSet),
	}

	return result
}

func (w *windowsMenu) update() {
	defer refreshSystemTrayMenus(w.menu)
	defer refreshWindowMenus(w.menu)

	// Stage the rebuild into a fresh HMENU and fresh mapping, only swapping
	// the old state out once processMenu returns successfully. See
	// Win32Menu.Update for the item.impl caveat on the failure path.
	newHMENU := w32.NewPopupMenu()
	oldHMENU := w.hMenu
	oldMapping := w.menuMapping
	oldBitmaps := w.bitmaps
	oldDetachedSubmenus := w.detachedSubmenus

	// Transfer runtime SetBitmap handles off the old impls now, before
	// processMenu reassigns item.impl and makes them unreachable via the
	// mapping walk. Every handle lives in oldBitmaps from here on.
	for _, item := range oldMapping {
		if impl, ok := item.impl.(*windowsMenuItem); ok && impl.bitmap != 0 {
			oldBitmaps = append(oldBitmaps, impl.bitmap)
			impl.bitmap = 0
		}
	}

	// The rebuild binds each item's current accelerator; drop the old
	// bindings first, or one changed with SetAccelerator keeps firing.
	w.unbindAccelerators(oldMapping)

	w.hMenu = newHMENU
	w.menuMapping = make(map[int]*MenuItem)
	w.currentMenuID = 0
	w.bitmaps = nil
	w.detachedSubmenus = make(detachedSubmenuSet)

	if err := w.processMenu(newHMENU, w.menu); err != nil {
		globalApplication.error("menu rebuild failed, keeping previous menu: %v", err)
		w.freeBitmaps()
		w.detachedSubmenus.destroyAll()
		w32.DestroyMenu(newHMENU)
		w.unbindAccelerators(w.menuMapping)
		w.hMenu = oldHMENU
		w.menuMapping = oldMapping
		w.bitmaps = oldBitmaps
		w.detachedSubmenus = oldDetachedSubmenus
		w.bindAccelerators(oldMapping)
		return
	}

	oldDetachedSubmenus.destroyAll()
	if oldHMENU != 0 {
		releaseMenuBitmaps(oldBitmaps, oldMapping)
		w32.DestroyMenu(oldHMENU)
	}
}

// unbindAccelerators drops every accelerator bound to one of items.
func (w *windowsMenu) unbindAccelerators(items map[int]*MenuItem) {
	if w.parentWindow != nil {
		w.parentWindow.parent.removeMenuBindingsTo(items)
	} else {
		globalApplication.KeyBinding.removeMenuBindingsTo(items)
	}
}

// bindAccelerators binds the accelerators of the shown items with handlers,
// as processMenu does while it builds the menu.
func (w *windowsMenu) bindAccelerators(items map[int]*MenuItem) {
	for _, item := range inMenuOrder(items) {
		if item.accelerator == nil || item.callback == nil || item.Hidden() {
			continue
		}
		if w.parentWindow != nil {
			w.parentWindow.parent.addMenuBinding(item.accelerator, item)
		} else {
			globalApplication.KeyBinding.addMenuBinding(item)
		}
	}
}

// processMenu populates parentMenu from inputMenu. Any native AppendMenu or
// SetMenuIcons failure returns an error; recursive submenu builds propagate
// the error so the outer update can back out cleanly instead of attaching a
// half-built submenu via MF_POPUP.
func (w *windowsMenu) processMenu(parentMenu w32.HMENU, inputMenu *Menu) error {
	for _, item := range inputMenu.items {
		w.currentMenuID++
		itemID := w.currentMenuID
		w.menuMapping[itemID] = item

		menuItemImpl := newMenuItemImpl(item, parentMenu, itemID)
		menuItemImpl.parent = inputMenu
		menuItemImpl.detachedSubmenus = w.detachedSubmenus
		item.impl = menuItemImpl

		if item.Hidden() {
			if item.accelerator != nil && item.callback != nil {
				if w.parentWindow != nil {
					w.parentWindow.parent.removeMenuBinding(item.accelerator)
				} else {
					globalApplication.KeyBinding.removeMenuBinding(item)
				}
			}
		}

		flags := uint32(w32.MF_STRING)
		if item.disabled {
			flags = flags | w32.MF_GRAYED
		}
		if item.checked {
			flags = flags | w32.MF_CHECKED
		}
		if item.IsSeparator() {
			flags = flags | w32.MF_SEPARATOR
		}
		if item.itemType == radio {
			flags = flags | w32.MFT_RADIOCHECK
		}

		if item.submenu != nil {
			flags = flags | w32.MF_POPUP
			newSubmenu := w32.CreateMenu()
			if err := w.processMenu(newSubmenu, item.submenu); err != nil {
				// Submenu was allocated but never attached, so the outer
				// DestroyMenu on parentMenu won't reach it. Free it here.
				w32.DestroyMenu(newSubmenu)
				return err
			}
			itemID = int(newSubmenu)
			menuItemImpl.submenu = newSubmenu
		}

		thisText := item.Label()
		if item.accelerator != nil && item.callback != nil && !item.Hidden() {
			if w.parentWindow != nil {
				w.parentWindow.parent.addMenuBinding(item.accelerator, item)
			} else {
				globalApplication.KeyBinding.addMenuBinding(item)
			}
			thisText = thisText + "\t" + item.accelerator.String()
		}
		var menuText = w32.MustStringToUTF16Ptr(thisText)

		// If the item is hidden, don't append
		if item.Hidden() {
			w.detachedSubmenus.add(menuItemImpl.submenu)
			continue
		}

		if ok := w32.AppendMenu(parentMenu, flags, uintptr(itemID), menuText); !ok {
			return fmt.Errorf("AppendMenu failed for %q: %v", thisText, syscall.GetLastError())
		}
		if item.submenu != nil {
			// The append above passed the submenu HMENU as uIDNewItem, so this
			// item currently has no command ID. Restore it, otherwise runtime
			// updates to the submenu item itself are silently dropped.
			if err := assignCommandID(parentMenu, menuItemImpl.id); err != nil {
				return fmt.Errorf("assigning a command ID failed for %q: %w", thisText, err)
			}
		}
		if item.bitmap != nil {
			// Address the row by its command ID: itemID holds the child HMENU
			// for submenu items, and SetMenuIcons looks up by MF_BYCOMMAND.
			handles, err := w32.SetMenuIcons(parentMenu, menuItemImpl.id, item.bitmap, nil)
			if err != nil {
				return fmt.Errorf("SetMenuIcons failed for %q: %w", thisText, err)
			}
			w.bitmaps = append(w.bitmaps, handles...)
		}
	}
	return nil
}

func (w *windowsMenu) ShowAtCursor() {
	InvokeSync(func() {
		x, y, ok := w32.GetCursorPos()
		if !ok {
			return
		}
		w.ShowAt(x, y)
	})
}

func (w *windowsMenu) ShowAt(x int, y int) {
	w.update()
	w32.TrackPopupMenuEx(w.hMenu,
		w32.TPM_LEFTALIGN,
		int32(x),
		int32(y),
		w.hWnd,
		nil)
	w32.PostMessage(w.hWnd, w32.WM_NULL, 0, 0)
}

func (w *windowsMenu) ProcessCommand(cmdMsgID int) {
	item := w.menuMapping[cmdMsgID]
	if item == nil {
		return
	}
	item.handleClick()
}

func DefaultApplicationMenu() *Menu {
	menu := NewMenu()
	menu.AddRole(FileMenu)
	menu.AddRole(EditMenu)
	menu.AddRole(ViewMenu)
	menu.AddRole(WindowMenu)
	menu.AddRole(HelpMenu)
	return menu
}

// refreshWindowMenus rebuilds the menu bar of every window that shows menu.
// Window bars are their own Win32Menu, built when the menu was set, so
// without this Menu.Update reached the application's bindings and the system
// trays but not the bars: a window kept its old accelerators, and new or
// removed items did not appear.
func refreshWindowMenus(menu *Menu) {
	if globalApplication == nil {
		return
	}
	for _, window := range globalApplication.Window.GetAll() {
		ww, ok := window.(*WebviewWindow)
		if !ok || ww.isDestroyed() {
			continue
		}
		if impl, ok := ww.impl.(*windowsWebviewWindow); ok {
			InvokeSync(func() { impl.refreshMenu(menu) })
		}
	}
}
