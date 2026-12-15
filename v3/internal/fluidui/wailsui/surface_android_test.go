//go:build android && cgo

package wailsui

import (
	"errors"
	"image/color"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/systemprefs"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// fakeAndroid replaces WailsGPUView for a test, and records what the host asked
// of it.
type fakeAndroid struct {
	requests  atomic.Int32
	pages     []color.NRGBA
	started   []string
	dismissed int
	moves     int
	thread    int32
	renderer  *fakeRenderer
	rendErr   error
	verifyErr error
	board     string
	changes   int
	spoken    []string
	editors   []string
}

func useFakeAndroid(t *testing.T) *fakeAndroid {
	t.Helper()
	f := &fakeAndroid{renderer: &fakeRenderer{}, thread: 1}
	saved := androidCalls
	androidCalls.requestFrame = func() { f.requests.Add(1) }
	androidCalls.setPage = func(c color.NRGBA) { f.pages = append(f.pages, c) }
	androidCalls.startTextInput = func(text string, _, _, _, _, _, _, _ int) { f.started = append(f.started, text) }
	androidCalls.dismissTextInput = func() { f.dismissed++ }
	androidCalls.moveTextInput = func(_, _, _, _ int) { f.moves++ }
	androidCalls.thread = func() int32 { return f.thread }
	androidCalls.newRenderer = func(gpu.Game, gpu.Host) (mobileRenderer, error) { return f.renderer, f.rendErr }
	androidCalls.verify = func(*Window) error { return f.verifyErr }
	androidCalls.accessibilityChanged = func(bool, int32) { f.changes++ }
	androidCalls.announce = func(text string, _ bool) { f.spoken = append(f.spoken, text) }
	androidCalls.setEditor = func(editor string) { f.editors = append(f.editors, editor) }
	androidCalls.clipboard = func() (func() (string, bool), func(string)) {
		return func() (string, bool) { return f.board, true }, func(text string) { f.board = text }
	}
	t.Cleanup(func() { androidCalls = saved; androidHost.Store(nil) })
	return f
}

func newAndroidSurface(t *testing.T, options Options) *surface {
	t.Helper()
	if options.NewSession == nil {
		options.NewSession = func(Metrics) (Session, error) {
			return Session{Game: &pageGame{page: color.NRGBA{R: 9, A: 255}}, Accessibility: &fluidui.UI{}}, nil
		}
	}
	s, err := newSurface(&application.WebviewWindow{}, &Window{done: make(chan struct{})}, options)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAndroidSurfaceOneWindow(t *testing.T) {
	useFakeAndroid(t)
	newAndroidSurface(t, Options{})
	if _, err := newSurface(&application.WebviewWindow{}, &Window{done: make(chan struct{})}, Options{}); err == nil || !strings.Contains(err.Error(), "one GPU window") {
		t.Fatalf("a second window: %v", err)
	}
}

func TestAndroidSurfaceFrames(t *testing.T) {
	f := useFakeAndroid(t)
	s := newAndroidSurface(t, Options{})
	surfaceCreated()
	if s.thread.Load() != 1 {
		t.Fatal("the rendering thread was not recorded")
	}

	// No frame before the surface has a size.
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)
	if s.renderer != nil {
		t.Fatal("a session started without a size")
	}

	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 1080, 2400, 2.625)
	if m := s.metrics(); m.Width != 411 || m.Height != 914 || m.PixelWidth != 1080 || m.Scale != 2.625 {
		t.Fatalf("metrics=%+v", m)
	}
	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 1080, 2400, 0) // a density of nothing keeps the last
	Java_com_wails_app_WailsGPUView_nativeDensity(nil, 0, 0)
	if s.metrics().Scale != 2.625 {
		t.Fatal("a zero density was taken")
	}

	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)
	if s.renderer == nil || f.renderer.frames != 1 {
		t.Fatalf("first frame: renderer=%v frames=%d", s.renderer, f.renderer.frames)
	}
	provider := s.session.Accessibility.(*fluidui.UI)
	if _, ok := provider.Clipboard.(*queuedClipboard); !ok {
		t.Fatalf("clipboard=%T", provider.Clipboard)
	}
	if err := provider.Clipboard.WriteText("copied"); err != nil {
		t.Fatal(err)
	}
	if text, err := provider.Clipboard.ReadText(); err != nil || text != "copied" {
		t.Fatalf("clipboard text=%q err=%v", text, err)
	}

	// The renderer asks the host for the frame's state.
	state := s.NextFrame()
	if state.PixelWidth != 1080 || !state.Visible || !state.Focused || len(f.pages) != 1 {
		t.Fatalf("state=%+v pages=%v", state, f.pages)
	}

	Java_com_wails_app_WailsGPUView_nativeDensity(nil, 0, 3)
	if s.metrics().Scale != 3 {
		t.Fatal("the density change was lost")
	}
	Java_com_wails_app_WailsGPUView_nativeVisible(nil, 0, 0, 0)
	if state := s.NextFrame(); state.Visible || state.Focused {
		t.Fatalf("hidden: %+v", state)
	}

	// Frames go on until a failure ends the window.
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)
	failure := errors.New("draw failed")
	f.renderer.frameErr = failure
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)
	if !errors.Is(s.result.Err(), failure) || f.renderer.closes != 1 {
		t.Fatalf("err=%v closes=%d", s.result.Err(), f.renderer.closes)
	}
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0) // a closed window draws nothing
	if f.renderer.frames != 3 {
		t.Fatalf("frames=%d", f.renderer.frames)
	}
}

