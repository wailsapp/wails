//go:build !ios && !android

package application

// Construction, running, window events and hooks, closing and destruction.

import (
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/events"
)

func TestHeadlessWindowNewWindowDefaults(t *testing.T) {
	h := newWinHarness(t)

	w := NewWindow(WebviewWindowOptions{})
	h.snapshot("window/new_window_defaults", observableOptions(w))
	if w.Name() != "window-1" || w.ID() != 1 {
		t.Errorf("first window = %q (id %d)", w.Name(), w.ID())
	}
	if w.impl != nil {
		t.Error("NewWindow must not create the platform window")
	}
	if len(h.app.Window.GetAll()) != 0 {
		t.Error("NewWindow must not register the window")
	}
	if len(w.eventListeners[uint(events.Common.WindowClosing)]) != 1 {
		t.Error("expected the single default WindowClosing listener")
	}
	if len(w.keyBindings) != 0 {
		t.Errorf("unexpected key bindings: %d", len(w.keyBindings))
	}
	if second := NewWindow(WebviewWindowOptions{Width: 10, Height: 20, URL: "/x", Name: "n"}); second.ID() != 2 ||
		second.Name() != "n" || second.options.Width != 10 || second.options.Height != 20 || second.options.URL != "/x" {
		t.Errorf("explicit options not preserved: %+v", observableOptions(second))
	}
}

func TestHeadlessWindowInlineEventShim(t *testing.T) {
	newWinHarness(t)
	const page = "<html><head></head><body></body></html>"
	if got := NewWindow(WebviewWindowOptions{HTML: page}).options.HTML; got != page {
		t.Errorf("HTML changed without AllowSimpleEventEmit: %q", got)
	}
	got := NewWindow(WebviewWindowOptions{HTML: page, AllowSimpleEventEmit: true}).options.HTML
	if got == page || !strings.Contains(got, "wails") {
		t.Errorf("expected the event shim to be injected, got %q", got)
	}
}

func TestHeadlessWindowRun(t *testing.T) {
	h := newWinHarness(t)
	waiter := &activationWaitingApp{mockPlatformApp: h.plat}
	h.app.impl = waiter

	w := NewWindow(WebviewWindowOptions{Name: "w"})
	w.Run()
	w.Run()
	assertCalls(t, h.rec.Take(), "window:w.run()")
	if waiter.waited != 1 {
		t.Errorf("waitForActivation called %d times, want 1", waiter.waited)
	}
}

type activationWaitingApp struct {
	*mockPlatformApp
	waited int
}

func (a *activationWaitingApp) waitForActivation() { a.waited++ }

func TestHeadlessWindowShowWithoutPlatformApp(t *testing.T) {
	h := newWinHarness(t)
	w := NewWindow(WebviewWindowOptions{Name: "w", Hidden: true})

	h.app.impl = nil
	defer func() { h.app.impl = h.plat }()
	if w.Show() != Window(w) || w.impl != nil || !w.options.Hidden {
		t.Error("Show must do nothing before the platform app exists")
	}
}

func TestHeadlessWindowHideThenShow(t *testing.T) {
	h := newWinHarness(t)
	w := NewWindow(WebviewWindowOptions{Name: "w", Hidden: true})

	// The first Show only runs the window: Hidden stays set and show is not sent.
	w.Show()
	assertCalls(t, h.rec.Take(), "window:w.run()")
	if !w.options.Hidden {
		t.Error("Hidden was cleared by the running Show")
	}
	w.Show()
	assertCalls(t, h.rec.Take(), "window:w.show()")
	if w.options.Hidden {
		t.Error("Hidden still set after showing a live window")
	}
}

func TestHeadlessWindowEventMapping(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})

	mapping := events.DefaultWindowEventMapping()
	if len(mapping) == 0 {
		t.Skip("no default mapping on this platform")
	}
	sources := make([]events.WindowEventType, 0, len(mapping))
	for source := range mapping {
		sources = append(sources, source)
	}
	slices.Sort(sources)
	for _, source := range sources {
		// A source mapped to WindowClosing only emits the common event here;
		// nothing handles it, so the window stays open.
		h.expectEmit(w.ID(), mapping[source], func() { w.HandleWindowEvent(uint(source)) })
	}
	if w.isDestroyed() {
		t.Error("mapping an event must not close the window by itself")
	}
}

