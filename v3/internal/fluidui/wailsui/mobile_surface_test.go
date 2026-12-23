//go:build darwin || (android && cgo)

package wailsui

import (
	"errors"
	"image/color"
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type fakeRenderer struct {
	frames, closes int
	frameErr       error
	closeErr       error
}

func (r *fakeRenderer) Frame() error { r.frames++; return r.frameErr }
func (r *fakeRenderer) Close() error { r.closes++; return r.closeErr }

type pageGame struct{ page color.NRGBA }

func (g *pageGame) Update() error              { return nil }
func (g *pageGame) Draw(*gpu.Image)            {}
func (g *pageGame) Layout(w, h int) (int, int) { return w, h }
func (g *pageGame) Page() color.NRGBA          { return g.page }

func newMobileSurface(t *testing.T, game gpu.Game, limit int) (*mobileSurface, *fakeRenderer) {
	t.Helper()
	r := &fakeRenderer{}
	s := &mobileSurface{result: &Window{done: make(chan struct{})}, options: Options{FrameLimit: limit}}
	s.options.NewSession = func(Metrics) (Session, error) { return Session{Game: game}, nil }
	if err := s.start(Metrics{Width: 10, Height: 10}, nil, func(gpu.Game) (mobileRenderer, error) { return r, nil }); err != nil {
		t.Fatal(err)
	}
	return s, r
}

func TestMobileSurfaceStart(t *testing.T) {
	failure := errors.New("no session")
	s := &mobileSurface{options: Options{NewSession: func(Metrics) (Session, error) { return Session{}, failure }}}
	if err := s.start(Metrics{}, nil, nil); !errors.Is(err, failure) {
		t.Fatalf("session failure: %v", err)
	}
	s.options.NewSession = func(Metrics) (Session, error) { return Session{}, nil }
	if err := s.start(Metrics{}, nil, nil); err == nil {
		t.Fatal("a session without a game started")
	}

	provider := &fluidui.UI{}
	clipboard := newQueuedClipboard(func() (string, bool) { return "", false }, func(string) {})
	var metrics Metrics
	var given gpu.Game
	game := &pageGame{}
	s.options.NewSession = func(m Metrics) (Session, error) {
		metrics = m
		return Session{Game: game, Accessibility: provider}, nil
	}
	rendererFailure := errors.New("no renderer")
	err := s.start(Metrics{Width: 3}, clipboard, func(g gpu.Game) (mobileRenderer, error) { given = g; return nil, rendererFailure })
	if !errors.Is(err, rendererFailure) || given != game || metrics.Width != 3 {
		t.Fatalf("err=%v game=%v metrics=%v", err, given, metrics)
	}
	if provider.Clipboard != clipboard {
		t.Fatal("the host's clipboard is not the toolkit's")
	}

	// A renderer that fails as a nil pointer is not kept, so letting go of the
	// window does not call it.
	s = &mobileSurface{options: Options{NewSession: func(Metrics) (Session, error) { return Session{Game: game}, nil }}}
	err = s.start(Metrics{}, nil, func(gpu.Game) (mobileRenderer, error) { return (*fakeRenderer)(nil), rendererFailure })
	if !errors.Is(err, rendererFailure) || s.renderer != nil {
		t.Fatalf("err=%v renderer=%v", err, s.renderer)
	}
	if err := s.release(); err != nil {
		t.Fatal(err)
	}
}

func TestMobileSurfaceStartKeepsToolkitClipboardWithoutHostOne(t *testing.T) {
	provider := &fluidui.UI{}
	s := &mobileSurface{options: Options{NewSession: func(Metrics) (Session, error) {
		return Session{Game: &pageGame{}, Accessibility: provider}, nil
	}}}
	if err := s.start(Metrics{}, nil, func(gpu.Game) (mobileRenderer, error) { return &fakeRenderer{}, nil }); err != nil {
		t.Fatal(err)
	}
	if provider.Clipboard != nil {
		t.Fatal("no host clipboard replaced the toolkit's own")
	}
}

func TestMobileSurfaceDraw(t *testing.T) {
	s, r := newMobileSurface(t, &pageGame{}, 0)
	verified := 0
	s.verify = func() error { verified++; return nil }
	for i := 0; i < 3; i++ {
		if more, err := s.draw(); !more || err != nil {
			t.Fatalf("frame %d: more=%v err=%v", i, more, err)
		}
	}
	if r.frames != 3 || verified != 1 || s.frames != 3 {
		t.Fatalf("frames=%d verified=%d counted=%d", r.frames, verified, s.frames)
	}

	failure := errors.New("draw failed")
	r.frameErr = failure
	if more, err := s.draw(); more || !errors.Is(err, failure) {
		t.Fatalf("failed frame: more=%v err=%v", more, err)
	}

	s, _ = newMobileSurface(t, &pageGame{}, 0)
	refused := errors.New("wrong device")
	s.verify = func() error { return refused }
	if more, err := s.draw(); more || !errors.Is(err, refused) {
		t.Fatalf("refused device: more=%v err=%v", more, err)
	}

	s, _ = newMobileSurface(t, &pageGame{}, 2)
	if more, _ := s.draw(); !more {
		t.Fatal("ended before the frame limit")
	}
	if more, err := s.draw(); more || err != nil {
		t.Fatalf("frame limit: more=%v err=%v", more, err)
	}

	s.closed = true
	if more, err := s.draw(); more || err != nil {
		t.Fatalf("closed: more=%v err=%v", more, err)
	}
}

func TestMobileSurfaceEndAndRelease(t *testing.T) {
	s, r := newMobileSurface(t, &pageGame{}, 0)
	sessionClosed := 0
	s.session.Close = func() { sessionClosed++ }
	r.closeErr = errors.New("close failed")
	var reported error
	s.options.OnError = func(err error) { reported = err }

	s.end(gpu.Termination, s.release)
	if !errors.Is(s.result.Err(), r.closeErr) || errors.Is(s.result.Err(), gpu.Termination) || !errors.Is(reported, r.closeErr) {
		t.Fatalf("err=%v reported=%v", s.result.Err(), reported)
	}
	if err := s.release(); !errors.Is(err, r.closeErr) || r.closes != 1 || sessionClosed != 1 {
		t.Fatalf("second release: err=%v closes=%d session=%d", err, r.closes, sessionClosed)
	}

	// A window that never got a renderer releases its session alone.
	s = &mobileSurface{}
	if err := s.release(); err != nil || !s.closed {
		t.Fatalf("release without a renderer: %v", err)
	}
}

func TestMobileSurfaceFrameState(t *testing.T) {
	game := &pageGame{page: color.NRGBA{R: 1, A: 255}}
	s, _ := newMobileSurface(t, game, 0)
	var pages []color.NRGBA
	s.setPage = func(c color.NRGBA) { pages = append(pages, c) }
	wakes := 0
	s.wake = func() { wakes++ }

	state := s.frameState(gpu.HostFrame{Focused: true, Width: 7})
	if state.Page != game.page || state.Width != 7 || len(pages) != 1 {
		t.Fatalf("state=%+v pages=%v", state, pages)
	}
	s.frameState(gpu.HostFrame{Focused: true})
	if len(pages) != 1 {
		t.Fatal("an unchanged page was set again")
	}
	game.page = color.NRGBA{G: 2, A: 255}
	s.frameState(gpu.HostFrame{Focused: true})
	if len(pages) != 2 || pages[1] != game.page {
		t.Fatalf("pages=%v", pages)
	}

	// A tap within one frame is split across two, and the second is asked for.
	s.touch(9, touchDown, 1, 2)
	s.touch(9, touchUp, 1, 2)
	wakes = 0
	first := s.frameState(gpu.HostFrame{Focused: true})
	if len(first.Input) != 1 || !first.Input[0].Down || wakes != 1 {
		t.Fatalf("first=%+v wakes=%d", first.Input, wakes)
	}
	second := s.frameState(gpu.HostFrame{Focused: true})
	if len(second.Input) != 1 || second.Input[0].Down {
		t.Fatalf("second=%+v", second.Input)
	}

	// Losing the focus releases what is held, once.
	s.touch(4, touchDown, 0, 0)
	lost := s.frameState(gpu.HostFrame{})
	if n := len(lost.Input); n != 2 || lost.Input[n-1].Kind != "focus-lost" || len(s.touches) != 0 {
		t.Fatalf("lost=%+v touches=%v", lost.Input, s.touches)
	}
	if again := s.frameState(gpu.HostFrame{}); len(again.Input) != 0 {
		t.Fatalf("focus lost twice: %+v", again.Input)
	}

	// A game without a page colour leaves it to the host.
	plain, _ := newMobileSurface(t, &plainGame{}, 0)
	if state := plain.frameState(gpu.HostFrame{}); state.Page != (color.NRGBA{}) {
		t.Fatalf("page=%v", state.Page)
	}
}

type plainGame struct{}

func (plainGame) Update() error              { return nil }
func (plainGame) Draw(*gpu.Image)            {}
func (plainGame) Layout(w, h int) (int, int) { return w, h }

func TestMobileSurfaceTouchIDs(t *testing.T) {
	s := &mobileSurface{}
	s.touch(100, touchMoved, 0, 0) // never went down
	s.touch(100, touchUp, 0, 0)
	if len(s.input) != 0 {
		t.Fatalf("a finger never down was reported: %+v", s.input)
	}
	s.touch(100, touchDown, 1, 1)
	s.touch(200, touchDown, 2, 2)
	s.touch(100, touchMoved, 3, 3)
	s.touch(100, touchUp, 3, 3)
	s.touch(100, touchDown, 4, 4) // the same UITouch again is a new finger
	var got []gpu.HostInput
	got = append(got, s.input...)
	want := []gpu.HostInput{
		{Kind: "touch", Key: 1, Down: true, X: 1, Y: 1},
		{Kind: "touch", Key: 2, Down: true, X: 2, Y: 2},
		{Kind: "touch", Key: 1, Down: true, X: 3, Y: 3},
		{Kind: "touch", Key: 1, Down: false, X: 3, Y: 3},
		{Kind: "touch", Key: 3, Down: true, X: 4, Y: 4},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestMobileSurfaceDropFiles(t *testing.T) {
	s, _ := newMobileSurface(t, &pageGame{}, 0)
	if s.acceptsFiles() || s.dropFiles([]string{"/a"}, 1, 2) {
		t.Fatal("a session without DropFiles took files")
	}
	var got []string
	var at [2]float64
	s.session.DropFiles = func(paths []string, x, y float64) { got, at = paths, [2]float64{x, y} }
	wakes := 0
	s.wake = func() { wakes++ }
	if !s.acceptsFiles() || s.dropFiles(nil, 0, 0) {
		t.Fatal("an empty drop was taken")
	}
	if !s.dropFiles([]string{"/a", "/b"}, 3, 4) || len(got) != 2 || at != [2]float64{3, 4} || wakes != 1 {
		t.Fatalf("got=%v at=%v wakes=%d", got, at, wakes)
	}
	s.closed = true
	if s.acceptsFiles() {
		t.Fatal("a closed window takes files")
	}
}
