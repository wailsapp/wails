//go:build server && !ios && !android

package application

// Server mode has no GUI. These record what each platform-facing API answers
// there, so that a change of behaviour (a new error, a silent success, a panic)
// is noticed.

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

var (
	_ platformApp        = (*serverApp)(nil)
	_ webviewWindowImpl  = (*serverWebviewWindow)(nil)
	_ Window             = (*BrowserWindow)(nil)
	_ WailsEventListener = (*WebSocketBroadcaster)(nil)
)

func serverErrorText(err error) string {
	if err == nil {
		return "<nil>"
	}
	return err.Error()
}

func TestHeadlessServerApplication(t *testing.T) {
	h := newServerHarness(t, func(o *Options) { o.Name = "Server App" })
	s := h.server

	screen, screenErr := s.getPrimaryScreen()
	screens, screensErr := s.getScreens()
	info := h.app.Env.Info()

	ran := false
	InvokeSync(func() { ran = true })
	direct := 0
	mainThreadFunctionStoreLock.Lock()
	id := generateFunctionStoreID()
	mainThreadFunctionStore[id] = func() { direct++ }
	mainThreadFunctionStoreLock.Unlock()
	s.dispatchOnMainThread(id)
	s.dispatchOnMainThread(id) // consumed: a second dispatch does nothing

	s.setApplicationMenu(nil)
	s.setIcon(nil)
	s.on(1)
	s.hide()
	s.show()
	s.setupCommonEvents()
	s.showAboutDialog("name", "description", nil)
	fatalHandler(func(error) { t.Error("fatal handler called") })
	h.app.logPlatformInfo()

	h.snapshot("server/application", map[string]any{
		"name":                s.name(),
		"currentWindowID":     s.getCurrentWindowID(),
		"isOnMainThread":      s.isOnMainThread(),
		"isDarkMode":          s.isDarkMode(),
		"accentColor":         s.getAccentColor(),
		"envIsDarkMode":       h.app.Env.IsDarkMode(),
		"envAccentColor":      h.app.Env.GetAccentColor(),
		"platformInfo":        info.PlatformInfo,
		"flags":               s.GetFlags(Options{Flags: map[string]any{"custom": 1}}),
		"flagsOverrideServer": s.GetFlags(Options{Flags: map[string]any{"server": false}}),
		"primaryScreen":       fmt.Sprintf("%v %s", screen, serverErrorText(screenErr)),
		"screens":             fmt.Sprintf("%d %s", len(screens), serverErrorText(screensErr)),
		"invokeSyncRan":       ran,
		"storedFunctionRuns":  direct,
		"isServer":            System.IsServer(),
		"isDesktop":           System.IsDesktop(),
		"isMobile":            System.IsMobile(),
		"isPlatformServer":    System.IsPlatform(PlatformServer),
		"isPlatformLinux":     System.IsPlatform(PlatformLinux),
		"logs":                h.logs.all(),
	})
}

