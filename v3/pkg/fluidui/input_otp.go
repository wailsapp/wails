package fluidui

import (
	"fmt"
	"image/color"
	"math"
	"regexp"
)

const (
	InputOTPKind    Kind = "input-otp"
	OTPDigits            = `^\d+$`
	OTPLetters           = `^[a-zA-Z]+$`
	OTPAlphanumeric      = `^[a-zA-Z0-9]+$`
	// Complete is emitted when an OTP changes from incomplete to full.
	Complete EventType = "complete"
)

// InputOTPOptions configures a single editable value displayed in fixed slots.
// MaxLength defaults to six rune slots. Groups partitions those slots; nil uses
// one group. Groups are separated by a minus, or just an 8px gap when hidden.
// Pattern uses Go regexp syntax and tests the entire proposed nonempty value;
// anchor custom expressions when a whole-value match is required. Empty values
// always remain valid. Nil/empty Pattern permits any characters.
// PasteTransformer runs before pattern validation, for example to remove a
// hyphen from a copied verification code. Input/clipboard/history methods use
// the OTP widget ID directly. Widget.Text is the value.
type InputOTPOptions struct {
	MaxLength        int
	Groups           []int
	HideSeparators   bool
	Pattern          string
	PasteTransformer func(string) string
	OnComplete       func(string)
	pattern          *regexp.Regexp
	pointerStart     int
	pointerAnchor    int
	pointerExtending bool
}

func inputOTPMax(w *Widget) int {
	if w.InputOTP == nil || w.InputOTP.MaxLength == 0 {
		return 6
	}
	return w.InputOTP.MaxLength
}

func inputOTPGroups(w *Widget) []int {
	if w.InputOTP == nil || len(w.InputOTP.Groups) == 0 {
		return []int{inputOTPMax(w)}
	}
	return w.InputOTP.Groups
}

func validateInputOTP(w *Widget) error {
	length := inputOTPMax(w)
	if length < 1 {
		return fmt.Errorf("input OTP MaxLength must be positive")
	}
	count := 0
	for _, group := range inputOTPGroups(w) {
		if group <= 0 {
			return fmt.Errorf("input OTP groups must contain positive slot counts")
		}
		count += group
	}
	if count != length {
		return fmt.Errorf("input OTP groups must sum to MaxLength")
	}
	if len([]rune(w.Text)) > length {
		return fmt.Errorf("input OTP value exceeds MaxLength")
	}
	if normalizeInputText(&Widget{Kind: InputKind}, w.Text) != w.Text {
		return fmt.Errorf("input OTP value must be a single line")
	}
	if w.InputOTP != nil && w.InputOTP.Pattern != "" {
		pattern, err := regexp.Compile(w.InputOTP.Pattern)
		if err != nil {
			return fmt.Errorf("invalid input OTP pattern: %w", err)
		}
		if w.Text != "" && !pattern.MatchString(w.Text) {
			return fmt.Errorf("input OTP value does not match its pattern")
		}
	}
	return nil
}

// ValidInputOTP reports whether a widget could hold value with these options.
func ValidInputOTP(value string, options *InputOTPOptions) bool {
	return validateInputOTP(&Widget{Text: value, InputOTP: options}) == nil
}

func initInputOTP(w *Widget) {
	if w.InputOTP == nil {
		w.InputOTP = &InputOTPOptions{}
	}
	w.InputOTP.MaxLength = inputOTPMax(w)
	if w.InputOTP.Pattern != "" {
		w.InputOTP.pattern = regexp.MustCompile(w.InputOTP.Pattern)
	}
	w.InputOTP.Groups = append([]int(nil), inputOTPGroups(w)...)
}

func inputOTPSize(w *Widget) (float64, float64) {
	gap := 40.
	if w.InputOTP != nil && w.InputOTP.HideSeparators {
		gap = 8
	}
	return float64(inputOTPMax(w))*36 + float64(len(inputOTPGroups(w))-1)*gap, 36
}

// SetInputOTPValue replaces a controlled OTP value after validation. It resets
// edit history and emits Change, followed by Complete for a newly full value.
func (ui *UI) SetInputOTPValue(id, value string) error {
	w := ui.byID[id]
	if w == nil || w.Kind != InputOTPKind {
		return fmt.Errorf("unknown input OTP %q", id)
	}
	copy := *w
	copy.Text = value
	if err := validateInputOTP(&copy); err != nil {
		return err
	}
	if value == w.Text {
		return nil
	}
	old := w.Text
	w.Text, w.cursor, w.selectionAnchor = value, len([]rune(value)), len([]rune(value))
	w.editHistory = nil
	if ui.focused == id {
		ui.inputOTPFocus(w)
	}
	ui.emit(w, Change, value)
	ui.inputOTPComplete(w, old, value)
	return nil
}

