//go:build cef && !server && !darwin && !windows && !linux

package application

import "errors"

// A native CEF backend is only implemented for macOS so far.
//
// This deliberately does not fall back to serving the assets over a loopback
// HTTP listener: that would put the asset server, and every bound Go method
// behind /wails/runtime, on a port reachable by any other process on the
// machine. Failing loudly is better than shipping that.

var errCefUnsupported = errors.New(
	"cef: the CEF backend is only implemented on macOS; build without -tags cef")

func initApplication() {}

func (c *cefApp) initBrowserLayer() error { return errCefUnsupported }

func (c *cefApp) runMessageLoop() error { return errCefUnsupported }

func (c *cefApp) quitMessageLoop(force bool) {}

// dispatchOnMainThread queues a main-thread function-store ID. Nothing drains
// the queue on these platforms because the message loop never starts.
func (c *cefApp) dispatchOnMainThread(id uint) {
	select {
	case c.mainThreadQueue <- id:
	case <-c.quit:
	}
}

// --- Menus ---------------------------------------------------------------

func newMenuImpl(menu *Menu) menuImpl { return &cefMenu{} }

type cefMenu struct{}

func (m *cefMenu) update() {}

func (c *cefApp) setApplicationMenu(menu *Menu) {}

// --- Clipboard -----------------------------------------------------------

func newClipboardImpl() clipboardImpl { return &cefClipboard{} }

type cefClipboard struct{}

func (c *cefClipboard) setText(text string) bool { return false }

func (c *cefClipboard) text() (string, bool) { return "", false }

// --- System tray -------------------------------------------------------

func newSystemTrayImpl(s *SystemTray) systemTrayImpl {
	return &cefSystemTray{parent: s}
}

type cefSystemTray struct {
	parent *SystemTray
}

func (t *cefSystemTray) setLabel(label string)            {}
func (t *cefSystemTray) setTooltip(tooltip string)        {}
func (t *cefSystemTray) run()                             {}
func (t *cefSystemTray) setIcon(icon []byte)              {}
func (t *cefSystemTray) setMenu(menu *Menu)               {}
func (t *cefSystemTray) setIconPosition(pos IconPosition) {}
func (t *cefSystemTray) setTemplateIcon(icon []byte)      {}
func (t *cefSystemTray) destroy()                         {}
func (t *cefSystemTray) setDarkModeIcon(icon []byte)      {}
func (t *cefSystemTray) bounds() (*Rect, error) {
	return nil, errors.New("system tray is not supported in CEF mode")
}
func (t *cefSystemTray) getScreen() (*Screen, error) {
	return nil, errors.New("system tray is not supported in CEF mode")
}
func (t *cefSystemTray) positionWindow(w Window, o int) error {
	return errors.New("system tray is not supported in CEF mode")
}
func (t *cefSystemTray) openMenu() {}
func (t *cefSystemTray) Show()     {}
func (t *cefSystemTray) Hide()     {}

// --- Appearance and screens ----------------------------------------------

func (c *cefApp) getCurrentWindowID() uint { return 0 }

func (c *cefApp) isDarkMode() bool { return false }

func (c *cefApp) getScreens() ([]*Screen, error) { return nil, errCefUnsupported }

func (c *cefApp) getPrimaryScreen() (*Screen, error) { return nil, errCefUnsupported }
