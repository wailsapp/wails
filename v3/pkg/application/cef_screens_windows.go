//go:build cef && !server && windows

package application

// Screens in a CEF build come from the same Win32 enumeration the system
// webview backend uses; see screen_common_windows.go. Only the handing over to
// the screen manager differs, because the platform app it hangs off does.

// cefCacheScreens fills the screen manager's cache. It is a function rather
// than a method because it has to run from initApplication, which is called
// before the platform app it would hang off has been assigned.
func cefCacheScreens() error {
	screens, err := windowsScreenList()
	if err != nil {
		return err
	}
	return globalApplication.Screen.LayoutScreens(screens)
}

func (c *cefApp) processAndCacheScreens() error { return cefCacheScreens() }

func (c *cefApp) getScreens() ([]*Screen, error) {
	return c.app.Screen.GetAll(), nil
}

func (c *cefApp) getPrimaryScreen() (*Screen, error) {
	return c.app.Screen.GetPrimary(), nil
}

// getScreenForCefWindow reports the screen a window is on rather than the
// primary one, which is what a window's Screen() has to answer once there is
// more than one display.
func getScreenForCefWindow(window *cefWebviewWindow) (*Screen, error) {
	if window.hwnd != 0 {
		if screen, err := getScreenForWindowHwnd(window.hwnd); err == nil {
			return screen, nil
		}
	}
	if screen := ScreenNearestPhysicalRect(window.physicalBounds()); screen != nil {
		return screen, nil
	}
	return globalApplication.impl.getPrimaryScreen()
}
