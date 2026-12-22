//go:build darwin || (android && cgo)

package wailsui

import (
	"errors"
	"fmt"
	"image/color"
	"sync"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// mobileRenderer is a hosted game's renderer: ebiten.HostedMetalGame on iOS,
// ebiten.HostedGLGame on Android.
type mobileRenderer interface {
	Frame() error
	Close() error
}

// mobileSurface is what the iOS and Android hosts share: the session and its
// renderer, the frames, the page colour, and the input that arrives between
// frames. The host owns the view, the thread frames are drawn on, and the clock.
// Everything but the input runs on the thread frames are drawn on.
type mobileSurface struct {
	result  *Window
	options Options
	session Session

	renderer mobileRenderer
	frames   int
	closed   bool
	closeErr error

	// verify is the device check of the first frame.
	verify func() error
	// setPage colours what is around the content.
	setPage func(color.NRGBA)
	page    color.NRGBA
	// wake asks the host for a frame.
	wake func()
	// semantics is the host's screen-reader bridge, if it has one.
	semantics *mobileSemantics

	mu        sync.Mutex
	input     []gpu.HostInput
	touches   map[uintptr]int // a host's touch to the ID the game sees, while it is down
	nextTouch int
	focused   bool

	// edits are what the platform's text controls did, and releaseKeys the keys of
	// theirs to let go of after the frame that saw them.
	edits       editorQueue
	keyboard    editorKeyboard
	releaseKeys []gpu.Key
}

// start makes the session for a view of size m, and its renderer. A clipboard
// given is the toolkit's, in place of its own.
func (s *mobileSurface) start(m Metrics, clipboard fluidui.Clipboard, newRenderer func(gpu.Game) (mobileRenderer, error)) error {
	session, err := s.options.NewSession(m)
	if err != nil {
		return err
	}
	if session.Game == nil {
		return fmt.Errorf("wailsui session returned no game")
	}
	s.session = session
	if provider, ok := session.Accessibility.(*fluidui.UI); ok && clipboard != nil {
		provider.Clipboard = clipboard
	}
	game := session.Game
	if s.semantics != nil && session.Accessibility != nil {
		// The toolkit publishes its tree after each update, and takes the
		// screen reader's requests before it.
		s.semantics.SetWake(s.wake)
		game = &accessibleGame{Game: game, bridge: s.semantics, provider: session.Accessibility, dispatch: func(f func()) { f() }}
	}
	// A failed renderer may come back as a nil pointer in the interface, which
	// release would call.
	renderer, err := newRenderer(game)
	if err != nil {
		return err
	}
	s.renderer = renderer
	return nil
}

// draw draws a frame. It reports whether the window goes on: a failure, or the
// last frame of a frame limit, ends it.
func (s *mobileSurface) draw() (bool, error) {
	if s.closed {
		return false, nil
	}
	if err := s.renderer.Frame(); err != nil {
		return false, err
	}
	if s.frames == 0 && s.verify != nil {
		if err := s.verify(); err != nil {
			return false, err
		}
	}
	s.frames++
	if s.options.FrameLimit > 0 && s.frames >= s.options.FrameLimit {
		return false, nil
	}
	return true, nil
}

// end ends the window's content with err, or with none for a game that ended
// itself, releasing what it had.
func (s *mobileSurface) end(err error, release func() error) {
	if errors.Is(err, gpu.Termination) {
		err = nil
	}
	s.result.complete(errors.Join(err, release()), s.options.OnError)
}

// release closes the session and the renderer, once.
func (s *mobileSurface) release() error {
	if s.closed {
		return s.closeErr
	}
	s.closed = true
	if s.session.Close != nil {
		s.session.Close()
		s.session.Close = nil
	}
	if s.renderer != nil {
		s.closeErr = s.renderer.Close()
		s.renderer = nil
	}
	return s.closeErr
}

// frameState completes a frame's state with the content's page colour and the
// input that has arrived. A frame takes at most one press and one release of a
// finger, and the rest waits for the next frame, which is asked for.
func (s *mobileSurface) frameState(state gpu.HostFrame) gpu.HostFrame {
	if game, ok := s.session.Game.(interface{ Page() color.NRGBA }); ok {
		state.Page = game.Page()
		if state.Page != s.page {
			s.page = state.Page
			if s.setPage != nil {
				s.setPage(state.Page)
			}
		}
	}
	s.mu.Lock()
	state.Input, s.input = splitTouchBatch(s.input)
	left := len(s.input) > 0
	if s.focused && !state.Focused {
		state.Input = append(state.Input, gpu.HostInput{Kind: "focus-lost"})
		clear(s.touches)
	}
	s.focused = state.Focused
	s.mu.Unlock()
	if left && s.wake != nil {
		s.wake() // for what this frame left to the next
	}
	return state
}

// enqueue queues an event for the next frame, from any thread.
func (s *mobileSurface) enqueue(e gpu.HostInput) {
	s.mu.Lock()
	s.input = append(s.input, e)
	s.mu.Unlock()
	if s.wake != nil {
		s.wake()
	}
}

// acceptsFiles reports whether the content takes files dropped on it from other
// applications.
func (s *mobileSurface) acceptsFiles() bool { return !s.closed && s.session.DropFiles != nil }

// dropFiles gives the content files another application dropped at x, y, on the
// main thread. It reports whether the content took them.
func (s *mobileSurface) dropFiles(paths []string, x, y float64) bool {
	if !s.acceptsFiles() || len(paths) == 0 {
		return false
	}
	s.session.DropFiles(paths, x, y)
	if s.wake != nil {
		s.wake()
	}
	return true
}

// Touch phases, as the hosts report them.
const (
	touchDown  = 0
	touchMoved = 1
	touchUp    = 2
)

// touch reports a finger by the host's own name for it, such as a UITouch,
// which it keeps for the whole gesture. Each finger gets a small ID for as long
// as it is down. A finger that was never seen going down is ignored.
func (s *mobileSurface) touch(touch uintptr, phase int, x, y float64) {
	s.mu.Lock()
	id, ok := s.touches[touch]
	if !ok {
		if phase != touchDown {
			s.mu.Unlock()
			return
		}
		if s.touches == nil {
			s.touches = map[uintptr]int{}
		}
		s.nextTouch++
		id = s.nextTouch
		s.touches[touch] = id
	}
	down := phase != touchUp
	if !down {
		delete(s.touches, touch)
	}
	s.mu.Unlock()
	s.enqueue(gpu.HostInput{Kind: "touch", Key: id, Down: down, X: x, Y: y})
}
