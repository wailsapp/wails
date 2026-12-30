//go:build darwin && !ios

package wailsui

import (
	"errors"
	"fmt"
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/macos"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/application"
	"image/png"
	"math"
	"os"
	"sync"
	"time"
	"unsafe"
)

type point struct{ X, Y float64 }
type size struct{ Width, Height float64 }
type rect struct {
	Origin point
	Size   size
}
type nsRange struct{ Location, Length uintptr }

var sel = objc.RegisterName
var views sync.Map

type surface struct {
	schedule           frameSchedule
	drag               desktopDrag
	window             *application.WebviewWindow
	result             *Window
	options            Options
	session            Session
	renderer           *gpu.HostedMetalGame
	closeAccessibility func() error
	closeWebViews      func()
	closed             bool
	frames             int
	closeErr           error
	accessibility      *macos.Adapter // AppKit main-thread access only
	native, view       objc.ID
	displayLink        objc.ID // nil before macOS 14
	keyUpMonitor       objc.ID
	linkWanted         bool
	linkPaused         bool
	mu                 sync.Mutex
	input              []gpu.HostInput
	focused            bool
	cursor             int
	marked             string
	opening            bool    // drawing the frame the window opens with
	backdrop           objc.ID // the view holding the window's backdrop, until it is back
	selection          hostedIMESelection
	caret              rect
	drawn              [2]int // the size in pixels the last frame was drawn for
	redraw             bool   // the window may have lost its picture; main thread
}

func newSurface(window *application.WebviewWindow, result *Window, options Options) (_ *surface, err error) {
	if err := registerContentView(); err != nil {
		return nil, err
	}
	native := objc.ID(uintptr(window.NativeWindow()))
	original := objc.Send[objc.ID](native, sel("contentView"))
	frame := objc.Send[rect](original, sel("bounds"))
	view := objc.Send[objc.ID](objc.ID(contentClass), sel("alloc"))
	view = objc.Send[objc.ID](view, sel("initWithFrame:"), frame)
	host := &surface{window: window, result: result, options: options, native: native, view: view, cursor: -1}
	views.Store(view, host)
	objc.Send[struct{}](view, sel("setAutoresizingMask:"), uintptr(18))
	if options.Transparent {
		host.backdrop = original
		objc.Send[struct{}](original, sel("retain"))
	}
	objc.Send[struct{}](native, sel("setContentView:"), view)
	if options.Window.EnableFileDrop {
		host.acceptFileDrops()
	}
	objc.Send[struct{}](native, sel("makeFirstResponder:"), view)
	objc.Send[struct{}](view, sel("release"))
	host.installCommandKeyUpMonitor()

	defer func() {
		if err != nil {
			host.stop()
		}
	}()
	host.session, err = options.NewSession(host.metrics())
	if err != nil {
		return nil, err
	}
	if host.session.Game == nil {
		return nil, fmt.Errorf("wailsui session returned no game")
	}
	game, closeAccessibility, err := attachAccessibility(host.session.Game, host.session.Accessibility, host)
	if err != nil {
		return nil, err
	}
	host.closeAccessibility = closeAccessibility
	game, host.closeWebViews = attachWebViews(game, host.session.WebViews, host.window)
	host.renderer, err = gpu.NewHostedMetalGame(game, host)
	if err != nil {
		return nil, err
	}
	center := objc.Send[objc.ID](objc.ID(objc.GetClass("NSNotificationCenter")), sel("defaultCenter"))
	for _, name := range []string{"NSWindowDidBecomeKeyNotification", "NSWindowDidResignKeyNotification", "NSWindowDidMoveNotification", "NSWindowDidResizeNotification", "NSWindowDidDeminiaturizeNotification", "NSWindowDidChangeScreenNotification", "NSWindowDidChangeOcclusionStateNotification"} {
		notification := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), sel("stringWithUTF8String:"), name)
		objc.Send[struct{}](center, sel("addObserver:selector:name:object:"), host.view, sel("fluiduiWake:"), notification, host.native)
	}
	// A display can wake without a key-window or occlusion change. Ask for
	// the retained picture again even if the application has nothing to paint.
	workspace := workspaceNotificationCenter()
	for _, name := range []string{"NSWorkspaceDidWakeNotification", "NSWorkspaceScreensDidWakeNotification"} {
		notification := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), sel("stringWithUTF8String:"), name)
		objc.Send[struct{}](workspace, sel("addObserver:selector:name:object:"), host.view, sel("fluiduiWake:"), notification, objc.ID(0))
	}
	host.followDisplay()
	host.schedule.flushPosted = host.flushPosted
	host.schedule.init(host.session.Game, host.frame)
	host.schedule.wake()
	return host, nil
}

