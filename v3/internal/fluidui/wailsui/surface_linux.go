//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server

package wailsui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"runtime/trace"
	"sync"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// All surface state belongs to the GTK main thread. Native callbacks queue
// input; game updates consume it at the next GLArea render.
type surface struct {
	schedule                          frameSchedule
	policy                            *gpudevice.Policy
	window                            *application.WebviewWindow
	result                            *Window
	options                           Options
	native                            *nativeSurface
	handle                            uintptr
	session                           Session
	renderer                          *gpu.HostedOpenGLGame
	input                             []gpu.HostInput
	frames                            int
	fbo                               uint32  // of the last render
	drawn                             Metrics // what the last render was drawn for
	asked                             bool    // a poll has left its frame to the next render
	focused, inFrame, closing, closed bool
	sessionErr                        error // from a session built to measure, for the first frame to report
	closeCallbacks                    []func()
	err                               error
	cursor                            int
	accessibilityActive               func(bool)
	closeAccessibility                func() error
	closeWebViews                     func()
	composing                         bool // the input method has text it has not committed
	filter                            keyFilter
}

// GTK clipboard reads run a nested event loop. No second window may enter the
// process-wide Ebitengine atlas or tear it down while another frame is active.
var renderingSurface *surface
var deferredSurfaceCloses = make(map[*surface]struct{})

func restoreActiveSurfaceAfterWindowCreation() {
	// NewWindow is also callable from services. Read GTK-owned frame state only
	// on its main context; off-thread native dispatch runs between frames, or
	// under the clipboard loop which restores its own suspended frame.
	if !onMainContext() {
		return
	}
	if active := renderingSurface; active != nil && active.renderer != nil {
		if err := active.restoreGraphicsState(); err != nil {
			active.fail(err)
		}
	}
}

func newSurface(window *application.WebviewWindow, result *Window, options Options) *surface {
	s := &surface{window: window, result: result, options: options, cursor: -1}
	s.handle = newHostHandle(s)
	if options.Window.Frameless {
		roundFrameless(window.NativeWindow())
	}
	s.native = newNativeSurface(window.NativeWindow(), s.handle)
	if options.Transparent && options.Window.BackgroundType == application.BackgroundTypeTranslucent {
		askForBlur(uintptr(window.NativeWindow())) // the compositor's frosted glass, where it has some
	}
	if options.Window.EnableFileDrop {
		s.native.acceptFiles()
	}
	return s
}

// contentSize measures before the window is first shown, so it builds the session that
// the first frame otherwise would. The window has no size yet, and the widget gives the
// first monitor's scale until it is on one, which is the best answer there is before
// that. The session needs no OpenGL context: nothing is drawn until the first frame.
func (s *surface) contentSize(width, height int) (int, int) {
	if s.session.Game == nil && s.sessionErr == nil {
		_, _, scale := s.native.size()
		w, h := max(1, s.options.Window.Width), max(1, s.options.Window.Height)
		if s.options.Window.Width == 0 {
			w = 800
		}
		if s.options.Window.Height == 0 {
			h = 600
		}
		s.session, s.sessionErr = s.options.NewSession(Metrics{Width: w, Height: h, PixelWidth: w * scale, PixelHeight: h * scale, Scale: float64(scale)})
	}
	if s.sessionErr != nil || s.session.ContentSize == nil {
		return 0, 0
	}
	return s.session.ContentSize(width, height)
}

