//go:build !ios && !android

package application

// Messages from the frontend, drag and drop, key bindings, context menus and
// the event queue.

import (
	"errors"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/events"
)

func TestHeadlessWindowHandleMessage(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})
	m := h.mock(w)

	type step struct {
		Message string   `json:"message"`
		Case    string   `json:"case,omitempty"`
		Calls   []string `json:"calls"`
		Errors  []string `json:"errors"`
	}
	var steps []step
	send := func(label, message string) {
		w.HandleMessage(message)
		errs := h.log.Errors()
		for i := range errs {
			// Keep our wording, not the Go toolchain's JSON error text.
			if head, _, found := strings.Cut(errs[i], "non-client regions: "); found {
				errs[i] = head + "non-client regions: <json error>"
			}
		}
		steps = append(steps, step{message, label, h.rec.Take(), errs})
	}

	send("", "wails:drag")
	m.DragErr = errors.New("drag refused")
	send("platform error", "wails:drag")
	send("", "wails:resize:n-resize")
	send("empty border", "wails:resize:")
	send("too many parts", "wails:resize:a:b")
	m.ResizeErr = errors.New("resize refused")
	send("platform error", "wails:resize:e-resize")
	m.State.Fullscreen = true
	send("fullscreen", "wails:drag")
	send("fullscreen", "wails:drag:doubleclick")
	send("fullscreen", "wails:resize:n-resize")
	send("fullscreen, too many parts", "wails:resize:a:b")
	m.State.Fullscreen = false
	send("", `wails:non-client-region:{"version":1,"regions":[`+
		`{"kind":"Caption","left":0,"top":0,"right":10,"bottom":10},`+
		`{"kind":"minimize","left":10,"top":0,"right":20,"bottom":10},`+
		`{"kind":"maximize","left":20,"top":0,"right":30,"bottom":10},`+
		`{"kind":"CLOSE","left":30,"top":0,"right":40,"bottom":10},`+
		`{"kind":"caption","left":5,"top":0,"right":5,"bottom":10},`+
		`{"kind":"caption","left":0,"top":10,"right":5,"bottom":10},`+
		`{"kind":"menu","left":0,"top":0,"right":1,"bottom":1},`+
		`{"left":0,"top":0,"right":1,"bottom":1}]}`)
	send("no regions", `wails:non-client-region:{}`)
	send("bad json", "wails:non-client-region:{")
	send("event emit not allowed", "wails:event:emit:hello")
	send("unknown", "something else")
	w.notchWindow = &notchWindowConfig{}
	send("notch window", "wails:drag")
	send("notch window", "wails:drag:doubleclick")
	w.notchWindow = nil
	w.markAsDestroyed()
	send("destroyed", "wails:drag")
	send("destroyed", "wails:resize:n-resize")

	h.snapshot("window/handle_message", steps)
}

func TestHeadlessWindowNonClientRegionsBeforeRun(t *testing.T) {
	h := newWinHarness(t)
	w := NewWindow(WebviewWindowOptions{Name: "w"})

	// There is no nil check: the dereference panics on the main thread and is
	// recovered there.
	w.HandleMessage(`wails:non-client-region:{"regions":[]}`)
	panics := h.log.Panics()
	if len(panics) != 1 || !strings.Contains(panics[0], "nil pointer dereference") {
		t.Errorf("panics = %q", panics)
	}
}

func TestHeadlessWindowRuntimeReady(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w", DisableResize: true})
	w.ExecJS("first()")
	w.ExecJS("second()")
	assertCalls(t, h.rec.Take())

	w.HandleMessage("wails:runtime:ready")
	h.snapshot("window/runtime_ready", h.rec.Take())
	if len(pendingJSOf(w)) != 0 || !w.runtimeLoaded {
		t.Error("pending JavaScript not flushed")
	}
	w.ExecJS("third()")
	assertCalls(t, h.rec.Take(), `window:w.execJS("third()")`)

	h.expectEmit(w.ID(), events.Common.WindowRuntimeReady, func() { w.HandleMessage("wails:runtime:ready") })
}

