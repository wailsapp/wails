//go:build js && !server

package application

import (
	"errors"
	"fmt"
	"sync/atomic"
	"syscall/js"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/events"
)

// errOnePage is what a window gets that the page has no room for. The renderer of native
// content starts once in a process, so the first window keeps the page until it closes, and
// the application ends with it.
var errOnePage = errors.New("a page shows only an application's first window")

// pageTaken is set by the window that is the page.
var pageTaken atomic.Bool

// browserWindow is the page the application runs in. The person and the browser decide its
// size and place, so what would change those does nothing.
type browserWindow struct {
	parent    *WebviewWindow
	owner     bool // this window is the page
	listeners []pageListener
}

func newWindowImpl(parent *WebviewWindow) *browserWindow {
	return &browserWindow{parent: parent}
}

func (w *browserWindow) run() {
	native := w.parent.options.NativeContent
	if native == nil || native.Attach == nil {
		err := fmt.Errorf("window %q: only a FluidUI window can open in the browser", w.parent.Name())
		if pageTaken.Load() {
			globalApplication.handleError(err)
			w.parent.closeNow()
			return
		}
		go globalApplication.QuitWithError(err)
		return
	}
	if pageTaken.Swap(true) {
		globalApplication.handleError(fmt.Errorf("window %q: %w", w.parent.Name(), errOnePage))
		w.parent.closeNow()
		return
	}
	w.owner = true
	w.setTitle(w.parent.options.Title)
	w.listen()
	// The content says what went wrong, and ends the application if it cannot go on.
	if err := native.Attach(w.parent); err != nil {
		globalApplication.handleError(err)
		return
	}
	if native.BeforeShow != nil {
		native.BeforeShow()
	}
}

// listen turns what happens to the page into the events of a window.
func (w *browserWindow) listen() {
	window, document := js.Global().Get("window"), js.Global().Get("document")
	on := func(target js.Value, name string, event func() events.WindowEventType) {
		// The event is queued from a goroutine, as a full queue must not hold up the browser.
		w.listeners = append(w.listeners, listenTo(target, name, func() {
			kind := event()
			go w.parent.emit(kind)
		}))
	}
	always := func(event events.WindowEventType) func() events.WindowEventType {
		return func() events.WindowEventType { return event }
	}
	on(window, "resize", always(events.Common.WindowDidResize))
	on(window, "focus", always(events.Common.WindowFocus))
	on(window, "blur", always(events.Common.WindowLostFocus))
	on(document, "visibilitychange", func() events.WindowEventType {
		if w.isVisible() {
			return events.Common.WindowShow
		}
		return events.Common.WindowHide
	})
	on(document, "fullscreenchange", func() events.WindowEventType {
		if w.isFullscreen() {
			return events.Common.WindowFullscreen
		}
		return events.Common.WindowUnFullscreen
	})
}

// close ends the application with the window that is its page, as no other can open.
func (w *browserWindow) close() {
	for _, listener := range w.listeners {
		listener.stop()
	}
	w.listeners = nil
	if w.owner {
		go globalApplication.Quit()
	}
}

func (w *browserWindow) destroy() { w.parent.markAsDestroyed() }

func (w *browserWindow) setTitle(title string) {
	if document := js.Global().Get("document"); w.owner && title != "" && document.Truthy() {
		document.Set("title", title)
	}
}

func (w *browserWindow) size() (int, int) {
	window := js.Global().Get("window")
	if !window.Truthy() {
		return 0, 0
	}
	return window.Get("innerWidth").Int(), window.Get("innerHeight").Int()
}

func (w *browserWindow) width() int {
	width, _ := w.size()
	return width
}

func (w *browserWindow) height() int {
	_, height := w.size()
	return height
}

func (w *browserWindow) bounds() Rect {
	width, height := w.size()
	return Rect{Width: width, Height: height}
}

func (w *browserWindow) physicalBounds() Rect { return physicalRect(w.bounds()) }

func (w *browserWindow) getScreen() (*Screen, error) { return pageScreen() }

func (w *browserWindow) isVisible() bool {
	document := js.Global().Get("document")
	return document.Truthy() && document.Get("visibilityState").String() == "visible"
}

func (w *browserWindow) isFocused() bool {
	document := js.Global().Get("document")
	return document.Truthy() && document.Call("hasFocus").Bool()
}

func (w *browserWindow) isFullscreen() bool {
	document := js.Global().Get("document")
	return document.Truthy() && document.Get("fullscreenElement").Truthy()
}

// fullscreen works only just after a click or a key press, which is the browser's rule.
func (w *browserWindow) fullscreen() {
	if !w.owner {
		return
	}
	root := js.Global().Get("document").Get("documentElement")
	if root.Get("requestFullscreen").Type() != js.TypeFunction {
		return
	}
	promise := root.Call("requestFullscreen")
	go func() {
		if _, err := await(promise); err != nil {
			globalApplication.warning("the browser refused to go fullscreen: %s", err.Error())
		}
	}()
}

