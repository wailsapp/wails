package fluidui

// A Textarea taller in text than in room shows where it is scrolled to: a thumb along
// its right edge, as a scroll area's, which can be dragged, and a track a press jumps on.

const (
	textThumbWidth = 6.
	textThumbReach = 12. // how far in from the edge a press takes the thumb
	textThumbLeast = 24.
)

// textScrollThumb is the track and thumb of a Textarea that scrolls, in its world.
func (ui *UI) textScrollThumb(w *Widget) (track, thumb Rect, ok bool) {
	if w == nil || w.Kind != TextareaKind {
		return Rect{}, Rect{}, false
	}
	p := ui.textPresentationFor(w)
	view := p.contentHeight(w)
	total := float64(len(p.rows)) * p.lineHeight
	if total <= view+.5 || view <= 0 {
		return Rect{}, Rect{}, false
	}
	b := ui.worldBounds(w)
	track = Rect{b.X + b.W - textThumbWidth - 3, b.Y + 3, textThumbWidth, max(0, b.H-6)}
	length := max(textThumbLeast, track.H*view/total)
	travel := max(0, track.H-length)
	at := 0.
	if total > view {
		at = p.scrollY / (total - view) * travel
	}
	return track, Rect{track.X, track.Y + at, track.W, length}, true
}

// textThumbPress takes a press near a scrolling Textarea's right edge for its thumb:
// holding the thumb where it was taken, or moving it under the press on its track.
func (ui *UI) textThumbPress(w *Widget, x, y float64) bool {
	track, thumb, ok := ui.textScrollThumb(w)
	if !ok {
		return false
	}
	x, y = ui.inputPoint(w, x, y)
	if x < track.X+track.W-textThumbReach || x > track.X+track.W+3 {
		return false
	}
	grab := thumb.H / 2
	if y >= thumb.Y && y <= thumb.Y+thumb.H {
		grab = y - thumb.Y
	}
	ui.textThumb, ui.textThumbGrab, ui.textSelecting = w.ID, grab, w.ID
	ui.textThumbMove(w, y)
	return true
}

// textThumbMove scrolls a Textarea so that its thumb is under the pointer.
func (ui *UI) textThumbMove(w *Widget, y float64) {
	track, thumb, ok := ui.textScrollThumb(w)
	if !ok {
		return
	}
	p := ui.textPresentationFor(w)
	travel := track.H - thumb.H
	if travel <= 0 {
		return
	}
	share := clamp((y-ui.textThumbGrab-track.Y)/travel, 0, 1)
	p.scrollY = share * (float64(len(p.rows))*p.lineHeight - p.contentHeight(w))
	p.clampScroll(w)
}

func (ui *UI) drawTextScrollbar(r *Renderer, w *Widget) {
	_, thumb, ok := ui.textScrollThumb(w)
	if !ok {
		return
	}
	ink := alpha(r.Theme.MutedForeground, .35)
	if ui.textThumb == w.ID {
		ink = alpha(r.Theme.MutedForeground, .6)
	}
	r.Fill(thumb, thumb.W/2, ink)
}
