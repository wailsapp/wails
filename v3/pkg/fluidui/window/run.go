package window

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// ErrDisabled reports that the experimental toolkit is switched off.
var ErrDisabled = errors.New("FluidUI is turned off by " + features.FluidUIEnv + "=0")

// keepSettleLimit is how long quitting waits for fluidui.Keep to finish saving.
const keepSettleLimit = 3 * time.Second

// Option changes how Content shows its element.
type Option func(*settings)

type settings struct {
	skin           string
	family         *skins.Family
	view           []func(*View)
	frameLimit     int
	screenshotPath string
}

// Skin chooses the look by family name: skins.Borealis, the default, or
// skins.Australis. The window follows the system's light or dark appearance. Any other
// name is an error, as is using it with Theme.
func Skin(family string) Option {
	return func(s *settings) { s.skin = family }
}

// Theme chooses a look of your own, from skins.ParseTheme, in place of Skin, so using
// both is an error. The window follows the system's light or dark appearance in the
// same way.
func Theme(family skins.Family) Option {
	return func(s *settings) { s.family = &family }
}

// FontSmoothing chooses how heavily text is drawn: fluidui.FontSmoothingAntialiased, the
// default, or fluidui.FontSmoothingMacOS, which thickens strokes as macOS's own font
// smoothing does, most of all for light text on a dark background.
func FontSmoothing(smoothing fluidui.FontSmoothing) Option {
	return WithView(func(v *View) { v.FontSmoothing = smoothing })
}

// WithView changes the View before it starts, for what these options do not
// cover: Update, Theme, FontData or Close.
func WithView(change func(*View)) Option {
	return func(s *settings) { s.view = append(s.view, change) }
}

// Capture closes the window after frameLimit frames and saves the last as a PNG at
// path. Only this module's tools can use it.
func Capture(_ uihost.Key, frameLimit int, path string) Option {
	return func(s *settings) { s.frameLimit, s.screenshotPath = frameLimit, path }
}

func collect(options []Option) *settings {
	s := &settings{}
	for _, option := range options {
		option(s)
	}
	return s
}

// Content is what a GPU window shows: the element content returns.
//
//	func main() {
//		app := application.New(application.Options{Name: "Notes"})
//		app.Window.NewFluidWindow(application.FluidWindowOptions{
//			Title: "Notes", Width: 900, Height: 600,
//			Content: window.Content(func() fluidui.Element {
//				return fluidui.FlexColumn("root", fluidui.Text("hello", "Hello")).Padding(24)
//			}),
//		})
//		if err := app.Run(); err != nil {
//			log.Fatal(err)
//		}
//	}
//
// content runs once for each window, before its first frame. The element it returns
// fills the window unless it sets its own size. Callbacks on its widgets run on the UI
// thread. Everything about the window is in application.FluidWindowOptions, and only the
// look is here, because the application package does not know the toolkit.
//
// A look that cannot be used, or a toolkit that is switched off, comes back from
// app.Run. Content that returns no element, or a failure before the first window
// starts, ends the process with status 1, with the reason on stderr at once, because
// the application is by then running. Someone who started the application from a
// desktop, with stderr going nowhere they can read, also gets a dialog, which SIGTERM
// or SIGINT ends. A window that fails once another is running says so the same way,
// and the application goes on.
//
// When the application quits, however it quits, saves from fluidui.Keep and queued actions
// have finished, or had a few seconds to, before its OnShutdown functions run. That is
// where to close what main opened: on macOS app.Run does not return, so code after
// it, and a defer in main, may never run.
func Content(content func() fluidui.Element, options ...Option) application.Content {
	return hosted{content: content, settings: collect(options)}
}

// Retained is what a window shows when the application keeps its own View, built up
// front or as the window opens, rather than describing it with an Element: an editor or
// anything else that holds a UI of its own. newView runs on the render thread as the
// window opens.
func Retained(newView func() (*View, error), options ...Option) application.Content {
	return hosted{settings: collect(options), view: newView}
}

// hosted is what Content and Retained return.
type hosted struct {
	content  func() fluidui.Element
	settings *settings
	view     func() (*View, error)
}

func (h hosted) NewWindow(app *application.App, options application.WebviewWindowOptions) (*application.WebviewWindow, error) {
	// An application that uses FluidUI has chosen it: only WAILS_EXP_FLUIDUI=0 stops it.
	if features.FluidUIDisabled() {
		return nil, ErrDisabled
	}
	if app == nil || h.content == nil && h.view == nil {
		return nil, errors.New("a window needs an application and content")
	}
	if err := h.settings.checkLook(); err != nil {
		return nil, err
	}
	window, err := NewWindow(app, h.windowOptions(options))
	if err != nil {
		return nil, err
	}
	return window.Native, nil
}

func (h hosted) windowOptions(options application.WebviewWindowOptions) WindowOptions {
	newView := h.view
	if newView == nil {
		newView = func() (*View, error) { return newContentView(h.content, h.settings) }
	}
	return WindowOptions{Window: options, FrameLimit: h.settings.frameLimit, ScreenshotPath: h.settings.screenshotPath, NewView: newView}
}

// seeThrough reports a window with something behind its page to show: a backdrop on
// macOS, or a background that is not solid elsewhere.
func seeThrough(options application.WebviewWindowOptions) bool {
	if runtime.GOOS == "darwin" {
		return options.Mac.Backdrop != application.MacBackdropNormal
	}
	return options.BackgroundType != application.BackgroundTypeSolid
}

