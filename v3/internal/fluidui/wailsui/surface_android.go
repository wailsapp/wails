//go:build android && cgo

package wailsui

/*
#include <stdlib.h>
#include "surface_android.h"
*/
import "C"

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"sync/atomic"
	"unicode/utf16"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/systemprefs"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// surface hosts a GPU window in the Wails Android activity, in place of its
// WebView. WailsGPUView owns a GLSurfaceView: it makes the OpenGL ES context and
// the surface, and draws on its own thread, where every frame, the session and
// the renderer live. Touches, keys and the input method arrive on the main
// thread and are queued for the next frame.
type surface struct {
	mobileSurface
	schedule requestSchedule
	window   *application.WebviewWindow
	closing  atomic.Bool  // asked to close from another thread
	thread   atomic.Int32 // the thread frames are drawn on

	// The surface's size and density, and whether the activity is shown and
	// has the focus, as WailsGPUView last reported them.
	view atomic.Pointer[androidView]

	// saved is set while what the window has on the GPU is saved, from the
	// activity pausing until a frame in the same context resumes or a new
	// context restores it. saving draws the frame that saves. Rendering thread.
	saved, saving bool

	editor string // the field the platform's text field shows, encoded
}

// gpuResources is a renderer that can save what it has on the GPU, for a context
// that replaces its own: ebiten.HostedGLGame.
type gpuResources interface {
	SaveGPUResources()
	GPUResourcesSaved() bool
	RestoreGPUResources() bool
	Resume()
}

type androidView struct {
	pixelWidth, pixelHeight int
	density                 float64
	visible, focused        bool
}

// androidHost is the window on screen. An Android application shows one.
var androidHost atomic.Pointer[surface]

// androidCalls is how the host reaches WailsGPUView; tests replace it.
var androidCalls = struct {
	requestFrame     func()
	setPage          func(color.NRGBA)
	startTextInput   func(text string, selectionStart, selectionEnd, caretX, caretY, caretWidth, caretHeight, generation int)
	moveTextInput    func(caretX, caretY, caretWidth, caretHeight int)
	dismissTextInput func()
	thread           func() int32
	newRenderer      func(gpu.Game, gpu.Host) (mobileRenderer, error)
	verify           func(*Window) error
	clipboard        func() (read func() (string, bool), write func(string))
	// accessibilityChanged and announce reach WailsGPUView's screen-reader bridge.
	accessibilityChanged func(moved bool, focused int32)
	announce             func(text string, assertive bool)
	// setEditor shows Android's text field over the focused field.
	setEditor func(editor string)
}{
	setEditor:    setAndroidEditor,
	requestFrame: func() { C.wailsuiRequestFrame() },
	setPage: func(page color.NRGBA) {
		C.wailsuiSetPageColour(C.int32_t(int32(uint32(page.A)<<24 | uint32(page.R)<<16 | uint32(page.G)<<8 | uint32(page.B))))
	},
	startTextInput: func(text string, selectionStart, selectionEnd, caretX, caretY, caretWidth, caretHeight, generation int) {
		units := utf16.Encode([]rune(text))
		var data *C.uint16_t
		if len(units) > 0 {
			data = (*C.uint16_t)(unsafe.Pointer(&units[0]))
		}
		C.wailsuiStartTextInput(data, C.int(len(units)), C.int64_t(selectionStart), C.int64_t(selectionEnd),
			C.int64_t(caretX), C.int64_t(caretY), C.int64_t(caretWidth), C.int64_t(caretHeight), C.int64_t(generation))
	},
	moveTextInput: func(caretX, caretY, caretWidth, caretHeight int) {
		C.wailsuiMoveTextInput(C.int(caretX), C.int(caretY), C.int(caretWidth), C.int(caretHeight))
	},
	dismissTextInput: func() { C.wailsuiDismissTextInput() },
	thread:           func() int32 { return int32(C.wailsuiThread()) },
	newRenderer: func(game gpu.Game, host gpu.Host) (mobileRenderer, error) {
		return gpu.NewHostedGLGame(game, host)
	},
	verify: func(w *Window) error { return w.verifyDevice(desktopPolicy.policy) },
	accessibilityChanged: func(moved bool, focused int32) {
		C.wailsuiAccessibilityChanged(cBool(moved), C.int32_t(focused))
	},
	announce: func(text string, assertive bool) {
		units := utf16.Encode([]rune(text))
		if len(units) == 0 {
			return
		}
		C.wailsuiAnnounce((*C.uint16_t)(unsafe.Pointer(&units[0])), C.int(len(units)), cBool(assertive))
	},
	clipboard: func() (func() (string, bool), func(string)) {
		clipboard := func() *application.ClipboardManager {
			if app := application.Get(); app != nil {
				return app.Clipboard
			}
			return nil
		}
		return func() (string, bool) {
				if c := clipboard(); c != nil {
					return c.Text()
				}
				return "", false
			}, func(text string) {
				if c := clipboard(); c != nil {
					c.SetText(text)
				}
			}
	},
}