func (s *surface) metrics() Metrics {
	width, height, scale := s.native.size()
	return Metrics{Width: width, Height: height, PixelWidth: width * scale, PixelHeight: height * scale, Scale: float64(scale)}
}
func (s *surface) NativeWindow() uintptr { return uintptr(s.window.NativeWindow()) }
func (s *surface) Dispatch(f func())     { application.InvokeSync(f) }
func (s *surface) NextFrame() gpu.HostFrame {
	m := s.metrics()
	state := gpu.HostFrame{Width: float64(m.Width), Height: float64(m.Height), PixelWidth: m.PixelWidth, PixelHeight: m.PixelHeight, Scale: m.Scale, Visible: s.native.mapped(), Focused: s.focused, Input: s.input}
	s.input = nil
	return state
}
func (s *surface) SetCursorShape(shape int) {
	shape = s.native.windowCursor(shape)
	if s.cursor == shape {
		return
	}
	s.cursor = shape
	names := []string{"default", "text", "crosshair", "pointer", "ew-resize", "ns-resize", "nwse-resize", "nesw-resize", "grab", "not-allowed"}
	if shape < 0 || shape >= len(names) {
		shape = 0
	}
	s.native.setCursor(names[shape])
}
func (s *surface) Command(name string, x, y int) {
	switch name {
	case "size":
		s.window.SetSize(x, y)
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
	}
}
func (s *surface) SetTextInputCaret(x, y, width, height int) {
	scale := max(1, int(s.metrics().Scale))
	s.native.caret(x/scale, y/scale, max(1, width/scale), max(1, height/scale))
}
func (s *surface) ResetTextInput() { s.native.resetIME() }

func (s *surface) endFrame() {
	s.inFrame = false
	renderingSurface = nil
	if s.closing {
		s.release()
	}
	for pending := range deferredSurfaceCloses {
		delete(deferredSurfaceCloses, pending)
		pending.release()
	}
}

func (s *surface) flushPosted() bool {
	game, ok := s.session.Game.(interface{ FlushPosted() bool })
	if !ok || s.closing || s.closed || renderingSurface != nil || s.frames == 0 {
		return false
	}
	renderingSurface, s.inFrame = s, true
	defer s.endFrame()
	s.renderer.Activate()
	return game.FlushPosted()
}

func (s *surface) render() {
	if trace.IsEnabled() {
		defer trace.StartRegion(context.Background(), "fluidui.surface").End()
	}
	// Reading the GTK clipboard may dispatch native events while Update waits.
	// Never reenter the renderer or tear its context down in that nested loop.
	if s.closing || s.closed {
		return
	}
	if renderingSurface != nil || s.inFrame {
		s.schedule.begin()
		s.schedule.afterFrame(true)
		return
	}
	s.inFrame = true
	renderingSurface = s

	defer s.endFrame()
	if s.renderer == nil && linuxPolicy.restoreEGL != nil {
		linuxPolicy.restoreEGL()
	}
	if message, failed := s.native.glError(); failed {
		s.fail(fmt.Errorf("create GTK OpenGL context: %s", message))
		return
	}
	m := s.metrics()
	if m.Width < 1 || m.Height < 1 {
		return
	}
	if s.renderer == nil {
		err := s.sessionErr
		if s.session.Game == nil && err == nil {
			s.session, err = s.options.NewSession(m)
		}
		if err != nil {
			s.fail(err)
			return
		}
		if s.session.Game == nil {
			s.fail(fmt.Errorf("wailsui session returned no game"))
			return
		}
		// DISPLAY is usually set on Wayland too. Only the GTK backend
		// that owns this window knows whether X11 can ever find it.
		if game, ok := s.session.Game.(interface{ SkipX11Anchor() }); ok && !s.native.usesX11() {
			game.SkipX11Anchor()
		}
		if provider, ok := s.session.Accessibility.(*fluidui.UI); ok {
			provider.Clipboard = s
		}
		game, closeAccessibility, err := attachAccessibility(s.session.Game, s.session.Accessibility, s)
		if err != nil {
			s.fail(err)
			return
		}
		s.closeAccessibility = closeAccessibility
		game, s.closeWebViews = attachWebViews(game, s.session.WebViews, s.window)
		s.renderer, err = gpu.NewHostedOpenGLGame(game, s, s.native.usesES())
		if err != nil {
			s.fail(err)
			return
		}
		if err := s.result.verifyDevice(s.policy); err != nil {
			s.fail(err)
			return
		}
		s.schedule.continuous = s.native.setContinuous
		s.schedule.flushPosted = s.flushPosted
		s.schedule.init(s.session.Game, func() {
			if !s.closed && !s.closing && !s.poll() {
				s.native.requestFrame()
			}
		})
	}
	s.schedule.begin()
	s.asked = false
	fbo := framebuffer()
	if fbo == ^uint32(0) {
		s.fail(fmt.Errorf("cannot resolve the GTK OpenGL framebuffer"))
		return
	}
	s.fbo, s.drawn = fbo, m
	if err := s.renderer.Frame(fbo); err != nil {
		if errors.Is(err, gpu.Termination) {
			s.fail(nil)
		} else {
			s.fail(err)
		}
		return
	}
	s.schedule.afterFrame(s.options.FrameLimit > 0)
	s.frames++
	if s.options.FrameLimit > 0 && s.frames >= s.options.FrameLimit {
		if s.options.ScreenshotPath != "" {
			if err := s.capture(s.options.ScreenshotPath, m, fbo); err != nil {
				s.fail(err)
				return
			}
		}
		s.fail(nil)
	}
}