func TestHeadlessWindowSimpleEventEmit(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w", AllowSimpleEventEmit: true})

	heard := make(chan *CustomEvent, 1)
	off := h.app.Event.On("headless-window:simple", func(e *CustomEvent) { heard <- e })
	defer off()

	w.HandleMessage("wails:event:emit:headless-window:simple")
	e := receive(t, heard, "custom event")
	if e.Name != "headless-window:simple" || e.Sender != "w" || e.Data != nil {
		t.Errorf("event = %+v", e)
	}

	w.HandleMessage("wails:event:emit:")
	if errs := h.log.Errors(); !slices.Equal(errs, []string{"in window 'w': empty event name in wails:event:emit"}) {
		t.Errorf("errors = %q", errs)
	}
}

func TestHeadlessWindowTitlebarDoubleClick(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("the outcome follows a macOS user preference")
	}
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})
	w.HandleMessage("wails:drag:doubleclick")
	assertCalls(t, h.rec.Take())
}

func TestHeadlessWindowMessageRouting(t *testing.T) {
	type raw struct {
		window, message, origin string
	}
	var raws []raw
	h := newWinHarness(t, func(o *Options) {
		o.RawMessageHandler = func(w Window, message string, origin *OriginInfo) {
			raws = append(raws, raw{w.Name(), message, origin.Origin})
		}
	})
	w := h.window(WebviewWindowOptions{Name: "w"})
	send := func(id uint, message string, child bool) {
		h.app.handleWindowMessage(&windowMessage{
			windowId: id, message: message, childFrame: child,
			originInfo: &OriginInfo{Origin: "o"},
		})
	}

	send(w.ID(), "wails:drag", false)
	assertCalls(t, h.rec.Take(), "window:w.startDrag()")
	send(w.ID(), "wails:drag", true)
	assertCalls(t, h.rec.Take())
	send(w.ID(), "custom", true)
	send(99, "custom", false)
	if !slices.Equal(raws, []raw{{"w", "custom", "o"}}) {
		t.Errorf("raw messages = %v", raws)
	}

	h.app.handleWindowKeyEvent(&windowKeyEvent{windowId: w.ID(), acceleratorString: "ctrl+a"})
	h.app.KeyBinding.handleWindowKeyEvent(&windowKeyEvent{windowId: w.ID(), acceleratorString: "f1"})
	assertCalls(t, h.rec.Take(), `window:w.handleKeyEvent("ctrl+a")`, `window:w.handleKeyEvent("f1")`)
	h.app.handleWindowKeyEvent(&windowKeyEvent{windowId: 99, acceleratorString: "f1"})
	assertCalls(t, h.rec.Take())

	if got := h.log.Warnings(); !slices.Equal(got, []string{"WebviewWindow #99 not found", "WebviewWindow #99 not found"}) {
		t.Errorf("warnings = %q", got)
	}
}

