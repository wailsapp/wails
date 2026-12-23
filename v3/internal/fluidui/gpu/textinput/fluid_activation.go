package textinput

import "github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hostinput"

func configureDeferredActivation(target Target, valid func() bool) func() {
	if b, ok := theTextInput.backend().(interface {
		configureDeferredActivation(Target, func() bool) func()
	}); ok {
		return b.configureDeferredActivation(target, valid)
	}
	return nil
}

// IdleForActivation reports whether starting an editor would reorder pending
// text/commands or interrupt an existing composition. It is UI-thread only.
func (c *Composer) IdleForActivation() bool {
	e := &theTextInput.events
	if hostinput.Pending() || c.s != nil || e.getActiveSession() != nil {
		return false
	}
	if b, ok := theTextInput.backend().(interface{ composingForActivation() bool }); ok && b.composingForActivation() {
		return false
	}
	e.m.Lock()
	defer e.m.Unlock()
	return e.ch == nil && len(e.queuedStates) == 0
}