func TestAndroidSurfaceStartFailures(t *testing.T) {
	f := useFakeAndroid(t)
	f.rendErr = errors.New("no context")
	s := newAndroidSurface(t, Options{})
	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 10, 10, 1)
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)
	if !errors.Is(s.result.Err(), f.rendErr) {
		t.Fatalf("err=%v", s.result.Err())
	}
}

func TestAndroidSurfaceFrameLimitAndDevice(t *testing.T) {
	f := useFakeAndroid(t)
	f.verifyErr = errors.New("software renderer")
	s := newAndroidSurface(t, Options{})
	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 10, 10, 1)
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)
	if !errors.Is(s.result.Err(), f.verifyErr) {
		t.Fatalf("err=%v", s.result.Err())
	}

	androidHost.Store(nil)
	f = useFakeAndroid(t)
	s = newAndroidSurface(t, Options{FrameLimit: 1})
	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 10, 10, 1)
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)
	select {
	case <-s.result.Done():
	default:
		t.Fatal("the frame limit did not end the window")
	}
	if s.result.Err() != nil {
		t.Fatal(s.result.Err())
	}
}

func TestAndroidSurfaceContextLost(t *testing.T) {
	f := useFakeAndroid(t)
	s := newAndroidSurface(t, Options{})
	surfaceCreated()
	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 10, 10, 1)
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)
	Java_com_wails_app_WailsGPUView_nativeSurfaceCreated(nil, 0) // a second context
	if err := s.result.Err(); err == nil || !strings.Contains(err.Error(), "context was lost") || f.renderer.closes != 1 {
		t.Fatalf("err=%v closes=%d", err, f.renderer.closes)
	}
}

func TestAndroidSurfaceStop(t *testing.T) {
	f := useFakeAndroid(t)
	s := newAndroidSurface(t, Options{})
	surfaceCreated()
	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 10, 10, 1)
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)

	// From another thread, the next frame releases the window.
	f.thread = 2
	before := f.requests.Load()
	if err := s.stop(); err != nil || f.renderer.closes != 0 || f.requests.Load() != before+1 {
		t.Fatalf("err=%v closes=%d", err, f.renderer.closes)
	}
	f.thread = 1
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)
	if f.renderer.closes != 1 {
		t.Fatal("the frame after closing did not release the renderer")
	}
	select {
	case <-s.result.Done():
	default:
		t.Fatal("the window did not end")
	}

	// On the rendering thread, it is released at once.
	androidHost.Store(nil)
	f = useFakeAndroid(t)
	s = newAndroidSurface(t, Options{})
	surfaceCreated()
	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 10, 10, 1)
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)
	if err := s.stop(); err != nil || f.renderer.closes != 1 {
		t.Fatalf("err=%v closes=%d", err, f.renderer.closes)
	}
}