func TestHeadlessWindowCustomEventMapping(t *testing.T) {
	h := newWinHarness(t)
	custom := map[events.WindowEventType]events.WindowEventType{
		events.Common.WindowShow: events.Common.WindowHide,
	}
	w := h.window(WebviewWindowOptions{
		Name:    "w",
		Mac:     MacWindow{EventMapping: custom},
		Windows: WindowsWindow{EventMapping: custom},
	})

	listeners := len(w.eventListeners[uint(events.Common.WindowShow)])
	switch runtime.GOOS {
	case "darwin", "windows":
		if listeners != 1 {
			t.Fatalf("custom mapping not installed: %d listeners", listeners)
		}
		h.expectEmit(w.ID(), events.Common.WindowHide, func() { w.HandleWindowEvent(uint(events.Common.WindowShow)) })
	default:
		// Other platforms have no EventMapping option and use the defaults.
		if listeners != 0 {
			t.Fatalf("custom mapping unexpectedly installed: %d listeners", listeners)
		}
	}
}

func TestHeadlessWindowHooksAndListeners(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})

	var mu sync.Mutex
	var order []string
	note := func(s string) {
		mu.Lock()
		defer mu.Unlock()
		order = append(order, s)
	}
	take := func() []string {
		mu.Lock()
		defer mu.Unlock()
		out := order
		order = nil
		return out
	}

	heard := make(chan *WindowEvent, 4)
	event := events.Common.WindowFocus
	removeFirst := w.RegisterHook(event, func(*WindowEvent) { note("hook1") })
	removeSecond := w.RegisterHook(event, func(*WindowEvent) { note("hook2") })
	removeListener := w.OnWindowEvent(event, func(e *WindowEvent) { heard <- e })
	// Hooks do not ask the platform to watch the event; listeners do.
	assertCalls(t, h.rec.Take(), "window:w.on(1035)")

	w.HandleWindowEvent(uint(event))
	got := receive(t, heard, "listener")
	if got.Context() != nil {
		t.Error("window events raised by HandleWindowEvent have no context")
	}
	if got.IsCancelled() {
		t.Error("event unexpectedly cancelled")
	}
	note("end")
	if o := take(); !slices.Equal(o, []string{"hook1", "hook2", "end"}) {
		t.Errorf("hook order = %v", o)
	}
	// The event is also forwarded to the page, queued until the runtime loads.
	h.snapshot("window/hooks_dispatched_js", pendingJSOf(w))

	// A cancelling hook stops later hooks, listeners and the page dispatch.
	removeSecond()
	w.RegisterHook(event, func(e *WindowEvent) { note("cancel"); e.Cancel() })
	w.RegisterHook(event, func(*WindowEvent) { note("never") })
	before := len(pendingJSOf(w))
	w.HandleWindowEvent(uint(event))
	if o := take(); !slices.Equal(o, []string{"hook1", "cancel"}) {
		t.Errorf("hook order with cancel = %v", o)
	}
	if len(pendingJSOf(w)) != before {
		t.Error("cancelled event reached the page")
	}
	select {
	case <-heard:
		t.Error("listener ran for a cancelled event")
	default:
	}

	removeFirst()
	removeListener()
	removeListener() // removing twice is harmless
	if n := len(w.eventListeners[uint(event)]); n != 0 {
		t.Errorf("%d listeners left", n)
	}
	if n := len(w.eventHooks[uint(event)]); n != 2 {
		t.Errorf("%d hooks left, want the two added later", n)
	}
}

func TestHeadlessWindowListenerPanicIsRecovered(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})
	w.OnWindowEvent(events.Common.WindowFocus, func(*WindowEvent) { panic("boom") })
	w.HandleWindowEvent(uint(events.Common.WindowFocus))

	var panics []string
	eventually(t, "the panic handler", func() bool {
		panics = append(panics, h.log.Panics()...)
		return len(panics) > 0
	})
	if !slices.Equal(panics, []string{"boom"}) {
		t.Errorf("panics = %v", panics)
	}
}

// pumpClose runs the whole close flow: Close emits WindowClosing, which is then
// handled the way the application's event loop would.
func pumpClose(h *winHarness, w *WebviewWindow) {
	h.t.Helper()
	h.expectEmit(w.ID(), events.Common.WindowClosing, w.Close)
	h.app.handleWindowEvent(&windowEvent{WindowID: w.ID(), EventID: uint(events.Common.WindowClosing)})
}

func TestHeadlessWindowClose(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})

	pumpClose(h, w)
	eventually(t, "the window to be removed", func() bool {
		_, found := h.app.Window.GetByID(w.ID())
		return !found
	})
	assertCalls(t, h.rec.Take(), "window:w.close()")
	if !w.isDestroyed() || !w.shouldUnconditionallyClose() {
		t.Error("window not marked destroyed")
	}

	// Closing again, and later events for the removed window, do nothing.
	w.Close()
	w.closeNow()
	h.app.handleWindowEvent(&windowEvent{WindowID: w.ID(), EventID: uint(events.Common.WindowClosing)})
	assertCalls(t, h.rec.Take())
}

