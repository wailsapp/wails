//go:build ios

package wailsui

import (
	"errors"
	"image/color"
	"reflect"
	"strings"
	"sync"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	_ "github.com/wailsapp/wails/v3/internal/fluidui/wailsui/internal/iostest"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// An application that has not run queues what it is asked to run on the main
// thread, so a schedule's wakes go nowhere.
var testApp = sync.OnceValue(func() *application.App { return application.New(application.Options{}) })

// fakeIOS replaces the UIView for a test, and records what the host asked of it.
type fakeIOS struct {
	view      iosView
	noView    bool
	removed   int
	ticking   []bool
	pages     []color.NRGBA
	main      bool
	renderer  *fakeRenderer
	rendErr   error
	verifyErr error
	trees     []string
	spoken    []string
}

func useFakeIOS(t *testing.T) *fakeIOS {
	t.Helper()
	testApp()
	f := &fakeIOS{view: iosView{width: 390, height: 844, scale: 3, visible: true, focused: true}, renderer: &fakeRenderer{}, main: true}
	saved := iosCalls
	iosCalls.newView = func(unsafe.Pointer, uintptr) unsafe.Pointer {
		if f.noView {
			return nil
		}
		return unsafe.Pointer(f)
	}
	iosCalls.removeView = func(unsafe.Pointer) { f.removed++ }
	iosCalls.metrics = func(unsafe.Pointer) iosView { return f.view }
	iosCalls.setTicking = func(_ unsafe.Pointer, on bool) { f.ticking = append(f.ticking, on) }
	iosCalls.refreshRate = func(unsafe.Pointer) float64 { return 120 }
	iosCalls.setPage = func(_ unsafe.Pointer, c color.NRGBA) { f.pages = append(f.pages, c) }
	iosCalls.onMain = func() bool { return f.main }
	iosCalls.newRenderer = func(gpu.Game, gpu.Host) (mobileRenderer, error) { return f.renderer, f.rendErr }
	iosCalls.verify = func(*Window) error { return f.verifyErr }
	iosCalls.setAccessibility = func(_ unsafe.Pointer, tree string, _ bool, _ int32) { f.trees = append(f.trees, tree) }
	iosCalls.announce = func(text string) { f.spoken = append(f.spoken, text) }
	t.Cleanup(func() { iosCalls = saved; desktopRendering = nil; desktopDeferred = nil })
	return f
}

func newIOSSurface(t *testing.T, options Options) (*surface, error) {
	t.Helper()
	if options.NewSession == nil {
		options.NewSession = func(Metrics) (Session, error) {
			return Session{Game: &pageGame{page: color.NRGBA{B: 9, A: 255}}, Accessibility: &fluidui.UI{}}, nil
		}
	}
	return attachSurface(nil, &application.WebviewWindow{}, &Window{done: make(chan struct{})}, options)
}

func TestIOSSurfaceAttach(t *testing.T) {
	f := useFakeIOS(t)
	var metrics Metrics
	s, err := newIOSSurface(t, Options{NewSession: func(m Metrics) (Session, error) {
		metrics = m
		return Session{Game: &pageGame{}, Accessibility: &fluidui.UI{}}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	if metrics != (Metrics{390, 844, 1170, 2532, 3}) {
		t.Fatalf("metrics=%+v", metrics)
	}
	if s.NativeWindow() != uintptr(unsafe.Pointer(f)) {
		t.Fatal("the renderer was not given the view")
	}
	// The toolkit keeps its own clipboard, UIPasteboard, on iOS.
	if provider := s.session.Accessibility.(*fluidui.UI); provider.Clipboard != nil {
		t.Fatalf("clipboard=%T", provider.Clipboard)
	}
	if got := s.schedule.period(); got.Milliseconds() != 8 {
		t.Fatalf("refresh period=%v", got)
	}
	s.schedule.continuous(true)
	if len(f.ticking) == 0 || !f.ticking[len(f.ticking)-1] {
		t.Fatal("the display link was not started")
	}
}

func TestIOSSurfaceAttachFailures(t *testing.T) {
	f := useFakeIOS(t)
	f.noView = true
	if _, err := newIOSSurface(t, Options{}); err == nil || !strings.Contains(err.Error(), "no view") {
		t.Fatalf("no view: %v", err)
	}

	f = useFakeIOS(t)
	f.rendErr = errors.New("no Metal")
	if _, err := newIOSSurface(t, Options{}); !errors.Is(err, f.rendErr) || f.removed != 1 {
		t.Fatalf("err=%v removed=%d", err, f.removed)
	}
}

func TestIOSSurfaceFrames(t *testing.T) {
	f := useFakeIOS(t)
	s, err := newIOSSurface(t, Options{})
	if err != nil {
		t.Fatal(err)
	}
	s.beforeShow()
	if f.renderer.frames != 1 || len(f.pages) != 0 {
		t.Fatalf("first frame: frames=%d", f.renderer.frames)
	}
	state := s.NextFrame()
	if state.Width != 390 || state.PixelWidth != 1170 || !state.Visible || len(f.pages) != 1 {
		t.Fatalf("state=%+v pages=%v", state, f.pages)
	}

	// A view in the background draws nothing until it returns.
	f.view.visible = false
	s.frame()
	if f.renderer.frames != 1 {
		t.Fatal("a hidden view was drawn")
	}
	f.view.visible = true

	// Another window's frame defers this one.
	desktopRendering = &surface{}
	s.frame()
	desktopRendering = nil
	if f.renderer.frames != 1 {
		t.Fatal("a frame was drawn inside another")
	}

	failure := errors.New("draw failed")
	f.renderer.frameErr = failure
	s.frame()
	if !errors.Is(s.result.Err(), failure) || f.renderer.closes != 1 || f.removed != 1 {
		t.Fatalf("err=%v closes=%d removed=%d", s.result.Err(), f.renderer.closes, f.removed)
	}
	if err := s.stop(); !errors.Is(err, nil) || f.removed != 1 {
		t.Fatalf("second stop: err=%v removed=%d", err, f.removed)
	}
	s.frame() // a closed window draws nothing
}

func TestIOSSurfaceFrameLimitAndDevice(t *testing.T) {
	f := useFakeIOS(t)
	s, err := newIOSSurface(t, Options{FrameLimit: 2})
	if err != nil {
		t.Fatal(err)
	}
	s.beforeShow() // a counted run draws only when its schedule asks
	if f.renderer.frames != 0 {
		t.Fatal("a counted run drew before it was shown")
	}
	s.frame()
	s.frame()
	if !isDone(s.result) || s.result.Err() != nil {
		t.Fatalf("frame limit: err=%v", s.result.Err())
	}

	f = useFakeIOS(t)
	f.verifyErr = errors.New("software renderer")
	s, err = newIOSSurface(t, Options{})
	if err != nil {
		t.Fatal(err)
	}
	s.frame()
	if !errors.Is(s.result.Err(), f.verifyErr) {
		t.Fatalf("err=%v", s.result.Err())
	}
}

func isDone(w *Window) bool {
	select {
	case <-w.Done():
		return true
	default:
		return false
	}
}

func TestIOSSurfaceInput(t *testing.T) {
	useFakeIOS(t)
	s, err := newIOSSurface(t, Options{})
	if err != nil {
		t.Fatal(err)
	}
	h := uintptr(s.handle)
	callExport(wailsuiTouch, h, 0xbeef, touchDown, 10.0, 20.0)
	callExport(wailsuiPointer, h, 5.0, 6.0)
	callExport(wailsuiScroll, h, 1.0, -2.0, 4, 7.5)
	callExport(wailsuiKey, h, 4, true)   // A
	callExport(wailsuiKey, h, 999, true) // not a key the game reads
	want := []gpu.HostInput{
		{Kind: "touch", Key: 1, Down: true, X: 10, Y: 20},
		{Kind: "pointer", X: 5, Y: 6},
		{Kind: "scroll", Scroll: gpu.ScrollEvent{DeltaX: 1, DeltaY: -2, Precise: true, Phase: 4, Timestamp: 7.5}},
		{Kind: "key", Key: int(gpu.KeyA), Down: true},
	}
	if len(s.input) != len(want) {
		t.Fatalf("input=%+v", s.input)
	}
	for i := range want {
		if s.input[i] != want[i] {
			t.Fatalf("input %d: got %+v want %+v", i, s.input[i], want[i])
		}
	}
	callExport(wailsuiWake, h)
	s.schedule.ticking = true
	callExport(wailsuiTick, h)

	ran := false
	s.Dispatch(func() { ran = true })
	if !ran {
		t.Fatal("Dispatch on the main thread did not run")
	}
	s.SetCursorShape(1)
	s.Command("minimise", 0, 0)

	// A removed view's callbacks carry no window.
	s.stop()
	h = 0
	callExport(wailsuiTouch, h, 0xbeef, touchUp, 0.0, 0.0)
	callExport(wailsuiKey, h, 4, false)
	callExport(wailsuiPointer, h, 0.0, 0.0)
	callExport(wailsuiScroll, h, 0.0, 0.0, 0, 0.0)
	callExport(wailsuiWake, h)
	callExport(wailsuiTick, h)
}

// callExport calls a function exported to Objective-C, whose parameters are C
// types a test cannot name, converting each argument to its parameter's type.
func callExport(fn any, args ...any) {
	f := reflect.ValueOf(fn)
	in := make([]reflect.Value, len(args))
	for i, arg := range args {
		if p, ok := arg.(unsafe.Pointer); ok {
			in[i] = reflect.NewAt(f.Type().In(i).Elem(), p)
			continue
		}
		in[i] = reflect.ValueOf(arg).Convert(f.Type().In(i))
	}
	f.Call(in)
}

// newTestContentView makes a UIKit object with a content view, as a Wails
// native-content view controller has. A table cell has one.
func newTestContentView() unsafe.Pointer {
	cell := objc.ID(objc.GetClass("UITableViewCell")).Send(objc.RegisterName("alloc"))
	cell = cell.Send(objc.RegisterName("initWithStyle:reuseIdentifier:"), 0, objc.ID(0))
	return *(*unsafe.Pointer)(unsafe.Pointer(&cell))
}

func releaseTestObject(p unsafe.Pointer) { objc.ID(p).Send(objc.RegisterName("release")) }

// The calls into UIKit, on a view of a test's own, outside any window.
func TestIOSCallsOnAView(t *testing.T) {
	calls := iosCalls
	_ = calls.onMain()
	saved := checkDevice
	t.Cleanup(func() { checkDevice = saved })
	refused := errors.New("refused")
	checkDevice = func(*gpudevice.Policy) (gpudevice.Info, error) { return gpudevice.Info{}, refused }
	if err := calls.verify(&Window{done: make(chan struct{})}); !errors.Is(err, refused) {
		t.Fatalf("verify: %v", err)
	}
	if calls.newView(nil, 1) != nil {
		t.Fatal("a view without a view controller")
	}
	container := newTestContentView()
	defer releaseTestObject(container)
	view := calls.newView(container, 1)
	if view == nil {
		t.Fatal("no view in the content view")
	}
	m := calls.metrics(view)
	if m.width <= 0 || m.height <= 0 || m.scale <= 0 || m.visible {
		t.Fatalf("metrics=%+v", m)
	}
	if calls.refreshRate(view) <= 0 {
		t.Fatal("no refresh rate")
	}
	calls.setPage(view, color.NRGBA{R: 255, A: 255})
	calls.setTicking(view, true)
	calls.setTicking(view, false)
	if _, err := calls.newRenderer(&plainGame{}, nil); err == nil {
		t.Fatal("a renderer started without a host")
	}
	calls.removeView(view)
}

func TestIOSDropFiles(t *testing.T) {
	useFakeIOS(t)
	var got []string
	var at [2]float64
	s, err := newIOSSurface(t, Options{NewSession: func(Metrics) (Session, error) {
		return Session{Game: &pageGame{}, DropFiles: func(paths []string, x, y float64) { got, at = paths, [2]float64{x, y} }}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	h := uintptr(s.handle)
	if !callExportBool(wailsuiAcceptsFiles, h) {
		t.Fatal("the content does not take files")
	}
	paths := []byte("/tmp/a.txt\x00/tmp/b 雪.png")
	f := reflect.ValueOf(wailsuiDropFiles)
	f.Call([]reflect.Value{
		reflect.ValueOf(h).Convert(f.Type().In(0)),
		reflect.NewAt(f.Type().In(1).Elem(), unsafe.Pointer(&paths[0])),
		reflect.ValueOf(len(paths)).Convert(f.Type().In(2)),
		reflect.ValueOf(5.0).Convert(f.Type().In(3)),
		reflect.ValueOf(6.0).Convert(f.Type().In(4)),
	})
	if len(got) != 2 || got[1] != "/tmp/b 雪.png" || at != [2]float64{5, 6} {
		t.Fatalf("got=%q at=%v", got, at)
	}
	s.stop()
	if callExportBool(wailsuiAcceptsFiles, 0) {
		t.Fatal("a removed view takes files")
	}
}

// callExportBool calls an exported function that answers a C bool.
func callExportBool(fn any, args ...any) bool {
	f := reflect.ValueOf(fn)
	in := make([]reflect.Value, len(args))
	for i, arg := range args {
		in[i] = reflect.ValueOf(arg).Convert(f.Type().In(i))
	}
	return f.Call(in)[0].Bool()
}