func workspaceNotificationCenter() objc.ID {
	workspace := objc.Send[objc.ID](objc.ID(objc.GetClass("NSWorkspace")), sel("sharedWorkspace"))
	return objc.Send[objc.ID](workspace, sel("notificationCenter"))
}

// displayStall is how long a window that wants frames waits for a display link before
// drawing without it, and so the rate of a window whose link is not running: a link
// stops with its view, and is paused for a window nobody can see, and the application
// still has to run.
const displayStall = 250 * time.Millisecond

// nsWindowOcclusionStateVisible is set while any of a window is on screen.
const nsWindowOcclusionStateVisible = 1 << 1

// followDisplay gives the schedule what paces this window's frames. A view's display
// link goes with the view from one display to another, and across a change of refresh
// rate, and is there from macOS 14. Before that the timer runs at the rate of the
// window's screen.
func (s *surface) followDisplay() {
	s.schedule.displayPaced, s.schedule.stall, s.schedule.period = true, displayStall, s.screenPeriod
	modes, err := commonRunLoopModes()
	if err != nil || !objc.Send[bool](s.view, sel("respondsToSelector:"), sel("displayLinkWithTarget:selector:")) {
		return
	}
	link := objc.Send[objc.ID](s.view, sel("displayLinkWithTarget:selector:"), s.view, sel("fluiduiTick:"))
	if link == 0 {
		return
	}
	s.displayLink, s.linkPaused = objc.Send[objc.ID](link, sel("retain")), true
	objc.Send[struct{}](s.displayLink, sel("setPaused:"), true)
	objc.Send[struct{}](s.displayLink, sel("addToRunLoop:forMode:"), objc.Send[objc.ID](objc.ID(objc.GetClass("NSRunLoop")), sel("mainRunLoop")), modes)
	s.schedule.continuous = func(active bool) {
		s.linkWanted = active
		s.updateDisplayLink()
	}
}

// updateDisplayLink runs the link while frames are wanted and could be seen. The link
// goes on ticking for a window that is entirely covered, at the display's full rate.
func (s *surface) updateDisplayLink() {
	if s.displayLink == 0 {
		return
	}
	paused := !s.linkWanted || objc.Send[uintptr](s.native, sel("occlusionState"))&nsWindowOcclusionStateVisible == 0
	if paused != s.linkPaused {
		s.linkPaused = paused
		objc.Send[struct{}](s.displayLink, sel("setPaused:"), paused)
	}
}

// releaseDisplayLink lets go of the link, which holds the view until it is invalidated.
func (s *surface) releaseDisplayLink() {
	if s.displayLink == 0 {
		return
	}
	objc.Send[struct{}](s.displayLink, sel("invalidate"))
	objc.Send[struct{}](s.displayLink, sel("release"))
	s.displayLink = 0
}

// commonRunLoopModes is the framework's own constant. An equal string will not do: a
// display link added for one stays silent, with nothing to say why.
func commonRunLoopModes() (objc.ID, error) {
	library, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return 0, err
	}
	modes, err := purego.Dlsym(library, "kCFRunLoopCommonModes")
	if err != nil {
		return 0, err
	}
	return **(**objc.ID)(unsafe.Pointer(&modes)), nil
}

