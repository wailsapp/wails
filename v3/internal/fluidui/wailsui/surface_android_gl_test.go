//go:build android && cgo

package wailsui

import (
	"image/color"
	"runtime"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/inpututil"
	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui/internal/egltest"
)

// inputGame records what the game reads of its input, each frame.
type inputGame struct {
	plainGame
	frames  int
	touches [][]gpu.TouchID
	cursor  [2]int
	right   bool
	wheel   float64
	keyA    bool
	runes   []rune
	size    [2]int
}

func (g *inputGame) Update() error {
	g.frames++
	g.touches = append(g.touches, gpu.AppendTouchIDs(nil))
	g.cursor[0], g.cursor[1] = gpu.CursorPosition()
	g.right = g.right || gpu.IsMouseButtonPressed(gpu.MouseButtonRight)
	_, y := gpu.Wheel()
	g.wheel += y
	g.keyA = g.keyA || inpututil.IsKeyJustPressed(gpu.KeyA)
	g.runes = gpu.AppendInputChars(g.runes)
	return nil
}

func (g *inputGame) Draw(screen *gpu.Image) {
	screen.Fill(color.NRGBA{R: 0x20, G: 0x40, B: 0x80, A: 0xff})
}

func (g *inputGame) Layout(w, h int) (int, int) { g.size = [2]int{w, h}; return w, h }

// The whole host, with the real renderer, on an offscreen OpenGL ES context as
// GLSurfaceView's thread has. A process runs one hosted game, so this is the one
// test that draws.
func TestAndroidRendererEndToEnd(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := egltest.MakeCurrent(64, 32); err != nil {
		t.Fatal(err)
	}
	f := useFakeAndroid(t)
	androidCalls.newRenderer = func(game gpu.Game, host gpu.Host) (mobileRenderer, error) {
		return gpu.NewHostedGLGame(game, host)
	}
	game := &inputGame{}
	s := newAndroidSurface(t, Options{NewSession: func(Metrics) (Session, error) { return Session{Game: game}, nil }})
	frame := func() { Java_com_wails_app_WailsGPUView_nativeDrawFrame(nil, 0) }

	surfaceCreated()
	Java_com_wails_app_WailsGPUView_nativeSurfaceChanged(nil, 0, 64, 32, 2)
	frame()
	if s.result.Err() != nil || game.frames != 1 || game.size != [2]int{32, 16} {
		t.Fatalf("first frame: err=%v frames=%d size=%v", s.result.Err(), game.frames, game.size)
	}

	// A finger: down, moved, and up in the same frame, which the next frame ends.
	Java_com_wails_app_WailsGPUView_nativeTouch(nil, 0, 7, touchDown, 10, 10)
	Java_com_wails_app_WailsGPUView_nativeTouch(nil, 0, 7, touchMoved, 20, 10)
	Java_com_wails_app_WailsGPUView_nativeTouch(nil, 0, 7, touchUp, 20, 10)
	frame()
	if got := game.touches[len(game.touches)-1]; len(got) != 1 {
		t.Fatalf("touches while down: %v", got)
	}
	frame()
	if got := game.touches[len(game.touches)-1]; len(got) != 0 {
		t.Fatalf("touches after up: %v", got)
	}

	// A mouse: pointer, right button, wheel. A button that does not change, and
	// one past the last, change nothing.
	Java_com_wails_app_WailsGPUView_nativePointer(nil, 0, 40, 20)
	Java_com_wails_app_WailsGPUView_nativeButton(nil, 0, 2, 1) // right, as WailsGPUView numbers it
	Java_com_wails_app_WailsGPUView_nativeButton(nil, 0, 2, 1)
	Java_com_wails_app_WailsGPUView_nativeButton(nil, 0, 99, 1)
	Java_com_wails_app_WailsGPUView_nativeScroll(nil, 0, 0, 2)
	s.enqueue(gpu.HostInput{Kind: "scroll", Scroll: gpu.ScrollEvent{DeltaY: 40, Precise: true}})
	frame()
	if game.cursor != [2]int{20, 10} || !game.right || game.wheel != 3 {
		t.Fatalf("mouse: cursor=%v right=%v wheel=%v", game.cursor, game.right, game.wheel)
	}

	// Keys, text, and a key out of range.
	Java_com_wails_app_WailsGPUView_nativeKey(nil, 0, 29, 1)
	s.enqueue(gpu.HostInput{Kind: "key", Key: -1, Down: true})
	s.enqueue(gpu.HostInput{Kind: "text", Text: "雪"})
	frame()
	if !game.keyA || !slices.Contains(game.runes, '雪') {
		t.Fatalf("keys: A=%v runes=%q", game.keyA, string(game.runes))
	}

	// Losing the focus releases every key, button and finger.
	Java_com_wails_app_WailsGPUView_nativeTouch(nil, 0, 8, touchDown, 1, 1)
	frame()
	Java_com_wails_app_WailsGPUView_nativeVisible(nil, 0, 1, 0)
	frame()
	if gpu.IsKeyPressed(gpu.KeyA) || gpu.IsMouseButtonPressed(gpu.MouseButtonRight) || len(game.touches[len(game.touches)-1]) != 0 {
		t.Fatal("focus loss left input held")
	}

	// A hidden surface updates nothing.
	Java_com_wails_app_WailsGPUView_nativeVisible(nil, 0, 0, 0)
	before := game.frames
	frame()
	if game.frames != before {
		t.Fatal("a hidden surface was updated")
	}
	Java_com_wails_app_WailsGPUView_nativeVisible(nil, 0, 1, 1)

	// Pausing saves what the game has on the GPU; frames then wait. Resuming in
	// the same context goes on, and a new context is given what was saved.
	s.saveGPUResources()
	if !s.saved {
		t.Fatal("nothing was saved")
	}
	Java_com_wails_app_WailsGPUView_nativeVisible(nil, 0, 1, 1)
	frame()
	if s.saved || s.result.Err() != nil {
		t.Fatalf("resume: saved=%v err=%v", s.saved, s.result.Err())
	}
	s.saveGPUResources()
	surfaceCreated()
	before = game.frames
	frame()
	frame()
	if s.saved || s.result.Err() != nil || game.frames == before {
		t.Fatalf("restore: saved=%v err=%v frames=%d", s.saved, s.result.Err(), game.frames-before)
	}

	// What the renderer refuses, and what it has no use for on Android.
	r := s.renderer.(*gpu.HostedGLGame)
	r.Activate()
	if _, err := r.Capture(); err == nil {
		t.Fatal("a capture on Android")
	}
	if _, err := gpu.NewHostedGLGame(nil, s); err == nil {
		t.Fatal("a renderer without a game")
	}
	if _, err := gpu.NewHostedGLGame(game, s); err == nil {
		t.Fatal("a second game in one process")
	}
	noContext := make(chan error)
	go func() {
		runtime.LockOSThread()
		_, err := gpu.NewHostedGLGame(game, s)
		noContext <- err
	}()
	if err := <-noContext; err == nil {
		t.Fatal("a renderer without a current context")
	}

	if err := s.stop(); err != nil {
		t.Fatal(err)
	}
	if f.renderer.closes != 0 || s.renderer != nil {
		t.Fatal("the real renderer was not the one closed")
	}
}
