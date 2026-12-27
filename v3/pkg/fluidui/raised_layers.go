package fluidui

import "fmt"

// Raised layers. A widget that is not an overlay, such as an
// application's in-window panel or popover window, normally paints with the
// tree, so a dialog or sheet open over the tree covers it and blocks it.
// RaiseLayer puts it on the overlay stack instead, above every overlay open
// now: it paints and takes presses there, in its place in the tree (its
// ancestors' transforms and scroll clips still apply), and the modals below
// it in the stack no longer block it, so a window opened from a dialog sits
// above that dialog and can be used. Dialogs, sheets and popovers opened
// after it go above it again.
//
// A raised layer is not an overlay: Escape and a press outside it don't
// close it, and the overlay below it keeps them, except that a press on the
// layer or on something inside it goes to it, and Escape goes to the
// application's OnKey while the layer is on top, so its owner closes it.
// Whoever raises a layer lowers it again (LowerLayer); removing it does too.

// RaiseLayer lifts widget id onto the overlay stack, above every overlay
// open now. Raising a layer that is raised already brings it to the top,
// with the overlays opened from inside it still above it.
func (ui *UI) RaiseLayer(id string) error {
	w := ui.byID[id]
	if w == nil {
		return fmt.Errorf("unknown widget %q", id)
	}
	if isOverlay(w) {
		return fmt.Errorf("%q is an overlay: OpenOverlay stacks it", id)
	}
	if ui.raised == nil {
		ui.raised = map[string]bool{}
	}
	if !ui.RaisedLayer(id) {
		ui.raised[id] = true
		ui.overlays = append(ui.overlays, id)
		return nil
	}
	var others, moved []string
	above := false
	for _, other := range ui.overlays {
		switch {
		case other == id:
			above = true
			moved = append([]string{id}, moved...)
		case above && ui.descendant(ui.byID[other], id):
			moved = append(moved, other)
		default:
			others = append(others, other)
		}
	}
	ui.overlays = append(others, moved...)
	return nil
}

// LowerLayer puts a raised widget back with the tree. It does nothing to a
// widget that isn't raised.
func (ui *UI) LowerLayer(id string) {
	if !ui.raised[id] {
		return
	}
	delete(ui.raised, id)
	stack := ui.overlays[:0]
	for _, other := range ui.overlays {
		if other != id {
			stack = append(stack, other)
		}
	}
	ui.overlays = stack
}

// RaisedLayer reports whether widget id is raised.
func (ui *UI) RaisedLayer(id string) bool {
	if !ui.raised[id] {
		return false
	}
	for _, other := range ui.overlays {
		if other == id {
			return true
		}
	}
	return false
}

// OverlayStack lists the overlay stack from the bottom up: the dialogs,
// sheets and popovers open now and the raised layers, each where it was
// stacked.
func (ui *UI) OverlayStack() []string { return append([]string(nil), ui.overlays...) }

// stacked reports whether w paints and takes input from the overlay stack
// rather than with the tree: an overlay, or a raised layer.
func (ui *UI) stacked(w *Widget) bool {
	return isOverlay(w) || len(ui.raised) > 0 && ui.raised[w.ID] && ui.RaisedLayer(w.ID)
}

// modalAllows reports whether the top modal leaves w available: w is inside
// it, or inside a layer raised above it.
func (ui *UI) modalAllows(w *Widget, modal *Widget) bool {
	if ui.descendant(w, modal.ID) {
		return true
	}
	if len(ui.raised) == 0 {
		return false
	}
	above := false
	for _, id := range ui.overlays {
		if id == modal.ID {
			above = true
		} else if above && ui.raised[id] && ui.descendant(w, id) {
			return true
		}
	}
	return false
}

// raisedTakesPress reports whether a press at x, y lands inside a layer
// raised above overlay below, so it goes there rather than to below's
// outside-press handling.
func (ui *UI) raisedTakesPress(below *Widget, x, y float64) bool {
	if len(ui.raised) == 0 {
		return false
	}
	target := ui.hit(x, y)
	if target == nil {
		return false
	}
	above := false
	for _, id := range ui.overlays {
		if id == below.ID {
			above = true
		} else if above && ui.raised[id] && ui.descendant(target, id) {
			return true
		}
	}
	return false
}

// raisedOnTop reports whether the topmost shown entry of the stack is a
// raised layer, whose owner takes Escape.
func (ui *UI) raisedOnTop() bool {
	if len(ui.raised) == 0 {
		return false
	}
	for i := len(ui.overlays) - 1; i >= 0; i-- {
		if w := ui.byID[ui.overlays[i]]; ui.visible(w) {
			return ui.raised[w.ID]
		}
	}
	return false
}

// drawRaisedLayer paints raised layer w from the overlay stack where the tree
// would have painted it: inside its ancestors' transforms and scroll clips.
func (ui *UI) drawRaisedLayer(r *Renderer, w *Widget) {
	draw := func() { ui.composeScreenWidget(r, ui.byID[w.Parent], func() { ui.drawNode(r, w) }) }
	if clip, ok := ui.raisedClip(w); ok {
		r.clip(clip, 0, draw)
		return
	}
	draw()
}

// raisedClip is the screen area w's scrolling ancestors show, if any.
func (ui *UI) raisedClip(w *Widget) (Rect, bool) {
	var clip Rect
	clipped := false
	for p, depth := ui.byID[w.Parent], 0; p != nil && depth < len(ui.widgets); p, depth = ui.byID[p.Parent], depth+1 {
		if isOverlay(p) {
			break
		}
		if p.Kind != ScrollAreaKind {
			continue
		}
		view := transformedBounds(ui.scrollViewport(p), ui.widgetMatrix(p, nil))
		if !clipped {
			clip, clipped = view, true
			continue
		}
		x0, y0 := max(clip.X, view.X), max(clip.Y, view.Y)
		x1, y1 := min(clip.X+clip.W, view.X+view.W), min(clip.Y+clip.H, view.Y+view.H)
		clip = Rect{x0, y0, max(0, x1-x0), max(0, y1-y0)}
	}
	return clip, clipped
}
