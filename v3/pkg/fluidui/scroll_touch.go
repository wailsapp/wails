package fluidui

import "math"

type scrollTouch struct {
	startX, startY, x, y float64
	eligible, scrolling  bool
	// pending is a press that waits for the finger to lift, on a text field the host
	// edits: a finger that drags over one scrolls, as on the platform's own.
	pending bool
	field   *Widget // the field, for a press that waits
}

// touchSlop is how far a finger moves, in logical pixels, before it drags.
const touchSlop = 6

// TouchDown starts a single-finger interaction. Taps use ordinary pointer
// behaviour; after six logical pixels, a drag over a scroll area becomes a precise
// scroll gesture. Editors, sliders, existing drags and carousels retain capture.
func (ui *UI) TouchDown(x, y float64) {
	if !finite(x) || !finite(y) {
		return
	}
	ui.CancelPointer()
	if w := ui.hit(x, y); ui.hostTextEditing && w != nil && (w.Kind == InputKind || w.Kind == TextareaKind) && w.TextInputSource == nil && !w.noCaret && ui.available(w) && ui.selectMenu == nil {
		ui.scrollTouch = &scrollTouch{startX: x, startY: y, x: x, y: y, eligible: true, pending: true, field: w}
		return
	}
	ui.fingerPressing = true
	ui.PointerDown(x, y)
	ui.fingerPressing = false
	eligible := ui.textSelecting == "" && ui.drag == nil && ui.carouselDrag == nil && ui.resizableDrag == nil && ui.scrollDrag == nil && !ui.resizing
	if w := ui.byID[ui.captured]; w != nil && (w.Kind == SliderKind || w.Kind == InputKind || w.Kind == TextareaKind || w.Kind == TimePickerKind) {
		eligible = false
	}
	ui.scrollTouch = &scrollTouch{startX: x, startY: y, x: x, y: y, eligible: eligible}
}

func (ui *UI) TouchMove(x, y float64) {
	t := ui.scrollTouch
	if t == nil || !finite(x) || !finite(y) {
		return
	}
	dx, dy := t.x-x, t.y-y
	if !t.scrolling && t.eligible && math.Hypot(x-t.startX, y-t.startY) > touchSlop {
		in := ScrollInput{X: t.startX, Y: t.startY, DeltaX: t.startX - x, DeltaY: t.startY - y, Precise: true}
		if ui.scrollTarget(in) != nil || ui.textScrollsBy(t.field, in) {
			ui.CancelPointer()
			ui.scrollTouch = t
			t.scrolling = true
			ui.HandleScroll(ScrollInput{X: t.startX, Y: t.startY, Phase: ScrollBegin, Precise: true})
			dx, dy = in.DeltaX, in.DeltaY
		}
	}
	if t.scrolling {
		ui.HandleScroll(ScrollInput{X: x, Y: y, DeltaX: dx, DeltaY: dy, Phase: ScrollUpdate, Precise: true})
	} else if !t.pending {
		ui.PointerMove(x, y)
	}
	t.x, t.y = x, y
}

// TouchUp ends the gesture and may emit Refresh. Interrupted/multiple touches
// must use CancelPointer instead, which never refreshes or activates a tap.
func (ui *UI) TouchUp(x, y float64) {
	t := ui.scrollTouch
	if t == nil {
		return
	}
	ui.TouchMove(x, y)
	ui.scrollTouch = nil
	if t.scrolling {
		ui.HandleScroll(ScrollInput{X: x, Y: y, Phase: ScrollEnd, Precise: true})
	} else if t.pending {
		if math.Hypot(x-t.startX, y-t.startY) <= touchSlop {
			ui.PointerDown(x, y)
			ui.PointerUp(x, y)
		}
	} else {
		ui.fingerLifting = true
		ui.PointerUp(x, y)
		ui.fingerLifting = false
	}
}

// textScrollsBy reports whether a text field with more text than shows moves with in.
func (ui *UI) textScrollsBy(w *Widget, in ScrollInput) bool {
	if w == nil || w.Kind != TextareaKind || ui.byID[w.ID] != w || !ui.available(w) {
		return false
	}
	p := ui.textPresentationFor(w)
	_, dy := ui.inputVector(w, in.DeltaX, in.DeltaY)
	room := float64(len(p.rows))*p.lineHeight - p.contentHeight(w)
	return dy > 0 && p.scrollY < room || dy < 0 && p.scrollY > 0
}
