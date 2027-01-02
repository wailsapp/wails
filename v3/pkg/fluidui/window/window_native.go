//go:build (windows || (darwin && (!ios || cgo)) || (android && cgo) || (linux && !android && !gtk3 && (cgo || purego || fluidui))) && !server

package window

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"runtime"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/systemprefs"
	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func newWindow(app *application.App, options WindowOptions) (*Window, error) {
	if app == nil || options.NewView == nil {
		return nil, fmt.Errorf("FluidUI requires an app and NewView factory")
	}
	if !options.Window.Hidden {
		gpudraw.PrepareWindowShaders()
	}
	var native atomic.Pointer[application.WebviewWindow]
	var serving atomic.Pointer[func()]
	closeWindow := func() {
		if window := native.Load(); window != nil {
			window.Close()
		}
	}
	raise := func() {
		if window := native.Load(); window != nil {
			window.Show()
			window.Focus()
		}
	}
	newView := func() (*View, error) {
		view, err := options.NewView()
		if view != nil {
			view.raise = raise
			view.dropped = func(paths []string, x, y int, target string) {
				if window := native.Load(); window != nil {
					window.FilesDropped(paths, x, y, target)
				}
			}
		}
		return view, err
	}
	sized := &atomic.Pointer[[2]int]{}
	// A window opened once the application is running starts drawing before it is known
	// here, so what its frame should be is kept, and shown when both have happened.
	var frameAsked atomic.Int32
	showFrame := func() {
		application.InvokeAsync(func() {
			window, asked := native.Load(), frameAsked.Load()
			if window == nil || asked == 0 {
				return
			}
			if handle := window.NativeWindow(); handle != nil {
				systemprefs.SetWindowDark(uintptr(handle), asked == frameDark)
			}
		})
	}
	onError := options.OnError
	if onError == nil {
		onError = reportFailure(app)
	}
	settleAtShutdown.Do(func() { app.OnShutdown(settleKeeps) })
	host, err := wailsui.NewWindow(app, wailsui.Options{
		Window: options.Window, OnError: onError, OnEvent: options.OnEvent, Settle: settleKeeps,
		Transparent: seeThrough(options.Window), KeepSize: options.keepSize, Sized: func(width, height int) { sized.Store(&[2]int{width, height}) },
		FrameLimit: options.FrameLimit, ScreenshotPath: options.ScreenshotPath,
		Started: func() {
			if announce := serving.Load(); announce != nil {
				(*announce)()
			}
		},
		NewSession: func(m wailsui.Metrics) (wailsui.Session, error) {
			keys := func(key fluidui.Key, mods fluidui.Modifiers) bool {
				window := native.Load()
				return window != nil && runKeyBinding(window, key, mods)
			}
			// A window whose content is not the desktop's appearance would otherwise have
			// the desktop's title bar on it. An appearance the application chose stays.
			var frame func(bool)
			if options.Window.Mac.Appearance == application.DefaultAppearance {
				frame = func(dark bool) {
					asked := frameLight
					if dark {
						asked = frameDark
					}
					frameAsked.Store(asked)
					showFrame()
				}
			}
			session, view, err := newSession(m, newView, options.Window, closeWindow, keys, frame)
			if err == nil {
				announce := view.automationServing
				serving.Store(&announce)
			}
			return session, err
		},
	})
	if err != nil {
		return nil, err
	}
	native.Store(host.Native)
	showFrame()
	return &Window{Native: host.Native, done: host.Done(), failure: host.Err, sized: sized}, nil
}

// systemFonts shares the tables of the system's fonts between the application's windows.
var systemFonts gpudraw.FontCache

// What a window's frame has been asked to be. Zero is nothing yet.
const (
	frameLight int32 = iota + 1
	frameDark
)

// reportFailure is where a window's failure goes when nothing asked to hear it, once
// another window has started. A failure before that ends the process in wailsui. With
// a window left the application goes on and says so. With none it has nothing to show,
// so it ends, with the reason as its last words and a failing status.
func reportFailure(app *application.App) func(error) {
	return func(err error) {
		if len(app.Window.GetAll()) > 1 {
			wailsui.ShowFailure(err)
			return
		}
		go app.QuitWithError(err) // this is on the path of a window closing
	}
}

func newSession(m wailsui.Metrics, factory func() (*View, error), options application.WebviewWindowOptions, closeWindow func(), keys func(fluidui.Key, fluidui.Modifiers) bool, frame func(dark bool)) (session wailsui.Session, view *View, err error) {
	view, err = factory()
	stopAutomation := func() {}
	defer func() {
		if err != nil {
			stopAutomation()
		}
		if err != nil && view != nil && view.Close != nil {
			view.Close()
		}
	}()
	if err != nil {
		return session, view, err
	}
	if err = view.check(); err != nil {
		return session, view, err
	}
	see := seeThrough(options)
	if see {
		view.showBehindPage(sidebarOpacity(options, wailsui.CompositorBlurs()))
	}
	view.applyDefaults()
	view.UI.SetHostKeys(uihost.Key{}, keys)
	stopAutomation = view.startAutomation(options.Title, closeWindow)
	// Linux reads motion with the other portal settings before the first update.
	// Keep the separate initial value for a view with its own preference source.
	prefs := view.host.Preferences
	if runtime.GOOS != "linux" || prefs != nil && (prefs.Read != nil || prefs.Fields&fluidui.PreferenceReducedMotion == 0) {
		if reduced, e := stage.SystemReducedMotion(); e == nil {
			view.UI.ReducedMotion = reduced
		}
	}
	game, err := newViewGame(view, m.Width, m.Height, m.Scale, gpudraw.Options{SystemFonts: true, FontCache: &systemFonts})
	if err != nil {
		return session, view, err
	}
	game.PresentTarget, game.seeThrough, game.frame = true, see, frame
	var dragDrop *wailsui.DragDrop
	if d := view.DragDrop; d != nil {
		dragDrop = &wailsui.DragDrop{Prepare: d.Prepare, CanLeave: d.CanLeave, Label: d.Label, Over: d.Over, Leave: d.Leave, Drop: d.Drop, End: d.End}
	}
	chrome := &wailsui.WindowChrome{
		Frameless: func() bool {
			if c := view.WindowChrome; c != nil {
				return c.Frameless != nil && c.Frameless()
			}
			return options.Frameless
		},
		Drag: func(x, y float64) bool {
			if c := view.WindowChrome; c != nil {
				return c.Drag != nil && c.Drag(x, y)
			}
			if view.UI.WindowDragAt(uihost.Key{}, x, y) {
				return true
			}
			return runtime.GOOS == "darwin" && y < float64(invisibleTitleBar(options)) && !view.UI.WindowDragDenied(uihost.Key{}, x, y)
		},
	}
	dropFiles := func(paths []string, x, y float64) {
		view.UI.Post(func() {
			target := view.UI.FilesDroppedAt(uihost.Key{}, x, y, paths)
			if view.dropped != nil {
				go view.dropped(paths, int(x), int(y), target)
			}
		})
		view.Invalidate()
	}
	return wailsui.Session{Game: game, Accessibility: view.UI, WebViews: view.UI, DragDrop: dragDrop, WindowChrome: chrome, DropFiles: dropFiles, ContentSize: game.contentSize, Close: func() {
		view.UI.Close()
		view.setWake(nil)
		game.Close()
		stopAutomation()
		game.Renderer.Close()
		if view.Close != nil {
			view.Close()
		}
	}}, view, nil
}
