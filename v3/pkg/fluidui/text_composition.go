package fluidui

import (
	"math"
	"unicode/utf8"
)

// TextComposition is uncommitted text and its IME selection, in rune offsets.
// CompositionChange carries this value; an empty value clears the preview.
type TextComposition struct {
	Text                         string
	SelectionStart, SelectionEnd int
}

// TextInputContext supplies the surrounding committed text and the displayed
// caret in window logical coordinates. The original selection is excluded.
type TextInputContext struct {
	Before, After string
	CaretBounds   Rect
}

// TextInputCommit replaces a session's original selection and surrounding text.
// Normally Before/After are the original context. An IME may replace parts of
// them for reconversion or spelling corrections. The caret follows Text.
type TextInputCommit struct {
	Before, Text, After string
}

// TextInputSession binds an IME to a particular field, value and selection.
// Use it only on the UI goroutine. Stale sessions cannot change another field.
type TextInputSession struct {
	ui          *UI
	widget      *Widget
	kind        Kind
	base        textEditSnapshot
	composition TextComposition
	display     *Widget
	composed    bool
	custom      TextCompositionSession
}

// BeginTextInput starts a host input session for the focused text field.
// It returns nil when no eligible field is available. Preedit never changes
// Widget.Text, emits Change, or adds undo entries; Commit applies one edit.
func (ui *UI) BeginTextInput() *TextInputSession {
	ui.textInput.Cancel()
	w := ui.byID[ui.focused]
	if w == nil || (!isTextEditor(w) && w.TextInputSource == nil) || !ui.available(w) || ui.selectMenu != nil {
		return nil
	}
	s := &TextInputSession{ui: ui, widget: w, kind: w.Kind, base: editSnapshot(w)}
	if w.TextInputSource != nil {
		s.custom = w.TextInputSource.BeginComposition()
		if s.custom == nil {
			return nil
		}
	}
	ui.textInput = s
	return s
}

// Valid reports whether this session still owns its original editing target.
func (s *TextInputSession) Valid() bool {
	return s != nil && s.ui.textInput == s && s.matchesTarget()
}

func (s *TextInputSession) matchesTarget() bool {
	if s.custom != nil {
		return s.ui.byID[s.widget.ID] == s.widget && s.ui.focused == s.widget.ID && s.ui.selectMenu == nil && s.ui.available(s.widget) && s.custom.Valid()
	}
	return s.ui.byID[s.widget.ID] == s.widget &&
		s.ui.focused == s.widget.ID && s.ui.selectMenu == nil && s.ui.available(s.widget) &&
		s.widget.Kind == s.kind && editSnapshot(s.widget) == s.base
}

// Context returns current caret geometry and the session's surrounding text.
// Geometry may change during preedit, scrolling or layout without ending input.
func (s *TextInputSession) Context() (TextInputContext, bool) {
	if !s.Valid() {
		return TextInputContext{}, false
	}
	if s.custom != nil {
		return s.custom.Context()
	}
	value := []rune(s.base.text)
	start, end := min(s.base.anchor, s.base.caret), max(s.base.anchor, s.base.caret)
	w := *s.ui.textDisplay(s.widget)
	w.Bounds = s.ui.worldBounds(s.widget)
	if w.Kind == InputOTPKind {
		slots := inputOTPSlots(&w, w.Bounds)
		bounds := slots[min(w.cursor, len(slots)-1)].Inset(6)
		return TextInputContext{Before: string(value[:start]), After: string(value[end:]), CaretBounds: transformedBounds(bounds, s.ui.widgetMatrix(s.widget, nil))}, true
	}
	p := s.ui.textPresentationFor(&w)
	return TextInputContext{Before: string(value[:start]), After: string(value[end:]), CaretBounds: transformedBounds(textCaretBounds(&w, p), s.ui.widgetMatrix(s.widget, nil))}, true
}

// Update displays a composition and returns whether the visible preedit changed.
// Selection offsets are clamped. Invalid UTF-8 and stale updates are ignored.
func (s *TextInputSession) Update(value TextComposition) bool {
	if !s.Valid() || !utf8.ValidString(value.Text) {
		return false
	}
	if s.custom != nil {
		return s.custom.Update(value)
	}
	input := []rune(value.Text)
	start, end := min(max(value.SelectionStart, 0), len(input)), min(max(value.SelectionEnd, 0), len(input))
	value.SelectionStart = utf8.RuneCountInString(normalizeInputText(s.widget, string(input[:start])))
	value.SelectionEnd = utf8.RuneCountInString(normalizeInputText(s.widget, string(input[:end])))
	value.Text = normalizeInputText(s.widget, value.Text)
	if value == s.composition {
		return false
	}
	if value.Text == "" && s.composed {
		s.Cancel()
		return true
	}
	s.composition = value
	if value.Text != "" {
		s.composed = true
		w := s.ui.textDisplay(s.widget)
		s.ui.textEditReveal(w)
	}
	s.ui.emit(s.widget, CompositionChange, value)
	return true
}

