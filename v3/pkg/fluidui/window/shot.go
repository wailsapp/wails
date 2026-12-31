package window

import (
	"fmt"
	"os"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// shotSettleFrames lets what lays itself out over a few frames finish before the
// picture is taken.
const shotSettleFrames = 30

// shotLoadLimit is how long a shot waits for actions: one that never ends must not
// stop the picture.
const shotLoadLimit = 5 * time.Second

// The size of a Wails window that did not ask for one.
const (
	defaultWidth  = 800
	defaultHeight = 600
)

// NewWindow creates a Wails-owned native toolkit window. The host initialises
// GPU rendering, scaling, input, accessibility, and orderly renderer shutdown.
//
// Outside production builds, wails3 shot asks through the environment for a
// picture of the first window instead: a real window, off the screen, draws it on
// whatever graphics device there is, and the process ends.
func NewWindow(app *application.App, options WindowOptions) (*Window, error) {
	shot, requested := uihost.RequestedShot()
	if !requested || !shotsEnabled || options.NewView == nil {
		options.keepSize = remembersSize(&options.Window)
		follow := keepsPlace(&options.Window)
		keepsWidgets(&options)
		window, err := newWindow(app, options)
		if err == nil {
			follow(window)
		}
		return window, err
	}
	if !claimShot() {
		// The picture is of the first window. Another would write the same file and
		// end the process when it is drawn, so it may be the one in the picture.
		besideShot(&options)
		return newWindow(app, options)
	}
	options.FrameLimit, options.ScreenshotPath = shotSettleFrames, shot.Path
	shotWindow(&options, shot)
	window, err := newWindow(app, options)
	if err != nil {
		return nil, err
	}
	// Windows cuts a window to the screen as it makes one.
	window.Native.OnWindowEvent(events.Common.WindowShow, func(*application.WindowEvent) {
		window.Native.SetSize(options.Window.Width, options.Window.Height)
	})
	go func() {
		<-window.Done()
		// What the view started, such as a load event's action, finishes first, as it
		// does when an application quits.
		settleKeeps()
		endProcess(window.Err())
	}()
	return window, nil
}

// shotTaker is set once a window has taken the picture.
var shotTaker atomic.Bool

// claimShot reports whether this window is the one to take the picture: the first.
func claimShot() bool { return shotTaker.CompareAndSwap(false, true) }

// besideShot keeps a window that is not in the picture out of the way: hidden, off
// the screen, and not remembering a size or place.
func besideShot(options *WindowOptions) {
	window := &options.Window
	window.Hidden, window.ShowInactive = true, true
	window.InitialPosition, window.X, window.Y = application.WindowXY, offScreen, offScreen
}

// offScreen is far past any display, so that nobody sees the window take the picture.
const offScreen = -32000

// shotWindow makes a real window draw what was asked for. It has no frame, which
// leaves all of its size to the content. A side the shot asked for, or one the window
// fixes, is held at that size, or a window taller than the screen would be cut to fit; a
// side the window takes from its content is left to it, as it would be on screen.
func shotWindow(options *WindowOptions, shot uihost.Shot) {
	window := &options.Window
	freeWidth, freeHeight := window.SizesToContent()
	if shot.Width > 0 || !freeWidth {
		window.Width = firstPositive(shot.Width, window.Width, defaultWidth)
		window.MinWidth, window.MaxWidth = window.Width, window.Width
	}
	if shot.Height > 0 || !freeHeight {
		window.Height = firstPositive(shot.Height, window.Height, defaultHeight)
		if runtime.GOOS == "windows" {
			window.Height-- // Windows adds a row to a frameless window
		}
		window.MinHeight, window.MaxHeight = window.Height, window.Height
	}
	window.Frameless, window.ShowInactive = true, true
	// A window that starts hidden, as a tray application's panel does, still draws the
	// picture: this one is off the screen, and macOS draws no window that is not shown.
	window.Hidden = false
	// Nothing is behind a picture: a see-through window would show black where the
	// desktop would be, so the picture is of the window as it is drawn on a solid page.
	window.BackgroundType, window.Mac.Backdrop = application.BackgroundTypeSolid, application.MacBackdropNormal
	window.Windows.DisableFramelessWindowDecorations = true
	window.InitialPosition, window.X, window.Y = application.WindowXY, offScreen, offScreen
	newView := options.NewView
	options.NewView = func() (*View, error) {
		view, err := newView()
		if err == nil && view != nil && view.UI != nil {
			// A picture shows where motion ends, and what a load action sets or an
			// image's source names, however long it took, up to a limit: one that never
			// ends must not stop the picture.
			view.UI.ReducedMotion = true
			for wait := time.Now().Add(shotLoadLimit); (view.UI.ActionsBusy(uihost.Key{}) || view.UI.ImagesBusy(uihost.Key{})) && time.Now().Before(wait); {
				time.Sleep(time.Millisecond)
			}
		}
		// Only a view that follows the system: one that chose light or dark is drawn so.
		if err == nil && view != nil && view.host.Preferences != nil && view.host.Preferences.Fields&fluidui.PreferenceColorScheme != 0 {
			// The picture is light unless asked otherwise, whatever the system's
			// appearance is, and that is not to change it on the first frame.
			theme := shotTheme(view, shot.Dark)
			view.host.Preferences.Light, view.host.Preferences.Dark = theme, theme
			view.Theme = theme
		}
		return view, err
	}
}

func endProcess(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

func shotTheme(view *View, dark bool) fluidui.Theme {
	theme := view.Theme
	// --dark is for a view that follows the system; one that chose is drawn as it chose.
	if preferences := view.host.Preferences; preferences != nil && preferences.Fields&fluidui.PreferenceColorScheme != 0 {
		theme = preferences.Light
		if dark {
			theme = preferences.Dark
		}
	}
	if theme == (fluidui.Theme{}) {
		theme = borealis.Light()
	}
	return theme
}

func firstPositive(values ...int) int {
	for _, value := range values {
		if value > 0 {
			return value
		}
	}
	return 0
}