func TestHeadlessWindowCloseCancelledByHook(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})
	w.RegisterHook(events.Common.WindowClosing, func(e *WindowEvent) { e.Cancel() })

	pumpClose(h, w)
	if _, found := h.app.Window.GetByID(w.ID()); !found || w.isDestroyed() || w.shouldUnconditionallyClose() {
		t.Error("a cancelled close must leave the window alone")
	}
	assertCalls(t, h.rec.Take())
}

func TestHeadlessWindowCloseNowBeforeRun(t *testing.T) {
	h := newWinHarness(t)
	w := NewWindow(WebviewWindowOptions{Name: "w"})
	h.app.Window.Add(w)

	w.closeNow()
	if _, found := h.app.Window.GetByID(w.ID()); found || !w.isDestroyed() {
		t.Error("a window without a native window is still removed")
	}
	assertCalls(t, h.rec.Take())
}

func TestHeadlessWindowDestroyRunsCancellers(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})

	id := uint(events.Common.ThemeChanged)
	w.onApplicationEvent(events.Common.ThemeChanged, func(*ApplicationEvent) {})
	eventually(t, "the platform to be asked for the event", func() bool {
		return slices.Contains(h.rec.Calls(), "app.on(1027)")
	})
	h.rec.Take()
	listeners := func() int {
		h.app.applicationEventListenersLock.RLock()
		defer h.app.applicationEventListenersLock.RUnlock()
		return len(h.app.applicationEventListeners[id])
	}

	// Closing does not run the cancellers: the application listener stays.
	w.closeNow()
	if listeners() != 1 {
		t.Errorf("listeners after close = %d, want 1", listeners())
	}
	assertCalls(t, h.rec.Take(), "window:w.close()")

	// destroy() is a no-op once the window is marked destroyed.
	w.destroy()
	assertCalls(t, h.rec.Take())

	other := h.window(WebviewWindowOptions{Name: "other"})
	other.addCancellationFunction(func() { h.rec.record("canceller", "run") })
	other.destroy()
	assertCalls(t, h.rec.Take(), "canceller.run()", "window:other.destroy()")
	// destroy() itself does not mark the window destroyed or remove it.
	if other.isDestroyed() {
		t.Error("destroy() marked the window destroyed")
	}
}

func TestHeadlessWindowHideOnEscapeAndKeyBindingOptions(t *testing.T) {
	h := newWinHarness(t)
	called := make(chan Window, 1)
	w := h.window(WebviewWindowOptions{
		Name:         "w",
		HideOnEscape: true,
		KeyBindings: map[string]func(Window){
			"Shift+Ctrl+K": func(window Window) { called <- window },
			"nope+nope":    func(Window) {},
		},
	})

	keys := make([]string, 0, len(w.keyBindings))
	for key := range w.keyBindings {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	errs := h.log.Errors()
	if len(errs) != 1 || !strings.HasPrefix(errs[0], "invalid keybinding: ") {
		t.Errorf("errors = %q", errs)
	}
	if len(keys) != 2 || !slices.Contains(keys, canonicalKey(t, "escape")) {
		t.Fatalf("key bindings = %v", keys)
	}
	if runtime.GOOS == "linux" && !slices.Equal(keys, []string{"Ctrl+Shift+K", "ESCAPE"}) {
		t.Errorf("accelerators were not normalised: %v", keys)
	}

	for _, key := range keys {
		if !w.processKeyBinding(key) {
			t.Errorf("%q not handled", key)
		}
	}
	if receive(t, called, "key binding") != Window(w) {
		t.Error("key binding got another window")
	}
	eventually(t, "escape to hide the window", func() bool {
		return slices.Contains(h.rec.Calls(), "window:w.hide()")
	})
}

func TestHeadlessWindowHideOnFocusLost(t *testing.T) {
	previous := shouldSkipHideOnFocusLost
	defer func() { shouldSkipHideOnFocusLost = previous }()

	for _, skip := range []bool{false, true} {
		shouldSkipHideOnFocusLost = func() bool { return skip }
		h := newWinHarness(t)
		w := h.window(WebviewWindowOptions{Name: "w", HideOnFocusLost: true})

		// Only Linux consults the focus-follows-mouse check.
		want := 1
		if skip && runtime.GOOS == "linux" {
			want = 0
		}
		if got := len(w.eventListeners[uint(events.Common.WindowLostFocus)]); got != want {
			t.Fatalf("skip=%v: %d listeners, want %d", skip, got, want)
		}
		if want == 1 {
			w.HandleWindowEvent(uint(events.Common.WindowLostFocus))
			eventually(t, "the window to hide", func() bool {
				return slices.Contains(h.rec.Calls(), "window:w.hide()")
			})
		}
	}
}

func TestHeadlessWindowSetMenu(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})
	menu := NewMenu()
	menu.Add("Item")

	windowMenu := func() *Menu {
		if runtime.GOOS == "windows" {
			return w.options.Windows.Menu
		}
		return w.options.Linux.Menu
	}

	w.SetMenu(menu)
	if runtime.GOOS == "darwin" {
		assertCalls(t, h.rec.Take())
		w.SetMenu(nil)
		if w.menuRemoved {
			t.Error("SetMenu must do nothing on macOS")
		}
		return
	}
	calls := h.rec.Take()
	if len(calls) != 1 || !strings.HasPrefix(calls[0], `window:w.setMenu([{"label":"Item"`) {
		t.Errorf("calls = %q", calls)
	}
	if windowMenu() != menu || w.menuRemoved {
		t.Error("menu not recorded")
	}
	w.SetMenu(nil)
	assertCalls(t, h.rec.Take(), "window:w.setMenu(null)")
	if windowMenu() != nil || !w.menuRemoved {
		t.Error("menu removal not recorded")
	}

	unrun := NewWindow(WebviewWindowOptions{Name: "u"})
	unrun.SetMenu(nil)
	assertCalls(t, h.rec.Take())
	if !unrun.menuRemoved {
		t.Error("menuRemoved not set before run")
	}
}

