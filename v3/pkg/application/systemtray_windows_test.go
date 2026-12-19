//go:build windows && !server

package application

import (
	"runtime"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

// messageWindow makes a message-only window standing in for the tray's own.
func messageWindow(t *testing.T) w32.HWND {
	t.Helper()
	// DestroyWindow only works on the thread that made the window: keep the
	// test on it until the window is gone (cleanups run last-in first-out).
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	hwnd := w32.CreateWindowEx(0, w32.MustStringToUTF16Ptr("STATIC"), nil, 0, 0, 0, 0, 0,
		w32.HWND_MESSAGE, 0, 0, nil)
	if hwnd == 0 {
		t.Fatal("CreateWindowEx failed")
	}
	t.Cleanup(func() { w32.DestroyWindow(hwnd) })
	return hwnd
}

func trayMenu() *Menu {
	menu := NewMenu()
	menu.Add("Quit")
	return menu
}

// A menu set before the tray's window exists makes no popup: one made then
// would keep 0 as its owner and TrackPopupMenuEx would refuse it with
// ERROR_INVALID_WINDOW_HANDLE for as long as the app runs.
func TestTrayMenuSetBeforeTheWindowMakesNoPopup(t *testing.T) {
	s := &windowsSystemTray{parent: &SystemTray{}}
	s.setMenu(trayMenu())
	if s.menu != nil {
		t.Fatalf("popup made with owner %#x before the tray window existed", s.menu.parent)
	}
}

// Once the window exists, the popup is owned by it.
func TestTrayMenuOwnedByTheTrayWindow(t *testing.T) {
	s := &windowsSystemTray{parent: &SystemTray{}, hwnd: messageWindow(t)}
	s.setMenu(trayMenu())
	if s.menu == nil {
		t.Fatal("no popup made")
	}
	t.Cleanup(s.menu.Destroy)
	if s.menu.parent != s.hwnd {
		t.Fatalf("popup owner = %#x, want the tray window %#x", s.menu.parent, s.hwnd)
	}
}

// A popup rebuilt in place takes the tray's current window as its owner, so
// one made with a stale owner is mended by the next menu update.
func TestTrayMenuRebuiltTakesTheTrayWindow(t *testing.T) {
	s := &windowsSystemTray{parent: &SystemTray{}, hwnd: messageWindow(t)}
	s.setMenu(trayMenu())
	if s.menu == nil {
		t.Fatal("no popup made")
	}
	t.Cleanup(s.menu.Destroy)
	popup := s.menu
	popup.parent = 0
	s.setMenu(trayMenu())
	if s.menu != popup {
		t.Fatal("the popup was made again instead of rebuilt in place")
	}
	if popup.parent != s.hwnd {
		t.Fatalf("popup owner = %#x, want the tray window %#x", popup.parent, s.hwnd)
	}
}

// Clearing the menu of a running tray destroys its popup instead of building
// one from nil, which panicked and ended the app.
func TestTrayMenuClearedOnALiveWindow(t *testing.T) {
	s := &windowsSystemTray{parent: &SystemTray{}, hwnd: messageWindow(t)}
	s.setMenu(trayMenu())
	if s.menu == nil {
		t.Fatal("no popup made")
	}
	s.setMenu(nil)
	if s.menu != nil {
		t.Fatal("the popup was kept after the menu was cleared")
	}
	s.setMenu(trayMenu())
	if s.menu == nil {
		t.Fatal("no popup made for a menu set again")
	}
	t.Cleanup(s.menu.Destroy)
	if s.menu.parent != s.hwnd {
		t.Fatalf("popup owner = %#x, want the tray window %#x", s.menu.parent, s.hwnd)
	}
}
