//go:build android || ios

package ui

import (
	"fmt"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/atlas"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicscommand"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hostscroll"
)

// hostedMobileGame draws into a view a mobile host owns. The host owns the view,
// the frame clock and the touches, and calls every method on the thread it draws
// on, so no render thread exists. A mobile application shows one window, so a
// process hosts one game at a time.
type hostedMobileGame struct {
	host     Host
	graphics graphicsdriver.Graphics
	context  *context
	touches  []TouchForInput
	buttons  [MouseButtonMax + 1]bool
	closed   bool
	closeErr error
}

var hostedMobile *hostedMobileGame

// startHostedMobile makes graphics the running game's driver.
func (u *UserInterface) startHostedMobile(game Game, host Host, graphics graphicsdriver.Graphics, library GraphicsLibrary) (*hostedMobileGame, error) {
	if hostedMobile != nil || u.isRunning() || !hostedStarted.CompareAndSwap(false, true) {
		return nil, fmt.Errorf("fluidui hosted renderer supports one game per process on mobile")
	}
	u.graphicsDriver = graphics
	u.setGraphicsLibrary(library)
	close(u.graphicsLibraryInitCh)
	u.context = newContext(game, hostTransparent(host))
	u.setRunning(true)
	g := &hostedMobileGame{host: host, graphics: graphics, context: u.context}
	hostedMobile = g
	// Keys a platform text editor takes instead of the view, such as Return and
	// Backspace on the software keyboard, reach the game through these on iOS.
	u.setHostedKeyDispatchers()
	return g, nil
}

// frame updates and presents the view once. displayInfo records what the host
// knows of its display, for the monitor APIs.
func (g *hostedMobileGame) frame(displayInfo func(HostFrame)) error {
	if g.closed {
		return fmt.Errorf("fluidui hosted renderer is closed")
	}
	u := theUI
	state := g.host.NextFrame()
	if state.Closed {
		return RegularTermination
	}
	if state.Scale <= 0 || math.IsNaN(state.Scale) || math.IsInf(state.Scale, 0) {
		state.Scale = 1
	}
	g.applyInput(u, state.Input, state.Scale)
	u.foreground.Store(state.Focused || state.Visible)
	u.userInterfaceImpl.outsideSize.Store(&pointF{x: state.Width, y: state.Height})
	u.userInterfaceImpl.surfaceSize.Store(&pointI{x: state.PixelWidth, y: state.PixelHeight})
	displayInfo(state)
	if !state.Visible || state.Minimized || state.PixelWidth <= 0 || state.PixelHeight <= 0 {
		return nil
	}
	if _, err := g.context.updateFrameImpl(g.graphics, 1, state.Width, state.Height, state.PixelWidth, state.PixelHeight, state.Scale, u, true); err != nil {
		return err
	}
	return atlas.FlushCommands(g.graphics, true)
}

// applyInput turns the host's events into the state the game reads. Touches and
// the pointer are in the game's device-independent pixels. A mouse, a trackpad
// or a stylus that hovers moves the pointer, and its buttons and wheel are a
// mouse's.
func (g *hostedMobileGame) applyInput(u *UserInterface, input []HostInput, scale float64) {
	for _, e := range input {
		switch e.Kind {
		case "touch":
			g.touch(TouchID(e.Key), e.Down, e.X, e.Y)
		case "pointer":
			x, y := g.context.clientPositionToLogicalPosition(e.X, e.Y, scale)
			if math.IsNaN(x) || math.IsNaN(y) {
				continue
			}
			u.mu.Lock()
			u.inputState.CursorX, u.inputState.CursorY = x, y
			u.mu.Unlock()
		case "button":
			if e.Key >= 0 && e.Key <= int(MouseButtonMax) {
				g.button(u, MouseButton(e.Key), e.Down)
			}
		case "scroll":
			hostscroll.Push(e.Scroll)
			x, y := e.Scroll.DeltaX, e.Scroll.DeltaY
			if e.Scroll.Precise {
				x /= 40
				y /= 40
			}
			u.mu.Lock()
			u.inputState.WheelX += x
			u.inputState.WheelY += y
			u.mu.Unlock()
		case "key":
			if e.Key >= 0 && e.Key <= int(KeyMax) {
				u.hostedKey(Key(e.Key), e.Down)
			}
		case "text":
			u.mu.Lock()
			u.inputState.Runes = append(u.inputState.Runes, []rune(e.Text)...)
			u.mu.Unlock()
		case "focus-lost":
			g.touches = g.touches[:0]
			for key := Key(0); key <= KeyMax; key++ {
				u.hostedKey(key, false)
			}
			for button := MouseButton(0); button <= MouseButtonMax; button++ {
				g.button(u, button, false)
			}
		}
	}
	u.mu.Lock()
	u.touches = append(u.touches[:0], g.touches...)
	u.mu.Unlock()
}

// button records a mouse button's change, ignoring one that changes nothing.
func (g *hostedMobileGame) button(u *UserInterface, button MouseButton, down bool) {
	if g.buttons[button] == down {
		return
	}
	g.buttons[button] = down
	u.mu.Lock()
	defer u.mu.Unlock()
	if down {
		u.inputState.MouseButtonPressedTimes[button] = u.InputTime()
	} else {
		u.inputState.MouseButtonReleasedTimes[button] = u.InputTime()
	}
}

func (g *hostedMobileGame) touch(id TouchID, down bool, x, y float64) {
	for i, t := range g.touches {
		if t.ID != id {
			continue
		}
		if !down {
			g.touches = append(g.touches[:i], g.touches[i+1:]...)
			return
		}
		g.touches[i].X, g.touches[i].Y = x, y
		return
	}
	if down {
		g.touches = append(g.touches, TouchForInput{ID: id, X: x, Y: y})
	}
}

// hostedKey records a key's change, ignoring one that changes nothing.
func (u *UserInterface) hostedKey(key Key, down bool) {
	if key < 0 || key > KeyMax {
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	pressed := u.inputState.KeyPressedTimes[key] > u.inputState.KeyReleasedTimes[key]
	if pressed == down {
		return
	}
	if down {
		u.inputState.KeyPressedTimes[key] = u.InputTime()
	} else {
		u.inputState.KeyReleasedTimes[key] = u.InputTime()
	}
}

// HostedKeyboardShift is how far the last frame was shifted to keep text out of what
// the software keyboard covers, in pixels. It runs on the thread frames are drawn on.
func (u *UserInterface) HostedKeyboardShift() float64 {
	if u.context == nil {
		return 0
	}
	return u.context.virtualKeyboardOffsetY
}

// close drains GPU work while the view still exists. It is idempotent. The
// renderer cannot start again in this process.
func (g *hostedMobileGame) close() error {
	if g.closed {
		return g.closeErr
	}
	g.closed = true
	if g.context.offscreen != nil {
		g.context.offscreen.Deallocate()
	}
	if g.context.screen != nil {
		g.context.screen.Deallocate()
	}
	g.closeErr = graphicscommand.Terminate(g.graphics)
	theUI.setRunning(false)
	theUI.clearHostedKeyDispatchers()
	hostedMobile = nil
	return g.closeErr
}