func TestHeadlessWindowFilesDropped(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})

	type drop struct {
		Listener string             `json:"listener"`
		Files    []string           `json:"files"`
		Target   *DropTargetDetails `json:"target"`
	}
	var drops []drop
	hookRan := false
	// Hooks and cancellation are not honoured on this path.
	w.RegisterHook(events.Common.WindowFilesDropped, func(e *WindowEvent) { hookRan = true; e.Cancel() })
	for _, name := range []string{"first", "second"} {
		w.OnWindowEvent(events.Common.WindowFilesDropped, func(e *WindowEvent) {
			drops = append(drops, drop{name, e.Context().DroppedFiles(), e.Context().DropTargetDetails()})
			e.Cancel()
		})
	}
	id := uint(events.Common.WindowFilesDropped)
	w.eventListeners[id] = append(w.eventListeners[id], nil)
	h.rec.Take()

	// Listeners run synchronously, in registration order.
	h.app.handleDragAndDropMessage(&dragAndDropMessage{windowId: w.ID(), filenames: []string{"/a", "/b"}})
	h.app.handleDragAndDropMessage(&dragAndDropMessage{
		windowId: w.ID(),
		DropTarget: &DropTargetDetails{
			X: 1, Y: 2, ElementID: "drop", ClassList: []string{"c"}, Attributes: map[string]string{"k": "v"},
		},
	})
	h.app.handleDragAndDropMessage(&dragAndDropMessage{windowId: 99})

	h.snapshot("window/files_dropped", drops)
	if hookRan {
		t.Error("hook ran for a native file drop")
	}
	assertCalls(t, h.rec.Take())
	if got := h.log.Warnings(); !slices.Equal(got, []string{"WebviewWindow #99 not found"}) {
		t.Errorf("warnings = %q", got)
	}
}

type dragOverWindow struct{ *MockWindow }

func (w dragOverWindow) execJSDragOver(x, y int) { w.rec.record(w.name, "execJSDragOver", x, y) }

func TestHeadlessWindowDragOverThrottle(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})
	setRuntimeLoaded(w, true)

	dragHover.lastSentX, dragHover.lastSentY = 500, 500
	w.HandleDragEnter() // resets the throttle
	points := [][2]int{{4, 4}, {5, 0}, {9, 4}, {9, 5}, {4, 5}, {0, 0}}
	for _, p := range points {
		w.HandleDragOver(p[0], p[1])
	}
	h.snapshot("window/drag_over", h.rec.Take())

	// A platform with its own allocation-free path gets that instead.
	w.impl = dragOverWindow{w.impl.(*MockWindow)}
	w.HandleDragOver(100, 200)
	assertCalls(t, h.rec.Take(), "window:w.execJSDragOver(100, 200)")

	// The throttle state is shared by all windows.
	other := h.window(WebviewWindowOptions{Name: "other"})
	setRuntimeLoaded(other, true)
	other.HandleDragOver(101, 201)
	assertCalls(t, h.rec.Take())
	dragHover.lastSentX, dragHover.lastSentY = 0, 0
}

func TestHeadlessWindowKeyBindingPrecedence(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})
	heard := make(chan string, 8)
	item := func(label, accel string) *MenuItem {
		i := NewMenuItem(label)
		i.SetAccelerator(accel)
		i.OnClick(func(*Context) { heard <- label })
		return i
	}
	menuItem := item("window menu", "f5")
	appItem := item("app menu", "f5")

	w.addMenuBinding(menuItem.accelerator, menuItem)
	if w.RegisterKeyBinding("F5", func(Window) { heard <- "window binding" }) != w {
		t.Error("RegisterKeyBinding must return the window")
	}
	key := canonicalKey(t, "f5")
	h.app.KeyBinding.Add(key, func(Window) { heard <- "app binding" })
	h.app.KeyBinding.addMenuBinding(appItem)

	var order []string
	press := func() {
		if !w.processKeyBinding(key) {
			order = append(order, "unhandled")
			return
		}
		order = append(order, receive(t, heard, "a key binding"))
	}
	press()
	w.removeMenuBinding(menuItem.accelerator)
	press()
	delete(w.keyBindings, key)
	press()
	h.app.KeyBinding.Remove(key)
	press()
	h.app.KeyBinding.addMenuBinding(appItem)
	press()
	// A window whose menu was removed ignores the application menu's items.
	h.app.applicationMenu = NewMenu()
	h.app.applicationMenu.items = []*MenuItem{appItem}
	w.menuRemoved = true
	press()
	h.snapshot("window/key_binding_precedence", order)

	// Window bindings are normalised on registration, application bindings are
	// stored verbatim, and neither lookup normalises the pressed key.
	w.RegisterKeyBinding("f6", func(Window) { heard <- "window f6" })
	h.app.KeyBinding.Add("f7", func(Window) { heard <- "app f7" })
	if canonicalKey(t, "f6") != "f6" && w.processKeyBinding("f6") {
		t.Error("window binding matched an unnormalised key")
	}
	if canonicalKey(t, "f7") != "f7" && w.processKeyBinding(canonicalKey(t, "f7")) {
		t.Error("verbatim application binding matched the normalised key")
	}

	w.RegisterKeyBinding("nope+nope", func(Window) {})
	if errs := h.log.Errors(); len(errs) != 1 || !strings.HasPrefix(errs[0], "invalid keybinding: ") {
		t.Errorf("errors = %q", errs)
	}
}

