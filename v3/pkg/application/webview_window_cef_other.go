//go:build cef && !server && !darwin && !windows && !linux

package application

import (
	"errors"
	"sync"
	"unsafe"
)

// newWindowImpl creates a webview window implementation backed by CEF.
func newWindowImpl(parent *WebviewWindow) *cefWebviewWindow {
	return &cefWebviewWindow{parent: parent}
}

// cefWebviewWindow is inert: on these platforms the CEF backend refuses to
// start, so no window is ever run.
type cefWebviewWindow struct {
	parent *WebviewWindow

	mu           sync.Mutex
	title        string
	w, h         int
	x, y         int
	zoomLevel    float64
	visible      bool
	minimised    bool
	maximised    bool
	fullscreened bool
}

func (w *cefWebviewWindow) run() {
	w.parent.Error("cef: %s", errCefUnsupported)
}

func (w *cefWebviewWindow) setURL(url string) {}

func (w *cefWebviewWindow) execJS(js string) {}

func (w *cefWebviewWindow) destroy() {}

func (w *cefWebviewWindow) close() {}

func (w *cefWebviewWindow) setTitle(title string) {
	w.mu.Lock()
	w.title = title
	w.mu.Unlock()
}

func (w *cefWebviewWindow) setSize(width, height int) {
	w.mu.Lock()
	w.w, w.h = width, height
	w.mu.Unlock()
}

func (w *cefWebviewWindow) size() (int, int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.w, w.h
}

func (w *cefWebviewWindow) width() int {
	width, _ := w.size()
	return width
}

func (w *cefWebviewWindow) height() int {
	_, height := w.size()
	return height
}

func (w *cefWebviewWindow) position() (int, int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.x, w.y
}

func (w *cefWebviewWindow) setPosition(x int, y int) {
	w.mu.Lock()
	w.x, w.y = x, y
	w.mu.Unlock()
}

func (w *cefWebviewWindow) relativePosition() (int, int) { return w.position() }
func (w *cefWebviewWindow) setRelativePosition(x, y int) { w.setPosition(x, y) }

func (w *cefWebviewWindow) bounds() Rect {
	x, y := w.position()
	width, height := w.size()
	return Rect{X: x, Y: y, Width: width, Height: height}
}

func (w *cefWebviewWindow) setBounds(bounds Rect) {
	w.setPosition(bounds.X, bounds.Y)
	w.setSize(bounds.Width, bounds.Height)
}

func (w *cefWebviewWindow) physicalBounds() Rect          { return w.bounds() }
func (w *cefWebviewWindow) setPhysicalBounds(bounds Rect) { w.setBounds(bounds) }

func (w *cefWebviewWindow) show() {
	w.mu.Lock()
	w.visible = true
	w.mu.Unlock()
}

func (w *cefWebviewWindow) hide() {
	w.mu.Lock()
	w.visible = false
	w.mu.Unlock()
}

func (w *cefWebviewWindow) isVisible() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.visible
}

func (w *cefWebviewWindow) minimise() {
	w.mu.Lock()
	w.minimised = true
	w.mu.Unlock()
}

func (w *cefWebviewWindow) unminimise() {
	w.mu.Lock()
	w.minimised = false
	w.mu.Unlock()
}

func (w *cefWebviewWindow) maximise() {
	w.mu.Lock()
	w.maximised = true
	w.mu.Unlock()
}

func (w *cefWebviewWindow) unmaximise() {
	w.mu.Lock()
	w.maximised = false
	w.mu.Unlock()
}

func (w *cefWebviewWindow) fullscreen() {
	w.mu.Lock()
	w.fullscreened = true
	w.mu.Unlock()
}

func (w *cefWebviewWindow) unfullscreen() {
	w.mu.Lock()
	w.fullscreened = false
	w.mu.Unlock()
}

func (w *cefWebviewWindow) isMinimised() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.minimised
}

func (w *cefWebviewWindow) isMaximised() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.maximised
}

func (w *cefWebviewWindow) isFullscreen() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.fullscreened
}

func (w *cefWebviewWindow) isNormal() bool {
	return !w.isMinimised() && !w.isMaximised() && !w.isFullscreen()
}

func (w *cefWebviewWindow) getZoom() float64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.zoomLevel
}

func (w *cefWebviewWindow) setZoom(zoom float64) {
	w.mu.Lock()
	w.zoomLevel = zoom
	w.mu.Unlock()
}

