package automation

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// DrawOverlay implements stage's optional presentation hook. Enable Visuals
// before attaching the session to show pointer, click and key feedback in both
// the app and its captures. Nil keeps pixel-accurate clean captures unchanged.
func (s *Session) DrawOverlay(r *fluidui.Renderer, app *fluidui.UI) {
	if s.Visuals != nil {
		s.Visuals.Draw(r, app.Viewport, app.AnimationTime, app.ReducedMotion)
	}
}

// showInput turns the input feedback on or off on the UI goroutine, where it is drawn.
// Turned on, the pointer appears where automation last left it.
func (s *Session) showInput(app *fluidui.UI, on bool) {
	if !on {
		s.Visuals = nil
		return
	}
	if s.Visuals == nil {
		s.Visuals = NewInputVisuals()
		if s.pointerKnown {
			s.Visuals.Observe(InputEvent{Type: "move", X: s.pointerX, Y: s.pointerY}, app.AnimationTime)
		}
	}
}

func (s *Session) stepVisuals(app *fluidui.UI) bool {
	return s.Visuals != nil && s.Visuals.Step(app.AnimationTime, app.ReducedMotion)
}