func TestAndroidSurfaceInput(t *testing.T) {
	f := useFakeAndroid(t)
	s := newAndroidSurface(t, Options{})
	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 200, 100, 2)

	Java_com_wails_app_WailsGPUView_nativeTouch(nil, 0, 0, touchDown, 20, 40)
	Java_com_wails_app_WailsGPUView_nativePointer(nil, 0, 10, 10)
	Java_com_wails_app_WailsGPUView_nativeButton(nil, 0, 1, 1)
	Java_com_wails_app_WailsGPUView_nativeScroll(nil, 0, 0, -1)
	Java_com_wails_app_WailsGPUView_nativeKey(nil, 0, 29, 1)  // A
	Java_com_wails_app_WailsGPUView_nativeKey(nil, 0, 999, 1) // not a key the game reads
	want := []gpu.HostInput{
		{Kind: "touch", Key: 1, Down: true, X: 10, Y: 20},
		{Kind: "pointer", X: 5, Y: 5},
		{Kind: "button", Key: 1, Down: true},
		{Kind: "scroll", Scroll: gpu.ScrollEvent{DeltaY: -1}},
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
	if f.requests.Load() == 0 {
		t.Fatal("input asked for no frame")
	}

	s.StartTextInput("hello", 0, 5, 0, 0, 1, 10, 3)
	s.MoveTextInput(5, 0, 1, 10)
	s.DismissTextInput()
	if len(f.started) != 1 || f.started[0] != "hello" || f.dismissed != 1 || f.moves != 1 {
		t.Fatalf("started=%v dismissed=%d", f.started, f.dismissed)
	}
	Java_com_wails_app_WailsGPUView_nativeTextInputState(nil, 0, 0, 0, 0, -1, -1, 0, 3)
	Java_com_wails_app_WailsGPUView_nativeTextInputEnded(nil, 0)
	Java_com_wails_app_WailsGPUView_nativeVirtualKeyboard(nil, 0, 1, 0, 0, 200, 50)

	if s.NativeWindow() != 0 {
		t.Fatal("an Android surface has a native window")
	}
	s.SetCursorShape(1)
	s.Command("minimise", 0, 0)
	s.beforeShow()
}

func TestAndroidNativesWithoutWindow(t *testing.T) {
	useFakeAndroid(t)
	androidHost.Store(nil)
	surfaceCreated()
	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 1, 1, 1)
	Java_com_wails_app_WailsGPUView_nativeDensity(nil, 0, 1)
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)
	Java_com_wails_app_WailsGPUView_nativeVisible(nil, 0, 1, 1)
	Java_com_wails_app_WailsGPUView_nativeTouch(nil, 0, 0, 0, 0, 0)
	Java_com_wails_app_WailsGPUView_nativePointer(nil, 0, 0, 0)
	Java_com_wails_app_WailsGPUView_nativeButton(nil, 0, 0, 1)
	Java_com_wails_app_WailsGPUView_nativeScroll(nil, 0, 0, 1)
	Java_com_wails_app_WailsGPUView_nativeKey(nil, 0, 29, 1)
	Java_com_wails_app_WailsGPUView_nativeTextInputState(nil, 0, 0, 0, 0, -1, -1, 0, 0)
	Java_com_wails_app_WailsGPUView_nativeTextInputEnded(nil, 0)
	Java_com_wails_app_WailsGPUView_nativeVirtualKeyboard(nil, 0, 0, 0, 0, 0, 0)
	Java_com_wails_app_WailsGPUView_nativePreferences(nil, 0, 0, -1, 0, 1, 0, 0, 0, 0, 0)
}

func TestAndroidPreferencesReported(t *testing.T) {
	useFakeAndroid(t)
	s := newAndroidSurface(t, Options{})
	before := s.schedule.request
	woken := false
	s.schedule.request = func() { woken = true; before() }
	Java_com_wails_app_WailsGPUView_nativePreferences(nil, 0, 1, 1, 1, 1.5, 0, 1, 1, 1, -16777216|0x336699)
	p, err := systemprefs.Read()
	if err != nil {
		t.Fatal(err)
	}
	if !p.Dark || !p.HighContrast || !p.ReducedMotion || p.TextScale != 1.5 || !p.Hour24 || p.Accent != (color.NRGBA{0x33, 0x66, 0x99, 0xff}) || p.Known&fluidui.PreferenceLocale != 0 {
		t.Fatalf("preferences=%+v", p)
	}
	if !woken {
		t.Fatal("new preferences asked for no frame")
	}
}

func TestAndroidJavaStringOfNothing(t *testing.T) {
	if s := javaString(nil, 0); s != "" {
		t.Fatalf("javaString(nil)=%q", s)
	}
}

