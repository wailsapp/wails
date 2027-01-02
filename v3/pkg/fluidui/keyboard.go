package fluidui

import (
	"math"
	"sort"
)

type Key string

const (
	KeyTab            Key = "tab"
	KeyEnter          Key = "enter"
	KeySpace          Key = "space"
	KeyLeft           Key = "left"
	KeyRight          Key = "right"
	KeyUp             Key = "up"
	KeyDown           Key = "down"
	KeyHome           Key = "home"
	KeyEnd            Key = "end"
	KeyBackspace      Key = "backspace"
	KeyDelete         Key = "delete"
	KeyInsert         Key = "insert"
	KeyEscape         Key = "escape"
	KeyContextMenu    Key = "context-menu"
	KeyF1             Key = "f1"
	KeyF2             Key = "f2"
	KeyF3             Key = "f3"
	KeyF4             Key = "f4"
	KeyF5             Key = "f5"
	KeyF6             Key = "f6"
	KeyF7             Key = "f7"
	KeyF8             Key = "f8"
	KeyF9             Key = "f9"
	KeyF10            Key = "f10"
	KeyF11            Key = "f11"
	KeyF12            Key = "f12"
	KeyPageUp         Key = "page-up"
	KeyPageDown       Key = "page-down"
	KeyNumpad0        Key = "numpad-0"
	KeyNumpad1        Key = "numpad-1"
	KeyNumpad2        Key = "numpad-2"
	KeyNumpad3        Key = "numpad-3"
	KeyNumpad4        Key = "numpad-4"
	KeyNumpad5        Key = "numpad-5"
	KeyNumpad6        Key = "numpad-6"
	KeyNumpad7        Key = "numpad-7"
	KeyNumpad8        Key = "numpad-8"
	KeyNumpad9        Key = "numpad-9"
	KeyNumpadDecimal  Key = "numpad-decimal"
	KeyNumpadDivide   Key = "numpad-divide"
	KeyNumpadMultiply Key = "numpad-multiply"
	KeyNumpadSubtract Key = "numpad-subtract"
	KeyNumpadAdd      Key = "numpad-add"
	KeyNumpadEnter    Key = "numpad-enter"
	KeyNumpadEqual    Key = "numpad-equal"
	KeyMinus          Key = "minus"
	KeyEqual          Key = "equal"
	Key0              Key = "0"
	KeyA              Key = "a"
	KeyB              Key = "b"
	KeyC              Key = "c"
	KeyD              Key = "d"
	KeyE              Key = "e"
	KeyF              Key = "f"
	KeyG              Key = "g"
	KeyH              Key = "h"
	KeyI              Key = "i"
	KeyJ              Key = "j"
	KeyK              Key = "k"
	KeyL              Key = "l"
	KeyM              Key = "m"
	KeyN              Key = "n"
	KeyO              Key = "o"
	KeyP              Key = "p"
	KeyQ              Key = "q"
	KeyR              Key = "r"
	KeyS              Key = "s"
	KeyT              Key = "t"
	KeyU              Key = "u"
	KeyV              Key = "v"
	KeyW              Key = "w"
	KeyX              Key = "x"
	KeyY              Key = "y"
	KeyZ              Key = "z"
	Key1              Key = "1"
	Key2              Key = "2"
	Key3              Key = "3"
	Key4              Key = "4"
	Key5              Key = "5"
	Key6              Key = "6"
	Key7              Key = "7"
	Key8              Key = "8"
	Key9              Key = "9"
	KeyComma          Key = ","
	KeyPeriod         Key = "."
	KeySlash          Key = "/"
)

// Modifiers carries the keyboard state alongside a logical key. Control and
// Meta both activate clipboard and editing shortcuts; Alt enables word motion.
type Modifiers struct {
	Shift, Control, Alt, Meta bool
}

