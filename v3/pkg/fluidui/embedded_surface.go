package fluidui

// SurfacePointer describes local coordinates inside an embedded surface.
// Phase is move, down, up, leave or cancel. Down indicates left-button capture.
type SurfacePointer struct {
	Phase string
	X, Y  float64
	Down  bool
}

// EmbeddedSurfaceProps connects a foreign renderer to retained native layout,
// clipping, focus and input. Callbacks run on the UI goroutine. Tab/Escape may
// return false from Key to continue native focus navigation and cancellation.
type EmbeddedSurfaceProps struct {
	// Update advances embedded content and reports whether it needs repainting.
	Update func() bool
	// UpdateAt is Update told the UI's clock (UI.AnimationTime, seconds; 0 when the host keeps
	// none), for content that moves with time. It runs before Update.
	UpdateAt func(seconds float64) bool
	Paint    func(*Renderer, Rect)
	Pointer  func(SurfacePointer)
	Key      func(Key, Modifiers) bool
	Text     func(string, Modifiers)
	Wheel    func(x, y, dx, dy float64) bool
	// Scroll is Wheel told whether the input is exact (a touchpad following the fingers, which
	// a surface should follow directly, as it should when UI.ReducedMotion is set) or a wheel's
	// steps (which it may ease). It is used instead of Wheel when set.
	Scroll  func(x, y, dx, dy float64, precise bool) bool
	Focus   func(bool)
	Removed func()
}

// NewEmbeddedSurface creates a focusable host without introducing a dependency
// on its document or graphics engine into the native component library.
func NewEmbeddedSurface(p EmbeddedSurfaceProps) Element {
	return idNewEmbeddedSurface(placeholderID(), p)
}

// idNewEmbeddedSurface is NewEmbeddedSurface with the ID it is given.
func idNewEmbeddedSurface(id string, p EmbeddedSurfaceProps) Element {
	e := idButton(id, "")
	s := &embeddedSurface{props: p}
	e.Widget.PaintControl = func(r *Renderer, w *Widget, _ ControlState) bool {
		if p.Paint != nil {
			p.Paint(r, w.Bounds)
		}
		return true
	}
	e.Widget.OnEvent = func(e Event) {
		if p.Focus != nil && (e.Type == Focus || e.Type == Blur) {
			p.Focus(e.Type == Focus)
		}
	}
	e.Widget.component = &componentHooks{clip: true, surface: true, state: s, pointer: s.pointer,
		key: func(u *UI, w *Widget, key Key, mods Modifiers) bool {
			if u.focused == w.ID && u.drag == nil && u.selectMenu == nil && p.Key != nil && p.Key(key, mods) {
				u.repaint.surfaceHits++
				return true
			}
			return false
		},
		text: func(u *UI, _ *Widget, text string, mods Modifiers) {
			if p.Text != nil {
				p.Text(text, mods)
				u.repaint.surfaceHits++
			}
		},
		wheel: func(u *UI, w *Widget, x, y, dx, dy float64) bool {
			b := u.worldBounds(w)
			if p.Scroll != nil && p.Scroll(x-b.X, y-b.Y, dx, dy, u.wheelPrecise || u.ReducedMotion) || p.Scroll == nil && p.Wheel != nil && p.Wheel(x-b.X, y-b.Y, dx, dy) {
				u.repaint.surfaceHits++
				return true
			}
			return false
		},
		step: s.step,
		removed: func(*UI, *Widget) {
			if p.Removed != nil {
				p.Removed()
			}
		},
	}
	return e
}

type embeddedSurface struct {
	props            EmbeddedSurfaceProps
	pressed, hovered bool
}

func (s *embeddedSurface) send(u *UI, phase string, x, y float64) {
	if s.props.Pointer != nil {
		u.scrollHeard = true
		s.props.Pointer(SurfacePointer{phase, x, y, s.pressed})
	}
}

func (s *embeddedSurface) pointer(u *UI, w *Widget, phase pointerPhase, x, y float64) bool {
	if u.drag != nil || u.selectMenu != nil {
		return false
	}
	inside := u.hit(x, y) == w
	if !inside && u.captured != w.ID {
		if s.hovered {
			s.hovered = false
			s.send(u, "leave", 0, 0)
		}
		return false
	}
	b := u.worldBounds(w)
	s.hovered = inside
	name := "move"
	if phase == pointerDown {
		u.setFocus(w, false)
		u.captured, s.pressed, name = w.ID, true, "down"
	} else if phase == pointerUp {
		u.captured, s.pressed, name = "", false, "up"
	}
	s.send(u, name, x-b.X, y-b.Y)
	u.repaint.surfaceHits++
	return true
}

func (s *embeddedSurface) step(u *UI, w *Widget) bool {
	changed := false
	if s.props.UpdateAt != nil {
		changed = s.props.UpdateAt(u.AnimationTime)
	}
	if s.props.Update != nil && s.props.Update() {
		changed = true
	}
	u.repaint.stepSurface = changed
	if s.pressed && u.captured != w.ID {
		s.pressed = false
		s.send(u, "cancel", 0, 0)
		u.repaint.stepSurface = false
		return true
	}
	// Another embedded control can consume the move before this one sees it.
	if s.hovered && !s.pressed && u.hasPointer && u.hit(u.pointerX, u.pointerY) != w {
		s.hovered = false
		s.send(u, "leave", 0, 0)
		u.repaint.stepSurface = false
		return true
	}
	return changed
}