// newSurface runs on the main thread, once the activity has put WailsGPUView on
// screen. The session waits for the first frame, which knows the surface's size.
func newSurface(window *application.WebviewWindow, result *Window, options Options) (*surface, error) {
	host := &surface{window: window}
	host.view.Store(&androidView{density: 1, visible: true, focused: true})
	if !androidHost.CompareAndSwap(nil, host) {
		return nil, fmt.Errorf("window %q: an Android application shows one GPU window", window.Name())
	}
	host.result, host.options = result, options
	host.schedule.request = androidCalls.requestFrame
	host.wake = host.schedule.wake
	host.setPage = androidCalls.setPage
	host.verify = func() error { return androidCalls.verify(result) }
	host.semantics = newMobileSemantics(
		func(moved bool, focused int32) { androidCalls.accessibilityChanged(moved, focused) },
		func(text string, assertive bool) { androidCalls.announce(text, assertive) })
	return host, nil
}

func cBool(b bool) C.int {
	if b {
		return 1
	}
	return 0
}

func (s *surface) metrics() Metrics {
	v := s.view.Load()
	return Metrics{int(math.Round(float64(v.pixelWidth) / v.density)), int(math.Round(float64(v.pixelHeight) / v.density)), v.pixelWidth, v.pixelHeight, v.density}
}

// update changes what WailsGPUView reported, from any thread, and asks for a
// frame that shows it.
func (s *surface) update(change func(*androidView)) {
	for {
		old := s.view.Load()
		v := *old
		change(&v)
		if s.view.CompareAndSwap(old, &v) {
			break
		}
	}
	s.schedule.wake()
}

// frame draws one frame, on the rendering thread with the context current. The
// session starts with the first frame, which knows the surface's size.
func (s *surface) frame() {
	if s.closed {
		return
	}
	if s.closing.Load() {
		s.result.complete(s.teardown(), s.options.OnError)
		return
	}
	m := s.metrics()
	if m.PixelWidth <= 0 || m.PixelHeight <= 0 {
		return
	}
	// A frame in the context that was kept goes on from where it was.
	if s.saved && !s.saving {
		s.saved = false
		s.renderer.(gpuResources).Resume()
	}
	if s.renderer == nil {
		read, write := androidCalls.clipboard()
		err := s.start(m, newQueuedClipboard(read, write), func(game gpu.Game) (mobileRenderer, error) {
			return androidCalls.newRenderer(game, s)
		})
		if err != nil {
			s.finish(err)
			return
		}
		gpu.SetGPUUITextInputDriver(s)
		if provider := s.editorUI(); provider != nil {
			provider.SetHostTextEditing(uihost.Key{}, true)
		}
		s.schedule.init(s.session.Game)
	}
	s.applyEditorOps()
	more, err := s.draw()
	if !more {
		s.finish(err)
		return
	}
	s.releaseEditorKeys()
	s.syncEditor()
	s.schedule.afterFrame()
}

// saveGPUResources runs on the rendering thread as the activity pauses, while the
// context is current, and draws the frame that saves what the window has on the
// GPU. A new context, which a new activity makes or Android gives a resumed one
// whose context it took, is then given it.
func (s *surface) saveGPUResources() {
	r, ok := s.renderer.(gpuResources)
	if !ok || s.closed {
		return
	}
	r.SaveGPUResources()
	s.saving = true
	s.frame()
	s.saving = false
	s.saved = !s.closed && r.GPUResourcesSaved()
}

// beforeShow does nothing: the first frame waits for the surface.
func (s *surface) beforeShow() {}

// finish ends the window's content, on the render thread. An Android application
// does not quit with it: the view stays, showing the page colour.
func (s *surface) finish(err error) { s.end(err, s.teardown) }

// stop ends the window. The session and renderer can only be released on the
// render thread, with the context current, so from any other thread this asks
// the next frame to release them. A surface whose activity has gone draws no
// frame, and the process takes them with it.
func (s *surface) stop() error {
	s.schedule.close()
	if androidCalls.thread() == s.thread.Load() {
		return s.teardown()
	}
	s.closing.Store(true)
	androidCalls.requestFrame()
	return nil
}