// The calls into WailsGPUView do nothing before an activity attaches one, and
// without a current context the renderer refuses to start.
func TestAndroidCallsWithoutActivity(t *testing.T) {
	calls := androidCalls
	calls.requestFrame()
	calls.setPage(color.NRGBA{R: 1, G: 2, B: 3, A: 255})
	calls.startTextInput("", 0, 0, 0, 0, 0, 0, 0)
	calls.startTextInput("雪", 0, 1, 0, 0, 1, 10, 1)
	calls.dismissTextInput()
	calls.moveTextInput(1, 2, 3, 4)
	if calls.thread() <= 0 {
		t.Fatal("no thread id")
	}
	if _, err := calls.newRenderer(&plainGame{}, nil); err == nil {
		t.Fatal("a renderer started without a host")
	}
	saved := checkDevice
	t.Cleanup(func() { checkDevice = saved })
	refused := errors.New("refused")
	checkDevice = func(*gpudevice.Policy) (gpudevice.Info, error) { return gpudevice.Info{}, refused }
	if err := calls.verify(&Window{done: make(chan struct{})}); !errors.Is(err, refused) {
		t.Fatalf("verify: %v", err)
	}
	calls.accessibilityChanged(true, 3)
	calls.announce("", false)
	calls.announce("Saved", true)
	read, write := calls.clipboard()
	write("text") // no application: nothing to write to
	if _, ok := read(); ok {
		t.Fatal("a clipboard read without an application")
	}
}

// The screen reader reads the content through the host, and acts on it.
func TestAndroidSurfaceAccessibility(t *testing.T) {
	f := useFakeAndroid(t)
	semantics := fluidui.NewUI()
	clicked := 0
	if err := semantics.Add(&fluidui.Widget{ID: "go", Kind: fluidui.ButtonKind, Text: "Go", Bounds: fluidui.Rect{X: 10, Y: 10, W: 80, H: 30},
		OnEvent: func(e fluidui.Event) {
			if e.Type == fluidui.Click {
				clicked++
			}
		}}); err != nil {
		t.Fatal(err)
	}
	var game gpu.Game
	androidCalls.newRenderer = func(g gpu.Game, _ gpu.Host) (mobileRenderer, error) {
		game = g
		return f.renderer, nil
	}
	s := newAndroidSurface(t, Options{NewSession: func(Metrics) (Session, error) {
		return Session{Game: &pageGame{}, Accessibility: semantics}, nil
	}})
	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 400, 400, 2)
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)
	if _, ok := game.(*accessibleGame); !ok {
		t.Fatalf("the renderer was given %T", game)
	}
	// An update publishes the tree.
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if f.changes == 0 || len(s.semantics.Readable()) != 1 {
		t.Fatalf("changes=%d readable=%v", f.changes, s.semantics.Readable())
	}
	id := Java_com_wails_app_WailsGPUView_nativeAccessibilityAt(nil, 0, 40, 40) // pixels, at density 2
	if int32(id) != s.semantics.Readable()[0] {
		t.Fatalf("At=%d", id)
	}
	if Java_com_wails_app_WailsGPUView_nativeAccessibilityAt(nil, 0, 700, 700) != 0 {
		t.Fatal("a node where there is none")
	}
	before := f.requests.Load()
	if !s.semantics.Request(int32(id), "activate", "", 0, 0, 0) || f.requests.Load() == before {
		t.Fatal("activation refused or asked for no frame")
	}
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if clicked != 1 {
		t.Fatalf("clicked=%d", clicked)
	}
	s.semantics.PublishAnnouncements([]fluidui.AccessibilityAnnouncement{{Text: "Done"}})
	if len(f.spoken) != 1 || f.spoken[0] != "Done" {
		t.Fatalf("spoken=%v", f.spoken)
	}
	androidHost.Store(nil)
	if Java_com_wails_app_WailsGPUView_nativeAccessibilityAt(nil, 0, 40, 40) != 0 {
		t.Fatal("a node without a window")
	}
}

// savingRenderer is a renderer that saves what it has on the GPU.
type savingRenderer struct {
	fakeRenderer
	saves, restores, resumes int
	saved, restorable        bool
}

func (r *savingRenderer) SaveGPUResources()       { r.saves++; r.saved = true }
func (r *savingRenderer) GPUResourcesSaved() bool { return r.saved }
func (r *savingRenderer) RestoreGPUResources() bool {
	r.restores++
	return r.restorable
}
func (r *savingRenderer) Resume() { r.resumes++ }

