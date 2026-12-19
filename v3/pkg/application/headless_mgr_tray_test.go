//go:build !ios && !android

package application

import (
	"errors"
	"runtime"
	"testing"
	"time"
)

func mgrTray(t *testing.T, tray *SystemTray) *mockSystemTray {
	t.Helper()
	m, ok := tray.impl.(*mockSystemTray)
	if !ok {
		t.Fatalf("tray is not backed by the mock: %T", tray.impl)
	}
	return m
}

func TestHeadlessMgrSystemTrayLifecycle(t *testing.T) {
	h := newHarness(t)
	menu := NewMenu()
	menu.Add("Quit")

	// Configure a tray before the application runs.
	h.app.running = false
	tray := h.app.SystemTray.New()
	tray.SetIcon([]byte{1}).SetDarkModeIcon([]byte{1, 2}).SetMenu(menu).
		SetIconPosition(NSImageOnly).SetTemplateIcon([]byte{1, 2, 3}).
		OnDoubleClick(func() {}).OnRightDoubleClick(func() {}).
		OnMouseEnter(func() {}).OnMouseLeave(func() {}).
		WindowOffset(7).WindowDebounce(time.Second)
	tray.SetLabel("label")
	tray.SetTooltip("tooltip")
	tray.Show()
	tray.Hide()
	tray.OpenMenu()
	tray.Run() // ignored while not running
	err := tray.PositionWindow(nil, 0)
	tray.destroy()

	stored := map[string]any{
		"icon": len(tray.icon), "darkModeIcon": len(tray.darkModeIcon), "iconPosition": tray.iconPosition,
		"template": tray.isTemplateIcon, "label": tray.Label(), "offset": tray.attachedWindow.Offset,
		"debounceMs": tray.attachedWindow.Debounce.Milliseconds(), "hasMenu": tray.menu == menu,
		"positionError": err.Error(), "pending": len(h.app.pendingRun),
		"handlers": []bool{tray.doubleClickHandler != nil, tray.rightDoubleClickHandler != nil,
			tray.mouseEnterHandler != nil, tray.mouseLeaveHandler != nil},
	}
	beforeRun := h.rec.Take()

	h.app.running = true
	tray.Run()
	tray.SetIcon([]byte{1}).SetDarkModeIcon([]byte{1, 2}).SetMenu(menu).
		SetIconPosition(NSImageRight).SetTemplateIcon([]byte{1, 2, 3})
	tray.SetLabel("label2")
	tray.SetTooltip("tooltip2")
	tray.Show()
	tray.Hide()
	tray.OpenMenu()
	tray.ShowMenu()
	tray.SetMenu(nil)
	tray.OpenMenu()
	tray.defaultClickHandler() // no window: opens the menu, of which there is none

	// Once running, icons go straight to the platform and are not stored.
	stored["iconPositionAfterRun"] = tray.iconPosition

	mgrTray(t, tray).Err = errors.New("nope")
	stored["positionFailure"] = tray.PositionWindow(&WebviewWindow{options: WebviewWindowOptions{Name: "w"}}, 3).Error()

	_, registered := h.app.systemTrays[tray.id]
	tray.Destroy()
	_, stillRegistered := h.app.systemTrays[tray.id]
	stored["registered"] = []bool{registered, stillRegistered}

	h.snapshot("manager/system_tray_lifecycle", map[string]any{
		"beforeRun": beforeRun,
		"calls":     h.rec.Calls(),
		"state":     stored,
	})
}

func TestHeadlessMgrSystemTrayCreatedWhileRunning(t *testing.T) {
	h := newHarness(t)
	first := h.app.SystemTray.New()
	second := h.app.SystemTray.New()
	if first.id != 1 || second.id != 2 || first.impl == nil {
		t.Fatalf("ids %d %d impl %v", first.id, second.id, first.impl)
	}
	// Smart defaults are applied by Run, which New has already called, so a
	// menu or window attached afterwards gets no default handlers.
	menu := NewMenu()
	menu.Add("x")
	w := h.window(WebviewWindowOptions{Name: "main"})
	first.SetMenu(menu).AttachWindow(w)
	if first.clickHandler != nil || first.rightClickHandler != nil {
		t.Error("late attachments now receive default handlers")
	}
}

func TestHeadlessMgrSystemTrayAttachedWindow(t *testing.T) {
	h := newHarness(t)
	w := h.window(WebviewWindowOptions{Name: "main", Hidden: true})
	tray := h.app.SystemTray.New()
	h.rec.Take()

	// Without a window these do nothing.
	tray.ToggleWindow()
	tray.ShowWindow()
	tray.HideWindow()
	if calls := h.rec.Calls(); len(calls) != 0 {
		t.Fatalf("calls without a window: %v", calls)
	}

	tray.AttachWindow(w).WindowOffset(5)
	steps := map[string]any{}
	step := func(name string, fn func()) {
		fn()
		steps[name] = h.rec.Take()
	}
	step("01 toggle shows", tray.ToggleWindow)
	step("02 toggle hides", tray.ToggleWindow)
	step("03 default click shows", tray.defaultClickHandler)
	step("04 default click hides", tray.defaultClickHandler)
	step("05 show", tray.ShowWindow)
	step("06 hide", tray.HideWindow)
	h.snapshot("manager/system_tray_attached_window", steps)

	// Windows alone ignores the click that closed the window.
	tray.attachedWindow.justClosed = true
	for name, click := range map[string]func(){"toggle": tray.ToggleWindow, "default": tray.defaultClickHandler} {
		before := h.mock(w).Snapshot().Visible
		click()
		changed := h.mock(w).Snapshot().Visible != before
		if changed == (runtime.GOOS == "windows") {
			t.Errorf("%s: visibility changed = %v after justClosed", name, changed)
		}
	}
}

func TestHeadlessMgrStripANSI(t *testing.T) {
	results := map[string][]SystemTrayLabelPart{}
	for _, input := range []string{"", "plain", "\x1b[31mred\x1b[0m!", "a\x1b[unterminated", "tail\x1b"} {
		parts, err := SystemTrayLabelParser(input)
		if err != nil {
			t.Fatal(err)
		}
		results[input] = parts
	}
	assertSnapshot(t, "manager/strip_ansi", results)
}