// typing reports whether a key is text going into the focused field, which a shortcut
// on that key must leave alone.
func (ui *UI) typing(key Key, modifiers Modifiers) bool {
	if modifiers.Control || modifiers.Alt || modifiers.Meta {
		return false
	}
	return isTextEditor(ui.byID[ui.focused]) && (len(key) == 1 || key == KeySpace)
}

// KeyDown preserves the original Shift-only input API.
func (ui *UI) KeyDown(key Key, shift bool) {
	_ = ui.KeyDownWithModifiers(key, Modifiers{Shift: shift})
}

// KeyUp is the Shift-only form of KeyUpWithModifiers.
func (ui *UI) KeyUp(key Key, shift bool) bool {
	return ui.KeyUpWithModifiers(key, Modifiers{Shift: shift})
}

// KeyUpWithModifiers dispatches a key release to the focused widget and its
// ancestors. Return true from Widget.OnKeyUp to consume the event. Hosts call
// it once per release; key repeats do not produce releases.
func (ui *UI) KeyUpWithModifiers(key Key, modifiers Modifiers) bool {
	if ui.OnKeyUp != nil {
		ui.OnKeyUp(key, modifiers)
	}
	if ui.widgetKeyUp(key, modifiers) {
		ui.focusVisible = true
		return true
	}
	return false
}

// KeyDownWithModifiers dispatches a key and reports clipboard shortcut failures.
// Clipboard errors also emit ClipboardError with the error as Event.Value.
func (ui *UI) KeyDownWithModifiers(key Key, modifiers Modifiers) error {
	_, err := ui.keyDownWithModifiers(key, modifiers)
	return err
}

func (ui *UI) keyDownWithModifiers(key Key, modifiers Modifiers) (bool, error) {
	if ui.elementPick != nil && key == KeyEscape {
		ui.CancelElementPick()
		return false, nil
	}
	shift := modifiers.Shift
	if ui.componentKey(key, modifiers) {
		return false, nil
	}
	if ui.contextMenuKey(key, modifiers) {
		return false, nil
	}
	if ui.selectMenu != nil {
		ui.selectKey(key)
		return false, nil
	}
	if ui.dragKey(key, shift) {
		return false, nil
	}
	if ui.resizableKey(key, shift) {
		return false, nil
	}
	if ui.numberDrag != nil && key == KeyEscape {
		ui.numberDrag.cancelDrag()
		return false, nil
	}
	if handled, err := ui.hoverCardKey(key, modifiers); handled {
		return false, err
	}
	if ui.comboboxKey(ui.byID[ui.focused], key, modifiers) {
		return false, nil
	}
	if ui.overlayKey(key) {
		return false, nil
	}
	if ui.widgetKey(key, modifiers) {
		ui.focusVisible = true
		return true, nil
	}
	if ui.OnKey != nil && ui.drag == nil && ui.resizableDrag == nil && ui.carouselDrag == nil && ui.OnKey(key, modifiers) {
		return true, nil
	}
	if ui.hostKeys != nil && ui.drag == nil && ui.resizableDrag == nil && ui.carouselDrag == nil && !ui.typing(key, modifiers) && !ui.editKeyForFocus(key, modifiers) && ui.hostKeys(key, modifiers) {
		return true, nil
	}
	if key == KeyTab {
		ui.tab(shift)
		return false, nil
	}
	w := ui.byID[ui.focused]
	if w == nil || !ui.available(w) {
		return false, nil
	}
	ui.focusVisible = true
	if w.Kind == ChartKind && ui.chartKey(w, key) {
		return false, nil
	}
	if w.Kind == honeycombKind && ui.honeycombKey(w, key) {
		return false, nil
	}
	if w.Kind == ForceGraphKind && ui.graphKey(w, key, modifiers) {
		return false, nil
	}
	if w.Kind == ScrollAreaKind {
		ui.scrollKey(w, key, shift)
		return false, nil
	}
	if w.Kind == SelectKind || w.Kind == DropdownKind {
		ui.closedSelectKey(w, key)
		return false, nil
	}
	if ui.commandKey(w, key, modifiers) {
		return false, nil
	}
	if handled, err := ui.inputOTPKey(w, key, modifiers); handled {
		if err != nil {
			ui.emit(w, ClipboardError, err)
		}
		return false, err
	}
	if isTextEditor(w) {
		err := ui.editKey(w, key, modifiers)
		if err != nil {
			ui.emit(w, ClipboardError, err)
		}
		return false, err
	}
	if w.Kind == CalendarKind {
		ui.calendarKey(w, key, modifiers.Shift)
		return false, nil
	}
	if w.Kind == SliderKind {
		ui.sliderKey(w, key)
		return false, nil
	}
	if (w.Kind == RadioKind || w.Kind == TabKind || w.Kind == AccordionKind || w.Kind == ToggleGroupKind) && ui.groupKey(w, key) {
		return false, nil
	}
	if w.Kind == RadioKind && key == KeyEnter {
		return false, nil
	}
	if ui.carouselKey(key) {
		return false, nil
	}
	// Focus can outlast what made a widget a control, as when an Item loses its
	// callback. What takes no input is not clicked.
	if (key == KeyEnter || key == KeySpace) && w.acceptsInput() {
		ui.dismissTooltip(w)
		ui.activate(w)
	}

	return false, nil
}

