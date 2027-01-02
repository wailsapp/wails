//go:build js && !server

package application

import (
	"syscall/js"
	"unsafe"
)

// jsWebviewWindow is a window in the browser. The first one that was made stands for the
// page. A page cannot open, move or resize windows as an application can, so other
// windows exist without being shown, and what has no equivalent does nothing.
type jsWebviewWindow struct {
	parent *WebviewWindow
}

func newWindowImpl(parent *WebviewWindow) *jsWebviewWindow {
	return &jsWebviewWindow{parent: parent}
}

func (w *jsWebviewWindow) app() *webApp {
	app, _ := globalApplication.impl.(*webApp)
	return app
}

func (w *jsWebviewWindow) isPage() bool {
	app := w.app()
	return app != nil && app.page == w.parent
}

func (w *jsWebviewWindow) run() {
	// Windows made before Run start in no particular order, so look at which was made first.
	if app := w.app(); app != nil && app.page == nil && app.firstWindow() == w.parent {
		app.setPage(w.parent)
	}
}

// close makes the next window the page, if there is one.
func (w *jsWebviewWindow) close() {
	if !w.isPage() {
		return
	}
	app := w.app()
	app.page = nil
	if next := app.firstWindow(); next != nil && next.impl != nil && app.app.ctx.Err() == nil {
		// Scripts for a window that was not shown would now run in the page.
		next.pendingJSMutex.Lock()
		next.pendingJS = nil
		next.pendingJSMutex.Unlock()
		app.setPage(next)
	}
}

func (w *jsWebviewWindow) setTitle(title string) {
	if document := js.Global().Get("document"); w.isPage() && title != "" && !document.IsUndefined() {
		document.Set("title", title)
	}
}

// DispatchWailsEvent implements WailsEventListener, for events meant for this window only.
func (w *jsWebviewWindow) DispatchWailsEvent(event *CustomEvent) {
	if w.isPage() {
		w.app().DispatchWailsEvent(event)
	}
}

// execJS needs a Content-Security-Policy with 'unsafe-eval', if the page has one. Wails
// itself does not use it in the browser, only applications that call ExecJS.
func (w *jsWebviewWindow) execJS(source string) {
	if !w.isPage() {
		return
	}
	defer func() {
		if e := recover(); e != nil {
			w.parent.Error("ExecJS failed: %v", e)
		}
	}()
	js.Global().Call("eval", source)
}

func (w *jsWebviewWindow) reload() {
	if location := js.Global().Get("location"); w.isPage() && !location.IsUndefined() {
		location.Call("reload")
	}
}

func (w *jsWebviewWindow) forceReload() { w.reload() }

func (w *jsWebviewWindow) size() (int, int) {
	width, height := js.Global().Get("innerWidth"), js.Global().Get("innerHeight")
	if !w.isPage() || width.IsUndefined() || height.IsUndefined() {
		return 0, 0
	}
	return width.Int(), height.Int()
}

func (w *jsWebviewWindow) width() int { width, _ := w.size(); return width }

func (w *jsWebviewWindow) height() int { _, height := w.size(); return height }

func (w *jsWebviewWindow) bounds() Rect {
	width, height := w.size()
	return Rect{Width: width, Height: height}
}

func (w *jsWebviewWindow) isVisible() bool { return w.isPage() }

func (w *jsWebviewWindow) isFocused() bool {
	document := js.Global().Get("document")
	return w.isPage() && !document.IsUndefined() && document.Call("hasFocus").Bool()
}