func (w *browserWindow) unfullscreen() {
	if w.owner && w.isFullscreen() {
		promise := js.Global().Get("document").Call("exitFullscreen")
		go func() { _, _ = await(promise) }()
	}
}

func (w *browserWindow) reload() {
	if w.owner {
		js.Global().Get("location").Call("reload")
	}
}

func (w *browserWindow) forceReload() { w.reload() }

func (w *browserWindow) focus() {
	if w.owner {
		js.Global().Get("window").Call("focus")
	}
}

func (w *browserWindow) startDrag() error { return errors.New("a page cannot be moved") }
func (w *browserWindow) startResize(string) error {
	return errors.New("a page cannot be resized")
}
func (w *browserWindow) print() error                 { return ErrNoWebContent }
func (w *browserWindow) isMinimised() bool            { return false }
func (w *browserWindow) isMaximised() bool            { return false }
func (w *browserWindow) isNormal() bool               { return !w.isFullscreen() }
func (w *browserWindow) isIgnoreMouseEvents() bool    { return false }
func (w *browserWindow) getZoom() float64             { return 1 }
func (w *browserWindow) getBorderSizes() *LRTB        { return &LRTB{} }
func (w *browserWindow) nativeWindow() unsafe.Pointer { return nil }
func (w *browserWindow) position() (int, int)         { return 0, 0 }
func (w *browserWindow) relativePosition() (int, int) { return 0, 0 }

func (w *browserWindow) attachModal(*WebviewWindow)                          {}
func (w *browserWindow) center()                                             {}
func (w *browserWindow) centerOnScreen(*Screen)                              {}
func (w *browserWindow) copy()                                               {}
func (w *browserWindow) cut()                                                {}
func (w *browserWindow) delete()                                             {}
func (w *browserWindow) execJS(string)                                       {}
func (w *browserWindow) flash(bool)                                          {}
func (w *browserWindow) handleKeyEvent(string)                               {}
func (w *browserWindow) hide()                                               {}
func (w *browserWindow) hideMenuBar()                                        {}
func (w *browserWindow) maximise()                                           {}
func (w *browserWindow) minimise()                                           {}
func (w *browserWindow) on(uint)                                             {}
func (w *browserWindow) openContextMenu(*Menu, *ContextMenuData)             {}
func (w *browserWindow) openDevTools()                                       {}
func (w *browserWindow) paste()                                              {}
func (w *browserWindow) redo()                                               {}
func (w *browserWindow) selectAll()                                          {}
func (w *browserWindow) setAlwaysOnTop(bool)                                 {}
func (w *browserWindow) setBackgroundColour(RGBA)                            {}
func (w *browserWindow) setBounds(Rect)                                      {}
func (w *browserWindow) setCloseButtonState(ButtonState)                     {}
func (w *browserWindow) setContentProtection(bool)                           {}
func (w *browserWindow) setEnabled(bool)                                     {}
func (w *browserWindow) setFrameless(bool)                                   {}
func (w *browserWindow) setFullscreenButtonState(ButtonState)                {}
func (w *browserWindow) setHTML(string)                                      {}
func (w *browserWindow) setIgnoreMouseEvents(bool)                           {}
func (w *browserWindow) setMaxSize(int, int)                                 {}
func (w *browserWindow) setMaximiseButtonState(ButtonState)                  {}
func (w *browserWindow) setMenu(*Menu)                                       {}
func (w *browserWindow) setMinSize(int, int)                                 {}
func (w *browserWindow) setMinimiseButtonState(ButtonState)                  {}
func (w *browserWindow) setNonClientHitTestRegions([]nonClientHitTestRegion) {}
func (w *browserWindow) setPhysicalBounds(Rect)                              {}
func (w *browserWindow) setPosition(int, int)                                {}
func (w *browserWindow) setRelativePosition(int, int)                        {}
func (w *browserWindow) setResizable(bool)                                   {}
func (w *browserWindow) setSize(int, int)                                    {}
func (w *browserWindow) setURL(string)                                       {}
func (w *browserWindow) setZoom(float64)                                     {}
func (w *browserWindow) show()                                               {}
func (w *browserWindow) showMenuBar()                                        {}
func (w *browserWindow) snapAssist()                                         {}
func (w *browserWindow) toggleMenuBar()                                      {}
func (w *browserWindow) undo()                                               {}
func (w *browserWindow) unmaximise()                                         {}
func (w *browserWindow) unminimise()                                         {}
func (w *browserWindow) zoom()                                               {}
func (w *browserWindow) zoomIn()                                             {}
func (w *browserWindow) zoomOut()                                            {}
func (w *browserWindow) zoomReset()                                          {}
