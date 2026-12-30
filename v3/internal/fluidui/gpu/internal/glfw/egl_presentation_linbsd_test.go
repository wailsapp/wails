//go:build (freebsd || linux || netbsd) && !android

package glfw

import (
	"errors"
	"os"
	"reflect"
	"runtime"
	"testing"
	"unsafe"
)

func TestEGLFailedSwapDoesNotAcknowledgeResize(t *testing.T) {
	previousEGL, previousContext := _glfw.platformContext.egl, _glfw.currentContext
	previousCounter, previousFlush := _glfw.platformWindow.xsync.SetCounter, xFlush
	defer func() {
		_glfw.platformContext.egl, _glfw.currentContext = previousEGL, previousContext
		_glfw.platformWindow.xsync.SetCounter, xFlush = previousCounter, previousFlush
	}()
	window := &Window{}
	window.requestFrameSync(1)
	window.configureFrameSync(640, 480)
	window.PrepareFrameSync(640, 480)
	_glfw.platformContext.egl.QuerySurface = func(_, _ uintptr, attribute int32, value *int32) bool {
		*value = 640
		if attribute == 0x3056 {
			*value = 480
		}
		return true
	}
	_glfw.currentContext = window
	var operations []string
	succeed := false
	_glfw.platformContext.egl.SwapBuffers = func(uintptr, uintptr) bool { operations = append(operations, "swap"); return succeed }
	_glfw.platformContext.egl.GetError = func() int32 { return _EGL_BAD_SURFACE }
	_glfw.platformWindow.xsync.SetCounter = func(uintptr, _XID, uint64) int32 { operations = append(operations, "ack"); return 1 }
	xFlush = func(uintptr) int32 { operations = append(operations, "flush"); return 1 }
	if err := swapBuffersEGL(window); !errors.Is(err, PlatformError) {
		t.Fatalf("failed swap returned %v", err)
	}
	if !window.platform.syncRequested.Load() || !reflect.DeepEqual(operations, []string{"swap"}) {
		t.Fatalf("failed swap acknowledged resize: %v", operations)
	}
	succeed = true
	if err := swapBuffersEGL(window); err != nil {
		t.Fatal(err)
	}
	if window.platform.syncRequested.Load() || !reflect.DeepEqual(operations, []string{"swap", "swap", "ack", "flush"}) {
		t.Fatalf("successful swap ordering: %v", operations)
	}
}

func TestResizeSyncPresentsImmediately(t *testing.T) {
	previousEGL, previousContext := _glfw.platformContext.egl, _glfw.currentContext
	previousCounter, previousFlush := _glfw.platformWindow.xsync.SetCounter, xFlush
	defer func() {
		_glfw.platformContext.egl, _glfw.currentContext = previousEGL, previousContext
		_glfw.platformWindow.xsync.SetCounter, xFlush = previousCounter, previousFlush
	}()
	window := &Window{}
	if window.PresentImmediately() {
		t.Fatal("idle window presents immediately")
	}
	window.requestFrameSync(1)
	if !window.PresentImmediately() || !window.PresentImmediately() {
		t.Fatal("pending resize request did not present immediately")
	}
	// Acknowledge a frame drawn at the configured size.
	window.configureFrameSync(640, 480)
	window.PrepareFrameSync(640, 480)
	_glfw.platformContext.egl.QuerySurface = func(_, _ uintptr, attribute int32, value *int32) bool {
		*value = 640
		if attribute == 0x3056 {
			*value = 480
		}
		return true
	}
	_glfw.currentContext = window
	_glfw.platformContext.egl.SwapBuffers = func(uintptr, uintptr) bool { return true }
	_glfw.platformWindow.xsync.SetCounter = func(uintptr, _XID, uint64) int32 { return 1 }
	xFlush = func(uintptr) int32 { return 1 }
	if err := swapBuffersEGL(window); err != nil {
		t.Fatal(err)
	}
	if window.platform.syncRequested.Load() {
		t.Fatal("matching frame was not acknowledged")
	}
	for i := 0; i < resizeImmediateSwaps; i++ {
		if !window.PresentImmediately() {
			t.Fatalf("swap %d after the acknowledgement waited for the display", i)
		}
	}
	if window.PresentImmediately() {
		t.Fatal("immediate presentation did not end after the acknowledgement grace")
	}
	// A new request restarts immediate presentation.
	window.requestFrameSync(2)
	if !window.PresentImmediately() {
		t.Fatal("new request did not present immediately")
	}
}