func (ui *UI) inputOTPComplete(w *Widget, old, value string) {
	if w.Kind != InputOTPKind || w.Text != value || old == value || len([]rune(old)) >= inputOTPMax(w) || len([]rune(value)) != inputOTPMax(w) {
		return
	}
	ui.emit(w, Complete, value)
	if w.Text == value && w.InputOTP.OnComplete != nil {
		w.InputOTP.OnComplete(value)
	}
}

// inputOTPInsertion applies the native input's insertion capacity before its
// onChange pattern check. Invalid typing leaves both value and selection intact.
func inputOTPInsertion(w *Widget, start, end int, added []rune) ([]rune, bool) {
	old := []rune(w.Text)
	capacity := max(0, inputOTPMax(w)-len(old)+(end-start))
	added = added[:min(len(added), capacity)]
	next := append(append(append([]rune{}, old[:start]...), added...), old[end:]...)
	return added, len(next) == 0 || w.InputOTP.pattern == nil || w.InputOTP.pattern.MatchString(string(next))
}

func (ui *UI) inputOTPPaste(w *Widget, text string) (bool, error) {
	if w.Kind != InputOTPKind || w.InputOTP.PasteTransformer == nil {
		return false, nil
	}
	saved := editSnapshot(w)
	text = w.InputOTP.PasteTransformer(text)
	if !ui.available(w) || saved != editSnapshot(w) {
		return true, ErrClipboardChanged
	}
	text = normalizeInputText(w, text)
	start, end := selectionBounds(w)
	old := []rune(w.Text)
	next := append(append(append([]rune{}, old[:start]...), []rune(text)...), old[end:]...)
	next = next[:min(len(next), inputOTPMax(w))]
	value := string(next)
	if value != "" && w.InputOTP.pattern != nil && !w.InputOTP.pattern.MatchString(value) {
		return true, nil
	}
	ui.replaceTextRange(w, 0, len(old), value)
	if w.Text == value && ui.focused == w.ID && ui.available(w) {
		ui.inputOTPFocus(w)
	}
	return true, nil
}

func (ui *UI) inputOTPFocus(w *Widget) {
	if w == nil || w.Kind != InputOTPKind {
		return
	}
	length := len([]rune(w.Text))
	w.selectionAnchor = min(length, inputOTPMax(w)-1)
	w.cursor = length
}

func inputOTPSelectCaret(w *Widget, backward bool) {
	normalizeSelection(w)
	if w.cursor != w.selectionAnchor {
		return
	}
	length := len([]rune(w.Text))
	if length == 0 || w.cursor == length && length < inputOTPMax(w) {
		return
	}
	start := w.cursor
	if backward || start == inputOTPMax(w) {
		start--
	}
	start = max(0, min(start, length-1))
	if backward {
		w.selectionAnchor, w.cursor = start+1, start
	} else {
		w.selectionAnchor, w.cursor = start, start+1
	}
}

func (ui *UI) inputOTPKey(w *Widget, key Key, mods Modifiers) (bool, error) {
	if w == nil || w.Kind != InputOTPKind {
		return false, nil
	}
	before := editSnapshot(w)
	err := ui.editKey(w, key, mods)
	if err != nil {
		return true, err
	}
	if ui.focused != w.ID || !ui.available(w) {
		return true, nil
	}
	if key == KeyLeft || key == KeyRight || key == KeyHome || key == KeyEnd || key == KeyUp || key == KeyDown {
		backward := key == KeyLeft && w.cursor <= before.caret
		inputOTPSelectCaret(w, backward)
	}
	return true, nil
}

func inputOTPSlots(w *Widget, b Rect) []Rect {
	result := make([]Rect, 0, inputOTPMax(w))
	x := b.X
	for group, count := range inputOTPGroups(w) {
		if group > 0 {
			x += 8
			if !w.InputOTP.HideSeparators {
				x += 32
			}
		}
		for range count {
			result = append(result, Rect{x, b.Y, 36, 36})
			x += 36
		}
	}
	return result
}

func (ui *UI) inputOTPSlotAt(w *Widget, x, y float64) int {
	x, _ = ui.inputPoint(w, x, y)
	slots := inputOTPSlots(w, ui.worldBounds(w))
	for index, b := range slots {
		if x < b.X+b.W {
			return min(index, len([]rune(w.Text)))
		}
	}
	return min(inputOTPMax(w)-1, len([]rune(w.Text)))
}