func (ui *UI) tab(reverse bool) {
	order := ui.focusOrder()
	scope := ui.focusedPopover()
	if scope == nil {
		scope = ui.focusedDatePickerPopup()
	}
	count := len(order)
	if count == 0 {
		return
	}
	index := -1
	for i, w := range order {
		if w.ID == ui.focused {
			index = i
			break
		}
	}
	dir := 1
	if reverse {
		dir = -1
		if index == -1 {
			index = 0
		}
	}
	for step := 1; step <= count; step++ {
		i := (index + step*dir + count*2) % count
		if ui.tabStop(order[i]) && (scope == nil || ui.descendant(order[i], scope.ID)) {
			ui.setFocus(order[i], true)
			return
		}
	}
	ui.setFocus(scope, true)
}

func lineBounds(text []rune, cursor int) (start, end int) {
	start, end = cursor, cursor
	for start > 0 && text[start-1] != '\n' {
		start--
	}
	for end < len(text) && text[end] != '\n' {
		end++
	}
	return start, end
}

func moveVertical(w *Widget, text []rune, key Key) {
	start, end := lineBounds(text, w.cursor)
	b := textBoundariesFor(w)
	if w.preferredColumn < 0 {
		w.preferredColumn = sort.SearchInts(b.stops, b.snap(w.cursor, false)) - sort.SearchInts(b.stops, start)
	}
	if key == KeyUp {
		if start == 0 {
			return
		}
		start, end = lineBounds(text, start-1)
	} else {
		if end == len(text) {
			return
		}
		start, end = lineBounds(text, end+1)
	}
	column := sort.SearchInts(b.stops, start) + w.preferredColumn
	last := sort.SearchInts(b.stops, b.snap(end, false))
	w.cursor = b.stops[min(column, last)]
}

func (ui *UI) setSlider(w *Widget, value float64) {
	value = clamp(w.Min+math.Round((value-w.Min)/w.Step)*w.Step, w.Min, w.Max)
	if value != w.Value {
		w.Value = value
		ui.emit(w, Change, value)
	}
}

func (ui *UI) sliderKey(w *Widget, key Key) {
	value := w.Value
	if math.IsNaN(value) {
		value = w.Min
	}
	switch key {
	case KeyLeft, KeyDown:
		value -= w.Step
	case KeyRight, KeyUp:
		value += w.Step
	case KeyHome:
		value = w.Min
	case KeyEnd:
		value = w.Max
	default:
		return
	}
	ui.setSlider(w, value)
	ui.emit(w, Commit, w.Value)
}