// Commit applies one undoable edit and ends the session. It returns false for
// stale sessions or invalid UTF-8; callbacks observe the final value and caret.
func (s *TextInputSession) Commit(value TextInputCommit) bool {
	if !s.Valid() || !utf8.ValidString(value.Before+value.Text+value.After) {
		return false
	}
	if s.custom != nil {
		s.ui.textInput = nil
		return s.custom.Commit(value)
	}
	before := normalizeInputText(s.widget, value.Before)
	text := normalizeInputText(s.widget, value.Text)
	after := normalizeInputText(s.widget, value.After)
	finalText := before + text + after
	caret := utf8.RuneCountInString(before + text)
	if s.widget.Kind == InputOTPKind {
		accepted, ok := inputOTPInsertion(s.widget, 0, utf8.RuneCountInString(s.widget.Text), []rune(finalText))
		if !ok {
			s.end()
			return false
		}
		finalText, caret = string(accepted), min(caret, len(accepted))
	}
	s.end()
	// Clearing preedit notifies applications, which may change the target.
	if !s.matchesTarget() || s.ui.textInput != nil {
		return false
	}
	// The context came from text older than the bound value: keep only what was typed.
	if s.ui.textBehind(s.widget) {
		s.ui.settleText(s.widget)
		s.ui.replaceSelection(s.widget, text)
		return true
	}
	s.ui.commitTextEdit(s.widget, finalText, caret)
	return true
}

// Cancel discards preedit. A selection replaced when composition began is
// deleted, as in browser inputs; Undo restores that selection and its text.
func (s *TextInputSession) Cancel() {
	if s != nil && s.custom != nil {
		s.custom.Cancel()
		s.end()
		return
	}
	valid := s.Valid()
	s.end()
	if valid && s.composed && s.base.anchor != s.base.caret && s.matchesTarget() && s.ui.textInput == nil {
		s.ui.replaceTextRange(s.widget, min(s.base.anchor, s.base.caret), max(s.base.anchor, s.base.caret), "")
	}
}

func (s *TextInputSession) end() {
	if s == nil || s.ui.textInput != s {
		return
	}
	s.ui.textInput = nil
	if s.custom != nil {
		s.custom.Cancel()
	}
	if s.composition != (TextComposition{}) {
		s.ui.emit(s.widget, CompositionChange, TextComposition{})
	}
}

func (ui *UI) cancelWidgetTextInput(w *Widget) {
	if ui.textInput != nil && ui.textInput.widget == w {
		// The caller is already applying a new edit or selection to the original
		// document. Clearing its preview must not first delete that selection.
		ui.textInput.end()
	}
}

func (ui *UI) textDisplay(w *Widget) *Widget {
	s := ui.textInput
	if s == nil || s.widget.ID != w.ID || s.composition.Text == "" || !s.Valid() {
		return w
	}
	if s.display == nil {
		s.display = new(Widget)
	}
	p, b := s.display.textPresentation, s.display.textBoundaries
	*s.display = *w
	s.display.textPresentation, s.display.textBoundaries = p, b
	runes := []rune(s.base.text)
	start, end := min(s.base.anchor, s.base.caret), max(s.base.anchor, s.base.caret)
	s.display.Text = string(runes[:start]) + s.composition.Text + string(runes[end:])
	s.display.selectionAnchor = start + s.composition.SelectionStart
	s.display.cursor = start + s.composition.SelectionEnd
	return s.display
}

func textCaretBounds(w *Widget, p *textPresentation) Rect {
	row := p.rowAt(w.cursor)
	x := w.Bounds.X + p.insets.Left + p.rows[row].x(w.cursor) - p.scrollX
	y, height := w.Bounds.Y+9, w.Bounds.H-18
	if w.Kind == TextareaKind {
		y, height = w.Bounds.Y+p.insets.Top+(p.lineHeight-p.effectiveFontSize()-2)/2+float64(row)*p.lineHeight-p.scrollY, p.effectiveFontSize()+2
	} else if p.borderless {
		height = p.effectiveFontSize() + 2
		y = p.inputLineY(w.Bounds) + (w.Bounds.H-height)/2
	}
	return Rect{x, y, 1, max(1, height)}
}

func (ui *UI) drawCompositionLine(r *Renderer, w *Widget, p *textPresentation, row textRow, line Rect) {
	start, end, ok := ui.compositionRange(w)
	if !ok {
		return
	}
	left, right := max(start, row.start), min(end, row.end)
	if left >= right {
		return
	}
	y := line.Y + (line.H+p.fontSize*r.TextScale())/2 + 1
	r.Fill(Rect{line.X + row.x(left), math.Min(y, w.Bounds.Y+w.Bounds.H-2), max(1, row.x(right)-row.x(left)), 1}, 0, r.Theme.Foreground)
}

func (ui *UI) compositionRange(w *Widget) (start, end int, ok bool) {
	if ui.hostEdits(w) {
		if start, end, ok = ui.hostMarked.marked(w); ok {
			return start, end, start < end
		}
	}
	s := ui.textInput
	if s == nil || s.widget.ID != w.ID || s.composition.Text == "" || !s.Valid() {
		return 0, 0, false
	}
	start = min(s.base.anchor, s.base.caret)
	return start, start + utf8.RuneCountInString(s.composition.Text), true
}

func (ui *UI) drawInputOTPComposition(r *Renderer, w *Widget, slots []Rect) {
	start, end, ok := ui.compositionRange(w)
	if !ok {
		return
	}
	for _, box := range slots[min(start, len(slots)):min(end, len(slots))] {
		r.Fill(Rect{box.X + 6, box.Y + box.H - 5, box.W - 12, 1}, 0, r.Theme.Foreground)
	}
}
