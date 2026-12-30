//go:build windows || (darwin && !ios) || (linux && !android)

package ui

import (
	"fmt"
	"image"
	"math"
	"sync"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/atlas"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicscommand"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hostscroll"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/thread"
)

// Ebitengine textinput owns one process-wide focused session and installs its
// handlers once. Route that session through whichever hosted window is active.
var hostedTextInput struct {
	preedit func(string, int, int)
	commit  func(string)
	active  func() bool
}

// SetHostedTextInputHandlers routes composition through a host-owned native
// window instead of installing Ebitengine's standalone window hooks.
func (u *UserInterface) SetHostedTextInputHandlers(preedit func(string, int, int), commit func(string), active func() bool) bool {
	b, ok := u.runningBackend().(*hostBackend)
	if ok {
		b.setHostedTextInputHandlers(preedit, commit, active)
	}
	return ok
}

func (u *UserInterface) ResetHostedTextInput() bool {
	b, ok := u.runningBackend().(*hostBackend)
	if ok {
		b.resetHostedTextInput()
	}
	return ok
}

func (u *UserInterface) HostedTextInputCaret(x, y, w, h int) bool {
	b, ok := u.runningBackend().(*hostBackend)
	if ok {
		b.updateHostedTextInputCaret(x, y, w, h)
	}
	return ok
}

type hostBackend struct {
	*UserInterface
	host             Host
	monitor          *Monitor
	state            HostFrame
	input            InputState
	queuedInput      []HostInput
	inputUnread      bool
	cursorX, cursorY float64
	keys             [KeyMax + 1]bool
	buttons          [MouseButtonMax + 1]bool
	onPreedit        func(string, int, int)
	onCommit         func(string)
	textInputActive  func() bool
	textSelection    *hostedTextSelection
	mu               sync.RWMutex
}

// claimHostedRenderer reserves the process's one hosted renderer, for its first window.
func (u *UserInterface) claimHostedRenderer() error {
	if u.runningBackend() != nil || !hostedStarted.CompareAndSwap(false, true) {
		return fmt.Errorf("fluidui hosted renderer cannot attach to another renderer run")
	}
	return nil
}

func newHostBackend(u *UserInterface, host Host, graphics graphicsdriver.Graphics, library GraphicsLibrary) *hostBackend {
	b := &hostBackend{UserInterface: u, host: host}
	b.monitor = &Monitor{virtual: b}
	b.graphicsDriver = graphics
	b.mainThread = thread.NewNoopThread()
	b.setGraphicsLibrary(library)
	b.setRefreshRate(60)
	return b
}

// hostedWindow is what each desktop hosted renderer keeps for one native window.
// The device, the atlas and the command queue are process-wide and shared by every
// window; each window owns only its game context and its input.
type hostedWindow struct {
	backend  *hostBackend
	context  *context
	closed   bool
	closeErr error
}

// hostedWindows are the open windows of the process's hosted renderer.
var hostedWindows = map[*hostedWindow]struct{}{}

func newHostedWindow(b *hostBackend, game Game) *hostedWindow {
	w := &hostedWindow{backend: b, context: newContext(game, hostTransparent(b.host))}
	hostedWindows[w] = struct{}{}
	// Creating another window inside Game.Update must not switch the active
	// context or swap chain underneath that frame. Frame selects it later.
	if b.runningBackend() == nil {
		w.activate()
	}
	return w
}

// activate selects this window for window APIs, IME and session teardown.
func (w *hostedWindow) activate() {
	if w.closed {
		return
	}
	b := w.backend
	b.UserInterface.context = w.context
	b.onPreedit, b.onCommit, b.textInputActive = hostedTextInput.preedit, hostedTextInput.commit, hostedTextInput.active
	b.setRunningBackend(b)
}

// beginFrame activates the window and takes the host's state for the frame.
func (w *hostedWindow) beginFrame() (HostFrame, error) {
	if w.closed {
		return HostFrame{}, fmt.Errorf("fluidui hosted renderer is closed")
	}
	w.activate()
	b := w.backend
	state := b.host.NextFrame()
	if state.Closed {
		return state, RegularTermination
	}
	if state.Scale <= 0 || math.IsNaN(state.Scale) || math.IsInf(state.Scale, 0) {
		state.Scale = 1
	}
	b.mu.Lock()
	b.state = state
	b.mu.Unlock()
	return state, nil
}

