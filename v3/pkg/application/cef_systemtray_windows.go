//go:build cef && !server && windows

package application

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

// The system tray is shared with the system webview build rather than written
// again: systemtray_windows.go is plain Win32 - a message-only window, a
// Shell_NotifyIcon and a popup menu - with nothing WebView2 in it, so its build
// tag was widened.
//
// Unlike the Linux tray, which is pure Go over D-Bus and needed only the tag,
// this one has to be reachable from the backend's window procedure: its window
// is created with the application's window class, so its messages arrive at
// whichever procedure that class was registered with. What follows is that
// routing, and the taskbar-restart handling that goes with it.

var (
	cefSystemTrayLock sync.RWMutex
	cefSystemTrays    = map[w32.HWND]*windowsSystemTray{}

	// cefTaskbarRestarting debounces the taskbar-created broadcast. Explorer
	// can send it more than once as it comes back up, and re-adding an icon
	// that is already there fails. Atomic because the timer that clears it runs
	// on its own goroutine while the broadcast arrives on the main thread.
	cefTaskbarRestarting atomic.Bool
)

func registerWindowsSystemTray(s *windowsSystemTray) {
	cefSystemTrayLock.Lock()
	defer cefSystemTrayLock.Unlock()
	cefSystemTrays[s.hwnd] = s
}

func unregisterWindowsSystemTray(s *windowsSystemTray) {
	cefSystemTrayLock.Lock()
	defer cefSystemTrayLock.Unlock()
	delete(cefSystemTrays, s.hwnd)
}

// windowsSystemTrays returns the registered trays, for the shared tray code.
func windowsSystemTrays() []*windowsSystemTray {
	cefSystemTrayLock.RLock()
	defer cefSystemTrayLock.RUnlock()
	trays := make([]*windowsSystemTray, 0, len(cefSystemTrays))
	for _, tray := range cefSystemTrays {
		trays = append(trays, tray)
	}
	return trays
}

// cefSystemTrayByHWND finds the tray a message belongs to. cefWndProc consults
// it after the windows, since a tray's window is message-only and can never be
// one of them.
func cefSystemTrayByHWND(hwnd w32.HWND) *windowsSystemTray {
	cefSystemTrayLock.RLock()
	defer cefSystemTrayLock.RUnlock()
	return cefSystemTrays[hwnd]
}

// cefReshowSystemTrays puts every tray icon back after Explorer has restarted.
// The icons are gone with the taskbar that held them, and nothing tells the
// application except this broadcast. The system webview backend does the same
// on the same message.
func cefReshowSystemTrays() {
	if !cefTaskbarRestarting.CompareAndSwap(false, true) {
		return
	}
	// Cleared on a timer rather than when the last icon is back: the broadcast
	// arrives more than once, and the point is to ignore the repeats.
	time.AfterFunc(taskbarRestartDebounce, func() { cefTaskbarRestarting.Store(false) })

	for _, tray := range windowsSystemTrays() {
		if _, err := tray.show(); err != nil {
			globalApplication.warning("failed to re-add system tray icon: %v", err)
		}
	}
}