func TestHeadlessWindowRemoveMenuBindingsOf(t *testing.T) {
	newWinHarness(t)
	w := NewWindow(WebviewWindowOptions{Name: "w"})
	a := NewMenuItem("a")
	a.SetAccelerator("f1")
	b := NewMenuItem("b")
	b.SetAccelerator("f1")
	c := NewMenuItem("c")
	c.SetAccelerator("f2")
	w.addMenuBinding(a.accelerator, a)
	w.addMenuBinding(c.accelerator, c)

	w.removeMenuBindingsOf([]*MenuItem{NewMenuItem("no accelerator"), b})
	if w.menuBindings[canonicalKey(t, "f1")] != a {
		t.Error("another item's accelerator was removed")
	}
	w.removeMenuBindingsOf([]*MenuItem{a, c})
	if len(w.menuBindings) != 0 {
		t.Errorf("bindings left: %d", len(w.menuBindings))
	}
}

// Application key bindings run while processKeyBinding still holds the window's
// binding locks, so a callback that changes this window's bindings would
// deadlock. TryLock records that without deadlocking.
func TestHeadlessWindowKeyBindingLocksHeldDuringAppBinding(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})
	w.RegisterKeyBinding("f1", func(Window) {})

	var menuLockFree, keyLockFree bool
	h.app.KeyBinding.Add("f2", func(Window) {
		if menuLockFree = w.menuBindingsLock.TryLock(); menuLockFree {
			w.menuBindingsLock.Unlock()
		}
		if keyLockFree = w.keyBindingsLock.TryLock(); keyLockFree {
			w.keyBindingsLock.Unlock()
		}
	})
	if !w.processKeyBinding("f2") {
		t.Fatal("not handled")
	}
	if menuLockFree || keyLockFree {
		t.Errorf("locks free during the app binding: menu=%v key=%v", menuLockFree, keyLockFree)
	}
}

func TestHeadlessWindowOpenContextMenu(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})

	w.OpenContextMenu(&ContextMenuData{Id: "missing"})
	if errs := h.log.Errors(); !slices.Equal(errs, []string{"in window 'w': no context menu found for id: missing"}) {
		t.Errorf("errors = %q", errs)
	}

	menu := h.app.ContextMenu.New()
	item := menu.Add("Copy")
	h.app.ContextMenu.Add("ctx", menu)
	h.rec.Take()

	data := &ContextMenuData{Id: "ctx", X: 3, Y: 4, Data: "payload"}
	w.OpenContextMenu(data)
	h.snapshot("window/open_context_menu", h.rec.Take())
	if item.contextMenuData != data {
		t.Error("context data not set on the items")
	}

	// The data is still attached to the menu when there is no window to show it.
	unrun := NewWindow(WebviewWindowOptions{Name: "u"})
	other := &ContextMenuData{Id: "ctx"}
	unrun.OpenContextMenu(other)
	assertCalls(t, h.rec.Take())
	if item.contextMenuData != other {
		t.Error("context data not replaced")
	}
}

