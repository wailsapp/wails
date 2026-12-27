package fluidui

// Cursor is backend-independent pointer feedback. Adapters may substitute a
// move cursor for grab/grabbing when their native platform lacks hand cursors.
type Cursor uint8

const (
	CursorDefault Cursor = iota
	CursorText
	CursorPointer
	CursorGrab
	CursorGrabbing
	CursorEWResize
	CursorNSResize
	CursorNESWResize
	CursorNWSEResize
	CursorCrosshair
	CursorNotAllowed
)

// Cursor resolves the current pointer against live bounds, clipping, overlays,
// disabled state and capture. It does not advance animations or emit events.
func (ui *UI) Cursor() Cursor {
	if ui.elementPick != nil && ui.elementPickHit(ui.pointerX, ui.pointerY) != nil {
		return CursorCrosshair
	}
	if ui.drag != nil && ui.drag.active {
		// A drag that moves an edge is holding that edge, not carrying anything.
		if source := ui.byID[ui.drag.event.Source]; source != nil && source.dragResizes && source.CursorOverride != nil {
			return *source.CursorOverride
		}
		return CursorGrabbing
	}
	if ui.resizableDrag != nil {
		return ui.splitCursor(ui.byID[ui.resizableDrag.owner])
	}
	if ui.numberDrag != nil {
		return CursorEWResize
	}
	if ui.resizing {
		return CursorNWSEResize
	}
	if ui.textSelecting != "" {
		return CursorText
	}
	if !ui.hasPointer || !ui.pointerActive {
		return CursorDefault
	}
	if ui.selectMenu != nil {
		if ui.selectHit(ui.pointerX, ui.pointerY) >= 0 {
			return CursorPointer
		}
		return CursorDefault
	}
	order := ui.paintOrder()
	for i := len(order) - 1; i >= 0; i-- {
		w := order[i]
		// A linked label is a decoration for input purposes, yet it is clickable.
		if !w.acceptsInput() && w.CursorOverride == nil && w.labelFor == "" {
			continue
		}
		if !ui.visible(w) || !ui.pointVisible(w, ui.pointerX, ui.pointerY) || !ui.containsPoint(w, ui.pointerX, ui.pointerY) {
			continue
		}
		if !ui.available(w) {
			return CursorDefault
		}
		return ui.widgetCursor(w)
	}
	return CursorDefault
}

func (ui *UI) splitCursor(w *Widget) Cursor {
	if w != nil && w.Resizable != nil && w.Resizable.Vertical {
		return CursorNSResize
	}
	return CursorEWResize
}

func (ui *UI) widgetCursor(w *Widget) Cursor {
	if w.CursorOverride != nil {
		return *w.CursorOverride
	}
	if w.Kind == resizableHandleKind {
		return ui.splitCursor(ui.byID[w.Parent])
	}
	if w.Kind == TextareaKind && w.AllowResize && ui.inputGroupOwner(w) == nil {
		b := ui.worldBounds(w)
		x, y := ui.inputPoint(w, ui.pointerX, ui.pointerY)
		if x >= b.X+b.W-12 && y >= b.Y+b.H-12 {
			return CursorNWSEResize
		}
	}
	// A Textarea's scroll thumb is dragged, not typed in.
	if track, _, ok := ui.textScrollThumb(w); ok && ui.pointerX >= track.X+track.W-textThumbReach && w.Kind == TextareaKind {
		return CursorDefault
	}
	// Marked line numbers are buttons: a click adds or removes the line's mark.
	if line, on := ui.gutterLine(w, ui.pointerX, ui.pointerY); on && line > 0 {
		return CursorPointer
	}
	if w.Kind == InputKind || w.Kind == TextareaKind || w.Kind == InputOTPKind || w.Kind == TimePickerKind {
		return CursorText
	}
	if w.Draggable {
		return CursorGrab
	}
	if w.pressableItem() {
		return CursorPointer
	}
	switch w.Kind {
	case ButtonKind, CheckboxKind, SwitchKind, ToggleKind, RadioKind, TabKind,
		AccordionKind, SelectKind, DropdownKind, SliderKind, PaginationKind,
		ToggleGroupKind, dialogCloseKind, DatePickerKind, InputGroupButtonKind:
		return CursorPointer
	case LabelKind:
		if w.labelFor != "" {
			return CursorPointer
		}
	case BreadcrumbKind:
		if !w.Checked {
			return CursorPointer
		}
	case MapKind:
		return CursorGrab
	}
	return CursorDefault
}
