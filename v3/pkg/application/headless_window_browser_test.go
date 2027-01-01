//go:build server && !ios && !android

package application

import (
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/events"
)

// Almost every BrowserWindow method is inert. This records their results and
// that none of them reaches a platform object.
func TestHeadlessWindowBrowserWindow(t *testing.T) {
	h := newWinHarness(t)
	b := NewBrowserWindow(7, "client-1")
	var w Window = b

	self := func(got Window) bool { return got == w }
	allSelf := map[string]bool{
		"Fullscreen": self(w.Fullscreen()), "Hide": self(w.Hide()), "Maximise": self(w.Maximise()),
		"Minimise": self(w.Minimise()), "Show": self(w.Show()), "SetScreen": self(w.SetScreen(nil)),
		"SetAlwaysOnTop": self(w.SetAlwaysOnTop(true)), "SetBackgroundColour": self(w.SetBackgroundColour(RGBA{})),
		"SetFrameless": self(w.SetFrameless(true)), "SetHTML": self(w.SetHTML("h")),
		"SetMinimiseButtonState":   self(w.SetMinimiseButtonState(ButtonHidden)),
		"SetMaximiseButtonState":   self(w.SetMaximiseButtonState(ButtonHidden)),
		"SetCloseButtonState":      self(w.SetCloseButtonState(ButtonHidden)),
		"SetFullscreenButtonState": self(w.SetFullscreenButtonState(ButtonHidden)),
		"SetMaxSize":               self(w.SetMaxSize(1, 1)), "SetMinSize": self(w.SetMinSize(1, 1)),
		"SetRelativePosition": self(w.SetRelativePosition(1, 1)), "SetResizable": self(w.SetResizable(true)),
		"SetIgnoreMouseEvents": self(w.SetIgnoreMouseEvents(true)), "SetSize": self(w.SetSize(1, 1)),
		"SetTitle": self(w.SetTitle("t")), "SetURL": self(w.SetURL("u")), "SetZoom": self(w.SetZoom(2)),
		"ZoomReset": self(w.ZoomReset()), "SetContentProtection": self(w.SetContentProtection(true)),
	}
	for name, ok := range allSelf {
		if !ok {
			t.Errorf("%s did not return the window", name)
		}
	}

	w.Center()
	w.Close()
	w.DisableSizeConstraints()
	w.EnableSizeConstraints()
	w.ExecJS("x")
	w.Focus()
	w.ForceReload()
	w.handleDragAndDropMessage(nil, nil)
	w.InitiateFrontendDropProcessing(nil, 0, 0)
	w.HandleMessage("wails:drag")
	w.HandleWindowEvent(1)
	w.HideMenuBar()
	w.HandleKeyEvent("a")
	w.OnWindowEvent(events.Common.WindowFocus, nil)()
	w.OpenContextMenu(nil)
	w.Reload()
	w.Restore()
	w.Run()
	w.SetPosition(1, 1)
	w.ShowMenuBar()
	w.OpenDevTools()
	w.ToggleFullscreen()
	w.ToggleMaximise()
	w.ToggleMenuBar()
	w.ToggleFrameless()
	w.UnFullscreen()
	w.UnMaximise()
	w.UnMinimise()
	w.SetBounds(Rect{Width: 1})
	w.Zoom()
	w.ZoomIn()
	w.ZoomOut()
	w.SetMenu(nil)
	w.SnapAssist()
	w.AttachModal(nil)
	w.SetEnabled(true)
	w.Flash(true)
	w.RegisterHook(events.Common.WindowFocus, nil)()
	w.cut()
	w.copy()
	w.paste()
	w.undo()
	w.redo()
	w.delete()
	w.selectAll()
	w.DispatchWailsEvent(&CustomEvent{Name: "x"})

	width, height := w.Size()
	x, y := w.Position()
	rx, ry := w.RelativePosition()
	screen, err := w.GetScreen()
	h.snapshot("window/browser_window", map[string]any{
		"id": w.ID(), "name": w.Name(), "clientID": b.ClientID(),
		"borderSizes": w.GetBorderSizes(), "screen": screen, "screenErr": errString(err),
		"zoom": w.GetZoom(), "height": w.Height(), "width": w.Width(), "size": []int{width, height},
		"position": []int{x, y}, "relativePosition": []int{rx, ry}, "bounds": w.Bounds(),
		"focused": w.IsFocused(), "fullscreen": w.IsFullscreen(), "ignoreMouse": w.IsIgnoreMouseEvents(),
		"maximised": w.IsMaximised(), "minimised": w.IsMinimised(), "visible": w.IsVisible(),
		"resizable": w.Resizable(), "nativeNil": w.NativeWindow() == nil,
		"print": errString(w.Print()), "unconditionallyClose": w.shouldUnconditionallyClose(),
	})
	assertCalls(t, h.rec.Take())

	heard := make(chan *CustomEvent, 1)
	off := h.app.Event.On("headless-window:browser", func(e *CustomEvent) { heard <- e })
	defer off()
	if w.EmitEvent("headless-window:browser", 5) {
		t.Error("cancelled")
	}
	if e := receive(t, heard, "event"); e.Sender != "" || e.Data != 5 {
		t.Errorf("event = %+v", e)
	}

	w.Error("bad %s", "thing")
	if errs := h.log.Errors(); !slices.Equal(errs, []string{"bad thing"}) {
		t.Errorf("errors = %q", errs)
	}
	w.Info("note")
	var infos []string
	eventually(t, "the info log", func() bool {
		infos = append(infos, h.log.Infos()...)
		return slices.Contains(infos, "note")
	})
}