func TestEGLFailedIntervalIsRetried(t *testing.T) {
	previous := _glfw.platformContext.egl
	defer func() { _glfw.platformContext.egl = previous }()
	window := &Window{}
	calls, succeed := 0, false
	_glfw.platformContext.egl.SwapInterval = func(uintptr, int32) bool { calls++; return succeed }
	_glfw.platformContext.egl.GetError = func() int32 { return _EGL_BAD_SURFACE }
	if err := swapIntervalEGL(window, 1); !errors.Is(err, PlatformError) {
		t.Fatalf("failed interval returned %v", err)
	}
	succeed = true
	if err := swapIntervalEGL(window, 1); err != nil {
		t.Fatal(err)
	}
	if err := swapIntervalEGL(window, 1); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("failed interval not retried or success not cached: %d calls", calls)
	}
}

func TestEGLX11PlatformIsExplicit(t *testing.T) {
	if err := requireEGLX11Extensions("EGL_EXT_platform_x11 EGL_EXT_platform_base"); err != nil {
		t.Fatal(err)
	}
	for _, extensions := range []string{"", "EGL_EXT_platform_wayland EGL_EXT_platform_base", "EGL_EXT_platform_x11_fake EGL_EXT_platform_base"} {
		if err := requireEGLX11Extensions(extensions); !errors.Is(err, APIUnavailable) {
			t.Fatalf("accepted ambiguous platform: %q", extensions)
		}
	}
	called := false
	got := eglX11Display(func(platform uint32, display uintptr, attributes *int32) uintptr {
		called = true
		if platform != eglPlatformX11 || display != 123 || !reflect.DeepEqual(unsafe.Slice(attributes, 3), []int32{eglPlatformX11Screen, 2, _EGL_NONE}) {
			t.Fatal("did not pass the explicit X11 display and screen")
		}
		return 456
	}, 123, 2)
	if !called || got != 456 {
		t.Fatal("platform result was not returned")
	}
}

func TestEGLNativeWindowOpacity(t *testing.T) {
	if os.Getenv("FLUIDUI_TEST_EGL_VISUALS") != "1" || os.Getenv("LIBGL_ALWAYS_SOFTWARE") != "1" || os.Getenv("GALLIUM_DRIVER") != "llvmpipe" || os.Getenv("__EGL_VENDOR_LIBRARY_FILENAMES") != "/usr/share/glvnd/egl_vendor.d/50_mesa.json" {
		t.Skip("explicit Mesa-only native visual test")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := Init(); err != nil {
		t.Fatal(err)
	}
	defer Terminate()
	DefaultWindowHints()
	for hint, value := range map[Hint]int{ContextCreationAPI: EGLContextAPI, Visible: False, AlphaBits: 0, TransparentFramebuffer: False} {
		if err := WindowHint(hint, value); err != nil {
			t.Fatal(err)
		}
	}
	w, err := CreateWindow(64, 64, "EGL opacity validation", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Destroy()
	var attributes _XWindowAttributes
	xGetWindowAttributes(_glfw.platformWindow.display, w.platform.handle, &attributes)
	// Inspect the visual itself. GetAttrib also requires an X11 compositor
	// selection owner, which XWayland does not necessarily advertise.
	if w.platform.transparent || attributes.Depth != 24 {
		t.Fatalf("opaque window has native depth=%d alpha=%t", attributes.Depth, w.platform.transparent)
	}
}

func TestEGLFramebufferOpacitySelection(t *testing.T) {
	opaque := &fbconfig{redBits: 8, greenBits: 8, blueBits: 8, handle: 1}
	transparent := &fbconfig{redBits: 8, greenBits: 8, blueBits: 8, alphaBits: 8, transparent: true, handle: 2}
	for _, want := range []*fbconfig{opaque, transparent} {
		// Put the other candidate first so enumeration order cannot select it.
		other := opaque
		if want == opaque {
			other = transparent
		}
		if got := chooseFBConfig(want, []*fbconfig{other, want}); got != want {
			t.Fatalf("transparent=%t selected wrong native configuration", want.transparent)
		}
	}
}