func (w *jsWebviewWindow) setSize(width, height int)                           {}
func (w *jsWebviewWindow) setAlwaysOnTop(alwaysOnTop bool)                     {}
func (w *jsWebviewWindow) setURL(url string)                                   {}
func (w *jsWebviewWindow) setResizable(resizable bool)                         {}
func (w *jsWebviewWindow) setMinSize(width, height int)                        {}
func (w *jsWebviewWindow) setMaxSize(width, height int)                        {}
func (w *jsWebviewWindow) setBackgroundColour(color RGBA)                      {}
func (w *jsWebviewWindow) center()                                             {}
func (w *jsWebviewWindow) openDevTools()                                       {}
func (w *jsWebviewWindow) zoomReset()                                          {}
func (w *jsWebviewWindow) zoomIn()                                             {}
func (w *jsWebviewWindow) zoomOut()                                            {}
func (w *jsWebviewWindow) getZoom() float64                                    { return 1.0 }
func (w *jsWebviewWindow) setZoom(zoom float64)                                {}
func (w *jsWebviewWindow) destroy()                                            { w.close() }
func (w *jsWebviewWindow) zoom()                                               {}
func (w *jsWebviewWindow) setHTML(html string)                                 {}
func (w *jsWebviewWindow) on(eventID uint)                                     {}
func (w *jsWebviewWindow) minimise()                                           {}
func (w *jsWebviewWindow) unminimise()                                         {}
func (w *jsWebviewWindow) maximise()                                           {}
func (w *jsWebviewWindow) unmaximise()                                         {}
func (w *jsWebviewWindow) fullscreen()                                         {}
func (w *jsWebviewWindow) unfullscreen()                                       {}
func (w *jsWebviewWindow) isMinimised() bool                                   { return false }
func (w *jsWebviewWindow) isMaximised() bool                                   { return false }
func (w *jsWebviewWindow) isFullscreen() bool                                  { return false }
func (w *jsWebviewWindow) isNormal() bool                                      { return true }
func (w *jsWebviewWindow) focus()                                              {}
func (w *jsWebviewWindow) show()                                               {}
func (w *jsWebviewWindow) hide()                                               {}
func (w *jsWebviewWindow) setFrameless(frameless bool)                         {}
func (w *jsWebviewWindow) openContextMenu(menu *Menu, data *ContextMenuData)   {}
func (w *jsWebviewWindow) nativeWindow() unsafe.Pointer                        { return nil }
func (w *jsWebviewWindow) setEnabled(enabled bool)                             {}
func (w *jsWebviewWindow) physicalBounds() Rect                                { return Rect{} }
func (w *jsWebviewWindow) setPhysicalBounds(bounds Rect)                       {}
func (w *jsWebviewWindow) setBounds(bounds Rect)                               {}
func (w *jsWebviewWindow) position() (int, int)                                { return 0, 0 }
func (w *jsWebviewWindow) setPosition(x int, y int)                            {}
func (w *jsWebviewWindow) centerOnScreen(_ *Screen)                            {}
func (w *jsWebviewWindow) relativePosition() (int, int)                        { return 0, 0 }
func (w *jsWebviewWindow) setRelativePosition(x int, y int)                    {}
func (w *jsWebviewWindow) flash(enabled bool)                                  {}
func (w *jsWebviewWindow) handleKeyEvent(acceleratorString string)             {}
func (w *jsWebviewWindow) getBorderSizes() *LRTB                               { return &LRTB{} }
func (w *jsWebviewWindow) setMinimiseButtonState(state ButtonState)            {}
func (w *jsWebviewWindow) setMaximiseButtonState(state ButtonState)            {}
func (w *jsWebviewWindow) setCloseButtonState(state ButtonState)               {}
func (w *jsWebviewWindow) setFullscreenButtonState(state ButtonState)          {}
func (w *jsWebviewWindow) isIgnoreMouseEvents() bool                           { return false }
func (w *jsWebviewWindow) setIgnoreMouseEvents(ignore bool)                    {}
func (w *jsWebviewWindow) cut()                                                {}
func (w *jsWebviewWindow) copy()                                               {}
func (w *jsWebviewWindow) paste()                                              {}
func (w *jsWebviewWindow) undo()                                               {}
func (w *jsWebviewWindow) delete()                                             {}
func (w *jsWebviewWindow) selectAll()                                          {}
func (w *jsWebviewWindow) redo()                                               {}
func (w *jsWebviewWindow) showMenuBar()                                        {}
func (w *jsWebviewWindow) hideMenuBar()                                        {}
func (w *jsWebviewWindow) toggleMenuBar()                                      {}
func (w *jsWebviewWindow) setMenu(menu *Menu)                                  {}
func (w *jsWebviewWindow) snapAssist()                                         {}
func (w *jsWebviewWindow) attachModal(modalWindow *WebviewWindow)              {}
func (w *jsWebviewWindow) setContentProtection(enabled bool)                   {}
func (w *jsWebviewWindow) setNonClientHitTestRegions([]nonClientHitTestRegion) {}
func (w *jsWebviewWindow) getScreen() (*Screen, error)                         { return nil, errNotInBrowser }
func (w *jsWebviewWindow) startDrag() error                                    { return nil }
func (w *jsWebviewWindow) startResize(string) error                            { return nil }
func (w *jsWebviewWindow) print() error                                        { return errNotInBrowser }
