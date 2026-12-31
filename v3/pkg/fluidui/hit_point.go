package fluidui

// HitPoint is a point a press on widget id lands on, in the coordinates of
// Inspect's Bounds: the centre of the widget's bounds as it is drawn now.
// Tools that press a widget by its ID, such as automation's input target,
// press there, so a widget that has moved since it was inspected is still
// pressed where it is.
func (ui *UI) HitPoint(id string) (x, y float64, ok bool) {
	w := ui.byID[id]
	if w == nil {
		return 0, 0, false
	}
	p := ui.hitPoint(w)
	return p.X, p.Y, true
}

func (ui *UI) hitPoint(w *Widget) Point {
	b := ui.screenBounds(w)
	return Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
}