func TestHeadlessServerServices(t *testing.T) {
	h := newServerHarness(t)
	result := map[string]any{}

	text, ok := h.app.Clipboard.Text()
	result["clipboard"] = fmt.Sprintf("SetText=%t Text=%q,%t", h.app.Clipboard.SetText("x"), text, ok)

	// Message dialogs do nothing, so their buttons are never clicked.
	clicked := false
	dialog := h.app.Dialog.Question().SetMessage("continue?")
	dialog.AddButton("Yes").OnClick(func() { clicked = true })
	dialog.Show()
	result["messageDialogButtonClicked"] = clicked

	open, err := h.app.Dialog.OpenFile().PromptForSingleSelection()
	result["openFile"] = fmt.Sprintf("%q %s", open, serverErrorText(err))
	many, err := h.app.Dialog.OpenFile().PromptForMultipleSelection()
	result["openFiles"] = fmt.Sprintf("%d %s", len(many), serverErrorText(err))
	save, err := h.app.Dialog.SaveFile().PromptForSingleSelection()
	result["saveFile"] = fmt.Sprintf("%q %s", save, serverErrorText(err))

	status, statusErr := h.app.Autostart.Status()
	enabled, enabledErr := h.app.Autostart.IsEnabled()
	result["autostart"] = map[string]any{
		"enable":            serverErrorText(h.app.Autostart.Enable()),
		"disable":           serverErrorText(h.app.Autostart.Disable()),
		"status":            fmt.Sprintf("%+v %s", status, serverErrorText(statusErr)),
		"isEnabled":         fmt.Sprintf("%t %s", enabled, serverErrorText(enabledErr)),
		"isNotSupportedErr": errors.Is(statusErr, ErrAutostartNotSupported),
	}

	// A shortcut registered before startup is accepted, then reported to the
	// error handler and dropped when App.Run binds it.
	early := h.app.GlobalShortcut.Register("Ctrl+Shift+K", func() {})
	registeredEarly := h.app.GlobalShortcut.IsRegistered("Ctrl+Shift+K")
	h.app.GlobalShortcut.flushPending()
	late := h.app.GlobalShortcut.Register("Ctrl+Shift+L", func() {})
	result["globalShortcut"] = map[string]any{
		"registerBeforeStart":   serverErrorText(early),
		"registeredBeforeStart": registeredEarly,
		"registeredAfterStart":  h.app.GlobalShortcut.IsRegistered("Ctrl+Shift+K"),
		"registerAfterStart":    serverErrorText(late),
		"unregisterAll":         serverErrorText(h.app.GlobalShortcut.UnregisterAll()),
	}

	lock, err := newPlatformLock(nil)
	if err != nil {
		t.Fatal(err)
	}
	result["singleInstance"] = map[string]any{
		"acquireFirst":  serverErrorText(lock.acquire("id")),
		"acquireSecond": serverErrorText(lock.acquire("id")),
		"notify":        serverErrorText(lock.notify("data")),
	}
	lock.release()

	tray := newSystemTrayImpl(&SystemTray{})
	tray.setLabel("l")
	tray.setTooltip("t")
	tray.run()
	tray.setIcon(nil)
	tray.setMenu(nil)
	tray.setIconPosition(0)
	tray.setTemplateIcon(nil)
	tray.setDarkModeIcon(nil)
	tray.openMenu()
	tray.Show()
	tray.Hide()
	tray.destroy()
	bounds, boundsErr := tray.bounds()
	trayScreen, trayScreenErr := tray.getScreen()
	result["systemTray"] = map[string]any{
		"bounds":         fmt.Sprintf("%v %s", bounds, serverErrorText(boundsErr)),
		"screen":         fmt.Sprintf("%v %s", trayScreen, serverErrorText(trayScreenErr)),
		"positionWindow": serverErrorText(tray.positionWindow(nil, 0)),
	}

	newMenuImpl(NewMenu()).update()

	result["logs"] = h.logs.all()
	h.snapshot("server/services", result)
}