// update runs one update and draw for the frame. The host's frame clock schedules
// frames, so this never enters Ebitengine's pacing, and each native frame takes one
// input snapshot for its own window: a global fixed-step clock would let the first
// window consume every tick.
//
// present is false for a frame that is the same as the last one presented, which unpainted
// allows to be left out.
func (w *hostedWindow) update(graphics graphicsdriver.Graphics, s HostFrame, unpainted unpaintedFrame) (present bool, err error) {
	w.context.unpainted = unpainted
	return w.context.updateFrameImpl(graphics, 1, s.Width, s.Height, s.PixelWidth, s.PixelHeight, s.Scale, w.backend.UserInterface, true)
}

// submit flushes the frame. A capture reads the finished frame before it is presented.
func submitHostedFrame(graphics graphicsdriver.Graphics, capture *image.RGBA, present bool) error {
	if capture != nil {
		if err := atlas.FlushCommands(graphics, false); err != nil {
			return err
		}
		reader := graphics.(interface {
			ReadScreenPixels([]graphicsdriver.PixelsArgs) error
		})
		if err := reader.ReadScreenPixels([]graphicsdriver.PixelsArgs{{Pixels: capture.Pix, Region: capture.Bounds()}}); err != nil {
			return err
		}
	}
	return atlas.FlushCommands(graphics, present)
}

// unpaintedFor is what a frame with nothing to paint does, on a system whose windows keep
// the last picture presented to them.
func unpaintedFor(s HostFrame, capture *image.RGBA) unpaintedFrame {
	if s.Redraw || capture != nil {
		return unpaintedPresents
	}
	return unpaintedSkips
}

// captureImage sizes a capture of the window's next frame. It keeps any input
// drained while measuring the target.
func (w *hostedWindow) captureImage() (*image.RGBA, error) {
	s := w.backend.host.NextFrame()
	w.backend.queuedInput = append(w.backend.queuedInput, s.Input...)
	if s.PixelWidth <= 0 || s.PixelHeight <= 0 {
		return nil, fmt.Errorf("cannot capture an empty window")
	}
	return image.NewRGBA(image.Rect(0, 0, s.PixelWidth, s.PixelHeight)), nil
}

// close ends the window and reports whether the renderer ended with it. Only an error
// does that, once no window is left: the process-wide command queue cannot start again
// after one. Otherwise the device and what the windows share stay, for the remaining
// windows or for the next one to open.
func (w *hostedWindow) close(graphics graphicsdriver.Graphics) (ended bool) {
	w.backend.clearHostedTextInputSelectionOnMainThread()
	w.closed = true
	if w.context.offscreen != nil {
		w.context.offscreen.Deallocate()
	}
	if w.context.screen != nil {
		w.context.screen.Deallocate()
	}
	atlas.FlushDeferred() // or its images would wait for the next frame of another window
	delete(hostedWindows, w)
	w.closeErr = atlas.FlushCommands(graphics, false)
	for remaining := range hostedWindows {
		remaining.activate()
		return false
	}
	if err := graphicscommand.Terminate(graphics); err != nil {
		w.closeErr = err
	}
	w.backend.setRunningBackend(nil)
	return w.closeErr != nil
}

func (b *hostBackend) run(Game, *RunOptions) error {
	return fmt.Errorf("hosted backend requires a host entry point")
}
func (b *hostBackend) readInputState(out *InputState) {
	b.input.copyAndReset(out)
	b.inputUnread = false
}
func (b *hostBackend) updateInputStateForFrame(scale float64) error {
	b.mu.Lock()
	input := b.state.Input
	b.state.Input = nil
	b.mu.Unlock()
	for i := len(input) - 1; i >= 0; i-- {
		if input[i].Kind == "focus-lost" {
			b.queuedInput = nil
			b.inputUnread = false
			input = input[i:]
			break
		}
	}
	b.queuedInput = append(b.queuedInput, input...)
	b.consumeInput()
	x, y := b.context.clientPositionToLogicalPosition(b.cursorX, b.cursorY, scale)
	if !math.IsNaN(x) && !math.IsNaN(y) {
		b.input.CursorX, b.input.CursorY = x, y
	}
	return nil
}