func TestAndroidSurfaceSavesGPUResources(t *testing.T) {
	f := useFakeAndroid(t)
	r := &savingRenderer{restorable: true}
	androidCalls.newRenderer = func(gpu.Game, gpu.Host) (mobileRenderer, error) { return r, nil }
	s := newAndroidSurface(t, Options{})
	Java_com_wails_app_WailsGPUView_nativeSaveGPUResources(nil, 0) // nothing to save before the first frame
	surfaceCreated()
	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 10, 10, 1)
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)

	// Pausing draws the frame that saves, even though the activity is away.
	Java_com_wails_app_WailsGPUView_nativeVisible(nil, 0, 0, 0)
	frames := r.frames
	Java_com_wails_app_WailsGPUView_nativeSaveGPUResources(nil, 0)
	if r.saves != 1 || r.frames != frames+1 || !s.saved {
		t.Fatalf("saves=%d frames=%d saved=%v", r.saves, r.frames-frames, s.saved)
	}
	// Resuming in the same context goes on from where it was.
	Java_com_wails_app_WailsGPUView_nativeVisible(nil, 0, 1, 1)
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)
	if r.resumes != 1 || s.saved {
		t.Fatalf("resumes=%d saved=%v", r.resumes, s.saved)
	}

	// A new context is given what was saved.
	Java_com_wails_app_WailsGPUView_nativeSaveGPUResources(nil, 0)
	f.pages = nil
	surfaceCreated()
	if r.restores != 1 || s.saved || s.result.Err() != nil {
		t.Fatalf("restores=%d saved=%v err=%v", r.restores, s.saved, s.result.Err())
	}
	s.NextFrame() // as the renderer asks for the frame's state
	if len(f.pages) != 1 {
		t.Fatal("the new view's margins were not coloured")
	}

	// A context lost with nothing saved ends the window.
	surfaceCreated()
	if err := s.result.Err(); err == nil || !strings.Contains(err.Error(), "context was lost") {
		t.Fatalf("err=%v", err)
	}
	Java_com_wails_app_WailsGPUView_nativeSaveGPUResources(nil, 0) // a closed window saves nothing
	if r.saves != 2 {
		t.Fatalf("saves=%d", r.saves)
	}
}

func TestAndroidSurfaceRestoreRefused(t *testing.T) {
	useFakeAndroid(t)
	r := &savingRenderer{}
	androidCalls.newRenderer = func(gpu.Game, gpu.Host) (mobileRenderer, error) { return r, nil }
	s := newAndroidSurface(t, Options{})
	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 10, 10, 1)
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)
	Java_com_wails_app_WailsGPUView_nativeSaveGPUResources(nil, 0)
	surfaceCreated()
	if r.restores != 1 || s.result.Err() == nil {
		t.Fatalf("restores=%d err=%v", r.restores, s.result.Err())
	}
}

func TestAndroidDropFiles(t *testing.T) {
	useFakeAndroid(t)
	var got []string
	var at [2]float64
	s := newAndroidSurface(t, Options{NewSession: func(Metrics) (Session, error) {
		return Session{Game: &pageGame{}, DropFiles: func(paths []string, x, y float64) { got, at = paths, [2]float64{x, y} }}, nil
	}})
	if Java_com_wails_app_WailsGPUView_nativeAcceptsFiles(nil, 0) != 0 {
		t.Fatal("files taken before the content started")
	}
	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 100, 100, 2)
	Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0)
	if Java_com_wails_app_WailsGPUView_nativeAcceptsFiles(nil, 0) == 0 {
		t.Fatal("the content does not take files")
	}
	if dropFiles("", 0, 0) != 0 || Java_com_wails_app_WailsGPUView_nativeDropFiles(nil, 0, 0, 1, 1) != 0 {
		t.Fatal("an empty drop was taken")
	}
	if dropFiles("/cache/a.txt\x00/cache/b 雪.png", 20, 40) == 0 || len(got) != 2 || got[1] != "/cache/b 雪.png" || at != [2]float64{10, 20} {
		t.Fatalf("got=%q at=%v", got, at)
	}
	s.closed = true
	if Java_com_wails_app_WailsGPUView_nativeAcceptsFiles(nil, 0) != 0 {
		t.Fatal("a closed window takes files")
	}
	androidHost.Store(nil)
	if dropFiles("/a", 0, 0) != 0 || Java_com_wails_app_WailsGPUView_nativeAcceptsFiles(nil, 0) != 0 {
		t.Fatal("files taken without a window")
	}
}
