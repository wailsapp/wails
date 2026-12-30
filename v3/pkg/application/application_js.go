//go:build js && !server

package application

import (
	"errors"
	"sync"
	"syscall/js"

	"github.com/wailsapp/wails/v3/pkg/events"
)

// browserApp is the application in a web page, built with GOOS=js GOARCH=wasm. The page
// is its one window, and the browser ends it at once, with no shutdown, as the person
// leaves. What a page cannot do does nothing or returns an error.
type browserApp struct {
	app      *App
	quit     chan struct{}
	quitOnce sync.Once
}

func newPlatformApp(app *App) *browserApp {
	return &browserApp{app: app, quit: make(chan struct{})}
}

func (b *browserApp) run() error {
	if dark, ok := darkQuery(); ok {
		defer listenTo(dark, "change", func() {
			event := newApplicationEvent(events.Common.ThemeChanged)
			event.Context().setIsDarkMode(b.isDarkMode())
			go func() { applicationEvents <- event }()
		}).stop()
	}
	applicationEvents <- newApplicationEvent(events.Common.ApplicationStarted)
	<-b.quit
	b.app.waitForCleanup()
	return nil
}

// destroy has the window stop drawing before anything else. Until it has, shouldQuit
// answers no, and quits again when it is done.
func (b *browserApp) destroy() {
	if !b.app.shouldQuit() {
		return
	}
	b.app.cleanup()
	b.quitOnce.Do(func() { close(b.quit) })
}

// dispatchOnMainThread runs the function at once: a page has one thread, and goroutines
// take turns on it.
func (b *browserApp) dispatchOnMainThread(id uint) {
	mainThreadFunctionStoreLock.Lock()
	fn := mainThreadFunctionStore[id]
	delete(mainThreadFunctionStore, id)
	mainThreadFunctionStoreLock.Unlock()
	if fn != nil {
		fn()
	}
}

func (b *browserApp) isOnMainThread() bool { return true }

func (b *browserApp) name() string { return b.app.options.Name }

func (b *browserApp) getCurrentWindowID() uint {
	for _, window := range b.app.Window.GetAll() {
		if page, ok := window.(*WebviewWindow); ok {
			if impl, ok := page.impl.(*browserWindow); ok && impl.owner {
				return page.id
			}
		}
	}
	return 0
}

// darkQuery is the browser's answer to whether the person prefers dark, which it can be
// asked again and tells of when it changes.
func darkQuery() (js.Value, bool) {
	window := js.Global().Get("window")
	if !window.Truthy() || window.Get("matchMedia").Type() != js.TypeFunction {
		return js.Undefined(), false
	}
	return window.Call("matchMedia", "(prefers-color-scheme: dark)"), true
}

func (b *browserApp) isDarkMode() bool {
	dark, ok := darkQuery()
	return ok && dark.Get("matches").Bool()
}

func (b *browserApp) getPrimaryScreen() (*Screen, error) { return pageScreen() }

func (b *browserApp) getScreens() ([]*Screen, error) {
	screen, err := pageScreen()
	if err != nil {
		return nil, err
	}
	return []*Screen{screen}, nil
}

func (b *browserApp) GetFlags(options Options) map[string]any { return options.Flags }

func (b *browserApp) showAboutDialog(string, string, []byte) { b.app.warning(noDialogs) }
func (b *browserApp) getAccentColor() string                 { return "" }
func (b *browserApp) setApplicationMenu(*Menu)               {}
func (b *browserApp) setIcon([]byte)                         {}
func (b *browserApp) on(uint)                                {}
func (b *browserApp) hide()                                  {}
func (b *browserApp) show()                                  {}

func (a *App) logPlatformInfo() { a.info("Platform Info:", "mode", "browser") }

func (a *App) platformEnvironment() map[string]any { return map[string]any{"mode": "browser"} }

func fatalHandler(func(error)) {}

// pageScreen is the screen the page is on, the only one that a browser tells of.
func pageScreen() (*Screen, error) {
	screen := js.Global().Get("screen")
	if !screen.Truthy() {
		return nil, errors.New("there is no page to have a screen")
	}
	rect := func(width, height string) Rect {
		return Rect{Width: screen.Get(width).Int(), Height: screen.Get(height).Int()}
	}
	bounds, work := rect("width", "height"), rect("availWidth", "availHeight")
	return &Screen{
		ID: "browser", Name: "Browser", ScaleFactor: float32(pageScale()), IsPrimary: true,
		Size:   Size{Width: bounds.Width, Height: bounds.Height},
		Bounds: bounds, PhysicalBounds: physicalRect(bounds),
		WorkArea: work, PhysicalWorkArea: physicalRect(work),
	}, nil
}

// pageScale is how many of the screen's pixels one of the page's is across.
func pageScale() float64 {
	if scale := js.Global().Get("devicePixelRatio"); scale.Type() == js.TypeNumber && scale.Float() > 0 {
		return scale.Float()
	}
	return 1
}

