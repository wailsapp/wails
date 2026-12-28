package main

import (
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// toolWindow is a small window of the editor's own, beside the main one, such as the
// one a light is changed in. It shows the chrome as the main window does, and closes
// with it.
type toolWindow struct {
	h      *host
	view   *window.View
	native *application.WebviewWindow
	closed func()
}

// openToolWindow opens one for the editor. It is called on the UI thread.
func (h *host) openToolWindow(o constructor.ToolWindowOptions) (constructor.ToolWindow, error) {
	interfaceFont, codeFont, codeBold := h.editor.FontData()
	t := &toolWindow{h: h, closed: o.Closed}
	t.view = &window.View{UI: o.UI, Theme: h.editor.Theme, FontData: interfaceFont, MonoFontData: codeFont, MonoBoldFontData: codeBold,
		// It changes when the editor changes it, and says so with Invalidate.
		NextUpdate: func() time.Duration { return -1 }}
	t.native = h.app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Name: o.Name, Title: o.Title,
		Width: o.Width, Height: o.Height, MinWidth: o.Width, MinHeight: o.Height, DisableResize: true, AlwaysOnTop: true,
		Content: window.Retained(func() (*window.View, error) { return t.view, nil })})
	t.native.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		if h.forget(t) && t.closed != nil {
			h.post(t.closed)
		}
	})
	h.toolsMu.Lock()
	h.tools = append(h.tools, t)
	h.toolsMu.Unlock()
	return t, nil
}

func (t *toolWindow) SetTitle(title string) { t.native.SetTitle(title) }
func (t *toolWindow) Invalidate()           { t.view.Invalidate() }
func (t *toolWindow) Focus()                { t.native.Focus() }

func (t *toolWindow) Close() {
	if t.h.forget(t) {
		t.native.Close()
	}
}

// forget lets a tool window go from those open, and reports whether it was open.
func (h *host) forget(t *toolWindow) bool {
	h.toolsMu.Lock()
	defer h.toolsMu.Unlock()
	for i, open := range h.tools {
		if open == t {
			h.tools = append(h.tools[:i], h.tools[i+1:]...)
			return true
		}
	}
	return false
}

// showTools shows the tool windows in the theme the main window shows, each step of it.
func (h *host) showTools(theme fluidui.Theme) {
	h.toolsMu.Lock()
	tools := append([]*toolWindow(nil), h.tools...)
	h.toolsMu.Unlock()
	for _, t := range tools {
		if t.view.Theme != theme {
			t.view.ShowTheme(theme)
			t.view.Invalidate()
		}
	}
}

// closeTools closes the tool windows, as the main window closes: on Linux and
// Windows the application would go on running while one was open.
func (h *host) closeTools() {
	h.toolsMu.Lock()
	tools := h.tools
	h.tools = nil
	h.toolsMu.Unlock()
	for _, t := range tools {
		t.native.Close()
	}
}
