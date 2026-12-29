//go:build (windows || (darwin && (!ios || cgo)) || (android && cgo) || (linux && !android && !gtk3 && (cgo || purego || fluidui))) && !server

package window

import (
	"context"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"math"
	"runtime"
	"runtime/trace"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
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
	onError, started, settle := options.OnError, func() {}, settleKeeps
	switch {
	case options.instead != nil:
		var opened func()
		started, onError, opened = orInstead(options.instead, wailsui.ShowFailure)
		settle = func() { settleKeeps(); opened() }
	case onError == nil:
		onError = reportFailure(app)
	}
	settleAtShutdown.Do(func() { app.OnShutdown(settleKeeps) })
	host, err := wailsui.NewWindow(app, wailsui.Options{
		Window: options.Window, OnError: onError, OnEvent: options.OnEvent, Settle: settle,
		Transparent: seeThrough(options.Window), KeepSize: options.keepSize, Optional: options.instead != nil, Sized: func(width, height int) { sized.Store(&[2]int{width, height}) },
		FrameLimit: options.FrameLimit, ScreenshotPath: options.ScreenshotPath,
		Started: func() {
			started()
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
	if view == nil || view.UI == nil {
		return session, view, fmt.Errorf("FluidUI NewView must return a non-nil View and UI")
	}
	if view.Theme == (fluidui.Theme{}) {
		view.Theme = borealis.Light()
	}
	if err = view.Theme.Validate(); err != nil {
		return session, view, err
	}
	see := seeThrough(options)
	if see {
		view.showBehindPage(sidebarOpacity(options, wailsui.CompositorBlurs()))
	}
	view.applyDefaults()
	view.keepLook()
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
	var backend *gpudraw.Backend
	var activeRenderer *fluidui.Renderer
	create := func(w, h int, scale float64) (*fluidui.Renderer, error) {
		pw, ph := int(math.Ceil(float64(w)*scale)), int(math.Ceil(float64(h)*scale))
		// A logical resize keeps fonts, glyphs, shaders and retained layers.
		// Only a display-density change needs a replacement renderer.
		if activeRenderer != nil && activeRenderer.Scale() == scale {
			if err := activeRenderer.Resize(pw, ph); err != nil {
				return nil, err
			}
			return activeRenderer, nil
		}
		b, e := gpudraw.NewWithOptions(pw, ph, scale, gpudraw.Options{FontData: view.FontData, MonoFontData: view.MonoFontData, MonoBoldFontData: view.MonoBoldFontData, Smoothing: view.FontSmoothing, SystemFonts: true, FontCache: &systemFonts})
		if e != nil {
			return nil, e
		}
		r, e := fluidui.NewGPURenderer(uihost.Key{}, pw, ph, scale, view.Theme, b)
		if e != nil {
			b.Close()
			return nil, e
		}
		backend, activeRenderer = b, r
		view.UI.SetRendererMeasurer(r)
		return r, nil
	}
	renderer, err := create(m.Width, m.Height, m.Scale)
	if err != nil {
		return session, view, err
	}
	game := &viewGame{seeThrough: see, Stage: &stage.Stage{UI: view.UI, Renderer: renderer, Width: m.Width, Height: m.Height, ResizeRendererWithScale: create, PaintOnDemand: true, PresentTarget: true}, view: view, frame: frame}
	game.Preferences = view.host.Preferences
	ownsTheme := view.OnSystemPreferences != nil
	if game.Preferences == nil && ownsTheme {
		heard := view.OnSystemPreferences
		game.Preferences = &stage.PreferenceBinding{Fields: fluidui.PreferenceReducedMotion, OnChange: func(p fluidui.SystemPreferences, _ fluidui.Theme) { heard(p) }}
	}
	if game.Preferences == nil {
		fields := fluidui.PreferenceHighContrast | fluidui.PreferenceReducedMotion | fluidui.PreferenceTextScale | fluidui.PreferenceLocale | fluidui.PreferenceWeekStart | fluidui.PreferenceHourCycle
		game.Preferences = stage.FollowSystemPreferences(view.Theme, view.Theme, fields)
	}
	if game.Preferences.Read == nil && (runtime.GOOS == "darwin" || runtime.GOOS == "ios") {
		// AppKit and UIKit are read on the main thread.
		game.Preferences.Read = func() (p fluidui.SystemPreferences, err error) {
			application.InvokeSync(func() { p, err = systemprefs.Read() })
			return
		}
	}
	previousChange := game.Preferences.OnChange
	game.Preferences.OnChange = func(p fluidui.SystemPreferences, theme fluidui.Theme) {
		if !ownsTheme {
			view.Theme = theme
		}
		if previousChange != nil {
			previousChange(p, theme)
		}
	}
	game.FrameObserver = func(m stage.FrameMetrics) {
		if m.Repainted {
			if game.quietFrames > 0 {
				resting.busy()
			}
			game.quietFrames = 0
		} else if game.quietFrames++; game.quietFrames == settledFrames {
			resting.rest()
		}
		if view.host.FrameObserver != nil {
			view.host.FrameObserver(m)
		}
	}
	game.OnThemeFrame = view.OnThemeFrame
	if view.host.Automation != nil {
		game.Automation = view.host.Automation
	}
	game.GPUFrame = func() *gpu.Image { return backend.Image() }
	game.Tick = game.tick
	view.UI.SetWake(view.Invalidate)
	if err = game.layout(); err != nil {
		renderer.Close()
		return session, view, err
	}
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

type viewGame struct {
	*stage.Stage
	view                *View
	quietFrames         int
	invalidateRequested atomic.Bool
	width, height       int
	measured            bool
	seeThrough          bool // the page lets the window's backdrop show
	err                 error
	frame               func(dark bool) // tells the window's own frame what the content is
	frameDark, frameSet bool
}

// Apply application geometry before Ebitengine prepares the resized UI. Doing
// this from Tick would repeat that layout, then invalidate it for a third pass.
func (g *viewGame) Layout(width, height int) (int, int) {
	if g.err != nil {
		return g.Width, g.Height
	}
	width, height = max(1, width), max(1, height)
	if g.width != width || g.height != height {
		if err := g.notifyLayout(width, height); err != nil {
			g.err = err
			return g.Width, g.Height
		}
	}
	return g.Stage.Layout(width, height)
}

func (g *viewGame) notifyLayout(width, height int) error {
	if trace.IsEnabled() {
		defer trace.StartRegion(context.Background(), "fluidui.app-layout").End()
	}
	g.width, g.height = width, height
	g.UI.Viewport = fluidui.Rect{W: float64(width), H: float64(height)}
	if g.view.Layout != nil {
		return g.view.Layout(width, height)
	}
	return nil
}

// contentSize measures for a window that takes its size from what it shows, with the
// real renderer, on the main thread before the first frame. The system's text size
// changes what is measured, so it goes in first rather than with the first frame.
func (g *viewGame) contentSize(width, height int) (int, int) {
	if preferences := g.Preferences; preferences != nil && !g.measured {
		read := preferences.Read
		if read == nil { // the binding reads the system itself, once frames start
			read = systemprefs.Read
		}
		if current, err := read(); err == nil {
			_ = preferences.Apply(g.Stage, current)
		}
	}
	g.measured = true
	if g.err = g.layout(); g.err != nil {
		return 0, 0
	}
	var x, y float64
	measure := func() { x, y = g.UI.NaturalSize(uihost.Key{}, float64(width), float64(height)) }
	if around := g.view.host.AroundContentSize; around != nil {
		around(measure)
	} else {
		measure()
	}
	return int(math.Ceil(x)), int(math.Ceil(y))
}

func (g *viewGame) layout() error {
	if err := g.notifyLayout(g.Width, g.Height); err != nil {
		return err
	}
	return g.UI.Layout(g.UI.Viewport)
}
func (g *viewGame) tick() bool {
	if trace.IsEnabled() {
		defer trace.StartRegion(context.Background(), "fluidui.app-update").End()
	}
	changed := false
	if g.view.Update != nil {
		changed = g.view.Update()
	}
	g.Automation = g.view.host.Automation // a host can start it with the window already open
	if g.width != g.Width || g.height != g.Height {
		g.err = g.layout()
		changed = true
	}
	if g.seeThrough {
		g.view.Theme = clearPage(g.view.Theme, g.view.sidebar)
	}
	if g.ThemeTarget() != g.view.Theme {
		if g.view.themeAtOnce {
			g.err = g.SetTheme(g.view.Theme)
		} else {
			g.err = g.MorphTheme(g.view.Theme)
		}
		g.view.keepLook()
		changed = true
	}
	g.view.themeAtOnce = false
	if dark := g.view.Theme.Dark; g.frame != nil && (dark != g.frameDark || !g.frameSet) {
		g.frameDark, g.frameSet = dark, true
		g.frame(dark)
	}
	return changed
}
func (g *viewGame) Update() error {
	if g.invalidateRequested.Swap(false) {
		g.Invalidate()
	}
	if g.err != nil {
		return g.err
	}
	if err := g.Stage.Update(); err != nil {
		return err
	}
	return g.err
}

// Native hosts stop their frame source only after both toolkit and application
// work settle. Zero asks for the display's next refresh, which is for what is moving:
// something was invalidated, or painted a frame ago. Work that has only to be looked
// at, whether a timer, a held button or an application callback, polls at pollDelay
// until it changes something, whatever the display could do.
func (g *viewGame) NextFrameDelay() time.Duration {
	if g.invalidateRequested.Load() || g.quietFrames < settledFrames {
		return 0
	}
	return g.view.quietDelay(g.FramePending())
}

// settledFrames is how many frames in a row that paint nothing make a window settled.
const settledFrames = 2

// quietDelay is the wait of a view that painted nothing lately. pending is toolkit
// work that has to be looked at.
func (v *View) quietDelay(pending bool) time.Duration {
	if pending {
		return pollDelay()
	}
	if v.NextUpdate != nil {
		if delay := v.NextUpdate(); delay != 0 {
			return delay
		}
		return pollDelay()
	}
	if v.Update != nil {
		return pollDelay()
	}
	return -1
}

// pollDelay is how often to look at work that is not moving.
func pollDelay() time.Duration { return time.Second / 60 }

// FlushPosted lets the native event loop service worker callbacks while
// waiting for the next refresh. The wake already requested a full update.
func (g *viewGame) FlushPosted() bool {
	if !g.UI.FlushPosted(uihost.Key{}) {
		return false
	}
	g.invalidateRequested.Store(true)
	return true
}

func (g *viewGame) SetFrameWake(wake func()) {
	g.view.setWake(func() { g.invalidateRequested.Store(true); wake() })
	if g.Preferences != nil {
		previous := g.Preferences.Wake
		g.Preferences.Wake = func() {
			if previous != nil {
				previous()
			}
			wake()
		}
	}
}
