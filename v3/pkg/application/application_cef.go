//go:build cef && !server

package application

import (
	"runtime"
	"sync"
	"time"
	"unsafe"
)

// cefApp implements platformApp on top of the Chromium Embedded Framework.
//
// Rather than driving a per-platform system webview, CEF builds serve the
// application's assets over the wails:// scheme, handled inside this process.
// The JavaScript runtime's default transport talks to "/wails/runtime"
// relative to the page origin, so bindings, dialogs, events and window calls
// all work without any change to the public Wails API, and nothing is exposed
// outside the process.
//
// CEF mode is enabled by building with the "cef" build tag:
//
//	go build -tags cef
type cefApp struct {
	app *App

	// applicationMenu is the NSMenu currently installed, on platforms that
	// have one.
	applicationMenu unsafe.Pointer

	// mainThreadQueue carries function-store IDs that must run on the main
	// thread. It is drained by run() on platforms without a native CEF
	// message loop.
	mainThreadQueue chan uint

	quitOnce sync.Once
	quit     chan struct{}
}

// newPlatformApp creates a new CEF-mode platform app and binds the asset
// server's HTTP listener so that the base URL is known before any window is
// created.
//
// This function is only compiled when building with the "cef" tag.
func newPlatformApp(app *App) *cefApp {
	captureMainThread()
	initApplication()
	result := &cefApp{
		app:             app,
		mainThreadQueue: make(chan uint, 256),
		quit:            make(chan struct{}),
	}
	app.info("CEF mode enabled (built with -tags cef)")
	return result
}

// run starts the CEF message loop and blocks until the application quits.
func (c *cefApp) run() error {
	c.setupCommonEvents()
	return c.runMessageLoop()
}

// destroy shuts the browser layer down.
func (c *cefApp) destroy() {
	c.quitOnce.Do(func() {
		close(c.quit)
	})
	// This closes the windows, which the message loop has to outlive.
	c.app.cleanup()
	c.quitMessageLoop(false)
	// A browser that does not go must not keep the application alive.
	time.AfterFunc(cefQuitTimeout, func() {
		InvokeAsync(func() { c.quitMessageLoop(true) })
	})
}

// cefQuitTimeout is how long the application waits for its browsers to close.
const cefQuitTimeout = 3 * time.Second

// quitAfterLastWindow ends the application when its last window has gone.
func quitAfterLastWindow(remaining int) {
	if app := globalApplication; app != nil && cefShouldQuitOnClose(app.options, remaining, runtime.GOOS) {
		app.Quit()
	}
}

// cefShouldQuitOnClose reports whether the application ends with its last
// window. It does on Windows and Linux, and does not on macOS, unless its
// options say otherwise. The system webview backends do the same.
func cefShouldQuitOnClose(options Options, remaining int, goos string) bool {
	if remaining > 0 {
		return false
	}
	switch goos {
	case "windows":
		return !options.Windows.DisableQuitOnLastWindowClosed
	case "linux":
		return !options.Linux.DisableQuitOnLastWindowClosed
	}
	return options.Mac.ApplicationShouldTerminateAfterLastWindowClosed
}

// invokeMainThreadFunction runs the queued function with the given ID.
func invokeMainThreadFunction(id uint) {
	mainThreadFunctionStoreLock.Lock()
	fn, ok := mainThreadFunctionStore[id]
	if ok {
		delete(mainThreadFunctionStore, id)
	}
	mainThreadFunctionStoreLock.Unlock()
	if ok && fn != nil {
		fn()
	}
}

// drainMainThreadQueue runs every function currently queued for the main
// thread. It must only be called from the main thread.
func (c *cefApp) drainMainThreadQueue() {
	for {
		select {
		case id := <-c.mainThreadQueue:
			invokeMainThreadFunction(id)
		default:
			return
		}
	}
}

func (c *cefApp) name() string {
	return c.app.options.Name
}

func (c *cefApp) setIcon(icon []byte) {
	// The window icon is taken from the application bundle in CEF mode.
}

func (c *cefApp) on(id uint) {
	// No platform-specific application events are mapped in CEF mode.
}

func (c *cefApp) hide() {
	for _, w := range c.app.Window.GetAll() {
		w.Hide()
	}
}

func (c *cefApp) show() {
	for _, w := range c.app.Window.GetAll() {
		w.Show()
	}
}

func (c *cefApp) GetFlags(options Options) map[string]any {
	flags := make(map[string]any)
	if options.Flags != nil {
		for k, v := range options.Flags {
			flags[k] = v
		}
	}
	flags["cef"] = true
	return flags
}

func (c *cefApp) isOnMainThread() bool {
	return onMainThread()
}

func (c *cefApp) getAccentColor() string {
	return ""
}

// logPlatformInfo logs platform info for CEF mode.
func (a *App) logPlatformInfo() {
	a.info("Platform Info:", "mode", "cef")
}

// platformEnvironment returns environment info for CEF mode.
func (a *App) platformEnvironment() map[string]any {
	return map[string]any{
		"mode": "cef",
	}
}

// fatalHandler sets up fatal error handling for CEF mode.
func fatalHandler(errFunc func(error)) {
	// Fatal errors are handled via the standard mechanisms in CEF mode.
}