// poll looks at the application's work without a render, and reports whether that was all
// there was to do. A render draws the whole window again and has the compositor show it,
// where a timer or an application's Update mostly finds nothing to paint. Input and a
// change of size nearly always do, so those go straight to a render.
func (s *surface) poll() bool {
	if s.asked || s.renderer == nil || s.frames == 0 || s.options.FrameLimit > 0 || len(s.input) > 0 || s.inFrame || renderingSurface != nil ||
		!s.native.mapped() || s.metrics() != s.drawn {
		return false
	}
	s.inFrame, renderingSurface = true, s
	defer s.endFrame()
	batches := s.schedule.postBatches
	s.schedule.begin()
	s.native.makeCurrent()
	paint, err := s.renderer.Poll(s.fbo)
	if err != nil {
		if errors.Is(err, gpu.Termination) {
			err = nil
		}
		s.fail(err)
		return true
	}
	if paint {
		// The frame is the render to come. Until then neither poll again nor allow more
		// posted work, or callbacks that post more could keep GTK from getting to it.
		s.asked, s.schedule.postBatches = true, batches
		return false
	}
	s.schedule.afterFrame(false)
	return true
}

func (s *surface) fail(err error) {
	s.err = errors.Join(s.err, err)
	s.closing = true
	go s.window.Close()
}
func (s *surface) stop(done func()) {
	if s.closed {
		go done()
		return
	}
	s.closeCallbacks = append(s.closeCallbacks, done)
	s.closing = true
	if renderingSurface == nil {
		s.release()
	} else {
		deferredSurfaceCloses[s] = struct{}{}
	}
}
func (s *surface) release() {
	// A window can be closed without ever getting a render callback.
	if linuxPolicy.restoreEGL != nil {
		linuxPolicy.restoreEGL()
	}
	s.schedule.close()
	if s.closed {
		return
	}
	s.closed = true
	s.native.makeCurrent()
	if s.renderer != nil {
		s.renderer.Activate()
	}
	if s.closeWebViews != nil {
		s.closeWebViews()
		s.closeWebViews = nil
	}
	if s.session.Close != nil {
		s.session.Close()
	}
	if s.renderer != nil {
		s.err = errors.Join(s.err, s.renderer.Close())
	}
	if s.closeAccessibility != nil {
		s.err = errors.Join(s.err, s.closeAccessibility())
	}
	s.native.close()
	deleteHostHandle(s.handle)
	s.result.complete(s.err, s.options.OnError)
	for _, done := range s.closeCallbacks {
		go done()
	}
	s.closeCallbacks = nil
}
func (s *surface) capture(path string, m Metrics, fbo uint32) error {
	if m.PixelWidth > 8192 || m.PixelHeight > 8192 || int64(m.PixelWidth)*int64(m.PixelHeight) > 16*1024*1024 {
		return fmt.Errorf("capture exceeds 16 megapixels")
	}
	frame := image.NewRGBA(image.Rect(0, 0, m.PixelWidth, m.PixelHeight))
	if status := readPixels(fbo, m.PixelWidth, m.PixelHeight, frame.Pix); status != 0 {
		return fmt.Errorf("capture GTK framebuffer: OpenGL error 0x%x", status)
	}
	row := make([]byte, frame.Stride)
	for y := 0; y < m.PixelHeight/2; y++ {
		a, b := y*frame.Stride, (m.PixelHeight-1-y)*frame.Stride
		copy(row, frame.Pix[a:a+frame.Stride])
		copy(frame.Pix[a:a+frame.Stride], frame.Pix[b:b+frame.Stride])
		copy(frame.Pix[b:b+frame.Stride], row)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	err = png.Encode(f, frame)
	return errors.Join(err, f.Close())
}
func (s *surface) restoreGraphicsState() error {
	s.native.restoreFramebuffer()
	return s.renderer.RestoreGraphicsState(framebuffer())
}
func (s *surface) WriteText(text string) error {
	s.native.writeText(text)
	return nil
}

// Native callbacks carry a number rather than a Go pointer. runtime/cgo's Handle
// cannot be linked into a build without cgo, so both hosts keep theirs here.
var hostHandles struct {
	sync.Mutex
	last   uintptr
	values map[uintptr]any
}

func newHostHandle(value any) uintptr {
	hostHandles.Lock()
	defer hostHandles.Unlock()
	if hostHandles.values == nil {
		hostHandles.values = make(map[uintptr]any)
	}
	hostHandles.last++
	hostHandles.values[hostHandles.last] = value
	return hostHandles.last
}

func hostHandle(handle uintptr) any {
	hostHandles.Lock()
	defer hostHandles.Unlock()
	return hostHandles.values[handle]
}

func deleteHostHandle(handle uintptr) {
	hostHandles.Lock()
	defer hostHandles.Unlock()
	delete(hostHandles.values, handle)
}

func getSurface(handle uintptr) *surface { return hostHandle(handle).(*surface) }

func (s *surface) unrealize() {
	s.fail(fmt.Errorf("native GPU content was unrealised before its session closed"))
	if renderingSurface == nil {
		s.release()
	} else {
		deferredSurfaceCloses[s] = struct{}{}
	}
}

func (s *surface) pointer(x, y float64) {
	defer s.schedule.wake()
	s.input = append(s.input, gpu.HostInput{Kind: "pointer", X: x, Y: y})
}

func (s *surface) button(button uint32, down bool, x, y float64) {
	s.pointer(x, y)
	keys := map[uint32]gpu.MouseButton{1: gpu.MouseButtonLeft, 2: gpu.MouseButtonMiddle, 3: gpu.MouseButtonRight}
	if key, ok := keys[button]; ok {
		s.input = append(s.input, gpu.HostInput{Kind: "button", Key: int(key), Down: down})
	}
}

func (s *surface) text(text string) {
	defer s.schedule.wake()
	s.filter.commit = true
	s.input = append(s.input, gpu.HostInput{Kind: "text", Text: text})
}

// preedit takes the caret as GTK gives it, in characters, and passes it on in bytes.
func (s *surface) preedit(value string, cursor int) {
	defer s.schedule.wake()
	s.composing = value != ""
	offset := 0
	for i := 0; i < cursor && offset < len(value); i++ {
		_, size := utf8.DecodeRuneInString(value[offset:])
		offset += size
	}
	s.input = append(s.input, gpu.HostInput{Kind: "composition", Text: value, SelectionStart: offset, SelectionEnd: offset})
}

func (s *surface) focus(focused bool) {
	defer s.schedule.wake()
	s.focused = focused
	if !s.focused {
		s.input = append(s.input, gpu.HostInput{Kind: "focus-lost"})
	}
}

func (s *surface) scroll(x, y float64, precise bool, timestamp uint32) {
	defer s.schedule.wake()
	s.input = append(s.input, gpu.HostInput{Kind: "scroll", Scroll: gpu.ScrollEvent{DeltaX: x, DeltaY: y, Precise: precise, Timestamp: float64(timestamp) / 1000}})
}

func (s *surface) pinch(change float64) {
	defer s.schedule.wake()
	s.input = append(s.input, gpu.HostInput{Kind: "scroll", Scroll: gpu.ScrollEvent{Magnify: change}})
}

func (s *surface) windowActive(active bool) {
	if s.accessibilityActive != nil {
		s.accessibilityActive(active)
	}
}
