//go:build js && !server

package application

import (
	"context"
	"encoding/json"
	"errors"
	"runtime"
	"sync"
	"syscall/js"

	"github.com/wailsapp/wails/v3/pkg/events"
)

const runtimeReadyMessage = "wails:runtime:ready"

var errNotInBrowser = errors.New("not available in the browser")

// webApp runs the application inside a web page, compiled with GOOS=js GOARCH=wasm.
//
// The browser tab takes the place of the webview: it shows the frontend, and the
// first window of the application stands for it. The page reaches Go through
// window.wails, the same bridge that the frontend runtime uses on Android.
// wails_wasm.js provides that bridge and queues calls until connect.
type webApp struct {
	app    *App
	bridge js.Value

	// page is the window that stands for the browser tab, or nil. pageReady is closed
	// when there is one for the first time.
	page      *WebviewWindow
	pageOnce  sync.Once
	pageReady chan struct{}
	// runtimeReady is set once the frontend has loaded, which it does only once.
	runtimeReady bool

	running  bool
	quitting bool
}

func newPlatformApp(app *App) *webApp {
	a := &webApp{
		app:       app,
		bridge:    js.Global().Get("_wailsWasm"),
		pageReady: make(chan struct{}),
	}
	// The default transport evaluates script source and fetches large events over
	// HTTP. Neither is needed here, and there is no server to fetch from.
	app.wailsEventListenerLock.Lock()
	for i, listener := range app.wailsEventListeners {
		if _, ok := listener.(*EventIPCTransport); ok {
			app.wailsEventListeners[i] = a
		}
	}
	app.wailsEventListenerLock.Unlock()

	// If startup fails, run never gets to tell the page. Run cancels a last time after
	// it has shut the services down. main may return right after that, so a goroutine
	// would be too late.
	cancel := app.cancel
	app.cancel = func() {
		cancel()
		if !a.running && !a.quitting && len(app.options.Services) == 0 {
			a.disconnect()
		}
	}
	return a
}

// disconnect tells the page that the application has ended. The page notices by itself
// when main returns, but not with every compiler's wasm_exec.js.
func (a *webApp) disconnect() {
	if !a.bridge.IsUndefined() {
		a.bridge.Call("disconnect")
	}
}

// firstWindow returns the window that was made first, of those that run or are about to.
func (a *webApp) firstWindow() *WebviewWindow {
	var first *WebviewWindow
	for _, window := range a.app.Window.GetAll() {
		w, ok := window.(*WebviewWindow)
		if ok && w.runRequested.Load() && !w.isDestroyed() && (first == nil || w.ID() < first.ID()) {
			first = w
		}
	}
	return first
}

func (a *webApp) setPage(window *WebviewWindow) {
	a.page = window
	window.impl.setTitle(window.options.Title)
	window.emit(events.Common.WindowShow)
	a.pageOnce.Do(func() { close(a.pageReady) })
	if a.runtimeReady {
		go func() { windowMessageBuffer <- &windowMessage{windowId: window.ID(), message: runtimeReadyMessage} }()
	}
}

func (a *webApp) run() error {
	if a.bridge.IsUndefined() {
		return errors.New("wails_wasm.js is not loaded: it must start the application")
	}
	a.running = true
	if a.app.ctx.Err() == nil {
		// The page may have calls waiting. Hooks finish, and listeners start, before those run.
		a.app.Event.handleApplicationEvent(newApplicationEvent(events.Common.ApplicationStarted))
	}
	// The application can quit while it starts.
	if a.app.ctx.Err() == nil {
		a.connect()
	}
	// The page can only call Go while main has not returned.
	<-a.app.ctx.Done()
	// Quit cancels the context before it runs the shutdown hooks, and everything stops
	// once main returns. This starts them if nothing else did, and waits for the end.
	a.app.cleanup()
	a.app.waitForCleanup()
	a.disconnect()
	return nil
}

