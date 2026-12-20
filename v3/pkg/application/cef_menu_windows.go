//go:build cef && !server && windows

package application

import (
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// Menus in a CEF build are the same Win32 menus the system webview build shows,
// not a second implementation: menu_windows.go, menuitem_windows.go and
// popupmenu_windows.go are plain HMENU code with nothing webview-specific in
// them, so their build tags were widened rather than the code copied. The only
// change they needed was to name the window they belong to by its
// cross-platform *WebviewWindow instead of the system webview backend's own
// window type - they only ever wanted it to add and remove menu key bindings.
//
// What is left here is the wiring: which menu a window shows, and putting it on
// the window.

// --- application menu -----------------------------------------------------

// setApplicationMenu records the menu new windows will use. It matches the
// system webview backend exactly, including that it does not reach windows that
// already exist: a window resolves its menu when it is created, so on Windows
// SetApplicationMenu after that point is not visible in either build. The
// Linux CEF backend does re-apply, because the default Linux build does.
func (c *cefApp) setApplicationMenu(menu *Menu) {
	if menu == nil {
		menu = DefaultApplicationMenu()
	}
	menu.Update()
	c.app.applicationMenu = menu
}

// --- window menus ---------------------------------------------------------

// resolveMenu decides which menu a window shows, in the order the system
// webview backend decides it: a menu named in the window's own options wins,
// then the application menu if the window opted into it. A frameless window has
// no menu bar to put one in, and neither does an application that turned menus
// off.
//
// It returns nil when the window should have no menu bar at all.
func (w *cefWebviewWindow) resolveMenu() *Menu {
	options := w.parent.options
	if options.Frameless || options.Windows.DisableMenu {
		return nil
	}
	if menu := options.Windows.Menu; menu != nil {
		return menu
	}
	if options.UseApplicationMenu && globalApplication.applicationMenu != nil {
		return globalApplication.applicationMenu
	}
	return nil
}

// buildMenu turns the window's resolved menu into an HMENU, ready to be handed
// to CreateWindowEx. It runs before the window exists, which is why the HWND it
// is built against is zero - the same order the system webview backend builds
// its menu in, and the HWND is only read when a menu is popped up rather than
// hung off a window.
func (w *cefWebviewWindow) buildMenu() w32.HMENU {
	menu := w.resolveMenu()
	if menu == nil {
		return 0
	}
	menu.Update()
	w.menu = NewApplicationMenu(w.parent, w.hwnd, menu)
	return w.menu.menu
}

// setMenu gives this window its own menu bar in place of whichever one it was
// created with.
func (w *cefWebviewWindow) setMenu(menu *Menu) {
	if w.hwnd == 0 || menu == nil || w.parent.options.Windows.DisableMenu {
		return
	}
	menu.Update()

	// The menu being replaced owns handles nothing else will free once it has
	// been dropped. Its runtime bitmaps are taken before the replacement is
	// built, because building reassigns item.impl and would put them out of
	// reach, and it is destroyed only after the window has been given the new
	// menu - destroying one still assigned to a window leaves the window
	// pointing at a freed handle. The system webview backend does the same, in
	// the same order.
	previous := w.menu
	if previous != nil {
		previous.takeRuntimeBitmaps()
	}

	w.menu = NewApplicationMenu(w.parent, w.hwnd, menu)
	w32.SetMenu(w.hwnd, w.menu.menu)
	if previous != nil {
		previous.Destroy()
	}

	w32.DrawMenuBar(w.hwnd)
	// The menu bar takes height off the client area, so the browser has to
	// follow it. Windows does not send WM_SIZE for a menu bar appearing.
	w.resizeBrowserToClient()
}

func (w *cefWebviewWindow) showMenuBar() {
	if w.hwnd == 0 || w.menu == nil || w.parent.options.Windows.DisableMenu {
		return
	}
	if w32.GetMenu(w.hwnd) != 0 {
		return
	}
	w32.SetMenu(w.hwnd, w.menu.menu)
	w32.DrawMenuBar(w.hwnd)
	w.resizeBrowserToClient()
}

func (w *cefWebviewWindow) hideMenuBar() {
	if w.hwnd == 0 || w.menu == nil {
		return
	}
	if w32.GetMenu(w.hwnd) == 0 {
		return
	}
	w32.SetMenu(w.hwnd, 0)
	w32.DrawMenuBar(w.hwnd)
	w.resizeBrowserToClient()
}

func (w *cefWebviewWindow) toggleMenuBar() {
	if w.hwnd == 0 || w.menu == nil || w.parent.options.Windows.DisableMenu {
		return
	}
	if w32.GetMenu(w.hwnd) == 0 {
		w.showMenuBar()
		return
	}
	w.hideMenuBar()
}

// --- context menus --------------------------------------------------------

// openContextMenu pops a menu up at the cursor. The coordinates the runtime
// reports are not used, for the same reason the system webview backend ignores
// them: TrackPopupMenuEx wants screen coordinates and the cursor is already
// where the right click was.
func (w *cefWebviewWindow) openContextMenu(menu *Menu, _ *ContextMenuData) {
	if w.hwnd == 0 || menu == nil {
		return
	}
	// A menu left over from a previous right click still owns its handles.
	if w.currentlyOpenContextMenu != nil {
		w.currentlyOpenContextMenu.Destroy()
		w.currentlyOpenContextMenu = nil
	}
	thisMenu := NewPopupMenu(w.hwnd, menu)
	thisMenu.Update()
	w.currentlyOpenContextMenu = thisMenu
	thisMenu.ShowAtCursor()
}

// processMenuCommand routes a WM_COMMAND to whichever menu raised it: the
// context menu that is open, if one is, and otherwise the menu bar. The system
// webview backend routes it the same way and in the same order.
func (w *cefWebviewWindow) processMenuCommand(cmdMsgID int) {
	var processed bool
	if w.currentlyOpenContextMenu != nil {
		processed = w.currentlyOpenContextMenu.ProcessCommand(cmdMsgID)
		w.currentlyOpenContextMenu = nil
	}
	if !processed && w.menu != nil {
		w.menu.ProcessCommand(cmdMsgID)
	}
}

// destroyMenus frees the handles the window's menus own. DestroyWindow frees
// the menu bar's HMENU tree but not the bitmaps set on it, and not a context
// menu that was never attached to a window at all.
func (w *cefWebviewWindow) destroyMenus() {
	if w.currentlyOpenContextMenu != nil {
		w.currentlyOpenContextMenu.Destroy()
		w.currentlyOpenContextMenu = nil
	}
	if w.menu != nil {
		w.menu.Destroy()
		w.menu = nil
	}
}