func (ui *UI) inputOTPPointerDown(w *Widget, x, y float64, extend bool) bool {
	if !ui.available(w) {
		return false
	}
	index := ui.inputOTPSlotAt(w, x, y)
	c := w.InputOTP
	c.pointerStart, c.pointerAnchor, c.pointerExtending = index, w.selectionAnchor, extend
	ui.textSelecting = w.ID
	ui.inputOTPPointerMove(w, x, y)
	return true
}

func (ui *UI) inputOTPPointerMove(w *Widget, x, y float64) bool {
	if !ui.available(w) {
		ui.textSelecting = ""
		return false
	}
	index, length := ui.inputOTPSlotAt(w, x, y), len([]rune(w.Text))
	c := w.InputOTP
	if c.pointerExtending {
		w.selectionAnchor = c.pointerAnchor
		w.cursor = index
		if index >= c.pointerAnchor {
			w.cursor = min(index+1, length)
		}
	} else if index < c.pointerStart {
		w.selectionAnchor, w.cursor = min(c.pointerStart+1, length), index
	} else {
		w.selectionAnchor, w.cursor = c.pointerStart, min(index+1, length)
	}
	return true
}

func (ui *UI) drawInputOTP(r *Renderer, w *Widget, s State) {
	slots := inputOTPSlots(w, w.Bounds)
	value := []rune(w.Text)
	start, end := selectionBounds(w)
	active := func(index int) bool {
		return ui.focused == w.ID && !s.Disabled && (start == end && index == start || index >= start && index < end)
	}
	draw := func() {
		for _, focused := range []bool{false, true} {
			index := 0
			for _, count := range inputOTPGroups(w) {
				for slot := range count {
					if active(index) == focused {
						char := ""
						if index < len(value) {
							char = string(value[index])
						}
						ui.drawInputOTPSlot(r, slots[index], char, slot == 0, slot == count-1, focused, s.Invalid)
					}
					index++
				}
			}
		}
		ui.drawInputOTPComposition(r, w, slots)
		if !w.InputOTP.HideSeparators {
			index := 0
			for group, count := range inputOTPGroups(w) {
				index += count
				if group < len(inputOTPGroups(w))-1 {
					b := slots[index-1]
					r.svgLine(b.X+b.W+8, b.Y+6, 24, [][2]float64{{5, 12}, {19, 12}}, r.Theme.Foreground)
				}
			}
		}
	}
	if opacity := s.DisabledOpacity(.5); opacity < 1 {
		width, height := inputOTPSize(w)
		r.clip(Rect{w.Bounds.X - 5, w.Bounds.Y - 5, width + 10, height + 10}, 0, func() { r.WithOpacity(opacity, draw) })
	} else {
		draw()
	}
}

func (ui *UI) drawInputOTPSlot(r *Renderer, b Rect, char string, first, last, active, invalid bool) {
	border := r.Theme.Input
	if active {
		border = r.Theme.Ring
	}
	if invalid {
		border = r.Theme.Destructive
	}
	var bg color.Color = color.NRGBA{}
	if r.Theme.Dark {
		bg = alpha(r.Theme.Input, .3)
	}
	shape := controlShape{SquareTopLeft: !first, SquareBottomLeft: !first, SquareTopRight: !last, SquareBottomRight: !last, NoLeftBorder: !first}
	if !ui.skinPart(r, &PartPaint{Kind: PartOTPSlot, Bounds: b, Label: char, First: first, Last: last, State: State{Focused: active, Invalid: invalid}}) {
		r.controlShapeFocus(b, r.Theme.Corner(RadiusMD), State{Focused: active, Invalid: invalid}, alpha(r.Theme.Ring, .5), shape, func() {
			r.shadowXsShape(b, r.Theme.Corner(RadiusMD), false, shape)
			r.boxShape(b, r.Theme.Corner(RadiusMD), bg, border, shape)
		})
	}
	text := Rect{b.X, b.Y + 1, b.W - 1, b.H - 2}
	if first {
		text.X++
		text.W--
	}
	if char != "" {
		r.Text(text, char, 14, 400, r.Theme.Foreground, true)
	} else if active && (ui.ReducedMotion || ui.AnimationTime == 0 || math.Mod(ui.AnimationTime, 1) < .5) {
		r.Fill(Rect{text.X + (text.W-1)/2, b.Y + 10, 1, 16}, 0, r.Theme.Foreground)
	}
}