// connect hands the page its flags and the functions that call Go.
//
// Functions called from JavaScript must not block, as that would stop the event loop
// that everything else in the page needs, so the work happens in goroutines.
func (a *webApp) connect() {
	environment := map[string]any{
		"OS":    runtime.GOOS,
		"Arch":  runtime.GOARCH,
		"Debug": a.app.isDebugMode,
	}
	flags, err := json.Marshal(a.GetFlags(a.app.options))
	if err != nil {
		a.app.error("unable to encode flags: %w", err)
		flags = []byte("{}")
	}

	call := js.FuncOf(func(_ js.Value, args []js.Value) any {
		payload, done := args[0].String(), args[1]
		go func() { done.Invoke(a.handleRuntimeCall(payload)) }()
		return nil
	})
	message := js.FuncOf(func(_ js.Value, args []js.Value) any {
		text := args[0].String()
		go func() {
			select {
			case <-a.pageReady:
			case <-a.app.ctx.Done():
				return
			}
			// Also without a page: the next window needs to know.
			a.runtimeReady = a.runtimeReady || text == runtimeReadyMessage
			if page := a.page; page != nil {
				windowMessageBuffer <- &windowMessage{windowId: page.ID(), message: text}
			}
		}()
		return nil
	})
	a.bridge.Call("connect", map[string]any{
		"environment": environment,
		"flags":       js.Global().Get("JSON").Call("parse", string(flags)),
		"call":        call,
		"message":     message,
	})
}

// handleRuntimeCall answers with the envelope that the runtime expects from the bridge:
// {"ok":true,"data":...}, {"ok":true,"text":"..."} or {"ok":false,"error":"..."}.
func (a *webApp) handleRuntimeCall(payload string) string {
	fail := func(message string) string {
		b, _ := json.Marshal(map[string]any{"ok": false, "error": message})
		return string(b)
	}

	var call struct {
		Object     *int            `json:"object"`
		Method     *int            `json:"method"`
		WindowName string          `json:"windowName"`
		Args       json.RawMessage `json:"args"`
		ClientID   string          `json:"clientId"`
	}
	if err := json.Unmarshal([]byte(payload), &call); err != nil {
		return fail("unable to parse runtime call: " + err.Error())
	}
	if call.Object == nil || call.Method == nil {
		return fail("runtime call without object or method")
	}

	response, err := a.app.messageProcessor.HandleRuntimeCallWithIDs(context.Background(), &RuntimeRequest{
		Object:            *call.Object,
		Method:            *call.Method,
		Args:              &Args{call.Args},
		WebviewWindowName: call.WindowName,
		WebviewWindowID:   uint32(a.getCurrentWindowID()), // if there is no name
		ClientID:          call.ClientID,
	})
	if err != nil {
		return fail(err.Error())
	}

	envelope := map[string]any{"ok": true}
	if text, ok := response.(string); ok {
		envelope["text"] = text
	} else {
		envelope["data"] = response
	}
	b, err := marshalJSON(envelope)
	if err != nil {
		return fail("unable to encode the response as JSON: " + err.Error())
	}
	return string(b)
}

// DispatchWailsEvent implements WailsEventListener.
func (a *webApp) DispatchWailsEvent(event *CustomEvent) {
	if payload := event.ToJSON(); payload != "" && !a.bridge.IsUndefined() {
		a.bridge.Call("dispatch", payload)
	}
}

func (a *webApp) destroy() {
	if a.app.ctx.Err() != nil || !a.app.shouldQuit() {
		return
	}
	a.quitting = true
	a.app.cleanup()
	a.quitting = false
}

func (a *webApp) GetFlags(options Options) map[string]any {
	flags := map[string]any{}
	for name, value := range options.Flags {
		flags[name] = value
	}
	return flags
}