func TestHeadlessWindowAttachModal(t *testing.T) {
	h := newWinHarness(t)
	parent := h.window(WebviewWindowOptions{Name: "parent"})
	child := h.window(WebviewWindowOptions{Name: "child"})

	parent.AttachModal(child)
	assertCalls(t, h.rec.Take(), `window:parent.attachModal("child")`)
	parent.AttachModal(nil)
	parent.AttachModal((*WebviewWindow)(nil))
	assertCalls(t, h.rec.Take())
	parent.markAsDestroyed()
	parent.AttachModal(child)
	NewWindow(WebviewWindowOptions{Name: "u"}).AttachModal(child)
	assertCalls(t, h.rec.Take())
}

var payloadIDPattern = regexp.MustCompile(`/wails/eventpayload/[0-9a-f]{32}`)

func TestHeadlessWindowLargeEventPayload(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})
	setRuntimeLoaded(w, true)
	event := &CustomEvent{Name: "big", Data: strings.Repeat("x", maxInlineEventPayload)}
	parked := func() int {
		store := h.app.eventPayloads
		store.mu.Lock()
		defer store.mu.Unlock()
		return len(store.items)
	}

	w.DispatchWailsEvent(event)
	calls := h.rec.Take()
	if len(calls) != 1 {
		t.Fatalf("%d calls", len(calls))
	}
	h.snapshot("window/large_event_by_reference",
		payloadIDPattern.ReplaceAllString(calls[0], "/wails/eventpayload/ID"))
	if parked() != 1 {
		t.Errorf("parked = %d", parked())
	}

	// A closed queue reclaims the payload it just parked.
	w.closeEventQueue()
	w.DispatchWailsEvent(event)
	assertCalls(t, h.rec.Take())
	if parked() != 1 {
		t.Errorf("parked after a closed queue = %d", parked())
	}

	// A store that refuses falls back to inline delivery.
	other := h.window(WebviewWindowOptions{Name: "other"})
	setRuntimeLoaded(other, true)
	h.app.eventPayloads.close()
	other.DispatchWailsEvent(event)
	calls = h.rec.Take()
	if len(calls) != 1 || strings.Contains(calls[0], "eventpayload") || len(calls[0]) < maxInlineEventPayload {
		t.Errorf("expected one inline delivery, got %d calls", len(calls))
	}
}

// A page that reloads while the store is full must still free what the old page
// left behind, although no further payload can be parked.
func TestHeadlessWindowReloadFreesPayloadsWhenStoreIsFull(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})
	setRuntimeLoaded(w, true)
	store := h.app.eventPayloads
	if _, ok := store.put(w.ID(), make([]byte, eventPayloadStoreMaxBytes)); !ok {
		t.Fatal("could not fill the store")
	}
	other, _ := store.put(w.ID()+1, nil)

	w.HandleMessage("wails:runtime:ready")

	var path string
	for _, call := range h.rec.Take() {
		if found := payloadIDPattern.FindString(call); found != "" {
			path = found
		}
	}
	if path == "" {
		t.Fatal("the new page was not told to fetch anything")
	}
	if store.bytes != eventPayloadStoreMaxBytes {
		t.Error("payloads were freed before the page got to them")
	}
	if _, ok := store.take(strings.TrimPrefix(path, eventPayloadPath), w.ID()); !ok {
		t.Fatal("nothing parked at the path")
	}
	if store.bytes != 0 || store.hasParked(w.ID()) {
		t.Errorf("%d bytes still parked", store.bytes)
	}
	if _, ok := store.take(other, 0); !ok {
		t.Error("another window's payload was freed")
	}
}

func TestHeadlessWindowEventQueueStopsWhenDestroyed(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})
	setRuntimeLoaded(w, true)

	// A batch already taken off the queue is dropped once the window is gone.
	w.enqueueEventJS("warm()")
	h.rec.Take()
	w.eventQueue = []string{"a()", "b()"}
	w.destroyed = true
	w.drainEventQueue()
	assertCalls(t, h.rec.Take())
}