// tintedSidebar is how opaque a see-through window's sidebar is where nothing blurs the
// backdrop: enough to read it as a surface of its own, with the desktop showing faintly.
const tintedSidebar = 210

// frostedSidebar is how opaque it is over a compositor's blur, which, unlike the
// materials of macOS and Windows, has no tint of its own: the colour of the theme's
// sidebar over the frosted desktop.
const frostedSidebar = 170

// sidebarOpacity is how opaque a see-through window paints the theme's sidebar. macOS
// blurs a translucent or Liquid Glass backdrop, and Windows a translucent one with Mica
// or Acrylic, so there the sidebar is cleared and the system's frosted glass is the
// sidebar. On Linux, KWin blurs behind a translucent window when asked, which
// compositorBlurs reports, and the sidebar is a tint of its colour over that. A transparent
// backdrop, or a compositor with no blur, blurs nothing: a cleared sidebar would be a
// hole onto the desktop, so it keeps a stronger tint.
func sidebarOpacity(options application.WebviewWindowOptions, compositorBlurs bool) uint8 {
	switch runtime.GOOS {
	case "darwin":
		if options.Mac.Backdrop == application.MacBackdropTranslucent || options.Mac.Backdrop == application.MacBackdropLiquidGlass {
			return 0
		}
	case "windows":
		if options.BackgroundType == application.BackgroundTypeTranslucent && options.Windows.BackdropType != application.None {
			return 0
		}
	default:
		if options.BackgroundType == application.BackgroundTypeTranslucent && compositorBlurs {
			return frostedSidebar
		}
	}
	return tintedSidebar
}

// clearPage takes the page away from a theme, so the backdrop shows behind it, and gives
// the sidebar the opacity sidebar, and leaves everything drawn on them alone. A colour
// that already has some transparency is a tint someone chose, and stays.
func clearPage(theme fluidui.Theme, sidebar uint8) fluidui.Theme {
	if theme.Background.A == 255 {
		theme.Background.A = 0
	}
	if theme.Sidebar.A == 255 {
		theme.Sidebar.A = sidebar
	}
	return theme
}

// showBehindPage makes the view's page see-through, in every theme it can change to,
// with the sidebar as opaque as sidebar.
func (v *View) showBehindPage(sidebar uint8) {
	v.sidebar = sidebar
	v.Theme = clearPage(v.Theme, sidebar)
	if preferences := v.host.Preferences; preferences != nil {
		preferences.Light, preferences.Dark = clearPage(preferences.Light, sidebar), clearPage(preferences.Dark, sidebar)
	}
	if v.OnThemeFrame != nil {
		v.OnThemeFrame(v.Theme)
	}
}

// invisibleTitleBar is the height of the strip that moves a window on macOS, where
// Mac.InvisibleTitleBarHeight asks for one and there is no title bar to hold.
func invisibleTitleBar(options application.WebviewWindowOptions) int {
	if options.Frameless || options.Mac.TitleBar.AppearsTransparent {
		return options.Mac.InvisibleTitleBarHeight
	}
	return 0
}

// checkLook refuses a look that would quietly be something else.
func (s *settings) checkLook() error {
	if _, ok := skins.Lookup(s.skin); !ok {
		return fmt.Errorf("unknown skin %q: use skins.Borealis or skins.Australis, or window.Theme for a look of your own", s.skin)
	}
	if s.skin != "" && s.family != nil {
		return fmt.Errorf("window.Skin(%q) and window.Theme both choose the look: keep one", s.skin)
	}
	return nil
}

func newContentView(content func() fluidui.Element, s *settings) (*View, error) {
	family, ok := skins.Lookup(s.skin)
	if s.family != nil {
		family, ok = *s.family, true
	}
	if !ok {
		return nil, fmt.Errorf("unknown skin %q", s.skin)
	}
	root := content()
	if root.Widget == nil {
		return nil, errors.New("the window's content returned no element")
	}
	model := fluidui.NewUI()
	model.SetSkin(family.Skin)
	if err := model.AddTree(fillsWindow(root)); err != nil {
		return nil, err
	}
	fields := fluidui.PreferenceColorScheme | fluidui.PreferenceHighContrast | fluidui.PreferenceReducedMotion | fluidui.PreferenceTextScale | fluidui.PreferenceLocale | fluidui.PreferenceWeekStart | fluidui.PreferenceHourCycle
	view := &View{UI: model, Theme: family.Light}
	view.host.Preferences = stage.FollowSystemPreferences(family.Light, family.Dark, fields)
	for _, change := range s.view {
		change(view)
	}
	return view, nil
}

// fillsWindow sizes a root that did not choose a size for itself.
func fillsWindow(root fluidui.Element) fluidui.Element {
	style := root.Widget.Flex
	if style == nil || style.Width.Unit == fluidui.AutoLength {
		root = root.Width(fluidui.Percent(100))
	}
	if style == nil || style.Height.Unit == fluidui.AutoLength {
		root = root.Height(fluidui.Percent(100))
	}
	return root
}

// settleAtShutdown adds settleKeeps to an application's shutdown once. The closing of
// the last window has settled what was in progress by then, ahead of the application's
// own OnShutdown. This catches what a worker started after that, with the application
// still open for a web window or a tray.
var settleAtShutdown sync.Once

func settleKeeps() { fluidui.SettleKeeps(uihost.Key{}, keepSettleLimit) }
