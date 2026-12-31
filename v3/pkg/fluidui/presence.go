package fluidui

import (
	"math"
	"slices"
)

func (ui *UI) presenceTransition(w *Widget) Transition {
	var timing Transition
	if ui.Motion != nil {
		timing = ui.Motion.Presence
	}
	if w.Presence != nil {
		timing = *w.Presence
	}
	if ui.ReducedMotion || validateTransition(&timing) != nil {
		return Transition{}
	}
	return timing
}

// Semantic visibility changes immediately; only painting survives dismissal.
// Starting before Open changes also supports open/close before the first Draw.
func (ui *UI) targetPresence(w *Widget, open bool) {
	timing := ui.presenceTransition(w)
	if timing.Duration == 0 && w.effects == nil {
		return
	}
	if w.effects == nil {
		w.effects = &widgetEffects{}
	}
	p := &w.effects.presence
	if !p.initialized {
		p.step(boolFloat(w.Open), ui.AnimationTime, Transition{})
	}
	p.step(boolFloat(open), ui.AnimationTime, timing)
	ui.exiting = slices.DeleteFunc(ui.exiting, func(id string) bool { return id == w.ID })
	if !open && p.value > 0 {
		ui.exiting = append(ui.exiting, w.ID)
	}
}

func (ui *UI) presenceAmount(w *Widget) float64 {
	if !isOverlay(w) {
		return 1
	}
	if w.effects != nil && w.effects.presence.initialized {
		return w.effects.presence.value
	}
	return boolFloat(w.Open)
}

func (ui *UI) stepPresence(w *Widget) bool {
	if !isOverlay(w) {
		return false
	}
	return w.effects.presence.step(boolFloat(w.Open && !w.Hidden), ui.AnimationTime, ui.presenceTransition(w))
}

func (ui *UI) cleanExits() {
	ui.exiting = slices.DeleteFunc(ui.exiting, func(id string) bool {
		w := ui.byID[id]
		return w == nil || w.Open || w.Hidden || ui.presenceAmount(w) <= 0
	})
}

func (ui *UI) paintVisible(w *Widget) bool {
	if ui.projectionHidden(w) {
		return false
	}
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		if w.Hidden || w.foldedOut() || ui.inactiveTabsContent(w) {
			return false
		}
		if ui.collapsedContent(w) && (w.effects == nil || w.effects.expansion.value <= 0) {
			return false
		}
		if isOverlay(w) && !w.Open && w.ID != ui.paintExit {
			return false
		}
		if w.Parent == "" {
			return true
		}
		w = ui.byID[w.Parent]
	}
	return false
}

func (ui *UI) drawExits(r *Renderer) {
	for _, id := range ui.exiting {
		w := ui.byID[id]
		if w == nil || w.Hidden || w.Open || ui.presenceAmount(w) <= 0 {
			continue
		}
		previous := ui.paintExit
		ui.paintExit = id
		ui.drawNode(r, w)
		ui.paintExit = previous
	}
}

// The final, collision-resolved position determines which direction a popup
// approaches from. The scale shares the same resolved anchor edge.
func (ui *UI) presenceOffset(w *Widget) (float64, float64) {
	if !isOverlay(w) || ui.presenceTransition(w).Duration == 0 {
		return 0, 0
	}
	amount := 1 - ui.presenceAmount(w)
	if amount == 0 {
		return 0, 0
	}
	if w.Kind == SheetKind {
		switch sheetSide(w) {
		case SheetLeft:
			return -16 * amount, 0
		case SheetRight:
			return 16 * amount, 0
		case SheetTop:
			return 0, -16 * amount
		default:
			return 0, 16 * amount
		}
	}
	if isModal(w) {
		return 0, 8 * amount
	}
	anchor := ui.presenceAnchor(w)
	if anchor == nil || anchor == w || ui.descendant(anchor, w.ID) {
		return 0, -6 * amount
	}
	box, trigger := ui.baseWorldBounds(w), ui.screenBounds(anchor)
	if box.Y >= trigger.Y+trigger.H {
		return 0, -6 * amount
	}
	if box.Y+box.H <= trigger.Y {
		return 0, 6 * amount
	}
	if box.X >= trigger.X+trigger.W {
		return -6 * amount, 0
	}
	return 6 * amount, 0
}

