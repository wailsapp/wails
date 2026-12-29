package window

import (
	"errors"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// ErrUnsupportedPlatform reports that the native Wails toolkit host is unavailable.
var ErrUnsupportedPlatform = errors.New("FluidUI native Wails windows require Windows, macOS with cgo, or Linux GTK4 with cgo (without server, gtk3, or mobile tags)")

// View owns a retained UI. Its fields and callbacks belong to the render thread
// after NewView returns (the native main thread on desktop hosts). Change Theme
// from a UI callback to restyle live controls.
type View struct {
	UI    *fluidui.UI
	Theme fluidui.Theme
	// OnThemeFrame receives each theme shown while Theme changes, including the
	// steps of a morph, for colours resolved ahead of paint.
	OnThemeFrame func(fluidui.Theme)
	// FontData optionally supplies the embedded primary text face. Empty uses Inter.
	FontData []byte
	// MonoFontData and MonoBoldFontData optionally replace the monospace faces code
	// is drawn in. Empty uses the bundled Ioskeley Mono.
	MonoFontData, MonoBoldFontData []byte
	// FontSmoothing chooses how heavily text is drawn: fluidui.FontSmoothingAntialiased,
	// the default, or fluidui.FontSmoothingMacOS for the heavier strokes of macOS's own
	// font smoothing. It is read once, as the window opens.
	FontSmoothing fluidui.FontSmoothing
	// DragDrop supplies native tab/workspace transfers. Coordinates
	// are logical content coordinates; callbacks run on the native view thread.
	DragDrop     *DragDrop
	WindowChrome *WindowChrome
	// Layout is called when the logical window size changes, before layout/input.
	// With nil Layout, a flex root can use UI.Viewport directly.
	Layout func(width, height int) error
	// Update applies queued work; return true when it changed the visible UI.
	Update func() bool
	// OnSystemPreferences makes the theme the application's own: Theme stays what the
	// application sets, and this hears each change to the desktop's settings instead, on
	// the render thread, to act on as it likes. Reduced motion is still followed.
	OnSystemPreferences func(fluidui.SystemPreferences)
	// NextUpdate optionally declares application work after a settled frame.
	// Zero keeps continuous updates, a positive delay schedules a deadline, and
	// a negative delay waits for input or Invalidate. Nil preserves continuous
	// polling whenever Update is supplied. Toolkit animations remain automatic.
	// Continuous updates poll at 60 Hz until Update reports a change, and follow the
	// display, at whatever its rate is, while it goes on reporting them.
	NextUpdate func() time.Duration
	host       stage.HostOptions
	// sidebar is the opacity a see-through window gives the theme's sidebar: none where
	// the system blurs the backdrop, and a tint where it does not.
	sidebar uint8
	// themeAtOnce shows the next Theme without a morph; see ShowTheme.
	themeAtOnce bool
	raise       func() // brings the window forward, for automation
	dropped     func(paths []string, x, y int, target string)
	wakeMu      sync.Mutex
	wake        func()
	// Close releases view-owned resources after rendering stops.
	Close func()
}

// DragDrop uses opaque application-owned tokens to move content between native
// windows. Reject unknown tokens. Prepare runs once the native drag threshold is passed.
// End reports the native transport result. dropped does not establish that an application
// Drop accepted the token: track that acknowledgement separately. An unacknowledged,
// uncancelled End can create a detached window. Native cancellation sets cancelled.
// Native transfers are supported on Windows, macOS and Linux GTK4.
type DragDrop struct {
	Prepare func(x, y float64) string
	// CanLeave reports whether the press at x, y may leave the window, on Windows
	// and macOS, where a drag inside its window stays the workspace's own until the
	// pointer leaves. Nil allows it.
	CanLeave func(x, y float64) bool
	// Label supplies a short title for the native drag preview.
	Label func(token string) string
	Over  func(token string, x, y float64) bool
	Leave func()
	Drop  func(token string, x, y float64) bool
	End   func(token string, dropped, cancelled bool)
}

// WindowOptions configures a Wails window and creates its toolkit content.
type WindowOptions struct {
	Window  application.WebviewWindowOptions
	NewView func() (*View, error)
	OnError func(error)
	// OnEvent runs on the Wails event goroutine. Enqueue changes for View.Update.
	OnEvent func(*application.CustomEvent)
	// FrameLimit closes the native host after this many rendered frames; zero runs continuously.
	FrameLimit int
	// ScreenshotPath saves the final native framebuffer as PNG; requires FrameLimit > 0.
	ScreenshotPath string
	// keepSize is true when an earlier run's size outranks SizeToContent.
	keepSize bool
	// instead is for a window that the application can do without, so that it fails is no
	// reason to end the process. If it cannot be drawn at all, this opens something in its
	// place, and reports whether there is such a thing. It is not run on the main thread.
	instead func() bool
}

// Window exposes the registered Wails window and renderer completion.
type Window struct {
	Native  *application.WebviewWindow
	done    <-chan struct{}
	failure func() error
	sized   *atomic.Pointer[[2]int] // what SizeToContent came to
}

func (w *Window) Done() <-chan struct{} { return w.done }
func (w *Window) Err() error            { return w.failure() }

// WindowChrome supplies hit testing for frameless native windows on Linux GTK4.
// Drag excludes interactive controls. The host supplies a five-pixel resize edge.
// Callbacks run on the GTK thread and must not block.
type WindowChrome struct {
	Frameless func() bool
	Drag      func(x, y float64) bool
}

// Host is what this module's tools can set on the view, behind a key they alone
// can name.
func (v *View) Host(uihost.Key) *stage.HostOptions { return &v.host }

// FollowSystemTheme makes the view light or dark as the desktop is, drawn in light or
// dark, as a window made by Content is: it starts in the one the desktop has and changes
// when the desktop does, and wails3 shot --dark draws it dark. Setting Theme afterwards
// shows another until the desktop changes again. It has no effect with
// OnSystemPreferences set, which makes the theme the application's own.
func (v *View) FollowSystemTheme(light, dark fluidui.Theme) {
	fields := fluidui.PreferenceColorScheme | fluidui.PreferenceHighContrast | fluidui.PreferenceReducedMotion | fluidui.PreferenceTextScale | fluidui.PreferenceLocale | fluidui.PreferenceWeekStart | fluidui.PreferenceHourCycle
	v.Theme = light
	v.host.Preferences = stage.FollowSystemPreferences(light, dark, fields)
}

// ShowTheme makes theme the view's Theme and shows it at once, where setting Theme
// morphs to it: for a theme that follows the pointer, which a morph would trail
// behind. Call it on the render thread, as setting Theme is. Experimental.
func (v *View) ShowTheme(theme fluidui.Theme) { v.Theme, v.themeAtOnce = theme, true }

// Invalidate schedules layout and painting after programmatic changes. It is
// safe to call from a worker, but widget mutations still belong to the UI thread.
// Workers should enqueue their changes for Update, then call Invalidate.
func (v *View) Invalidate() {
	v.wakeMu.Lock()
	wake := v.wake
	v.wakeMu.Unlock()
	if wake != nil {
		wake()
	}
}
func (v *View) setWake(wake func()) { v.wakeMu.Lock(); v.wake = wake; v.wakeMu.Unlock() }

// applyDefaults gives a view the Borealis skin unless it chose another, and
// turns on that skin's transitions unless it set UI.Motion. The system's reduced
// motion setting still overrides them.
func (v *View) applyDefaults() {
	if v.UI.Skin() == nil {
		v.UI.SetSkin(borealis.Skin())
	}
	v.UI.UseSkinMotion()
}
