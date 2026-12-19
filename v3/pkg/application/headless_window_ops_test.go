//go:build !ios && !android

package application

// Every WebviewWindow operation, run against a fresh window in three states:
// not yet run (no native implementation), live, and destroyed. The snapshots
// record what reaches the platform, what is returned and which options change.
//
// SetMenu and the titlebar double click depend on GOOS and are tested
// separately.

import (
	"errors"
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/events"
)

type windowOp struct {
	name string
	// live prepares a window that has been run, before the recording starts.
	// It is not applied to a window without a native implementation.
	live func(*WebviewWindow, *MockWindow)
	run  func(*WebviewWindow) any
}

type windowOutcome struct {
	Result    any            `json:"result,omitempty"`
	Calls     []string       `json:"calls,omitempty"`
	Options   map[string]any `json:"optionsChanged,omitempty"`
	PendingJS []string       `json:"pendingJS,omitempty"`
	Errors    []string       `json:"errors,omitempty"`
	Panics    []string       `json:"panics,omitempty"`
}

func observableOptions(w *WebviewWindow) map[string]any {
	o := w.options
	screen := ""
	if o.Screen != nil {
		screen = o.Screen.ID
	}
	return map[string]any{
		"Title": o.Title, "URL": o.URL, "HTML": o.HTML,
		"Width": o.Width, "Height": o.Height,
		"MinWidth": o.MinWidth, "MinHeight": o.MinHeight,
		"MaxWidth": o.MaxWidth, "MaxHeight": o.MaxHeight,
		"X": o.X, "Y": o.Y, "Zoom": o.Zoom,
		"AlwaysOnTop": o.AlwaysOnTop, "DisableResize": o.DisableResize,
		"Frameless": o.Frameless, "Hidden": o.Hidden,
		"StartState": o.StartState, "InitialPosition": o.InitialPosition,
		"Screen": screen, "BackgroundColour": o.BackgroundColour,
		"MinimiseButtonState": o.MinimiseButtonState, "MaximiseButtonState": o.MaximiseButtonState,
		"CloseButtonState": o.CloseButtonState, "FullscreenButtonState": o.FullscreenButtonState,
		"IgnoreMouseEvents": o.IgnoreMouseEvents, "ContentProtectionEnabled": o.ContentProtectionEnabled,
	}
}

// do wraps an operation that returns nothing.
func do(f func(w *WebviewWindow)) func(*WebviewWindow) any {
	return func(w *WebviewWindow) any {
		f(w)
		return nil
	}
}

// chain wraps a fluent setter and checks that it returns its receiver.
func chain(f func(w *WebviewWindow) Window) func(*WebviewWindow) any {
	return func(w *WebviewWindow) any {
		if got := f(w); got != Window(w) {
			return "did not return the receiver"
		}
		return nil
	}
}

func errString(err error) any {
	if err == nil {
		return nil
	}
	return err.Error()
}