// screenPeriod is one refresh of the window's screen, or displayStall for a window
// nobody can see, as with a display link. maximumFramesPerSecond is from macOS 12.
func (s *surface) screenPeriod() time.Duration {
	if objc.Send[uintptr](s.native, sel("occlusionState"))&nsWindowOcclusionStateVisible == 0 {
		return displayStall
	}
	screen := objc.Send[objc.ID](s.native, sel("screen"))
	if screen == 0 || !objc.Send[bool](screen, sel("respondsToSelector:"), sel("maximumFramesPerSecond")) {
		return refreshPeriod(0)
	}
	return refreshPeriod(float64(objc.Send[int](screen, sel("maximumFramesPerSecond"))))
}

// resized answers a change of the view's size. While a window's edge is being dragged
// the frame for the new size is drawn here, inside AppKit's resize: the renderer presents
// with the Core Animation transaction then, and this is the transaction with the new
// bounds in it. Drawn any later, the bounds reach the screen first, and the layer
// stretches the frame for the old size to fit them until the next one arrives.
func (s *surface) resized() {
	if s.renderer == nil || s.closed || s.frames == 0 || s.options.FrameLimit > 0 || desktopRendering != nil || !objc.Send[bool](s.native, sel("inLiveResize")) {
		s.schedule.wake()
		return
	}
	// AppKit sets a size more than once on its way through a resize.
	if m := s.metrics(); s.drawn != [2]int{m.PixelWidth, m.PixelHeight} {
		s.frame()
		s.schedule.aheadOfTick()
	}
}

func (s *surface) frame() {
	if s.closed {
		return
	}
	if !s.opening && !objc.Send[bool](s.native, sel("isVisible")) || objc.Send[bool](s.native, sel("isMiniaturized")) {
		s.schedule.suspend()
		return
	}
	if desktopRendering != nil {
		s.schedule.begin()
		s.schedule.afterFrame(true)
		return
	}
	s.schedule.begin()
	desktopRendering = s
	defer endDesktopFrame()
	err := s.renderer.Frame()
	if err != nil {
		s.finish(err)
		return
	}
	s.restoreBackdrop()
	if s.frames == 0 {
		if verifyErr := s.result.verifyDevice(desktopPolicy.policy); verifyErr != nil {
			s.finish(verifyErr)
			return
		}
	}
	s.schedule.afterFrame(s.options.FrameLimit > 0)
	s.frames++
	if s.options.FrameLimit > 0 && s.frames >= s.options.FrameLimit {
		if s.options.ScreenshotPath != "" {
			img, captureErr := s.renderer.Capture()
			err = captureErr
			if err == nil {
				file, openErr := os.Create(s.options.ScreenshotPath)
				err = openErr
				if err == nil {
					err = errors.Join(png.Encode(file, img), file.Close())
				}
			}
		}
		s.finish(err)
	}
}

// restoreBackdrop puts back the content view that holds a window's backdrop, with the
// surface as its child. The renderer takes the window's content view for its layer, in
// its first frame, so until then the surface has to be that view.
func (s *surface) restoreBackdrop() {
	if s.backdrop == 0 {
		return
	}
	frame := objc.Send[rect](s.view, sel("frame"))
	objc.Send[struct{}](s.view, sel("retain"))
	objc.Send[struct{}](s.native, sel("setContentView:"), s.backdrop)
	objc.Send[struct{}](s.view, sel("setFrame:"), frame)
	objc.Send[struct{}](s.backdrop, sel("addSubview:"), s.view)
	objc.Send[struct{}](s.view, sel("release"))
	objc.Send[struct{}](s.native, sel("makeFirstResponder:"), s.view)
	objc.Send[struct{}](s.backdrop, sel("release"))
	s.backdrop = 0
}

