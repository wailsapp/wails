//go:build js && !server

package window

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"syscall/js"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// readyEvent is what the page's window gets once the first frame is drawn, which is
// when a page can take away what it showed while the application loaded.
const readyEvent = "wails:ready"

// newWindow draws the view on a canvas that fills the page. The renderer starts once in a
// process, so an application has one such window.
func newWindow(app *application.App, options WindowOptions) (*Window, error) {
	if app == nil || options.NewView == nil {
		return nil, errors.New("FluidUI requires an app and NewView factory")
	}
	if options.FrameLimit != 0 || options.ScreenshotPath != "" {
		return nil, errors.New("a page cannot capture its window")
	}
	settleAtShutdown.Do(func() { app.OnShutdown(settleKeeps) })

	var (
		playing atomic.Pointer[pageGame]
		failure atomic.Pointer[error]
		done    = make(chan struct{})
		finish  sync.Once
	)
	// ended is where the window finishes, whether it was closed, failed or never started.
	ended := func(err error) {
		finish.Do(func() {
			if err != nil {
				failure.Store(&err)
			}
			close(done)
			if err != nil && options.OnError != nil {
				options.OnError(err)
			}
			if err != nil {
				go app.QuitWithError(err) // there is nothing else to show
			}
		})
	}
	options.Window.NativeContent = &application.NativeContentOptions{
		Attach: func(window *application.WebviewWindow) error {
			view, err := options.NewView()
			var game *pageGame
			if err == nil {
				view.raise = func() { window.Focus() }
				game, err = newPageGame(view, func(key fluidui.Key, mods fluidui.Modifiers) bool {
					return runKeyBinding(window, key, mods)
				})
			}
			if err != nil {
				if view != nil && view.Close != nil {
					view.Close()
				}
				// The application hears of it from here.
				ended(err)
				return nil
			}
			playing.Store(game)
			go func() { ended(game.play()) }()
			return nil
		},
		Close: func(closed func()) {
			game := playing.Load()
			if game == nil {
				ended(nil)
			} else {
				game.stop()
			}
			go func() {
				<-done
				settleKeeps()
				closed()
			}()
		},
		Event: options.OnEvent,
	}
	native := app.Window.NewWithOptions(options.Window)
	return &Window{Native: native, done: done, failure: func() error {
		if err := failure.Load(); err != nil {
			return *err
		}
		return nil
	}, sized: &atomic.Pointer[[2]int]{}}, nil
}

// pageGame is a view's game, run by the browser's frames.
type pageGame struct {
	*viewGame
	closing atomic.Bool
	poll    *time.Timer
}

func newPageGame(view *View, keys func(fluidui.Key, fluidui.Modifiers) bool) (*pageGame, error) {
	if err := view.check(); err != nil {
		return nil, err
	}
	view.applyDefaults()
	view.UI.SetHostKeys(uihost.Key{}, keys)
	if reduced, err := stage.SystemReducedMotion(); err == nil {
		view.UI.ReducedMotion = reduced
	}
	page := js.Global()
	width, height := max(1, page.Get("innerWidth").Int()), max(1, page.Get("innerHeight").Int())
	// A page cannot read the system's fonts, so there are the bundled ones and the view's.
	made, err := newViewGame(view, width, height, stage.DefaultRenderScale(), gpudraw.Options{})
	if err != nil {
		return nil, err
	}
	g := &pageGame{viewGame: made, poll: time.AfterFunc(time.Hour, gpu.ScheduleFrame)}
	g.poll.Stop()
	g.SetFrameWake(gpu.ScheduleFrame)
	observe, shown := g.FrameObserver, false
	g.FrameObserver = func(m stage.FrameMetrics) {
		observe(m)
		if !shown {
			shown = true
			page.Call("dispatchEvent", page.Get("Event").New(readyEvent))
		}
	}
	return g, nil
}

// wakers are the page's events that may change what is shown, or what the pointer is over.
var wakers = []string{
	"pointermove", "pointerdown", "pointerup", "pointercancel", "mousemove", "mousedown", "mouseup",
	"touchstart", "touchmove", "touchend", "touchcancel", "wheel", "keydown", "keyup",
	"input", "beforeinput", "compositionstart", "compositionupdate", "compositionend",
	"copy", "cut", "paste", "dragover", "drop", "resize", "orientationchange", "focus", "blur",
	"visibilitychange", "pageshow",
}

// play draws the view until stop, or until something goes wrong.
func (g *pageGame) play() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("FluidUI: %v", r)
		}
	}()
	page := js.Global()
	happened := js.FuncOf(func(js.Value, []js.Value) any {
		g.quietFrames = 0
		gpu.ScheduleFrame()
		return nil
	})
	defer happened.Release()
	passive := map[string]any{"capture": true, "passive": true}
	for _, event := range wakers {
		page.Call("addEventListener", event, happened, passive)
		defer page.Call("removeEventListener", event, happened, passive)
	}
	defer g.close()
	gpu.SetWindowSize(g.Width, g.Height)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	stage.SyncToDisplay()
	return gpu.RunGame(g)
}

func (g *pageGame) stop() {
	g.closing.Store(true)
	gpu.ScheduleFrame()
}

func (g *pageGame) close() {
	g.poll.Stop()
	g.UI.Close()
	g.view.setWake(nil)
	g.Stage.Close()
	g.Renderer.Close()
	if g.view.Close != nil {
		g.view.Close()
	}
}

func (g *pageGame) Update() error {
	if g.closing.Load() {
		return gpu.Termination
	}
	if err := g.viewGame.Update(); err != nil {
		return err
	}
	g.pace()
	return nil
}

// pace has the browser run a frame each time the display does while something moves, and
// otherwise only when something happens, so that a page nobody touches uses no processor.
func (g *pageGame) pace() {
	delay := g.NextFrameDelay()
	if delay == 0 {
		gpu.SetFPSMode(gpu.FPSModeVsyncOn)
		return
	}
	gpu.SetFPSMode(gpu.FPSModeVsyncOffMinimum)
	if delay > 0 {
		g.poll.Reset(delay)
	}
}