func windowOps() []windowOp {
	maximised := func(_ *WebviewWindow, m *MockWindow) { m.State.Maximised = true }
	minimised := func(_ *WebviewWindow, m *MockWindow) { m.State.Minimised = true }
	fullscreen := func(_ *WebviewWindow, m *MockWindow) { m.State.Fullscreen = true }
	loaded := func(w *WebviewWindow, _ *MockWindow) { setRuntimeLoaded(w, true) }

	return []windowOp{
		// queries
		{name: "ID", run: func(w *WebviewWindow) any { return w.ID() }},
		{name: "Name", run: func(w *WebviewWindow) any { return w.Name() }},
		{name: "IsMinimised", live: minimised, run: func(w *WebviewWindow) any { return w.IsMinimised() }},
		{name: "IsMaximised", live: maximised, run: func(w *WebviewWindow) any { return w.IsMaximised() }},
		{name: "IsFullscreen", live: fullscreen, run: func(w *WebviewWindow) any { return w.IsFullscreen() }},
		{name: "IsVisible", run: func(w *WebviewWindow) any { return w.IsVisible() }},
		{name: "IsFocused", live: func(_ *WebviewWindow, m *MockWindow) { m.State.Focused = true }, run: func(w *WebviewWindow) any { return w.IsFocused() }},
		{name: "IsIgnoreMouseEvents", live: func(_ *WebviewWindow, m *MockWindow) { m.State.IgnoreMouseEvents = true }, run: func(w *WebviewWindow) any { return w.IsIgnoreMouseEvents() }},
		{name: "Resizable", run: func(w *WebviewWindow) any { return w.Resizable() }},
		{name: "Size", run: func(w *WebviewWindow) any { x, y := w.Size(); return []int{x, y} }},
		{name: "Width", run: func(w *WebviewWindow) any { return w.Width() }},
		{name: "Height", run: func(w *WebviewWindow) any { return w.Height() }},
		{name: "Position", run: func(w *WebviewWindow) any { x, y := w.Position(); return []int{x, y} }},
		{name: "RelativePosition", run: func(w *WebviewWindow) any { x, y := w.RelativePosition(); return []int{x, y} }},
		{name: "Bounds", run: func(w *WebviewWindow) any { return w.Bounds() }},
		{name: "PhysicalBounds", run: func(w *WebviewWindow) any { return w.PhysicalBounds() }},
		{name: "GetZoom", run: func(w *WebviewWindow) any { return w.GetZoom() }},
		{name: "GetBorderSizes", live: func(_ *WebviewWindow, m *MockWindow) { m.BorderSizes = &LRTB{Left: 1, Right: 2, Top: 3, Bottom: 4} }, run: func(w *WebviewWindow) any { return w.GetBorderSizes() }},
		{name: "GetScreen", run: func(w *WebviewWindow) any {
			screen, err := w.GetScreen()
			if screen == nil {
				return map[string]any{"screen": nil, "err": errString(err)}
			}
			return map[string]any{"screen": screen.ID, "err": errString(err)}
		}},
		{name: "GetScreen(error)", live: func(_ *WebviewWindow, m *MockWindow) { m.Screen, m.ScreenErr = nil, errors.New("no screen") }, run: func(w *WebviewWindow) any {
			_, err := w.GetScreen()
			return errString(err)
		}},
		{name: "NativeWindow", run: func(w *WebviewWindow) any { return w.NativeWindow() == nil }},
		{name: "shouldUnconditionallyClose", run: func(w *WebviewWindow) any { return w.shouldUnconditionallyClose() }},

		// setters
		{name: "SetTitle", run: chain(func(w *WebviewWindow) Window { return w.SetTitle("new") })},
		{name: "SetURL", run: chain(func(w *WebviewWindow) Window { return w.SetURL("https://example.com/page") })},
		{name: "SetHTML", run: chain(func(w *WebviewWindow) Window { return w.SetHTML("<p>hi</p>") })},
		{name: "SetZoom", run: chain(func(w *WebviewWindow) Window { return w.SetZoom(1.5) })},
		{name: "SetAlwaysOnTop", run: chain(func(w *WebviewWindow) Window { return w.SetAlwaysOnTop(true) })},
		{name: "SetResizable(false)", run: chain(func(w *WebviewWindow) Window { return w.SetResizable(false) })},
		{name: "SetContentProtection", run: chain(func(w *WebviewWindow) Window { return w.SetContentProtection(true) })},
		{name: "SetIgnoreMouseEvents", run: chain(func(w *WebviewWindow) Window { return w.SetIgnoreMouseEvents(true) })},
		{name: "SetBackgroundColour", run: chain(func(w *WebviewWindow) Window { return w.SetBackgroundColour(NewRGB(1, 2, 3)) })},
		{name: "SetFrameless", run: chain(func(w *WebviewWindow) Window { return w.SetFrameless(true) })},
		{name: "SetMinimiseButtonState", run: chain(func(w *WebviewWindow) Window { return w.SetMinimiseButtonState(ButtonHidden) })},
		{name: "SetMaximiseButtonState", run: chain(func(w *WebviewWindow) Window { return w.SetMaximiseButtonState(ButtonDisabled) })},
		{name: "SetCloseButtonState", run: chain(func(w *WebviewWindow) Window { return w.SetCloseButtonState(ButtonDisabled) })},
		{name: "SetFullscreenButtonState", run: chain(func(w *WebviewWindow) Window { return w.SetFullscreenButtonState(ButtonHidden) })},
		{name: "SetEnabled", run: do(func(w *WebviewWindow) { w.SetEnabled(false) })},
		{name: "SetPosition", run: do(func(w *WebviewWindow) { w.SetPosition(10, 20) })},
		{name: "SetRelativePosition", run: chain(func(w *WebviewWindow) Window { return w.SetRelativePosition(30, 40) })},
		{name: "SetBounds", run: do(func(w *WebviewWindow) { w.SetBounds(Rect{X: 1, Y: 2, Width: 3, Height: 4}) })},
		{name: "SetPhysicalBounds", run: do(func(w *WebviewWindow) { w.SetPhysicalBounds(Rect{X: 5, Y: 6, Width: 7, Height: 8}) })},
		{name: "SetScreen", run: chain(func(w *WebviewWindow) Window { return w.SetScreen(&Screen{ID: "other"}) })},
		{name: "SetScreen(nil)", run: chain(func(w *WebviewWindow) Window { return w.SetScreen(nil) })},

		// size and constraints
		{name: "SetSize", run: chain(func(w *WebviewWindow) Window { return w.SetSize(500, 400) })},
		{name: "SetSize(above max)", run: chain(func(w *WebviewWindow) Window { return w.SetSize(1200, 900) })},
		{name: "SetSize(below min)", run: chain(func(w *WebviewWindow) Window { return w.SetSize(80, 40) })},
		{name: "SetSize(while fullscreen)", live: fullscreen, run: chain(func(w *WebviewWindow) Window { return w.SetSize(500, 400) })},
		{name: "SetSize(while maximised)", live: maximised, run: chain(func(w *WebviewWindow) Window { return w.SetSize(1200, 900) })},
		{name: "SetMinSize(grow)", run: chain(func(w *WebviewWindow) Window { return w.SetMinSize(600, 500) })},
		{name: "SetMinSize(while maximised)", live: maximised, run: chain(func(w *WebviewWindow) Window { return w.SetMinSize(600, 500) })},
		{name: "SetMaxSize(shrink)", run: chain(func(w *WebviewWindow) Window { return w.SetMaxSize(200, 150) })},
		{name: "SetMaxSize(while fullscreen)", live: fullscreen, run: chain(func(w *WebviewWindow) Window { return w.SetMaxSize(200, 150) })},
		{name: "DisableSizeConstraints", run: do((*WebviewWindow).DisableSizeConstraints)},
		{name: "EnableSizeConstraints", run: do((*WebviewWindow).EnableSizeConstraints)},

		// state changes
		{name: "Show", run: chain((*WebviewWindow).Show)},
		{name: "Hide", run: chain((*WebviewWindow).Hide)},
		{name: "Minimise", run: chain((*WebviewWindow).Minimise)},
		{name: "Minimise(already)", live: minimised, run: chain((*WebviewWindow).Minimise)},
		{name: "UnMinimise", run: do((*WebviewWindow).UnMinimise)},
		{name: "UnMinimise(minimised)", live: minimised, run: do((*WebviewWindow).UnMinimise)},
		{name: "Maximise", run: chain((*WebviewWindow).Maximise)},
		{name: "Maximise(already)", live: maximised, run: chain((*WebviewWindow).Maximise)},
		{name: "UnMaximise", run: do((*WebviewWindow).UnMaximise)},
		{name: "UnMaximise(maximised)", live: maximised, run: do((*WebviewWindow).UnMaximise)},
		{name: "Fullscreen", run: chain((*WebviewWindow).Fullscreen)},
		{name: "Fullscreen(already)", live: fullscreen, run: chain((*WebviewWindow).Fullscreen)},
		{name: "UnFullscreen", run: do((*WebviewWindow).UnFullscreen)},
		{name: "UnFullscreen(fullscreen)", live: fullscreen, run: do((*WebviewWindow).UnFullscreen)},
		{name: "Restore", run: do((*WebviewWindow).Restore)},
		{name: "Restore(minimised+maximised+fullscreen)", live: func(_ *WebviewWindow, m *MockWindow) {
			m.State.Minimised, m.State.Maximised, m.State.Fullscreen = true, true, true
		}, run: do((*WebviewWindow).Restore)},
		{name: "Restore(maximised+fullscreen)", live: func(_ *WebviewWindow, m *MockWindow) {
			m.State.Maximised, m.State.Fullscreen = true, true
		}, run: do((*WebviewWindow).Restore)},
		{name: "Restore(maximised)", live: maximised, run: do((*WebviewWindow).Restore)},
		{name: "ToggleFullscreen", run: do((*WebviewWindow).ToggleFullscreen)},
		{name: "ToggleFullscreen(fullscreen)", live: fullscreen, run: do((*WebviewWindow).ToggleFullscreen)},
		{name: "ToggleMaximise", run: do((*WebviewWindow).ToggleMaximise)},
		{name: "ToggleMaximise(maximised)", live: maximised, run: do((*WebviewWindow).ToggleMaximise)},
		{name: "ToggleFrameless", run: do((*WebviewWindow).ToggleFrameless)},
		{name: "Center", run: do((*WebviewWindow).Center)},
		{name: "Focus", run: do((*WebviewWindow).Focus)},
		{name: "Flash", run: do(func(w *WebviewWindow) { w.Flash(true) })},
		{name: "SnapAssist", run: do((*WebviewWindow).SnapAssist)},
		{name: "Zoom", run: do((*WebviewWindow).Zoom)},
		{name: "ZoomIn", run: do((*WebviewWindow).ZoomIn)},
		{name: "ZoomOut", run: do((*WebviewWindow).ZoomOut)},
		{name: "ZoomReset", run: chain((*WebviewWindow).ZoomReset)},
		{name: "Reload", run: do((*WebviewWindow).Reload)},
		{name: "ForceReload", run: do((*WebviewWindow).ForceReload)},
		{name: "OpenDevTools", run: do((*WebviewWindow).OpenDevTools)},
		{name: "ShowMenuBar", run: do((*WebviewWindow).ShowMenuBar)},
		{name: "HideMenuBar", run: do((*WebviewWindow).HideMenuBar)},
		{name: "ToggleMenuBar", run: do((*WebviewWindow).ToggleMenuBar)},
		{name: "Print", run: func(w *WebviewWindow) any { return errString(w.Print()) }},
		{name: "Print(error)", live: func(_ *WebviewWindow, m *MockWindow) { m.PrintErr = errors.New("no printer") }, run: func(w *WebviewWindow) any { return errString(w.Print()) }},
		{name: "cut", run: do((*WebviewWindow).cut)},
		{name: "copy", run: do((*WebviewWindow).copy)},
		{name: "paste", run: do((*WebviewWindow).paste)},
		{name: "undo", run: do((*WebviewWindow).undo)},
		{name: "redo", run: do((*WebviewWindow).redo)},
		{name: "delete", run: do((*WebviewWindow).delete)},
		{name: "selectAll", run: do((*WebviewWindow).selectAll)},
		{name: "Run", run: do((*WebviewWindow).Run)},
		{name: "destroy", run: do((*WebviewWindow).destroy)},
		{name: "Close", run: do((*WebviewWindow).Close)},

		// javascript, keys, drag and drop
		{name: "ExecJS(runtime not loaded)", run: do(func(w *WebviewWindow) { w.ExecJS("a()") })},
		{name: "ExecJS(runtime loaded)", live: loaded, run: do(func(w *WebviewWindow) { w.ExecJS("a()") })},
		{name: "HandleKeyEvent", run: do(func(w *WebviewWindow) { w.HandleKeyEvent("ctrl+a") })},
		{name: "DispatchWailsEvent(runtime loaded)", live: loaded, run: do(func(w *WebviewWindow) { w.DispatchWailsEvent(&CustomEvent{Name: "e", Data: 1}) })},
		{name: "InitiateFrontendDropProcessing(runtime not loaded)", run: do(func(w *WebviewWindow) { w.InitiateFrontendDropProcessing([]string{"/a b", `c"d`}, 3, 4) })},
		{name: "InitiateFrontendDropProcessing(runtime loaded)", live: loaded, run: do(func(w *WebviewWindow) { w.InitiateFrontendDropProcessing(nil, 3, 4) })},
		{name: "HandleDragEnter(runtime not loaded)", run: do((*WebviewWindow).HandleDragEnter)},
		{name: "HandleDragEnter", live: loaded, run: do((*WebviewWindow).HandleDragEnter)},
		{name: "HandleDragOver(runtime not loaded)", run: do(func(w *WebviewWindow) { w.HandleDragOver(100, 100) })},
		{name: "HandleDragLeave(runtime not loaded)", run: do((*WebviewWindow).HandleDragLeave)},
		{name: "HandleDragLeave", live: loaded, run: do((*WebviewWindow).HandleDragLeave)},
		{name: "OnWindowEvent", run: do(func(w *WebviewWindow) { w.OnWindowEvent(events.Common.WindowFocus, func(*WindowEvent) {}) })},
		{name: "RegisterHook", run: do(func(w *WebviewWindow) { w.RegisterHook(events.Common.WindowFocus, func(*WindowEvent) {}) })},
		{name: "HandleMessage(drag)", run: do(func(w *WebviewWindow) { w.HandleMessage("wails:drag") })},
		{name: "HandleMessage(resize)", run: do(func(w *WebviewWindow) { w.HandleMessage("wails:resize:se-resize") })},
	}
}

