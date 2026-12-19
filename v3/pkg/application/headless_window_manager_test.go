//go:build !ios && !android

package application

// WindowManager, the notch window handle and event contexts.

import (
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/events"
)

func windowNames(windows []Window) []string {
	names := []string{}
	for _, w := range windows {
		names = append(names, w.Name())
	}
	slices.Sort(names)
	return names
}

func TestHeadlessWindowManager(t *testing.T) {
	h := newWinHarness(t)
	wm := h.app.Window

	var created []string
	wm.OnCreate(func(w Window) {
		lockFree := h.app.windowsLock.TryLock()
		if lockFree {
			h.app.windowsLock.Unlock()
		}
		_, impl := w.(*WebviewWindow)
		hasImpl := impl && w.(*WebviewWindow).impl != nil
		entry := w.Name()
		if !lockFree {
			entry += " (under the window lock)"
		}
		if hasImpl {
			entry += " (already run)"
		}
		created = append(created, entry)
	})

	first := wm.New()
	second := wm.NewWithOptions(WebviewWindowOptions{Name: "dup"})
	third := wm.NewWithOptions(WebviewWindowOptions{Name: "dup"})
	manual := NewWindow(WebviewWindowOptions{Name: "manual"})
	wm.Add(manual)
	internal := NewWindow(WebviewWindowOptions{Name: "internal"})
	wm.add(internal)
	h.snapshot("window/manager_created", map[string]any{
		"callbacks": created,
		"all":       windowNames(wm.GetAll()),
		"calls":     h.rec.Take(),
	})

	if w, ok := wm.GetByName("window-1"); !ok || w != Window(first) {
		t.Error("GetByName(window-1)")
	}
	if w, ok := wm.Get("dup"); !ok || (w != Window(second) && w != Window(third)) {
		t.Error("Get(dup) must return one of the duplicates")
	}
	if w, ok := wm.GetByName("missing"); ok || w != nil {
		t.Error("GetByName(missing)")
	}
	if w, ok := wm.GetByID(third.ID()); !ok || w != Window(third) {
		t.Error("GetByID")
	}
	if _, ok := wm.GetByID(99); ok {
		t.Error("GetByID(99)")
	}

	h.plat.CurrentWindow = second.ID()
	if wm.Current() != Window(second) {
		t.Error("Current")
	}
	h.plat.CurrentWindow = 99
	if wm.Current() != nil {
		t.Error("Current for an unknown id")
	}
	h.app.impl = nil
	if wm.Current() != nil {
		t.Error("Current without a platform app")
	}
	h.app.impl = h.plat

	if wm.RemoveByName("missing") {
		t.Error("RemoveByName(missing)")
	}
	if !wm.RemoveByName("manual") {
		t.Error("RemoveByName(manual)")
	}
	wm.Remove(first.ID())
	wm.remove(internal.ID())
	wm.Remove(99)
	if got := windowNames(wm.GetAll()); !slices.Equal(got, []string{"dup", "dup"}) {
		t.Errorf("remaining = %v", got)
	}
}

func TestHeadlessWindowCreatedBeforeAppRun(t *testing.T) {
	h := newWinHarness(t)
	h.app.running = false
	defer func() { h.app.running = true }()

	w := h.app.Window.NewWithOptions(WebviewWindowOptions{Name: "early"})
	if w.impl != nil || len(h.app.pendingRun) != 1 || h.app.pendingRun[0] != runnable(w) {
		t.Fatal("window was not deferred to App.Run")
	}
	if _, ok := h.app.Window.GetByName("early"); !ok {
		t.Error("deferred window must already be registered")
	}
	assertCalls(t, h.rec.Take())
}

func TestHeadlessWindowNotchHandle(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "notch", Hidden: true})
	notch := &NotchWindow{window: w}

	if notch.Visibility() {
		t.Error("hidden window reported visible")
	}
	if notch.Show() != notch || !notch.Visibility() {
		t.Error("Show")
	}
	if notch.Hide() != notch || notch.Visibility() {
		t.Error("Hide")
	}
	h.rec.Take()
	h.expectEmit(w.ID(), events.Common.WindowClosing, notch.Close)

	for name, empty := range map[string]*NotchWindow{"nil": nil, "zero": {}} {
		if empty.Show() != empty || empty.Hide() != empty || empty.Visibility() {
			t.Errorf("%s handle is not inert", name)
		}
		empty.Close()
	}
}

func TestHeadlessWindowNewNotchWindow(t *testing.T) {
	h := newWinHarness(t)
	notch := h.app.Window.NewNotchWindow(NotchWindowOptions{
		Animated:      true,
		Screen:        &Screen{ID: "s"},
		WindowOptions: WebviewWindowOptions{Name: "n"},
	})
	if !notchWindowsSupported {
		if notch.window != nil || len(h.app.Window.GetAll()) != 0 {
			t.Error("unsupported platforms must not create a window")
		}
		assertCalls(t, h.rec.Take())
		return
	}
	want := notchWindowConfig{
		contentWidth: defaultNotchWindowWidth, contentHeight: defaultNotchWindowHeight,
		animated: true, animationSpeed: defaultNotchWindowAnimationSpeed, screenID: "s",
	}
	if notch.window == nil || *notch.window.notchWindow != want {
		t.Error("notch window not configured")
	}
	assertCalls(t, h.rec.Take(), "window:n.run()")
}

func TestHeadlessWindowEventContext(t *testing.T) {
	ctx := newWindowEventContext()
	if ctx.DroppedFiles() != nil || ctx.DropTargetDetails() != nil {
		t.Error("new context is not empty")
	}
	ctx.setCoordinates(1, 2)
	if ctx.data["x"] != 1 || ctx.data["y"] != 2 {
		t.Errorf("coordinates = %v", ctx.data)
	}
	ctx.setDropTargetDetails(nil)
	if ctx.DropTargetDetails() != nil {
		t.Error("nil details")
	}
	ctx.data[droppedFiles] = 1
	ctx.data[dropTargetDetailsKey] = 1
	if ctx.DroppedFiles() != nil || ctx.DropTargetDetails() != nil {
		t.Error("values of the wrong type must be ignored")
	}

	// The methods have value receivers, so a context without a map cannot keep
	// anything written to it.
	var zero WindowEventContext
	zero.setDroppedFiles([]string{"a"})
	zero.setCoordinates(1, 2)
	zero.setDropTargetDetails(&DropTargetDetails{})
	if zero.data != nil || zero.DroppedFiles() != nil || zero.DropTargetDetails() != nil {
		t.Error("zero context unexpectedly stored a value")
	}
}

func TestHeadlessWindowApplicationEventContext(t *testing.T) {
	ctx := newApplicationEventContext()
	read := func() map[string]any {
		return map[string]any{
			"openedFiles": ctx.OpenedFiles(), "filename": ctx.Filename(), "url": ctx.URL(),
			"dark": ctx.IsDarkMode(), "visible": ctx.HasVisibleWindows(),
		}
	}
	empty := read()
	ctx.setOpenedFiles([]string{"a"})
	ctx.setOpenedWithFile("f")
	ctx.setURL("u")
	ctx.setIsDarkMode(true)
	ctx.Data()["hasVisibleWindows"] = true
	set := read()
	ctx.setData(map[string]any{
		CONTEXT_OPENED_FILES: 1, CONTEXT_FILENAME: 1, CONTEXT_URL: 1,
		"isDarkMode": "yes", "hasVisibleWindows": "yes",
	})
	wrong := read()
	assertSnapshot(t, "window/application_event_context", map[string]any{
		"empty": empty, "set": set, "wrongTypes": wrong,
	})
}
