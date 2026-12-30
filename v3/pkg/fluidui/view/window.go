package view

import (
	"errors"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type nextUpdate = time.Duration

// waitForInput tells the host to sleep until input or an invalidation arrives.
const waitForInput nextUpdate = -1

// ErrDisabled reports that the experimental toolkit is switched off.
var ErrDisabled = window.ErrDisabled

// Option changes how Content shows a view.
type Option func(*settings)

type settings struct {
	onError        func(error)
	frameLimit     int
	screenshotPath string
	fallbackFonts  [][]byte
}

// OnError receives action and rendering errors, off the UI thread. An action's error
// also shows as a toast. A failure before any window has started, such as a refused
// software driver, ends the process instead: the reason is the last line on stderr and
// the exit status is 1.
func OnError(f func(error)) Option {
	return func(s *settings) { s.onError = f }
}

// FallbackFonts are the font files to look in, in this order, for a character that the
// text font lacks, before the system's fonts. A page in a browser cannot read those, so
// there an application brings the ones its text needs beyond Inter. A view opened by
// open: or OpenView has them too.
func FallbackFonts(files ...[]byte) Option {
	return func(s *settings) { s.fallbackFonts = append(s.fallbackFonts, files...) }
}

// Capture closes the window after frameLimit frames and saves the last as a PNG at
// path. Only this module's tools can use it.
func Capture(_ uihost.Key, frameLimit int, path string) Option {
	return func(s *settings) { s.frameLimit, s.screenshotPath = frameLimit, path }
}

// Content is what a GPU window shows: a view, from LoadView.
//
//	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Content: view.Content(page)})
//
// A Title, Width or Height left empty comes from the view file, and a view with a
// title bar of its own makes the window frameless. Everything else about the window
// is in application.FluidUIWindowOptions. A view opened by open: or OpenView gets a window
// the same way.
func Content(view *View, options ...Option) application.Content {
	s := settings{}
	for _, option := range options {
		option(&s)
	}
	return hosted{view, s}
}

// hosted is what Content returns.
type hosted struct {
	view     *View
	settings settings
}

func (h hosted) NewWindow(app *application.App, options application.WebviewWindowOptions) (*application.WebviewWindow, error) {
	// An application that uses FluidUI has chosen it: only WAILS_EXP_FLUIDUI=0 stops it.
	if features.FluidUIDisabled() {
		return nil, ErrDisabled
	}
	view := h.view
	if app == nil || view == nil {
		return nil, errors.New("a window needs an application and a view")
	}
	if shot, requested := uihost.RequestedShot(); requested && shot.Dark {
		view.SetAppearance(AppearanceDark)
	}
	view.onError = h.settings.onError
	view.fallbackFonts = h.settings.fallbackFonts
	view.publish = func(event ComponentEvent) { app.Event.Emit(ComponentEventName, event) }
	view.mu.Lock()
	view.openWindow = func(name string) error { return view.openIn(app, name) }
	view.mu.Unlock()
	// app.Env.Info says this too, but loads WebKitGTK on Linux to name its version.
	view.systemInfo = map[string]string{"debug": strconv.FormatBool(liveViewsAllowed)}
	if options.Title == "" {
		options.Title = view.window.Title
	}
	if options.Width == 0 {
		options.Width = view.window.Width
	}
	if options.Height == 0 {
		options.Height = view.window.Height
	}
	options.Frameless = options.Frameless || view.frameless()
	host := window.WindowOptions{
		Window:         options,
		NewView:        view.mount,
		OnError:        h.settings.onError,
		FrameLimit:     h.settings.frameLimit,
		ScreenshotPath: h.settings.screenshotPath,
	}
	if view.contains("event-log") {
		host.OnEvent = func(event *application.CustomEvent) { view.logEvent(event.Name, event.Data) }
	}
	opened, err := window.NewWindow(app, host)
	if err != nil {
		return nil, err
	}
	view.mu.Lock()
	view.host = nativeWindow{app: app, window: opened.Native}
	view.mu.Unlock()
	view.source.bindings.track(view.name, opened.Native, opened.Done())
	return opened.Native, nil
}

// openIn shows a view beside this one, inheriting where its errors go.
func (v *View) openIn(app *application.App, name string) error {
	file, bindings := v.viewFile(name), v.source.bindings
	if window := bindings.tracked(file); window != nil {
		window.Show()
		window.Focus()
		return nil
	}
	view, err := LoadView(v.source.files, file, bindings)
	if err != nil {
		return err
	}
	_, err = Content(view, OnError(v.onError), FallbackFonts(v.fallbackFonts...)).NewWindow(app, application.WebviewWindowOptions{})
	return err
}

// nativeWindow carries out what a view's controls ask of their window.
type nativeWindow struct {
	app    *application.App
	window *application.WebviewWindow
}

func (w nativeWindow) Close()                    { w.window.Close() }
func (w nativeWindow) SetTitle(title string)     { w.window.SetTitle(title) }
func (w nativeWindow) SetSize(width, height int) { w.window.SetSize(width, height) }
func (w nativeWindow) Minimise()                 { w.window.Minimise() }
func (w nativeWindow) ToggleMaximise()           { w.window.ToggleMaximise() }
func (w nativeWindow) OpenURL(url string) {
	if err := w.app.Browser.OpenURL(url); err != nil {
		w.app.Logger.Error("view could not open link", "url", url, "error", err)
	}
}