func (s *surface) teardown() error {
	s.schedule.close()
	return s.release()
}

// NativeWindow is unused on Android: the renderer draws to the current context.
func (s *surface) NativeWindow() uintptr { return 0 }

// Dispatch runs f on the main thread.
func (s *surface) Dispatch(f func()) { application.InvokeSync(f) }

func (s *surface) NextFrame() gpu.HostFrame {
	m := s.metrics()
	v := s.view.Load()
	return s.frameState(gpu.HostFrame{
		Width: float64(m.Width), Height: float64(m.Height), Scale: m.Scale, PixelWidth: m.PixelWidth, PixelHeight: m.PixelHeight,
		Visible: v.visible || s.saving, Focused: v.focused,
	})
}

// Android has no cursor, and its windows are always full screen.
func (s *surface) SetCursorShape(int)            {}
func (s *surface) Command(name string, x, y int) {}

// StartTextInput is ebiten.GPUUITextInputDriver: it seeds WailsGPUView's hidden
// edit text and shows the software keyboard.
func (s *surface) StartTextInput(text string, selectionStart, selectionEnd, caretX, caretY, caretWidth, caretHeight, generation int) {
	androidCalls.startTextInput(text, selectionStart, selectionEnd, caretX, caretY, caretWidth, caretHeight, generation)
}

// MoveTextInput moves the edit text to a session's caret, for a session that goes
// on with the edit text's own text rather than seeding it.
func (s *surface) MoveTextInput(caretX, caretY, caretWidth, caretHeight int) {
	androidCalls.moveTextInput(caretX, caretY, caretWidth, caretHeight)
}

// DismissTextInput is ebiten.GPUUITextInputDriver.
func (s *surface) DismissTextInput() { androidCalls.dismissTextInput() }

// MARK: WailsGPUView's natives

//export Java_com_wails_app_WailsGPUView_nativeAttach
func Java_com_wails_app_WailsGPUView_nativeAttach(env *C.JNIEnv, cls C.jclass, view C.jobject) {
	C.wailsuiAttach(env, view)
}

//export Java_com_wails_app_WailsGPUView_nativeSurfaceCreated
func Java_com_wails_app_WailsGPUView_nativeSurfaceCreated(env *C.JNIEnv, cls C.jclass) {
	surfaceCreated()
}

// surfaceCreated runs on the rendering thread when GLSurfaceView makes its
// context. A second context replaces the first: Android took it while the
// activity was away, or a new activity made it. What the window saved as the
// activity paused goes into it.
func surfaceCreated() {
	s := androidHost.Load()
	if s == nil {
		return
	}
	s.thread.Store(androidCalls.thread())
	if s.renderer == nil || s.closed {
		return
	}
	// A new activity's view has its own margins and bars to colour.
	s.page = color.NRGBA{}
	s.editor = ""
	if r, ok := s.renderer.(gpuResources); ok && s.saved && r.RestoreGPUResources() {
		s.saved = false
		return
	}
	s.finish(errors.New("the OpenGL ES context was lost, and the window's GPU resources with it"))
}

//export Java_com_wails_app_WailsGPUView_nativeSaveGPUResources
func Java_com_wails_app_WailsGPUView_nativeSaveGPUResources(env *C.JNIEnv, cls C.jclass) {
	if s := androidHost.Load(); s != nil {
		s.saveGPUResources()
	}
}

//export Java_com_wails_app_WailsGPUView_nativeSurfaceChanged
func Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(env *C.JNIEnv, cls C.jclass, width, height C.jint, density C.jfloat) {
	if s := androidHost.Load(); s != nil {
		s.update(func(v *androidView) {
			v.pixelWidth, v.pixelHeight = int(width), int(height)
			if density > 0 {
				v.density = float64(density)
			}
		})
	}
}

//export Java_com_wails_app_WailsGPUView_nativeDensity
func Java_com_wails_app_WailsGPUView_nativeDensity(env *C.JNIEnv, cls C.jclass, density C.jfloat) {
	if s := androidHost.Load(); s != nil && density > 0 {
		s.update(func(v *androidView) { v.density = float64(density) })
	}
}

//export Java_com_wails_app_WailsGPUView_nativeDrawFrame
func Java_com_wails_app_WailsGPUView_nativeDrawFrame(env *C.JNIEnv, cls C.jclass) {
	if s := androidHost.Load(); s != nil {
		s.frame()
	}
}