func TestHeadlessWindowSizeConstraintRoundTrip(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{
		Name: "w", Width: 400, Height: 300,
		MinWidth: 100, MinHeight: 50, MaxWidth: 1000, MaxHeight: 800,
	})
	step := func(name string, f func()) map[string]any {
		f()
		return map[string]any{
			"step":  name,
			"calls": h.rec.Take(),
			"min":   []int{w.options.MinWidth, w.options.MinHeight},
			"max":   []int{w.options.MaxWidth, w.options.MaxHeight},
			"saved": w.constraintsSaved,
		}
	}
	h.snapshot("window/size_constraints_round_trip", []any{
		step("maximise", func() { w.Maximise() }),
		step("set min while maximised", func() { w.SetMinSize(200, 150) }),
		step("fullscreen while maximised", func() { w.Fullscreen() }),
		step("disable again", w.DisableSizeConstraints),
		step("unfullscreen", w.UnFullscreen),
		step("unmaximise", w.UnMaximise),
		step("disable", w.DisableSizeConstraints),
		step("set max while disabled", func() { w.SetMaxSize(900, 700) }),
		step("enable", w.EnableSizeConstraints),
		step("enable without saved values", w.EnableSizeConstraints),
		step("clear min", func() { w.SetMinSize(0, 0) }),
		step("clear max", func() { w.SetMaxSize(0, 0) }),
		step("disable with none", w.DisableSizeConstraints),
		step("enable with none", w.EnableSizeConstraints),
	})
}

func TestHeadlessWindowStartStateBeforeRun(t *testing.T) {
	newWinHarness(t)
	w := NewWindow(WebviewWindowOptions{Name: "w"})
	w.Maximise()
	w.Fullscreen()
	w.Minimise()
	if w.options.StartState != WindowStateMinimised {
		t.Errorf("last call should win, got %d", w.options.StartState)
	}
	// There is no way back to normal before the window runs.
	w.UnMinimise()
	w.Restore()
	if w.options.StartState != WindowStateMinimised {
		t.Errorf("start state = %d", w.options.StartState)
	}
}

func TestHeadlessWindowRelativeURL(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})
	w.SetURL("/page?x=1")
	if !strings.HasSuffix(w.options.URL, "/page?x=1") || !strings.Contains(w.options.URL, "localhost") {
		t.Errorf("URL = %q", w.options.URL)
	}
	calls := h.rec.Take()
	if len(calls) != 1 || !strings.HasSuffix(calls[0], `/page?x=1")`) {
		t.Errorf("calls = %q", calls)
	}
	// A URL that cannot be parsed is replaced by the empty string.
	w.SetURL("http://[::1")
	if w.options.URL != "" {
		t.Errorf("URL after a parse error = %q", w.options.URL)
	}
}

