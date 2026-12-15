package window

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// shotScale is what a Retina window would draw, so that small text can be read.
const shotScale = 2

// shotSettleFrames lets what lays itself out over a few frames finish.
const shotSettleFrames = 3

// shotLoadLimit is how long a shot waits for actions: one that never ends must not
// stop the picture.
const shotLoadLimit = 5 * time.Second

// The size of a Wails window that did not ask for one.
const (
	defaultWidth  = 800
	defaultHeight = 600
)

// NewWindow creates a Wails-owned native toolkit window. The host initializes
// GPU rendering, scaling, input, accessibility, and orderly renderer shutdown.
//
// Outside production builds, wails3 shot asks through the environment for a
// picture of the first window instead: it is drawn on the CPU, with no window and
// no GPU, and the process ends. Where the CPU renderer's libraries are missing, as
// they are on a Windows machine without them installed, a real window off the screen
// takes the picture, on whatever device there is.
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
	if probe, err := fluidui.NewRenderer(1, 1, 1, fluidui.NeutralLight()); err == nil {
		probe.Close()
		endProcess(takeShot(shot, options))
	}
	const settleFrames = 30
	options.FrameLimit, options.ScreenshotPath = settleFrames, shot.Path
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
		endProcess(window.Err())
	}()
	return window, nil
}

// offScreen is far past any display, so that nobody sees the window take the picture.
const offScreen = -32000

// shotWindow makes a real window draw what was asked for. It has no frame, which
// leaves all of its size to the content, as the picture the CPU draws has, and Windows
// adds a row to a frameless window. Its limits are its size, or a window taller than
// the screen would be cut to fit.
func shotWindow(options *WindowOptions, shot uihost.Shot) {
	window := &options.Window
	window.Width = firstPositive(shot.Width, window.Width, defaultWidth)
	window.Height = firstPositive(shot.Height, window.Height, defaultHeight)
	if runtime.GOOS == "windows" {
		window.Height--
	}
	window.MinWidth, window.MaxWidth = window.Width, window.Width
	window.MinHeight, window.MaxHeight = window.Height, window.Height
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
		// Only a view that follows the system: one that chose light or dark is drawn so.
		if err == nil && view != nil && view.host.Preferences != nil && view.host.Preferences.Fields&fluidui.PreferenceColorScheme != 0 {
			// The picture is light unless asked otherwise, whatever the system's
			// appearance is, and that is not to change it on the first frame.
			preferences := view.host.Preferences
			if shot.Dark {
				preferences.Light = preferences.Dark
			}
			preferences.Dark = preferences.Light
			view.Theme = preferences.Light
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

// takeShot builds the window's view and draws it. An application can be running
// nothing yet: the services it has not started are not in the picture.
func takeShot(shot uihost.Shot, options WindowOptions) (err error) {
	view, err := options.NewView()
	if err != nil {
		return err
	}
	if view == nil || view.UI == nil {
		return fmt.Errorf("NewView must return a non-nil View and UI")
	}
	if view.Close != nil {
		defer view.Close()
	}
	defer view.UI.Close()
	width, height := firstPositive(shot.Width, options.Window.Width, defaultWidth), firstPositive(shot.Height, options.Window.Height, defaultHeight)
	view.Theme = shotTheme(view, shot.Dark)
	if err := view.Theme.Validate(); err != nil {
		return err
	}
	view.applyDefaults()
	view.UI.ReducedMotion = true
	registerShotFonts()
	width, height, err = shotContentSize(view, shot, options.Window, width, height)
	if err != nil {
		return err
	}
	renderer, err := fluidui.NewRenderer(width*shotScale, height*shotScale, shotScale, view.Theme)
	if err != nil {
		return err
	}
	defer renderer.Close()
	viewport := fluidui.Rect{W: float64(width), H: float64(height)}
	view.UI.Viewport = viewport
	if view.Layout != nil {
		if err := view.Layout(width, height); err != nil {
			return err
		}
	}
	for frame := range shotSettleFrames {
		// What a load action sets belongs in the picture, however long it took, and so do
		// the pictures an image's source names.
		for wait := time.Now().Add(shotLoadLimit); (view.UI.ActionsBusy(uihost.Key{}) || view.UI.ImagesBusy(uihost.Key{})) && time.Now().Before(wait); {
			time.Sleep(time.Millisecond)
		}
		view.UI.Flush()
		if view.Update != nil {
			view.Update()
		}
		view.UI.Update(time.Duration(frame) * 16 * time.Millisecond)
		renderer.Clear()
		view.UI.DrawViewport(renderer, viewport)
	}
	return writePNG(shot.Path, renderer)
}

// shotContentSize gives a picture of a window that sizes to its content the size that
// window opens at. A size the shot asked for stands, as a Width in the options does.
func shotContentSize(view *View, shot uihost.Shot, window application.WebviewWindowOptions, width, height int) (int, int, error) {
	freeWidth, freeHeight := window.SizesToContent()
	if !freeWidth && !freeHeight {
		return width, height, nil
	}
	measurer, err := fluidui.NewRenderer(1, 1, shotScale, view.Theme)
	if err != nil {
		return 0, 0, err
	}
	defer measurer.Close()
	defer view.UI.SetRendererMeasurer(nil)
	view.UI.SetRendererMeasurer(measurer)
	if err := view.UI.Layout(fluidui.Rect{W: float64(width), H: float64(height)}); err != nil {
		return 0, 0, err
	}
	window.Width, window.Height = width, height
	width, height = window.FitContent(application.Rect{}, func(atWidth, atHeight int) (int, int) {
		x, y := view.UI.NaturalSize(uihost.Key{}, float64(atWidth), float64(atHeight))
		return firstPositive(shot.Width, int(math.Ceil(x))), firstPositive(shot.Height, int(math.Ceil(y)))
	})
	return width, height, nil
}

func shotTheme(view *View, dark bool) fluidui.Theme {
	theme := view.Theme
	// --dark is for a view that follows the system; one that chose is drawn as it chose.
	if dark && view.host.Preferences != nil && view.host.Preferences.Fields&fluidui.PreferenceColorScheme != 0 {
		theme = view.host.Preferences.Dark
	}
	if theme == (fluidui.Theme{}) {
		theme = borealis.Light()
	}
	return theme
}

func writePNG(path string, renderer *fluidui.Renderer) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	if err := png.Encode(file, renderer.Image()); err != nil {
		return err
	}
	return file.Close()
}

// registerShotFonts gives the CPU renderer the faces a window has. Without them
// the picture still draws, in a system font that lays out differently.
func registerShotFonts() {
	folder, err := os.MkdirTemp("", "wails-shot-")
	if err != nil {
		return
	}
	data, err := assets.Fonts.ReadFile("Inter.ttf")
	if err != nil {
		return
	}
	path := filepath.Join(folder, "Inter.ttf")
	if os.WriteFile(path, data, 0o600) == nil {
		_ = fluidui.RegisterFont(path) // the file stays until the system clears its temporary folder
	}
}

func firstPositive(values ...int) int {
	for _, value := range values {
		if value > 0 {
			return value
		}
	}
	return 0
}