func TestHeadlessWindowOperationMatrix(t *testing.T) {
	states := []string{"before_run", "live", "destroyed"}
	base := WebviewWindowOptions{
		Name: "w", Title: "T", Width: 400, Height: 300,
		MinWidth: 100, MinHeight: 50, MaxWidth: 1000, MaxHeight: 800,
	}

	for _, state := range states {
		t.Run(state, func(t *testing.T) {
			outcomes := map[string]windowOutcome{}
			for _, op := range windowOps() {
				if _, duplicate := outcomes[op.name]; duplicate {
					t.Fatalf("duplicate operation %q", op.name)
				}
				ok := t.Run(op.name, func(t *testing.T) {
					h := newWinHarness(t)
					var w *WebviewWindow
					if state == "before_run" {
						w = NewWindow(base)
					} else {
						w = h.window(base)
						if op.live != nil {
							op.live(w, h.mock(w))
						}
						if state == "destroyed" {
							w.markAsDestroyed()
						}
					}
					h.rec.Take()
					before := observableOptions(w)
					pendingBefore := len(pendingJSOf(w))

					result := op.run(w)

					outcome := windowOutcome{
						Result:    result,
						Calls:     h.rec.Take(),
						PendingJS: pendingJSOf(w)[pendingBefore:],
						Errors:    h.log.Errors(),
						Panics:    h.log.Panics(),
						Options:   map[string]any{},
					}
					for key, value := range observableOptions(w) {
						if !reflect.DeepEqual(before[key], value) {
							outcome.Options[key] = value
						}
					}
					outcomes[op.name] = outcome
				})
				if !ok {
					return
				}
			}
			assertSnapshot(t, "window/operations_"+state, outcomes)
		})
	}
}
