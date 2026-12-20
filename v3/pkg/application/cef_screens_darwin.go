//go:build cef && !server && darwin

package application

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa

#include "cef_shim_darwin.h"
*/
import "C"

// Screen enumeration and its DIP mapping are shared with the native macOS
// backend (screen_darwin.go); only the binding to the platform app differs.

// processAndCacheScreens enumerates the displays and hands them to the screen
// manager, which owns the cache the runtime reads from.
//
// AppKit's screen APIs must be used on the main thread, and display
// reconfiguration events arrive on background goroutines, so this marshals
// unless it is already there.
func (c *cefApp) processAndCacheScreens() error {
	var screens []*Screen
	if c.isOnMainThread() {
		screens = allScreens()
	} else {
		InvokeSync(func() { screens = allScreens() })
	}
	// AppKit reports DIP coordinates already, as for the native backend
	// (#6346), so there is no device-pixel layout to rebuild.
	return c.app.Screen.layoutDIPScreens(screens)
}

func (c *cefApp) getScreens() ([]*Screen, error) {
	if len(c.app.Screen.GetAll()) == 0 {
		if err := c.processAndCacheScreens(); err != nil {
			return nil, err
		}
	}
	return c.app.Screen.GetAll(), nil
}

func (c *cefApp) getPrimaryScreen() (*Screen, error) {
	if c.app.Screen.GetPrimary() == nil {
		if err := c.processAndCacheScreens(); err != nil {
			return nil, err
		}
	}
	return c.app.Screen.GetPrimary(), nil
}

//export goCefScreensChanged
func goCefScreensChanged() {
	app := globalApplication
	if app == nil || app.impl == nil {
		return
	}
	if cef, ok := app.impl.(*cefApp); ok {
		if err := cef.processAndCacheScreens(); err != nil {
			app.handleError(err)
		}
	}
}

// isDarkMode reports the application's effective appearance.
func (c *cefApp) isDarkMode() bool {
	return C.wails_cef_is_dark_mode() == 1
}