//export Java_com_wails_app_WailsGPUView_nativeVisible
func Java_com_wails_app_WailsGPUView_nativeVisible(env *C.JNIEnv, cls C.jclass, visible, focused C.jboolean) {
	if s := androidHost.Load(); s != nil {
		s.update(func(v *androidView) { v.visible, v.focused = visible != 0, focused != 0 })
	}
}

// Positions arrive in the surface's pixels; the content's are device independent.
func (s *surface) dip(x, y C.jfloat) (float64, float64) {
	density := s.view.Load().density
	return float64(x) / density, float64(y) / density
}

//export Java_com_wails_app_WailsGPUView_nativeTouch
func Java_com_wails_app_WailsGPUView_nativeTouch(env *C.JNIEnv, cls C.jclass, id, phase C.jint, x, y C.jfloat) {
	if s := androidHost.Load(); s != nil {
		dx, dy := s.dip(x, y)
		s.touch(uintptr(id), int(phase), dx, dy)
	}
}

//export Java_com_wails_app_WailsGPUView_nativePointer
func Java_com_wails_app_WailsGPUView_nativePointer(env *C.JNIEnv, cls C.jclass, x, y C.jfloat) {
	if s := androidHost.Load(); s != nil {
		dx, dy := s.dip(x, y)
		s.enqueue(gpu.HostInput{Kind: "pointer", X: dx, Y: dy})
	}
}

//export Java_com_wails_app_WailsGPUView_nativeButton
func Java_com_wails_app_WailsGPUView_nativeButton(env *C.JNIEnv, cls C.jclass, button C.jint, down C.jboolean) {
	if s := androidHost.Load(); s != nil {
		s.enqueue(gpu.HostInput{Kind: "button", Key: int(button), Down: down != 0})
	}
}

// A wheel's notch is one line.
//
//export Java_com_wails_app_WailsGPUView_nativeScroll
func Java_com_wails_app_WailsGPUView_nativeScroll(env *C.JNIEnv, cls C.jclass, dx, dy C.jfloat) {
	if s := androidHost.Load(); s != nil {
		s.enqueue(gpu.HostInput{Kind: "scroll", Scroll: gpu.ScrollEvent{DeltaX: float64(dx), DeltaY: float64(dy)}})
	}
}

//export Java_com_wails_app_WailsGPUView_nativeKey
func Java_com_wails_app_WailsGPUView_nativeKey(env *C.JNIEnv, cls C.jclass, code C.jint, down C.jboolean) {
	s := androidHost.Load()
	key, ok := androidKeys[int(code)]
	if s != nil && ok {
		s.enqueue(gpu.HostInput{Kind: "key", Key: int(key), Down: down != 0})
	}
}

//export Java_com_wails_app_WailsGPUView_nativeTextInputState
func Java_com_wails_app_WailsGPUView_nativeTextInputState(env *C.JNIEnv, cls C.jclass, text C.jstring, selectionStart, selectionEnd, composingStart, composingEnd C.jint, passthroughKey C.jboolean, generation C.jlong) {
	if s := androidHost.Load(); s != nil {
		gpu.UpdateGPUUITextInputState(javaString(env, text), int(selectionStart), int(selectionEnd), int(composingStart), int(composingEnd), passthroughKey != 0, int(generation))
		s.schedule.wake()
	}
}

//export Java_com_wails_app_WailsGPUView_nativeTextInputEnded
func Java_com_wails_app_WailsGPUView_nativeTextInputEnded(env *C.JNIEnv, cls C.jclass) {
	if s := androidHost.Load(); s != nil {
		gpu.DispatchGPUUITextInputEndByUser()
		s.schedule.wake()
	}
}

//export Java_com_wails_app_WailsGPUView_nativeVirtualKeyboard
func Java_com_wails_app_WailsGPUView_nativeVirtualKeyboard(env *C.JNIEnv, cls C.jclass, shown C.jboolean, x, y, width, height C.jint) {
	if s := androidHost.Load(); s != nil {
		visible := image.Rect(int(x), int(y), int(x+width), int(y+height))
		gpu.UpdateGPUUIVirtualKeyboard(shown != 0, visible)
		s.keyboard.visible.Store(&visible)
		s.schedule.wake()
	}
}

