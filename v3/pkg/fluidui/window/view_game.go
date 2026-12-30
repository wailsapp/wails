//go:build ((windows || (darwin && (!ios || cgo)) || (android && cgo) || (linux && !android && !gtk3 && (cgo || purego || fluidui))) && !server) || (js && !server)

package window

import (
	"context"
	"errors"
	"math"
	"runtime"
	"runtime/trace"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/systemprefs"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// check refuses a view that cannot be shown, and gives one with no theme the default.
func (v *View) check() error {
	if v == nil || v.UI == nil {
		return errors.New("FluidUI NewView must return a non-nil View and UI")
	}
	if v.Theme == (fluidui.Theme{}) {
		v.Theme = borealis.Light()
	}
	return v.Theme.Validate()
}

// newViewGame lays the view out and makes what draws it, in a window of width by height.
// options says which fonts the host has. The view's own are added to them.
func newViewGame(view *View, width, height int, scale float64, options gpudraw.Options) (*viewGame, error) {
	options.FontData, options.MonoFontData, options.MonoBoldFontData, options.Smoothing = view.FontData, view.MonoFontData, view.MonoBoldFontData, view.FontSmoothing
	for _, data := range view.FallbackFontData {
		options.FallbackFontData = append(options.FallbackFontData, gpudraw.FontData{Bytes: data})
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
		b, e := gpudraw.NewWithOptions(pw, ph, scale, options)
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
	renderer, err := create(width, height, scale)
	if err != nil {
		return nil, err
	}
	game := &viewGame{Stage: &stage.Stage{UI: view.UI, Renderer: renderer, Width: width, Height: height, ResizeRendererWithScale: create, PaintOnDemand: true}, view: view}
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
	if err := game.layout(); err != nil {
		renderer.Close()
		return nil, err
	}
	return game, nil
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