func (w *cefWebviewWindow) zoomReset() { w.setZoom(1.0) }
func (w *cefWebviewWindow) zoomIn()    { w.setZoom(w.getZoom() * 1.1) }
func (w *cefWebviewWindow) zoomOut()   { w.setZoom(w.getZoom() / 1.1) }
func (w *cefWebviewWindow) zoom()      { w.zoomReset() }

func (w *cefWebviewWindow) reload()      { w.execJS("window.location.reload();") }
func (w *cefWebviewWindow) forceReload() { w.reload() }

func (w *cefWebviewWindow) setHTML(html string) {
	// Loading raw HTML is not supported in CEF mode; assets are served over HTTP.
}

func (w *cefWebviewWindow) getScreen() (*Screen, error) {
	return globalApplication.impl.getPrimaryScreen()
}

// Everything below has no meaningful CEF implementation yet.

func (w *cefWebviewWindow) setAlwaysOnTop(alwaysOnTop bool)                   {}
func (w *cefWebviewWindow) setResizable(resizable bool)                       {}
func (w *cefWebviewWindow) setMinSize(width, height int)                      {}
func (w *cefWebviewWindow) setMaxSize(width, height int)                      {}
func (w *cefWebviewWindow) setBackgroundColour(color RGBA)                    {}
func (w *cefWebviewWindow) center()                                           {}
func (w *cefWebviewWindow) centerOnScreen(_ *Screen)                          {}
func (w *cefWebviewWindow) openDevTools()                                     {}
func (w *cefWebviewWindow) on(eventID uint)                                   {}
func (w *cefWebviewWindow) isFocused() bool                                   { return w.isVisible() }
func (w *cefWebviewWindow) focus()                                            {}
func (w *cefWebviewWindow) setFrameless(frameless bool)                       {}
func (w *cefWebviewWindow) openContextMenu(menu *Menu, data *ContextMenuData) {}
func (w *cefWebviewWindow) nativeWindow() unsafe.Pointer                      { return nil }
func (w *cefWebviewWindow) setEnabled(enabled bool)                           {}
func (w *cefWebviewWindow) flash(enabled bool)                                {}
func (w *cefWebviewWindow) handleKeyEvent(acceleratorString string)           {}
func (w *cefWebviewWindow) getBorderSizes() *LRTB                             { return &LRTB{} }
func (w *cefWebviewWindow) setMinimiseButtonState(state ButtonState)          {}
func (w *cefWebviewWindow) setMaximiseButtonState(state ButtonState)          {}
func (w *cefWebviewWindow) setCloseButtonState(state ButtonState)             {}
func (w *cefWebviewWindow) setFullscreenButtonState(state ButtonState)        {}
func (w *cefWebviewWindow) isIgnoreMouseEvents() bool                         { return false }
func (w *cefWebviewWindow) setIgnoreMouseEvents(ignore bool)                  {}
func (w *cefWebviewWindow) cut()                                              {}
func (w *cefWebviewWindow) copy()                                             {}
func (w *cefWebviewWindow) paste()                                            {}
func (w *cefWebviewWindow) undo()                                             {}
func (w *cefWebviewWindow) delete()                                           {}
func (w *cefWebviewWindow) selectAll()                                        {}
func (w *cefWebviewWindow) redo()                                             {}
func (w *cefWebviewWindow) showMenuBar()                                      {}
func (w *cefWebviewWindow) hideMenuBar()                                      {}
func (w *cefWebviewWindow) toggleMenuBar()                                    {}
func (w *cefWebviewWindow) setMenu(menu *Menu)                                {}
func (w *cefWebviewWindow) snapAssist()                                       {}
func (w *cefWebviewWindow) setContentProtection(enabled bool)                 {}
func (w *cefWebviewWindow) attachModal(modalWindow *WebviewWindow)            {}

func (w *cefWebviewWindow) setNonClientHitTestRegions([]nonClientHitTestRegion) {}

func (w *cefWebviewWindow) startDrag() error {
	return errors.New("window dragging is not supported in CEF mode")
}

func (w *cefWebviewWindow) startResize(border string) error {
	return errors.New("window resizing is not supported in CEF mode")
}

func (w *cefWebviewWindow) print() error {
	return errors.New("printing is not supported in CEF mode")
}
