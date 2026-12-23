package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/textinput"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type touchSyncState struct {
	drawnFrame             int
	displayedOnDemand      bool
	busy, closed, consumed bool
	closePending           bool
	drawnOwner             *fluidui.UI
	dispose                func()
	owner                  *fluidui.UI
	revision, inputEpoch   uint64
	width, height          int
	candidate              *fluidui.TouchActivation
}

func (g *Stage) noteTouchDisplay() {
	s := &g.touchSync
	if s.dispose == nil && !s.closed {
		s.dispose = gpu.SetTouchEnd(g.syncTouchEnd)
	}
	if s.drawnOwner == g.UI && s.drawnFrame == g.frames && g.frameValid && g.layoutReady && !g.resize.pending && g.layoutError == nil {
		s.owner, s.revision, s.width, s.height = g.UI, g.invalidations, g.Width, g.Height
		s.displayedOnDemand = g.OnDemand
	} else {
		s.owner = nil
	}
}
func (g *Stage) touchDisplayValid() bool {
	s := &g.touchSync
	return !s.closed && !s.busy && s.displayedOnDemand == g.OnDemand && (g.OnDemand || s.drawnFrame == g.frames) && s.owner != nil && s.owner == g.UI && s.revision == g.invalidations && s.width == g.Width && s.height == g.Height && g.frameValid && g.layoutReady && !g.resize.pending && g.layoutError == nil && s.inputEpoch == gpu.BrowserInputEpoch()
}
func (g *Stage) syncTouchEnd() {
	if gpu.PendingKeyboardEvents() {
		return
	}
	if !g.touchDisplayValid() {
		return
	}
	g.editCommands.mu.Lock()
	pending := len(g.editCommands.pending) > 0
	g.editCommands.mu.Unlock()
	if pending {
		return
	}
	if g.textInput != nil {
		c, ok := g.textInput.composer.(*textinput.Composer)
		if !ok || !c.IdleForActivation() {
			return
		}
	}
	if g.touch.active || g.touch.blocked {
		return
	}
	es := gpu.TakeFluidUICompleteTap(nil)
	if len(es) == 0 {
		return
	}
	s := &g.touchSync
	s.busy = true
	defer g.leaveTouchOperation()
	owner := g.UI
	candidate := owner.CaptureTouchActivation(es[0].X, es[0].Y)
	g.touch.activation = candidate
	defer func() { g.touch.activation = nil }()
	revision := g.invalidations
	// Invalidate before callbacks; use the pre-dispatch revision to detect explicit callback invalidation.
	g.Invalidate()
	expected := revision + 1
	accepted := false
	for i, e := range es {
		g.touch.dispatchEvents(owner, []gpu.TouchEvent{e}, gpu.IsFocused())
		if i == 0 {
			accepted = candidate.Captured()
		}
	}
	s.consumed = true
	if s.closed || !accepted || owner != g.UI || g.invalidations != expected || !candidate.Valid() || !gpu.TouchGestureValid(es[0].Gesture) {
		return
	}
	s.candidate = candidate
	defer func() { s.candidate = nil }()
	if g.textInput == nil {
		g.textInput = newNativeTextInput(g)
	}
	g.textInput.touchGesture = es[0].Gesture

	if c, ok := g.textInput.composer.(*textinput.Composer); ok {
		if err := c.PrepareForActivation(); err != nil {
			g.layoutError = err
		}
	}
}

func (g *Stage) leaveTouchOperation() {
	g.touchSync.busy = false
	if g.touchSync.closePending {
		g.touchSync.closePending = false
		g.Close()
	}
}

func (g *Stage) invalidateTouchAtUpdate() {
	if !g.OnDemand {
		g.touchSync.owner = nil
	}
}