// A snapshot records which keys went down or up and what text was typed, but not
// the order. End an update before a second non-modifier key press, before a key
// that has already changed state in this update, or before a key press or
// modifier that follows text, so keys stay in order and earlier text reaches
// the control that had focus when it was typed.
func (b *hostBackend) consumeInput() {
	if b.inputUnread {
		return
	}
	var keysTouched [KeyMax + 1]bool
	textSeen, keyPressed, consumed := false, false, 0
	for _, e := range b.queuedInput {
		action := e.Kind == "button"
		modifier := false
		plainKeyPress := false
		keyEdge := false
		if e.Kind == "key" && e.Key >= 0 && e.Key <= int(KeyMax) && b.keys[e.Key] != e.Down {
			keyEdge = true
			if keysTouched[e.Key] {
				break
			}
			if e.Down {
				key := Key(e.Key)
				modifier = isModifierKey(key)
				if !modifier {
					plainKeyPress = true
					action = b.keys[KeyControlLeft] || b.keys[KeyControlRight] || b.keys[KeyAltLeft] || b.keys[KeyAltRight] || b.keys[KeyMetaLeft] || b.keys[KeyMetaRight]
					switch key {
					case KeyArrowDown, KeyArrowLeft, KeyArrowRight, KeyArrowUp, KeyBackspace, KeyDelete, KeyHome, KeyEnd, KeyPageDown, KeyPageUp, KeyEnter, KeyNumpadEnter, KeyTab, KeyEscape, KeyInsert:
						action = true
					}
				}
			}
		}
		if keyPressed && plainKeyPress {
			break
		}
		if textSeen && (action || modifier || plainKeyPress) {
			break
		}
		b.applyInput(e)
		if keyEdge {
			keysTouched[e.Key] = true
			if plainKeyPress {
				keyPressed = true
			}
		}
		consumed++
		textSeen = textSeen || e.Kind == "text" || e.Kind == "composition"
		if action {
			break
		}
	}
	clear(b.queuedInput[:consumed])
	b.queuedInput = b.queuedInput[consumed:]
	b.inputUnread = consumed > 0
}
func (b *hostBackend) applyInput(e HostInput) {
	now := b.InputTime()
	switch e.Kind {
	case "pointer":
		b.cursorX, b.cursorY = e.X, e.Y
	case "button":
		if e.Key < 0 || e.Key > int(MouseButtonMax) {
			return
		}
		if b.buttons[e.Key] == e.Down {
			return
		}
		b.buttons[e.Key] = e.Down
		if e.Down {
			b.input.setMouseButtonPressed(MouseButton(e.Key), now)
		} else {
			b.input.setMouseButtonReleased(MouseButton(e.Key), now)
		}
	case "key":
		if e.Key < 0 || e.Key > int(KeyMax) {
			return
		}
		if b.keys[e.Key] == e.Down {
			return
		}
		b.keys[e.Key] = e.Down
		if e.Down {
			b.input.setKeyPressed(Key(e.Key), now)
		} else {
			b.input.setKeyReleased(Key(e.Key), now)
		}
	case "text":
		active := b.textInputActive != nil && b.textInputActive()
		if b.onCommit != nil {
			b.onCommit(e.Text)
		}
		if !active {
			for _, r := range e.Text {
				b.input.appendRune(r)
			}
		}
	case "composition":
		if b.onPreedit != nil {
			b.onPreedit(e.Text, e.SelectionStart, e.SelectionEnd)
		}
	case "scroll":
		hostscroll.Push(e.Scroll)
		x, y := e.Scroll.DeltaX, e.Scroll.DeltaY
		if e.Scroll.Precise {
			x /= 40
			y /= 40
		}
		b.input.WheelX += x
		b.input.WheelY += y
	case "focus-lost":
		b.clearHostedTextInputSelectionOnMainThread()
		for key := Key(0); key <= KeyMax; key++ {
			b.input.setKeyReleased(key, now)
			b.keys[key] = false
		}
		for button := MouseButton(0); button <= MouseButtonMax; button++ {
			b.input.setMouseButtonReleased(button, now)
			b.buttons[button] = false
		}
	}
}
func (b *hostBackend) snapshot() HostFrame {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.state
}
func (b *hostBackend) deviceScaleFactor() float64 { return b.snapshot().Scale }
func (b *hostBackend) outsideSize() (float64, float64) {
	s := b.snapshot()
	return s.Width, s.Height
}
func (b *hostBackend) IsFocused() bool        { return b.snapshot().Focused }
func (b *hostBackend) IsFullscreen() bool     { return b.snapshot().Fullscreen }
func (b *hostBackend) SetFullscreen(v bool)   { b.host.Command("fullscreen", boolInt(v), 0) }
func (b *hostBackend) CursorMode() CursorMode { return CursorModeVisible }
func (b *hostBackend) SetCursorMode(mode CursorMode) {
	b.host.Command("cursor-mode", int(mode), 0)
}
func (b *hostBackend) applyCursorShape()                       { b.host.SetCursorShape(int(b.cursorShape.Load())) }
func (b *hostBackend) updateIconIfNeeded() error               { return nil }
func (b *hostBackend) applyFPSMode()                           {}
func (b *hostBackend) ScheduleFrame()                          {}
func (b *hostBackend) Monitor() *Monitor                       { return b.monitor }
func (b *hostBackend) appendMonitors(ms []*Monitor) []*Monitor { return append(ms, b.monitor) }
func (b *hostBackend) RunOnMainThread(f func())                { b.host.Dispatch(f) }
func (b *hostBackend) KeyName(Key) string                      { return "" }
func (b *hostBackend) Window() backendWindow                   { return &hostWindow{backend: b} }
func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func (b *hostBackend) setHostedTextInputHandlers(preedit func(string, int, int), commit func(string), active func() bool) {
	b.onPreedit, b.onCommit, b.textInputActive = preedit, commit, active
	hostedTextInput.preedit, hostedTextInput.commit, hostedTextInput.active = preedit, commit, active
}
func (b *hostBackend) resetHostedTextInput() {
	b.clearHostedTextInputSelection()
	if host, ok := b.host.(interface{ ResetTextInput() }); ok {
		host.ResetTextInput()
	}
}
func (b *hostBackend) updateHostedTextInputCaret(x, y, width, height int) {
	if host, ok := b.host.(interface{ SetTextInputCaret(int, int, int, int) }); ok {
		host.SetTextInputCaret(x, y, width, height)
	}
}