func TestHeadlessWindowEmitAndLog(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})

	heard := make(chan *CustomEvent, 4)
	off := h.app.Event.On("headless-window:emit", func(e *CustomEvent) { heard <- e })
	defer off()

	type seen struct {
		Data   any    `json:"data"`
		Sender string `json:"sender"`
	}
	var got []seen
	for _, data := range [][]any{nil, {"one"}, {"one", 2}} {
		if w.EmitEvent("headless-window:emit", data...) {
			t.Error("event reported cancelled")
		}
		e := receive(t, heard, "custom event")
		got = append(got, seen{e.Data, e.Sender})
	}
	h.snapshot("window/emit_event", got)

	removeHook := h.app.customEventProcessor.RegisterHook("headless-window:emit", func(e *CustomEvent) { e.Cancel() })
	defer removeHook()
	if !w.EmitEvent("headless-window:emit") {
		t.Error("expected EmitEvent to report the cancellation")
	}

	w.Info("hello", "k", "v")
	var infos []string
	eventually(t, "the info log", func() bool {
		infos = append(infos, h.log.Infos()...)
		return slices.Contains(infos, "hello k=v sender=w")
	})

	w.Error("failed %d", 7)
	if errs := h.log.Errors(); !slices.Equal(errs, []string{"in window 'w': failed 7"}) {
		t.Errorf("errors = %q", errs)
	}
}

// Before the window runs, Size() is 0x0, so the constraint setters treat the
// configured size as below any minimum and overwrite it. SetSize goes through
// them whenever a minimum is set, so the requested size is lost.
func TestHeadlessWindowSizeSettersBeforeRunUseTheMinimum(t *testing.T) {
	newWinHarness(t)

	w := NewWindow(WebviewWindowOptions{Name: "w", Width: 800, Height: 600})
	w.SetMinSize(100, 50)
	if w.options.Width != 100 || w.options.Height != 50 {
		t.Errorf("after SetMinSize: %dx%d, want 100x50", w.options.Width, w.options.Height)
	}

	w.SetSize(500, 400)
	if w.options.Width != 100 || w.options.Height != 50 {
		t.Errorf("after SetSize(500, 400): %dx%d, want 100x50", w.options.Width, w.options.Height)
	}

	unconstrained := NewWindow(WebviewWindowOptions{Name: "u"})
	unconstrained.SetSize(500, 400)
	if unconstrained.options.Width != 500 || unconstrained.options.Height != 400 {
		t.Errorf("unconstrained: %dx%d", unconstrained.options.Width, unconstrained.options.Height)
	}
}

// closingApp has a window close while a call for it waits for the main thread.
type closingApp struct {
	*mockPlatformApp
	window *WebviewWindow
}

func (a *closingApp) dispatchOnMainThread(id uint) {
	a.window.destroyedLock.Lock()
	a.window.destroyed = true
	a.window.destroyedLock.Unlock()
	a.mockPlatformApp.dispatchOnMainThread(id)
}

// A call that arrives after its window has closed must not touch the native window: that is gone.
func TestHeadlessWindowClosesWhileACallWaits(t *testing.T) {
	h := newWinHarness(t)
	for name, call := range map[string]func(*WebviewWindow){
		"SetSize":    func(w *WebviewWindow) { w.SetSize(300, 200) },
		"SetMinSize": func(w *WebviewWindow) { w.SetMinSize(300, 200) },
		"SetMaxSize": func(w *WebviewWindow) { w.SetMaxSize(300, 200) },
		"IsFullscreen": func(w *WebviewWindow) {
			if w.IsFullscreen() { // the native window would say so
				t.Error("a closed window is fullscreen")
			}
		},
	} {
		w := h.window(WebviewWindowOptions{Name: name})
		if name == "IsFullscreen" {
			w.Fullscreen()
		}
		h.rec.Take()
		h.app.impl = &closingApp{h.plat, w}
		call(w)
		h.app.impl = h.plat
		assertCalls(t, h.rec.Take())
	}
}

// The updater brings its window to the front, and hears if the user has closed it, also
// when that happens while the call waits.
func TestHeadlessUpdaterWindowComesToTheFront(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})
	w.Minimise()
	h.rec.Take()
	handle := w.AsUpdaterWindow().(*updaterWindowHandle)
	if !handle.BringToFront() {
		t.Error("an open window counts as closed")
	}
	assertCalls(t, h.rec.Take(), "window:w.unminimise()", "window:w.show()", "window:w.focus()")

	h.app.impl = &closingApp{h.plat, w}
	if handle.BringToFront() {
		t.Error("a closed window counts as open")
	}
	h.app.impl = h.plat
	assertCalls(t, h.rec.Take())
}