func (a *webApp) dispatchOnMainThread(id uint) {
	// There is only one thread.
	mainThreadFunctionStoreLock.Lock()
	fn := mainThreadFunctionStore[id]
	delete(mainThreadFunctionStore, id)
	mainThreadFunctionStoreLock.Unlock()
	if fn != nil {
		fn()
	}
}

func (a *webApp) isOnMainThread() bool { return true }
func (a *webApp) name() string         { return a.app.options.Name }

func (a *webApp) getCurrentWindowID() uint {
	if a.page == nil {
		return 0
	}
	return a.page.ID()
}

func (a *webApp) isDarkMode() bool {
	matchMedia := js.Global().Get("matchMedia")
	return !matchMedia.IsUndefined() &&
		matchMedia.Invoke("(prefers-color-scheme: dark)").Get("matches").Bool()
}

func (a *webApp) getPrimaryScreen() (*Screen, error)                 { return nil, errNotInBrowser }
func (a *webApp) getScreens() ([]*Screen, error)                     { return nil, errNotInBrowser }
func (a *webApp) getAccentColor() string                             { return "" }
func (a *webApp) setApplicationMenu(*Menu)                           {}
func (a *webApp) showAboutDialog(string, string, []byte)             {}
func (a *webApp) setIcon([]byte)                                     {}
func (a *webApp) on(uint)                                            {}
func (a *webApp) hide()                                              {}
func (a *webApp) show()                                              {}
func (a *App) logPlatformInfo()                                      { a.info("Platform Info:", "mode", "wasm") }
func (a *App) platformEnvironment() map[string]any                   { return map[string]any{"mode": "wasm"} }
func fatalHandler(func(error))                                       {}
func newClipboardImpl() clipboardImpl                                { return webUnsupported{} }
func newDialogImpl(*MessageDialog) messageDialogImpl                 { return webUnsupported{} }
func newMenuImpl(*Menu) menuImpl                                     { return webUnsupported{} }
func newOpenFileDialogImpl(*OpenFileDialogStruct) openFileDialogImpl { return webFileDialog{} }
func newSaveFileDialogImpl(*SaveFileDialogStruct) saveFileDialogImpl { return webFileDialog{} }
func newPlatformLock(*singleInstanceManager) (platformLock, error)   { return webLock{}, nil }
func newSystemTrayImpl(*SystemTray) systemTrayImpl                   { return webSystemTray{} }

// webUnsupported is what the browser offers for the clipboard, message dialogs and menus.
type webUnsupported struct{}

func (webUnsupported) setText(string) bool  { return false }
func (webUnsupported) text() (string, bool) { return "", false }
func (webUnsupported) show()                {}
func (webUnsupported) update()              {}

type webFileDialog struct{}

func (webFileDialog) show() (chan string, error) {
	files := make(chan string)
	close(files)
	return files, errNotInBrowser
}

// webLock lets every tab run its own application.
type webLock struct{}

func (webLock) acquire(string) error { return nil }
func (webLock) release()             {}
func (webLock) notify(string) error  { return errNotInBrowser }

type webSystemTray struct{}

func (webSystemTray) setLabel(string)                  {}
func (webSystemTray) setTooltip(string)                {}
func (webSystemTray) run()                             {}
func (webSystemTray) setIcon([]byte)                   {}
func (webSystemTray) setMenu(*Menu)                    {}
func (webSystemTray) setIconPosition(IconPosition)     {}
func (webSystemTray) setTemplateIcon([]byte)           {}
func (webSystemTray) destroy()                         {}
func (webSystemTray) setDarkModeIcon([]byte)           {}
func (webSystemTray) bounds() (*Rect, error)           { return nil, errNotInBrowser }
func (webSystemTray) getScreen() (*Screen, error)      { return nil, errNotInBrowser }
func (webSystemTray) positionWindow(Window, int) error { return errNotInBrowser }
func (webSystemTray) openMenu()                        {}
func (webSystemTray) Show()                            {}
func (webSystemTray) Hide()                            {}
