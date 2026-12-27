//go:build linux && !android && !server

package application

import "github.com/wailsapp/wails/v3/internal/assetserver/webview"

func (a *linuxApp) GetFlags(options Options) map[string]any {
	if options.Flags == nil {
		options.Flags = make(map[string]any)
	}
	return options.Flags
}

func (a *linuxApp) destroy() {
	// Once cleanup has started the application quits whatever ShouldQuit says, so it
	// is not asked again: cleanup closes the windows, and closing the last one comes
	// back here. That is also how a quit that GTK started reaches here.
	globalApplication.shutdownLock.Lock()
	quitting := globalApplication.performingShutdown
	globalApplication.shutdownLock.Unlock()
	if !quitting && !globalApplication.shouldQuit() {
		return
	}
	globalApplication.cleanup()
	appDestroy(a.application)
}

// mainLoopEnded handles the GApplication "shutdown" signal, which GLib emits on
// the main thread once the main loop has ended. After destroy() there is nothing
// left to do. GTK also quits the application by itself, for example at the end of
// a desktop session, and then the shutdown tasks have not run yet. ShouldQuit is
// not asked, because the application can no longer stay open. See #6774.
func (a *linuxApp) mainLoopEnded() {
	globalApplication.cleanup()
	webview.CloseActiveRequests()
}

func (a *linuxApp) getAccentColor() string {
	return "rgb(0,122,255)"
}

func (a *linuxApp) hide() {
	a.hideAllWindows()
}

func (a *linuxApp) isOnMainThread() bool {
	return isOnMainThread()
}

func (a *linuxApp) name() string {
	return appName()
}

func (a *linuxApp) on(eventID uint) {
}

func (a *linuxApp) registerWindow(window pointer, id uint) {
	a.windowMapLock.Lock()
	a.windowMap[windowPointer(window)] = id
	a.windowMapLock.Unlock()
}

func (a *linuxApp) show() {
	a.showAllWindows()
}

func fatalHandler(errFunc func(error)) {
	// Stub for windows function
	return
}

func getNativeApplication() *linuxApp {
	return globalApplication.impl.(*linuxApp)
}

func writeInt(buf []byte, n int) int {
	if n < 0 {
		buf[0] = '-'
		return 1 + writeInt(buf[1:], -n)
	}
	if n == 0 {
		buf[0] = '0'
		return 1
	}
	tmp := n
	digits := 0
	for tmp > 0 {
		digits++
		tmp /= 10
	}
	for i := digits - 1; i >= 0; i-- {
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return digits
}
