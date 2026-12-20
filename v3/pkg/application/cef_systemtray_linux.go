//go:build cef && !server && linux

package application

// The system tray is shared with the default Linux build rather than written
// again: systemtray_linux.go is a pure Go StatusNotifierItem over D-Bus, with
// no toolkit in it at all, so its build tag was widened instead of a second
// implementation growing beside it.
//
// It needs two small things from the platform, which the default build gets
// from linux_cgo.go. Neither is compiled into a CEF build, so they are supplied
// here.

// gtkDispatch runs a menu item's callback off the D-Bus thread it arrived on.
// The name comes from the default build, where it is also just a goroutine with
// panic handling despite what it is called.
func gtkDispatch(fn func()) {
	go func() {
		defer handlePanic()
		fn()
	}()
}

// getMousePosition is what the shared tray code calls to decide where to put a
// window it has been asked to position.
//
// It does not actually report the pointer. The default Linux build returns the
// first monitor it finds and a zero position, and this matches that rather than
// inventing better behaviour for one backend: a tray that positioned windows
// differently depending on the build tag would be worse than one that is
// consistently approximate.
func getMousePosition() (int, int, *Screen) {
	if globalApplication == nil || globalApplication.impl == nil {
		return 0, 0, nil
	}
	screen, err := globalApplication.impl.getPrimaryScreen()
	if err != nil || screen == nil {
		return 0, 0, nil
	}
	return 0, 0, screen
}
