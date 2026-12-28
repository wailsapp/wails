//go:build ios

package wailsui

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework UIKit -framework QuartzCore
#include <stdlib.h>
#include "surface_ios.h"
*/
import "C"

import (
	"fmt"
	"image/color"
	"runtime/cgo"
	"strings"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// surface hosts a GPU window in a Wails iOS view controller. UIKit owns the view,
// the display link and the touches. Frames are drawn on the main thread, where the
// view is laid out, so every method here except the input runs there.
type surface struct {
	mobileSurface
	schedule frameSchedule
	window   *application.WebviewWindow
	handle   cgo.Handle
	view     unsafe.Pointer
	editor   string // the field the platform's text controls show, encoded
}

// iosView is the view's metrics, as UIKit has them now.
type iosView struct {
	width, height, scale float64
	visible, focused     bool
}

// iosCalls is how the host reaches its UIView; tests replace it.
var iosCalls = struct {
	newView     func(viewController unsafe.Pointer, handle uintptr) unsafe.Pointer
	removeView  func(view unsafe.Pointer)
	metrics     func(view unsafe.Pointer) iosView
	setTicking  func(view unsafe.Pointer, ticking bool)
	refreshRate func(view unsafe.Pointer) float64
	setPage     func(view unsafe.Pointer, page color.NRGBA)
	onMain      func() bool
	newRenderer func(gpu.Game, gpu.Host) (mobileRenderer, error)
	verify      func(*Window) error
	// setAccessibility and announce reach VoiceOver.
	setAccessibility func(view unsafe.Pointer, tree string, moved bool, focused int32)
	announce         func(text string)
	// setEditor shows the platform's text controls over the focused field.
	setEditor func(view unsafe.Pointer, handle uintptr, editor string)
}{
	setEditor: setIOSEditor,
	newView: func(viewController unsafe.Pointer, handle uintptr) unsafe.Pointer {
		return C.wailsuiViewNew(viewController, C.uintptr_t(handle))
	},
	removeView: func(view unsafe.Pointer) { C.wailsuiViewRemove(view) },
	metrics: func(view unsafe.Pointer) iosView {
		m := C.wailsuiViewMetricsOf(view)
		return iosView{float64(m.width), float64(m.height), float64(m.scale), bool(m.visible), bool(m.focused)}
	},
	setTicking:  func(view unsafe.Pointer, ticking bool) { C.wailsuiViewSetTicking(view, C.bool(ticking)) },
	refreshRate: func(view unsafe.Pointer) float64 { return float64(C.wailsuiViewRefreshRate(view)) },
	setPage: func(view unsafe.Pointer, page color.NRGBA) {
		C.wailsuiViewSetPage(view, C.double(page.R)/255, C.double(page.G)/255, C.double(page.B)/255, C.double(page.A)/255)
	},
	onMain: func() bool { return bool(C.wailsuiOnMainThread()) },
	newRenderer: func(game gpu.Game, host gpu.Host) (mobileRenderer, error) {
		return gpu.NewHostedMetalGame(game, host)
	},
	verify: func(w *Window) error { return w.verifyDevice(desktopPolicy.policy) },
	setAccessibility: func(view unsafe.Pointer, tree string, moved bool, focused int32) {
		encoded := C.CString(tree)
		defer C.free(unsafe.Pointer(encoded))
		C.wailsuiViewSetAccessibility(view, encoded, C.bool(moved), C.int32_t(focused))
	},
	announce: func(text string) {
		encoded := C.CString(text)
		defer C.free(unsafe.Pointer(encoded))
		C.wailsuiAnnounce(encoded)
	},
}

// iosHost is set once a window has the screen. Windows with content run one after
// another in the order they were made, so it is the first.
var iosHost atomic.Bool

func newSurface(window *application.WebviewWindow, result *Window, options Options) (*surface, error) {
	if !iosHost.CompareAndSwap(false, true) {
		return nil, fmt.Errorf("window %q: %w", window.Name(), errOneWindow)
	}
	return attachSurface(window.NativeWindow(), window, result, options)
}

// attachSurface puts the content in the view controller's content view.
func attachSurface(viewController unsafe.Pointer, window *application.WebviewWindow, result *Window, options Options) (_ *surface, err error) {
	host := &surface{window: window}
	host.result, host.options = result, options
	host.handle = cgo.NewHandle(host)
	host.view = iosCalls.newView(viewController, uintptr(host.handle))
	if host.view == nil {
		host.handle.Delete()
		return nil, fmt.Errorf("window %q has no view for native content", window.Name())
	}
	defer func() {
		if err != nil {
			host.stop()
		}
	}()
	host.wake = host.schedule.wake
	host.setPage = func(page color.NRGBA) { iosCalls.setPage(host.view, page) }
	// The tree is published on the main thread, where frames are drawn.
	host.semantics = newMobileSemantics(
		func(moved bool, focused int32) {
			iosCalls.setAccessibility(host.view, host.semantics.Tree(), moved, focused)
		},
		func(text string, _ bool) { iosCalls.announce(text) })
	host.verify = func() error { return iosCalls.verify(result) }
	// The clipboard is UIPasteboard's, which frames on the main thread reach directly.
	if err := host.start(host.metrics(), nil, func(game gpu.Game) (mobileRenderer, error) {
		return iosCalls.newRenderer(game, host)
	}); err != nil {
		return nil, err
	}
	if provider := host.editorUI(); provider != nil {
		provider.SetHostTextEditing(uihost.Key{}, true)
	}
	host.schedule.displayPaced, host.schedule.stall = true, displayStall
	host.schedule.period = func() time.Duration { return refreshPeriod(iosCalls.refreshRate(host.view)) }
	host.schedule.continuous = func(active bool) { iosCalls.setTicking(host.view, active) }
	host.schedule.init(host.session.Game, host.frame)
	host.schedule.wake()
	return host, nil
}

// displayStall is how long a window that wants frames waits for the display link
// before drawing without it, as on macOS.
const displayStall = 250 * time.Millisecond

func (s *surface) metrics() Metrics {
	m := iosCalls.metrics(s.view)
	return Metrics{int(m.width), int(m.height), int(m.width*m.scale + 0.5), int(m.height*m.scale + 0.5), m.scale}
}

func (s *surface) frame() {
	if s.closed {
		return
	}
	if !iosCalls.metrics(s.view).visible {
		s.schedule.suspend()
		return
	}
	s.schedule.begin()
	if desktopRendering != nil {
		s.schedule.afterFrame(true)
		return
	}
	desktopRendering = s
	defer endDesktopFrame()
	more, err := s.draw()
	if !more {
		s.finish(err)
		return
	}
	s.syncEditor()
	s.schedule.afterFrame(s.options.FrameLimit > 0)
}

// beforeShow draws the first frame, so the window arrives with its content.
func (s *surface) beforeShow() {
	if desktopRendering == nil && s.options.FrameLimit == 0 {
		s.frame()
	}
}

// finish ends the window's content. An iOS application does not quit, so the view
// controller stays, showing its background.
func (s *surface) finish(err error) {
	afterDesktopFrame(func() { s.end(err, s.stop) })
}

func (s *surface) stop() error {
	s.schedule.close()
	if s.closed {
		return s.closeErr
	}
	err := s.release()
	iosCalls.removeView(s.view)
	s.handle.Delete()
	return err
}

// NativeWindow is the UIView the renderer draws in.
func (s *surface) NativeWindow() uintptr { return uintptr(s.view) }

// Dispatch runs f on the main thread. Frames are drawn there already.
func (s *surface) Dispatch(f func()) {
	if iosCalls.onMain() {
		f()
		return
	}
	application.InvokeSync(f)
}

func (s *surface) NextFrame() gpu.HostFrame {
	v := iosCalls.metrics(s.view)
	m := s.metrics()
	return s.frameState(gpu.HostFrame{
		Width: v.width, Height: v.height, Scale: m.Scale, PixelWidth: m.PixelWidth, PixelHeight: m.PixelHeight,
		Visible: v.visible, Focused: v.focused,
	})
}

// WakeFrame asks for a frame that shows what UIKit did to the text view of a text
// field, which has the keyboard while the field has focus.
func (s *surface) WakeFrame() { s.schedule.wake() }

// iOS has no cursor, and its windows are always full screen.
func (s *surface) SetCursorShape(int)            {}
func (s *surface) Command(name string, x, y int) {}

// surfaceOf is the window a view's callback is for. A removed view's handle is
// zero.
func surfaceOf(handle C.uintptr_t) *surface {
	if handle == 0 {
		return nil
	}
	s, _ := cgo.Handle(handle).Value().(*surface)
	if s == nil || s.closed {
		return nil
	}
	return s
}

//export wailsuiTouch
func wailsuiTouch(handle C.uintptr_t, touch C.uintptr_t, phase C.int, x, y C.double) {
	if s := surfaceOf(handle); s != nil {
		s.touch(uintptr(touch), int(phase), float64(x), float64(y))
	}
}

//export wailsuiKey
func wailsuiKey(handle C.uintptr_t, usage C.long, down C.bool) {
	s := surfaceOf(handle)
	key, ok := iosKeys[int(usage)]
	if s != nil && ok {
		s.enqueue(gpu.HostInput{Kind: "key", Key: int(key), Down: bool(down)})
	}
}

//export wailsuiPointer
func wailsuiPointer(handle C.uintptr_t, x, y C.double) {
	if s := surfaceOf(handle); s != nil {
		s.enqueue(gpu.HostInput{Kind: "pointer", X: float64(x), Y: float64(y)})
	}
}

// A trackpad's and a wheel's scrolls arrive in points, as precise deltas.
//
//export wailsuiScroll
func wailsuiScroll(handle C.uintptr_t, dx, dy C.double, phase C.uintptr_t, timestamp C.double) {
	if s := surfaceOf(handle); s != nil {
		s.enqueue(gpu.HostInput{Kind: "scroll", Scroll: gpu.ScrollEvent{
			DeltaX: float64(dx), DeltaY: float64(dy), Precise: true, Phase: uintptr(phase), Timestamp: float64(timestamp),
		}})
	}
}

//export wailsuiAccessibilityAction
func wailsuiAccessibilityAction(handle C.uintptr_t, node C.int32_t, action *C.char) C.bool {
	s := surfaceOf(handle)
	return C.bool(s != nil && s.semantics.Request(int32(node), C.GoString(action), "", 0, 0, 0))
}

//export wailsuiAcceptsFiles
func wailsuiAcceptsFiles(handle C.uintptr_t) C.bool {
	s := surfaceOf(handle)
	return C.bool(s != nil && s.acceptsFiles())
}

// paths are the dropped files' paths, separated by NULs.
//
//export wailsuiDropFiles
func wailsuiDropFiles(handle C.uintptr_t, paths *C.char, length C.int, x, y C.double) {
	if s := surfaceOf(handle); s != nil {
		s.dropFiles(strings.Split(C.GoStringN(paths, length), "\x00"), float64(x), float64(y))
	}
}

//export wailsuiWake
func wailsuiWake(handle C.uintptr_t) {
	if s := surfaceOf(handle); s != nil {
		s.schedule.wake()
	}
}

//export wailsuiTick
func wailsuiTick(handle C.uintptr_t) {
	if s := surfaceOf(handle); s != nil {
		s.schedule.tick()
	}
}