//export Java_com_wails_app_WailsGPUView_nativePreferences
func Java_com_wails_app_WailsGPUView_nativePreferences(env *C.JNIEnv, cls C.jclass, dark C.jboolean, contrast C.jint, reducedMotion C.jboolean, fontScale C.jfloat, locale C.jstring, firstWeekday C.jint, hour24, hasAccent C.jboolean, accent C.jint) {
	settings := androidSettings{
		Dark: dark != 0, Contrast: int(contrast), ReducedMotion: reducedMotion != 0, FontScale: float64(fontScale),
		Locale: javaString(env, locale), FirstWeekday: int(firstWeekday), Hour24: hour24 != 0,
	}
	if hasAccent != 0 {
		argb := uint32(accent)
		settings.Accent = &argb
	}
	systemprefs.Report(settings.preferences())
	if s := androidHost.Load(); s != nil {
		s.schedule.wake()
	}
}

//export Java_com_wails_app_WailsGPUView_nativeAcceptsFiles
func Java_com_wails_app_WailsGPUView_nativeAcceptsFiles(env *C.JNIEnv, cls C.jclass) C.jboolean {
	if s := androidHost.Load(); s != nil && s.acceptsFiles() {
		return 1
	}
	return 0
}

//export Java_com_wails_app_WailsGPUView_nativeDropFiles
func Java_com_wails_app_WailsGPUView_nativeDropFiles(env *C.JNIEnv, cls C.jclass, paths C.jstring, x, y C.jfloat) C.jboolean {
	return dropFiles(javaString(env, paths), x, y)
}

// dropFiles gives the content the files another application dropped at x, y in
// the view's pixels; paths are separated by NULs.
func dropFiles(paths string, x, y C.jfloat) C.jboolean {
	s := androidHost.Load()
	if s == nil || paths == "" {
		return 0
	}
	dx, dy := s.dip(x, y)
	if s.dropFiles(strings.Split(paths, "\x00"), dx, dy) {
		return 1
	}
	return 0
}

// MARK: The screen reader's natives. WailsGPUView's ExploreByTouchHelper calls
// them on the main thread; positions are in the view's pixels, from the
// content's top left.

//export Java_com_wails_app_WailsGPUView_nativeAccessibilityNodes
func Java_com_wails_app_WailsGPUView_nativeAccessibilityNodes(env *C.JNIEnv, cls C.jclass) C.jstring {
	if s := androidHost.Load(); s != nil {
		return newJavaString(env, s.semantics.Tree())
	}
	return newJavaString(env, "[]")
}

//export Java_com_wails_app_WailsGPUView_nativeAccessibilityNode
func Java_com_wails_app_WailsGPUView_nativeAccessibilityNode(env *C.JNIEnv, cls C.jclass, id C.jint) C.jstring {
	if s := androidHost.Load(); s != nil {
		return newJavaString(env, s.semantics.Node(int32(id)))
	}
	return newJavaString(env, "")
}

//export Java_com_wails_app_WailsGPUView_nativeAccessibilityAt
func Java_com_wails_app_WailsGPUView_nativeAccessibilityAt(env *C.JNIEnv, cls C.jclass, x, y C.jfloat) C.jint {
	if s := androidHost.Load(); s != nil {
		dx, dy := s.dip(x, y)
		return C.jint(s.semantics.At(dx, dy))
	}
	return 0
}

//export Java_com_wails_app_WailsGPUView_nativeAccessibilityAction
func Java_com_wails_app_WailsGPUView_nativeAccessibilityAction(env *C.JNIEnv, cls C.jclass, id C.jint, action, text C.jstring, start, end C.jint, value C.jfloat) C.jboolean {
	if s := androidHost.Load(); s != nil && s.semantics.Request(int32(id), javaString(env, action), javaString(env, text), int(start), int(end), float64(value)) {
		return 1
	}
	return 0
}

// newJavaString makes a Java string, through UTF-16 so that every character
// arrives whole.
func newJavaString(env *C.JNIEnv, s string) C.jstring {
	units := utf16.Encode([]rune(s))
	if len(units) == 0 {
		units = []uint16{0}
		return C.wailsuiNewString(env, (*C.uint16_t)(unsafe.Pointer(&units[0])), 0)
	}
	return C.wailsuiNewString(env, (*C.uint16_t)(unsafe.Pointer(&units[0])), C.int(len(units)))
}

// javaString copies a Java string.
func javaString(env *C.JNIEnv, s C.jstring) string {
	var length C.int
	chars := C.wailsuiStringChars(env, s, &length)
	if chars == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(chars))
	return string(utf16.Decode(unsafe.Slice((*uint16)(unsafe.Pointer(chars)), int(length))))
}
