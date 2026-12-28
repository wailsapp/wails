package fluidui

import "image/color"

const dragSettleTime = .22 // seconds

// dragSettle is a drag's picture finding its way to where the widget is now: wherever
// it was dropped, or back where it came from. The widget comes up under it as it lands.
// It is only painted, so nothing waits for it, and the next drag ends it.
type dragSettle struct {
	layer, owner *Renderer
	target       string // the widget, looked up each frame: a drop can rebuild it
	from         Rect
	lift         float64 // how lifted the picture was
	progress     tween
	opacity      float64
	widget       *Widget  // the widget being faded
	original     *float64 // its own opacity
}

// beginDragSettle starts from where the picture was last shown. Reduced motion has the
// widget simply there.
func (ui *UI) beginDragSettle(d *dragSession, target string) {
	picture := &d.picture
	if ui.ReducedMotion || target == "" || d.keyboard || picture.shown.W <= 0 || !picture.layer.open() {
		return
	}
	ui.endDragSettle()
	s := &dragSettle{layer: picture.layer, owner: picture.owner, target: target, from: picture.shown, lift: picture.lift.value}
	s.progress.step(0, ui.AnimationTime, Transition{})
	ui.settle = s
}

func (ui *UI) endDragSettle() {
	s := ui.settle
	if s == nil {
		return
	}
	if s.widget != nil && s.widget.Opacity == &s.opacity {
		s.widget.Opacity = s.original
	}
	ui.settle = nil
}

// stepDragSettle moves it on, and keeps the widget faint until the picture has landed.
func (ui *UI) stepDragSettle() bool {
	s := ui.settle
	if s == nil {
		return false
	}
	w := ui.byID[s.target]
	if w == nil || ui.ReducedMotion {
		ui.endDragSettle()
		return true
	}
	s.progress.step(1, ui.AnimationTime, Transition{Duration: dragSettleTime, Easing: EaseOut})
	k := s.progress.value
	if k >= 1 {
		ui.endDragSettle()
		return true
	}
	s.opacity = dragPictureHeld + (1-dragPictureHeld)*max(0, (k-.5)/.5)
	if w.Opacity != &s.opacity {
		if s.widget != nil && s.widget != w && s.widget.Opacity == &s.opacity {
			s.widget.Opacity = s.original
		}
		s.widget, s.original = w, w.Opacity
		w.Opacity = &s.opacity
	}
	return true
}

// dragPictureHeld is how faint the widget is under a picture that has not landed.
const dragPictureHeld = .35

func (ui *UI) drawDragSettle(r *Renderer) {
	s := ui.settle
	if s == nil || s.owner != r || !s.layer.open() {
		return
	}
	w := ui.byID[s.target]
	if w == nil {
		return
	}
	k := s.progress.value
	to := ui.laidOutScreenBounds(w)
	b := Rect{
		X: s.from.X + (to.X-s.from.X)*k, Y: s.from.Y + (to.Y-s.from.Y)*k,
		W: s.from.W + (to.W-s.from.W)*k, H: s.from.H + (to.H-s.from.H)*k,
	}
	r.Shadow(b, r.Theme.Corner(RadiusMD), dragPictureBlur, color.NRGBA{A: uint8(dragPictureInk * s.lift * (1 - k))})
	opacity := dragPictureOpacity
	if k > .7 {
		opacity *= (1 - k) / .3
	}
	r.WithOpacity(opacity, func() { _ = r.drawLayer(b, s.layer, ImageFill, 0) })
}