type hostWindow struct {
	nullWindow
	backend *hostBackend
}

func (w *hostWindow) IsVisible() bool   { return w.backend.snapshot().Visible }
func (w *hostWindow) SetVisible(v bool) { w.backend.host.Command("visible", boolInt(v), 0) }
func (w *hostWindow) Size() (int, int) {
	s := w.backend.snapshot()
	return int(s.Width), int(s.Height)
}
func (w *hostWindow) SetSize(x, y int)     { w.backend.host.Command("size", x, y) }
func (w *hostWindow) Position() (int, int) { s := w.backend.snapshot(); return s.X, s.Y }
func (w *hostWindow) SetPosition(x, y int) { w.backend.host.Command("position", x, y) }
func (w *hostWindow) IsDecorated() bool    { return true }
func (w *hostWindow) IsMinimized() bool    { return w.backend.snapshot().Minimized }
func (w *hostWindow) IsMaximized() bool    { return w.backend.snapshot().Maximized }
func (w *hostWindow) Minimize()            { w.backend.host.Command("minimize", 0, 0) }
func (w *hostWindow) Maximize()            { w.backend.host.Command("maximize", 0, 0) }
func (w *hostWindow) Restore()             { w.backend.host.Command("restore", 0, 0) }
func (w *hostWindow) RequestAttention()    { w.backend.host.Command("attention", 0, 0) }