// beforeShow draws the first frame while the window is still off screen, so that it
// arrives with its content, and AppKit has something to work the shadow out from.
func (s *surface) beforeShow() {
	if desktopRendering != nil || s.options.FrameLimit > 0 {
		return // frames cannot nest, and a counted run ends on a frame somebody saw
	}
	s.opening = true
	s.frame()
	s.opening = false
	if mac := s.options.Window.Mac; s.options.Window.Frameless && mac.CornerRadius > 0 && mac.CornerType != application.MacWindowCornerTypeSquare {
		layer := objc.Send[objc.ID](s.view, sel("layer"))
		objc.Send[struct{}](layer, sel("setCornerRadius:"), mac.CornerRadius)
		objc.Send[struct{}](layer, sel("setMasksToBounds:"), true)
		objc.Send[struct{}](s.native, sel("setOpaque:"), false)
		objc.Send[struct{}](s.native, sel("setBackgroundColor:"), objc.Send[objc.ID](objc.ID(objc.GetClass("NSColor")), sel("clearColor")))
	}
	objc.Send[struct{}](objc.ID(objc.GetClass("CATransaction")), sel("flush"))
}
func (s *surface) finish(err error) {
	// Defer resource destruction until this frame has returned to AppKit.
	afterDesktopFrame(func() {
		if errors.Is(err, gpu.Termination) {
			err = nil
		}
		s.result.complete(errors.Join(err, s.stop()), s.options.OnError)
		s.window.Close()
	})
}
func (s *surface) stop() error {
	s.schedule.close()
	s.releaseDisplayLink()
	if s.closed {
		return s.closeErr
	}
	s.dragRelease(true)
	s.closed = true
	center := objc.Send[objc.ID](objc.ID(objc.GetClass("NSNotificationCenter")), sel("defaultCenter"))
	objc.Send[struct{}](center, sel("removeObserver:"), s.view)
	objc.Send[struct{}](workspaceNotificationCenter(), sel("removeObserver:"), s.view)
	if s.renderer != nil {
		s.renderer.Activate()
	}
	if s.closeWebViews != nil {
		s.closeWebViews()
		s.closeWebViews = nil
	}
	if s.session.Close != nil {
		s.session.Close()
		s.session.Close = nil
	}
	if s.closeAccessibility != nil {
		s.closeErr = errors.Join(s.closeErr, s.closeAccessibility())
		s.closeAccessibility = nil
	}
	if s.renderer != nil {
		s.closeErr = errors.Join(s.closeErr, s.renderer.Close())
		s.renderer = nil
	}
	if s.keyUpMonitor != 0 {
		objc.Send[struct{}](objc.ID(objc.GetClass("NSEvent")), sel("removeMonitor:"), s.keyUpMonitor)
		s.keyUpMonitor = 0
	}
	views.Delete(s.view)
	return s.closeErr
}
func (s *surface) NativeWindow() uintptr { return uintptr(s.native) }
func (s *surface) Dispatch(f func())     { application.InvokeSync(f) }
func (s *surface) metrics() Metrics {
	b := objc.Send[rect](s.view, sel("bounds"))
	scale := objc.Send[float64](s.native, sel("backingScaleFactor"))
	return Metrics{int(b.Size.Width), int(b.Size.Height), int(math.Round(b.Size.Width * scale)), int(math.Round(b.Size.Height * scale)), scale}
}
func (s *surface) NextFrame() gpu.HostFrame {
	var state gpu.HostFrame
	s.Dispatch(func() {
		m := s.metrics()
		s.drawn = [2]int{m.PixelWidth, m.PixelHeight}
		pointer := objc.Send[point](s.native, sel("mouseLocationOutsideOfEventStream"))
		pointer = objc.Send[point](s.view, sel("convertPoint:fromView:"), pointer, objc.ID(0))
		s.mu.Lock()
		s.input = append(s.input, gpu.HostInput{Kind: "pointer", X: pointer.X, Y: pointer.Y})
		s.mu.Unlock()
		x, y := s.window.Position()
		redraw := s.redraw || s.opening
		s.redraw = false
		state = gpu.HostFrame{Redraw: redraw, Width: float64(m.Width), Height: float64(m.Height), PixelWidth: m.PixelWidth, PixelHeight: m.PixelHeight, Scale: m.Scale, X: x, Y: y, Visible: s.opening || objc.Send[bool](s.native, sel("isVisible")), Focused: objc.Send[bool](s.native, sel("isKeyWindow")), Minimized: objc.Send[bool](s.native, sel("isMiniaturized")), Maximized: objc.Send[bool](s.native, sel("isZoomed")), Fullscreen: objc.Send[uintptr](s.native, sel("styleMask"))&(1<<14) != 0}
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	state.Input = s.input
	s.input = nil
	if s.focused && !state.Focused {
		state.Input = append(state.Input, gpu.HostInput{Kind: "focus-lost"})
	}
	s.focused = state.Focused
	return state
}
func (s *surface) enqueue(e gpu.HostInput) {
	defer s.schedule.wake()
	s.mu.Lock()
	s.input = append(s.input, e)
	s.mu.Unlock()
}
func (s *surface) pointer(event objc.ID) {
	p := objc.Send[point](event, sel("locationInWindow"))
	p = objc.Send[point](s.view, sel("convertPoint:fromView:"), p, objc.ID(0))
	s.enqueue(gpu.HostInput{Kind: "pointer", X: p.X, Y: p.Y})
}
func (s *surface) SetCursorShape(shape int) {
	s.mu.Lock()
	if s.cursor == shape {
		s.mu.Unlock()
		return
	}
	s.cursor = shape
	s.mu.Unlock()
	names := []string{"arrowCursor", "IBeamCursor", "crosshairCursor", "pointingHandCursor", "resizeLeftRightCursor", "resizeUpDownCursor", "crosshairCursor", "crosshairCursor", "openHandCursor", "operationNotAllowedCursor"}
	if shape < 0 || shape >= len(names) {
		shape = 0
	}
	s.Dispatch(func() {
		c := objc.Send[objc.ID](objc.ID(objc.GetClass("NSCursor")), sel(names[shape]))
		objc.Send[struct{}](c, sel("set"))
	})
}
func (s *surface) Command(name string, x, y int) {
	switch name {
	case "size":
		s.Dispatch(func() { objc.Send[struct{}](s.native, sel("setContentSize:"), size{float64(x), float64(y)}) })
	case "position":
		s.window.SetPosition(x, y)
	case "visible":
		if x != 0 {
			s.window.Show()
		} else {
			s.window.Hide()
		}
	case "fullscreen":
		if x != 0 {
			s.window.Fullscreen()
		} else {
			s.window.UnFullscreen()
		}
	case "minimize":
		s.window.Minimise()
	case "maximize":
		s.window.Maximise()
	case "restore":
		s.window.Restore()
	case "attention":
		s.window.Flash(true)
	}
}
func viewSurface(id objc.ID) *surface {
	v, ok := views.Load(id)
	if !ok {
		return nil
	}
	return v.(*surface)
}
func nativeText(v objc.ID) string {
	if objc.Send[bool](v, sel("isKindOfClass:"), objc.ID(objc.GetClass("NSAttributedString"))) {
		v = objc.Send[objc.ID](v, sel("string"))
	}
	return objc.Send[string](v, sel("UTF8String"))
}

// SetTextInputCaret receives client native pixels and stores flipped view points.
func (s *surface) SetTextInputCaret(x, y, width, height int) {
	scale := s.metrics().Scale
	s.caret = rect{Origin: point{float64(x) / scale, float64(y) / scale}, Size: size{float64(width) / scale, float64(height) / scale}}
	context := objc.Send[objc.ID](s.view, sel("inputContext"))
	if context != 0 {
		objc.Send[struct{}](context, sel("invalidateCharacterCoordinates"))
	}
}
func (s *surface) ResetTextInput() {
	s.selection.begin(0, false)
	context := objc.Send[objc.ID](s.view, sel("inputContext"))
	if context != 0 {
		objc.Send[struct{}](context, sel("discardMarkedText"))
	}
	s.marked = ""
	s.enqueue(gpu.HostInput{Kind: "composition"})
}
