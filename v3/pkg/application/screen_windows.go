//go:build windows && !server && !cef

package application

func (m *windowsApp) processAndCacheScreens() error {
	screens, err := windowsScreenList()
	if err != nil {
		return err
	}
	return m.parent.Screen.LayoutScreens(screens)
}

// NOTE: should be moved to *App after DPI is implemented in all platforms
func (m *windowsApp) getScreens() ([]*Screen, error) {
	return m.parent.Screen.GetAll(), nil
}

// NOTE: should be moved to *App after DPI is implemented in all platforms
func (m *windowsApp) getPrimaryScreen() (*Screen, error) {
	return m.parent.Screen.GetPrimary(), nil
}

func getScreenForWindow(window *windowsWebviewWindow) (*Screen, error) {
	return ScreenNearestPhysicalRect(window.physicalBounds()), nil
}