// Match the reference popover/dialog zoom from 95%, with the anchor-facing
// edge fixed. Combine the uniform presence scale before an explicit transform
// so painting, clips and inverse input use exactly the same matrix.
func (ui *UI) presenceTransform(w *Widget, t Transform) Transform {
	if !isOverlay(w) || w.Kind == SheetKind || ui.presenceTransition(w).Duration == 0 {
		return t
	}
	amount := 1 - ui.presenceAmount(w)
	if amount <= 0 {
		return t
	}
	ox, oy := ui.presenceOrigin(w)
	b := ui.worldBounds(w)
	sx, sy := t.scales()
	dx, dy := .05*amount*(ox-t.OriginX)*b.W, .05*amount*(oy-t.OriginY)*b.H
	s, c := math.Sincos(t.Rotation)
	t.X += c*sx*dx - s*sy*dy
	t.Y += s*sx*dx + c*sy*dy
	t.ScaleX, t.ScaleY = sx*(1-.05*amount), sy*(1-.05*amount)
	return t
}

func (ui *UI) presenceOrigin(w *Widget) (float64, float64) {
	if isModal(w) {
		return .5, .5
	}
	anchor := ui.presenceAnchor(w)
	if anchor == nil || anchor == w || ui.descendant(anchor, w.ID) {
		return .5, 0
	}
	box, trigger := ui.baseWorldBounds(w), ui.screenBounds(anchor)
	x := clamp((trigger.X+trigger.W/2-box.X)/max(box.W, 1), 0, 1)
	y := clamp((trigger.Y+trigger.H/2-box.Y)/max(box.H, 1), 0, 1)
	if box.Y >= trigger.Y+trigger.H {
		return x, 0
	}
	if box.Y+box.H <= trigger.Y {
		return x, 1
	}
	if box.X >= trigger.X+trigger.W {
		return 0, y
	}
	return 1, y
}

func (ui *UI) presenceAnchor(w *Widget) *Widget {
	if w.HoverCard != nil {
		return ui.byID[w.HoverCard.AnchorID]
	}
	if anchor := ui.byID[w.returnFocus]; anchor != nil {
		return anchor
	}
	for _, anchor := range ui.widgets {
		if anchor.Trigger == w.ID {
			return anchor
		}
	}
	return nil
}

func (ui *UI) effectBounds(w *Widget) Rect {
	if isModal(w) && ui.presentationTransform(w).identity() {
		return ui.Viewport
	}
	box := ui.widgetPaintBounds(w)
	for _, child := range ui.widgets {
		if child == w || isOverlay(child) || !ui.descendant(child, w.ID) || !ui.paintVisible(child) {
			continue
		}
		b := transformedBounds(ui.widgetPaintBounds(child), ui.widgetMatrix(child, w))
		x, y := min(box.X, b.X), min(box.Y, b.Y)
		box = Rect{x, y, max(box.X+box.W, b.X+b.W) - x, max(box.Y+box.H, b.Y+b.H) - y}
	}
	return box
}

func (ui *UI) widgetPaintBounds(w *Widget) Rect {
	box := ui.worldBounds(w)
	if w.Kind == AccordionKind {
		box.H += 64
	}
	// Built-in popup shadows fit comfortably within this support. Custom
	// surface shadows add their explicitly configured extent.
	pad := 48.0
	if w.Surface != nil {
		for _, s := range w.Surface.Shadows {
			pad = max(pad, max(math.Abs(s.X), math.Abs(s.Y))+max(0, s.Spread)+3*s.Blur)
		}
	}
	return box.Inset(-pad)
}