func physicalRect(r Rect) Rect {
	scale := pageScale()
	return Rect{Width: int(float64(r.Width) * scale), Height: int(float64(r.Height) * scale)}
}

// pageListener listens to something of the page's until stop.
type pageListener struct {
	target js.Value
	name   string
	call   js.Func
}

func listenTo(target js.Value, name string, heard func()) pageListener {
	call := js.FuncOf(func(js.Value, []js.Value) any {
		heard()
		return nil
	})
	target.Call("addEventListener", name, call)
	return pageListener{target, name, call}
}

func (l pageListener) stop() {
	l.target.Call("removeEventListener", l.name, l.call)
	l.call.Release()
}

// await waits for a promise. A callback from the browser must not call it, as no promise
// settles until the callback returns.
func await(promise js.Value) (js.Value, error) {
	type settled struct {
		value js.Value
		err   error
	}
	done := make(chan settled, 1)
	first := func(args []js.Value) js.Value {
		if len(args) == 0 {
			return js.Undefined()
		}
		return args[0]
	}
	kept := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- settled{value: first(args)}
		return nil
	})
	defer kept.Release()
	refused := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- settled{err: errors.New(js.Global().Get("String").Invoke(first(args)).String())}
		return nil
	})
	defer refused.Release()
	promise.Call("then", kept, refused)
	result := <-done
	return result.value, result.err
}

type browserClipboard struct{}

func newClipboardImpl() clipboardImpl { return browserClipboard{} }

// pageClipboard is there only on HTTPS and localhost.
func pageClipboard() (js.Value, bool) {
	navigator := js.Global().Get("navigator")
	if !navigator.Truthy() {
		return js.Undefined(), false
	}
	clipboard := navigator.Get("clipboard")
	return clipboard, clipboard.Truthy()
}

func (browserClipboard) setText(text string) bool {
	clipboard, ok := pageClipboard()
	if !ok {
		return false
	}
	_, err := await(clipboard.Call("writeText", text))
	return err == nil
}

// text waits while the browser asks the person, if it does.
func (browserClipboard) text() (string, bool) {
	clipboard, ok := pageClipboard()
	if !ok || clipboard.Get("readText").Type() != js.TypeFunction {
		return "", false
	}
	text, err := await(clipboard.Call("readText"))
	if err != nil {
		return "", false
	}
	return text.String(), true
}

const noDialogs = "Wails dialogs are not available in the browser"

type browserDialog struct{ dialog *MessageDialog }

func newDialogImpl(d *MessageDialog) messageDialogImpl { return browserDialog{d} }

func (d browserDialog) show() {
	globalApplication.warning("%s: %s", noDialogs, d.dialog.Message)
}

type browserFileDialog struct{}

func newOpenFileDialogImpl(*OpenFileDialogStruct) openFileDialogImpl { return browserFileDialog{} }
func newSaveFileDialogImpl(*SaveFileDialogStruct) saveFileDialogImpl { return browserFileDialog{} }

func (browserFileDialog) show() (chan string, error) {
	none := make(chan string)
	close(none)
	return none, errors.New(noDialogs)
}

type browserMenu struct{}

func newMenuImpl(*Menu) menuImpl { return browserMenu{} }

func (browserMenu) update() {}

// browserLock lets each tab run an application of its own.
type browserLock struct{}

func newPlatformLock(*singleInstanceManager) (platformLock, error) { return browserLock{}, nil }

func (browserLock) acquire(string) error { return nil }
func (browserLock) release()             {}
func (browserLock) notify(string) error {
	return errors.New("single instance is not available in the browser")
}

var errNoTray = errors.New("a page has no system tray")

type browserSystemTray struct{}

func newSystemTrayImpl(*SystemTray) systemTrayImpl { return browserSystemTray{} }

func (browserSystemTray) setLabel(string)                  {}
func (browserSystemTray) setTooltip(string)                {}
func (browserSystemTray) run()                             {}
func (browserSystemTray) setIcon([]byte)                   {}
func (browserSystemTray) setMenu(*Menu)                    {}
func (browserSystemTray) setIconPosition(IconPosition)     {}
func (browserSystemTray) setTemplateIcon([]byte)           {}
func (browserSystemTray) destroy()                         {}
func (browserSystemTray) setDarkModeIcon([]byte)           {}
func (browserSystemTray) bounds() (*Rect, error)           { return nil, errNoTray }
func (browserSystemTray) getScreen() (*Screen, error)      { return nil, errNoTray }
func (browserSystemTray) positionWindow(Window, int) error { return errNoTray }
func (browserSystemTray) openMenu()                        {}
func (browserSystemTray) Show()                            {}
func (browserSystemTray) Hide()                            {}