func TestHeadlessServerWebviewWindow(t *testing.T) {
	h := newServerHarness(t)
	w := h.app.Window.NewWithOptions(WebviewWindowOptions{Name: "main", Width: 640, Height: 480})
	impl, ok := w.impl.(*serverWebviewWindow)
	if !ok {
		t.Fatalf("window implementation is %T", w.impl)
	}

	// Setters are accepted and forgotten; the getters below show that.
	w.SetTitle("title").SetSize(100, 200).SetZoom(2)
	w.SetPosition(10, 20)
	w.Show().Maximise()
	impl.fullscreen()
	impl.unfullscreen()
	impl.minimise()
	impl.unminimise()
	impl.unmaximise()

	// The rest of the no-op surface only has to be callable.
	impl.setAlwaysOnTop(true)
	impl.setURL("/")
	impl.setResizable(true)
	impl.setMinSize(1, 1)
	impl.setMaxSize(2, 2)
	impl.execJS("")
	impl.setBackgroundColour(RGBA{})
	impl.run()
	impl.center()
	impl.destroy()
	impl.reload()
	impl.forceReload()
	impl.openDevTools()
	impl.zoomReset()
	impl.zoomIn()
	impl.zoomOut()
	impl.close()
	impl.zoom()
	impl.setHTML("")
	impl.on(1)
	impl.focus()
	impl.show()
	impl.hide()
	impl.setFrameless(true)
	impl.openContextMenu(nil, nil)
	impl.setEnabled(false)
	impl.setPhysicalBounds(Rect{})
	impl.setBounds(Rect{})
	impl.setRelativePosition(1, 2)
	impl.centerOnScreen(nil)
	impl.flash(true)
	impl.handleKeyEvent("")
	impl.setMinimiseButtonState(ButtonHidden)
	impl.setMaximiseButtonState(ButtonHidden)
	impl.setCloseButtonState(ButtonHidden)
	impl.setFullscreenButtonState(ButtonHidden)
	impl.setIgnoreMouseEvents(true)
	impl.cut()
	impl.copy()
	impl.paste()
	impl.undo()
	impl.delete()
	impl.selectAll()
	impl.redo()
	impl.showMenuBar()
	impl.hideMenuBar()
	impl.toggleMenuBar()
	impl.setMenu(nil)
	impl.snapAssist()
	impl.attachModal(nil)
	impl.setContentProtection(true)
	impl.setNonClientHitTestRegions(nil)

	width, height := impl.size()
	x, y := impl.position()
	rx, ry := impl.relativePosition()
	screen, screenErr := impl.getScreen()
	h.snapshot("server/webview_window", map[string]any{
		"size":                fmt.Sprintf("%d %d", width, height),
		"width":               impl.width(),
		"height":              impl.height(),
		"position":            fmt.Sprintf("%d %d", x, y),
		"relativePosition":    fmt.Sprintf("%d %d", rx, ry),
		"zoom":                impl.getZoom(),
		"isMinimised":         impl.isMinimised(),
		"isMaximised":         impl.isMaximised(),
		"isFullscreen":        impl.isFullscreen(),
		"isNormal":            impl.isNormal(),
		"isVisible":           impl.isVisible(),
		"isFocused":           impl.isFocused(),
		"isIgnoreMouseEvents": impl.isIgnoreMouseEvents(),
		"screen":              fmt.Sprintf("%v %s", screen, serverErrorText(screenErr)),
		"nativeWindowIsNil":   impl.nativeWindow() == nil,
		"startDrag":           serverErrorText(impl.startDrag()),
		"startResize":         serverErrorText(impl.startResize("e")),
		"print":               serverErrorText(impl.print()),
		"physicalBounds":      impl.physicalBounds(),
		"bounds":              impl.bounds(),
		"borderSizes":         impl.getBorderSizes(),
	})
}

// Every exported method of BrowserWindow is called with zero arguments, so a
// method that is added or starts returning something else shows up here.
func TestHeadlessServerBrowserWindow(t *testing.T) {
	h := newServerHarness(t)
	window := NewBrowserWindow(7, "client")

	value := reflect.ValueOf(window)
	results := map[string]string{}
	for i := range value.NumMethod() {
		name := value.Type().Method(i).Name
		method := value.Method(i)
		var args []reflect.Value
		count := method.Type().NumIn()
		if method.Type().IsVariadic() {
			count--
		}
		for n := range count {
			args = append(args, reflect.Zero(method.Type().In(n)))
		}
		var out []string
		for _, result := range method.Call(args) {
			switch r := result.Interface().(type) {
			case *BrowserWindow:
				out = append(out, fmt.Sprintf("itself=%t", r == window))
			case func():
				r() // the unsubscribe functions must be safe to call
				out = append(out, "func")
			default:
				if result.Kind() == reflect.Pointer && result.IsNil() || result.Kind() == reflect.Interface && result.IsNil() {
					out = append(out, "nil")
				} else {
					out = append(out, fmt.Sprintf("%+v", r))
				}
			}
		}
		results[name] = strings.Join(out, ", ")
	}

	window.handleDragAndDropMessage(nil, nil)
	window.cut()
	window.copy()
	window.paste()
	window.undo()
	window.redo()
	window.delete()
	window.selectAll()
	results["shouldUnconditionallyClose"] = fmt.Sprint(window.shouldUnconditionallyClose())

	logs := h.logs.all()
	slices.Sort(logs)
	h.snapshot("server/browser_window", map[string]any{"methods": results, "logs": logs})
}
