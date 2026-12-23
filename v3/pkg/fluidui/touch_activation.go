package fluidui

// TouchActivation binds one browser gesture to its original displayed editor.
// It is used only on the UI actor and never owns a second hit-test tree.
type TouchActivation struct {
	invalid bool
	ui      *UI
	widget  *Widget
	matrix  affine
	bounds  Rect
	x, y    float64
}

func (ui *UI) CaptureTouchActivation(x, y float64) *TouchActivation {
	w := ui.hit(x, y)
	if w == nil || (!isTextEditor(w) && w.TextInputSource == nil) || ui.selectMenu != nil {
		return nil
	}
	return &TouchActivation{ui: ui, widget: w, matrix: ui.widgetMatrix(w, nil), bounds: ui.worldBounds(w), x: x, y: y}
}
func (a *TouchActivation) Valid() bool {
	return a != nil && !a.invalid && a.ui.byID[a.widget.ID] == a.widget && a.ui.focused == a.widget.ID && a.ui.hit(a.x, a.y) == a.widget && a.ui.widgetMatrix(a.widget, nil) == a.matrix && a.ui.worldBounds(a.widget) == a.bounds && a.ui.selectMenu == nil
}
func (a *TouchActivation) Captured() bool { return a.Valid() && a.ui.captured == a.widget.ID }

// DispatchDown uses ordinary pointer routing, allowing only the core focus
// reveal to advance the expected pose before application callbacks run.
func (a *TouchActivation) DispatchDown() {
	previous := a.ui.touchActivation
	a.ui.touchActivation = a
	defer func() { a.ui.touchActivation = previous }()
	a.ui.TouchDown(a.x, a.y)
}

// focusReveal is used only by scrollIntoView, never public ScrollTo.
func (a *TouchActivation) focusReveal(w *Widget) *TouchActivation {
	if a == nil || a.widget != w {
		return nil
	}
	if a.invalid || a.ui.byID[w.ID] != w || a.ui.worldBounds(w) != a.bounds || a.ui.widgetMatrix(w, nil) != a.matrix {
		a.invalid = true
		return nil
	}
	return a
}
func (a *TouchActivation) didFocusReveal() {
	// Follow the same original local point through the authorised core translation.
	// Ordinary pointer dispatch still receives the real event coordinates.
	x, y := a.matrix.inverse(a.x, a.y)
	x, y = x-a.bounds.X, y-a.bounds.Y
	a.bounds = a.ui.worldBounds(a.widget)
	a.matrix = a.ui.widgetMatrix(a.widget, nil)
	a.x, a.y = a.matrix.point(a.bounds.X+x, a.bounds.Y+y)
}
