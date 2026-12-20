//go:build cef && !server && windows

package application

import (
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// The pieces of Wails' Windows platform layer that a CEF build does not use
// its own version of yet.
//
// What is left here is the about box, which is the one dialog the two backends
// do not already share, and the appearance and screen questions the platform
// app is asked.
//
// Menus and the system tray used to be stubbed here. They are not any more:
// menu_windows.go, menuitem_windows.go, popupmenu_windows.go and
// systemtray_windows.go are all plain w32 with nothing webview-specific in
// them, so a CEF build shares them, with cef_menu_windows.go and
// cef_systemtray_windows.go holding the wiring each needs.

// --- Dialogs -------------------------------------------------------------

// The message and file dialogs themselves are shared with the system webview
// backend; see dialogs_windows.go. Only the about box needs a home on the
// platform app, which is where the two backends differ.

func (c *cefApp) showAboutDialog(title string, message string, _ []byte) {
	showWindowsAboutDialog(title, message)
}

// --- Appearance and screens ----------------------------------------------

// cefCurrentWindowID is the last window Windows activated. WindowManager.Current
// delegates to getCurrentWindowID, so this has to be answered from what Windows
// reported rather than by calling back into the manager.
var cefCurrentWindowID uint

func (c *cefApp) getCurrentWindowID() uint {
	if cefCurrentWindowID != 0 {
		return cefCurrentWindowID
	}
	// Nothing has been activated yet - before the first WM_ACTIVATE, or when
	// the application was started with its window already behind another.
	if w := cefWindowByHWND(w32.GetForegroundWindow()); w != nil {
		return w.parent.id
	}
	return 0
}

func (c *cefApp) isDarkMode() bool { return w32.IsCurrentlyDarkMode() }
