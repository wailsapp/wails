package fluidui

type PointerPhase string

const (
	PointerPress   PointerPhase = "press"
	PointerMove    PointerPhase = "move"
	PointerRelease PointerPhase = "release"
	PointerCancel  PointerPhase = "cancel"
)

// PointerEvent carries input relative to the receiving widget's untransformed
// top-left corner. Bounds starts at (0,0); X/Y can lie outside it while captured.
// Target is the original hit widget, including when the event reaches a parent.
// Modifiers are supplied on press. Capture ends on release/cancel; tree removal
// remains silent, as documented by Replace and Remove.
type PointerEvent struct {
	Phase     PointerPhase
	Target    string
	X, Y      float64
	Bounds    Rect
	Modifiers Modifiers
}

func (w *Widget) acceptsInput() bool {
	return w.customInteractive() || !isDecoration(w.Kind) || w.pressable() || w.Draggable || w.OnPointer != nil || w.OnKey != nil ||
		w.Motion != nil && (w.Motion.Drag != nil || w.Motion.WhileHover.HasAny() || w.Motion.WhileTap.HasAny())
}

// pressableItem is an Item with a callback or an action. It is used as a button is,
// where a plain Item is only read.
func (w *Widget) pressableItem() bool {
	return w.Kind == ItemKind && (w.OnEvent != nil || w.hasAction)
}

// pressableContainer is a flex container, such as a Card or a Row, given OnClick or
// Do. An event handler alone does not make one: containers have them for other events.
func (w *Widget) pressableContainer() bool {
	return w.Kind == FlexKind && (w.hasClick || w.hasAction)
}

func (w *Widget) pressable() bool { return w.pressableItem() || w.pressableContainer() }

func (ui *UI) widgetPointer(target *Widget, phase PointerPhase, x, y float64, modifiers Modifiers) bool {
	if target == nil {
		return false
	}
	for w, depth := target, 0; w != nil && depth <= len(ui.widgets); w, depth = ui.byID[w.Parent], depth+1 {
		if (w.OnPointer == nil && w.custom == nil) || phase != PointerCancel && !ui.available(w) {
			continue
		}
		localX, localY := ui.inputPoint(w, x, y)
		bounds := ui.worldBounds(w)
		event := PointerEvent{Phase: phase, Target: target.ID, X: localX - bounds.X, Y: localY - bounds.Y, Bounds: Rect{W: bounds.W, H: bounds.H}, Modifiers: modifiers}
		if w.custom != nil {
			ui.customPointerEvent(w, event)
			return true
		}
		if w.OnPointer(event) {
			return true
		}
	}
	return false
}

func (ui *UI) movePointerHandler(x, y float64) bool {
	w := ui.byID[ui.captured]
	if w == nil {
		return false
	}
	if !ui.available(w) {
		ui.cancelPointerHandlers()
		return true
	}
	return ui.widgetPointer(w, PointerMove, x, y, Modifiers{})
}

func (ui *UI) cancelPointerHandlers() {
	w := ui.byID[ui.captured]
	ui.captured = ""
	// Resizing can cancel capture during layout. Callbacks may mutate a
	// previously measured subtree or synchronously request another layout.
	clear(ui.flexMeasureCache)
	defer clear(ui.flexMeasureCache)
	ui.widgetPointer(w, PointerCancel, ui.pointerX, ui.pointerY, Modifiers{})
}

func (ui *UI) widgetKey(key Key, modifiers Modifiers) bool {
	for w, depth := ui.byID[ui.focused], 0; w != nil && depth <= len(ui.widgets); w, depth = ui.byID[w.Parent], depth+1 {
		if ui.available(w) && w.custom != nil && ui.customEvent(w, CustomElementEvent{Kind: CustomKeyDown, Key: key, Modifiers: modifiers}) {
			return true
		}
		if ui.available(w) && w.OnKey != nil && w.OnKey(key, modifiers) {
			return true
		}
	}
	return false
}

func (ui *UI) widgetKeyUp(key Key, modifiers Modifiers) bool {
	for w, depth := ui.byID[ui.focused], 0; w != nil && depth <= len(ui.widgets); w, depth = ui.byID[w.Parent], depth+1 {
		if ui.available(w) && w.custom != nil && ui.customEvent(w, CustomElementEvent{Kind: CustomKeyUp, Key: key, Modifiers: modifiers}) {
			return true
		}
		if ui.available(w) && w.OnKeyUp != nil && w.OnKeyUp(key, modifiers) {
			return true
		}
	}
	return false
}
