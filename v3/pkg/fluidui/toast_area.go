package fluidui

// A toaster's area. A toaster stacks its toasts in a corner of the
// window; SetArea gives it a part of the window instead, such as the panel
// whose work the toasts report on, so they don't cover the controls beside
// it. The area is read on every layout, so it follows the panel as it moves
// or is resized.

// SetArea stacks the toaster's toasts in a corner of the rectangle area
// returns, in the window's coordinates, instead of the window's. nil, or an
// empty rectangle, means the whole window.
func (t *Toaster) SetArea(area func() Rect) {
	if t == nil {
		return
	}
	t.area = area
}

// stackArea is the rectangle the toasts stack in.
func (t *Toaster) stackArea(ui *UI) Rect {
	if t.area != nil {
		if a := t.area(); a.W > 0 && a.H > 0 {
			return a
		}
	}
	return Rect{W: ui.Viewport.W, H: ui.Viewport.H}
}
