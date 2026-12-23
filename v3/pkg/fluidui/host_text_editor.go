package fluidui

import (
	"math"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

// A platform with text controls of its own, such as iOS, edits a field through
// these: the platform shows the caret, the selection and what moves them, and the
// toolkit keeps the text. They run on the UI goroutine.

// SetHostTextEditing says that the host edits text fields with the platform's own
// controls. The focused field then draws no caret or selection.
func (ui *UI) SetHostTextEditing(_ uihost.Key, on bool) { ui.hostTextEditing = on }

// HostEditsText reports whether the host edits what has focus.
func (ui *UI) HostEditsText(_ uihost.Key) bool { return ui.hostEditor() != nil }

// hostEditor is the focused field if the host edits it.
func (ui *UI) hostEditor() *Widget {
	if !ui.hostTextEditing || ui.selectMenu != nil {
		return nil
	}
	w := ui.byID[ui.focused]
	if w == nil || w.Kind != InputKind && w.Kind != TextareaKind || w.TextInputSource != nil || w.noCaret || !ui.available(w) {
		return nil
	}
	return w
}

// hostEdits reports whether the host edits w, or the copy of w that shows a
// composition, and so draws its caret and selection.
func (ui *UI) hostEdits(w *Widget) bool {
	editor := ui.hostEditor()
	return editor != nil && editor.ID == w.ID
}

// HostTextEditor is the focused field, if the host edits it.
func (ui *UI) HostTextEditor(_ uihost.Key) (uihost.TextEditor[Rect], bool) {
	w := ui.hostEditor()
	if w == nil {
		return uihost.TextEditor[Rect]{}, false
	}
	// A password's geometry is that of the marks it shows, one for each rune.
	text, shown := ui.textDisplay(w).Text, *ui.textRenderDisplay(w)
	shown.Bounds = ui.worldBounds(w)
	normalizeSelection(&shown)
	p, matrix := ui.textPresentationFor(&shown), ui.widgetMatrix(w, nil)
	e := uihost.TextEditor[Rect]{
		ID: uint64(w.accessibilityID), Text: text, Anchor: shown.selectionAnchor, Caret: shown.cursor,
		Bounds: ui.screenBounds(w), Multiline: w.Kind == TextareaKind, Password: w.Password, ReadOnly: w.ReadOnly,
	}
	e.Visible = intersectAccessibilityBounds(e.Bounds, ui.dragViewport(w))
	if start, end, ok := ui.compositionRange(w); ok {
		e.MarkedStart, e.MarkedEnd = start, end
	}
	first, last := 0, len(p.rows)
	if e.Multiline && p.lineHeight > 0 {
		first = max(0, min(last-1, int(p.scrollY/p.lineHeight)-hostRowsBeyond))
		last = min(last, int(math.Ceil((p.scrollY+p.contentHeight(w))/p.lineHeight))+hostRowsBeyond)
	}
	for index := first; index < last; index++ {
		e.Rows = append(e.Rows, hostTextRow(&shown, p, matrix, index))
	}
	return e, true
}

// hostRowsBeyond is how many rows past those that show a host is given, for a
// selection that is dragged past an edge.
const hostRowsBeyond = 4

func hostTextRow(w *Widget, p *textPresentation, matrix affine, index int) uihost.TextEditorRow {
	row := p.rows[index]
	left := w.Bounds.X + p.insets.Left - p.scrollX
	line := Rect{left, w.Bounds.Y + p.insets.Top + float64(index)*p.lineHeight - p.scrollY, 1, p.lineHeight}
	if isSingleLineEditor(w) {
		line.Y = p.inputLineY(w.Bounds) + (w.Bounds.H-p.lineHeight)/2
	}
	at := *w
	at.cursor = row.start
	keepRow, keepOffset := p.caretRow, p.caretOffset
	p.caretRow, p.caretOffset = index, row.start
	caret := transformedBounds(textCaretBounds(&at, p), matrix)
	p.caretRow, p.caretOffset = keepRow, keepOffset
	shown := transformedBounds(line, matrix)
	r := uihost.TextEditorRow{Start: row.start, End: row.end, Y: shown.Y, H: shown.H, CaretY: caret.Y, CaretH: caret.H}
	for offset := row.start; offset <= row.end; offset++ {
		box := transformedBounds(Rect{left + row.x(offset), line.Y, 1, line.H}, matrix)
		r.X = append(r.X, box.X)
	}
	return r
}

// hostEditing is the field id names, if the host still edits it.
func (ui *UI) hostEditing(id uint64) *Widget {
	if w := ui.hostEditor(); w != nil && uint64(w.accessibilityID) == id {
		return w
	}
	return nil
}

// HostReplaceText replaces a range of the field id's text, as one edit, and puts the
// caret after it. A composition is replaced with it. It reports whether the field
// took it.
func (ui *UI) HostReplaceText(_ uihost.Key, id uint64, start, end int, text string) bool {
	w := ui.hostEditing(id)
	if w == nil || w.ReadOnly || !utf8.ValidString(text) {
		return false
	}
	if s := ui.textInput; s != nil && s.widget == w && s.composition.Text != "" && s.Valid() {
		marked, markedEnd, _ := ui.compositionRange(w)
		if start == marked && end == markedEnd {
			context, _ := s.Context()
			return s.Commit(TextInputCommit{Before: context.Before, Text: text, After: context.After})
		}
		ui.HostCommitComposition(uihost.Key{}, id)
		if w = ui.hostEditing(id); w == nil {
			return false
		}
	}
	ui.settleText(w)
	length := utf8.RuneCountInString(w.Text)
	start = min(max(start, 0), length)
	end = min(max(end, start), length)
	ui.replaceTextRange(w, start, end, normalizeInputText(w, text))
	return true
}

// HostSelectText selects a range of the field id's text.
func (ui *UI) HostSelectText(_ uihost.Key, id uint64, anchor, caret int) bool {
	w := ui.hostEditing(id)
	return w != nil && ui.SetSelection(w.ID, anchor, caret) == nil
}

// HostComposeText shows text as the composition of the field id's selection, with
// its own selection in runes. Text that is empty ends the composition.
func (ui *UI) HostComposeText(_ uihost.Key, id uint64, text string, start, end int) bool {
	w := ui.hostEditing(id)
	if w == nil || w.ReadOnly {
		return false
	}
	s := ui.textInput
	if s == nil || s.widget != w || !s.Valid() {
		if text == "" {
			return false
		}
		if s = ui.BeginTextInput(); s == nil {
			return false
		}
	}
	return s.Update(TextComposition{Text: text, SelectionStart: start, SelectionEnd: end})
}

// HostCommitComposition keeps the field id's composition as text.
func (ui *UI) HostCommitComposition(_ uihost.Key, id uint64) bool {
	w, s := ui.hostEditing(id), ui.textInput
	if w == nil || s == nil || s.widget != w || s.composition.Text == "" || !s.Valid() {
		return false
	}
	context, _ := s.Context()
	return s.Commit(TextInputCommit{Before: context.Before, Text: s.composition.Text, After: context.After})
}

// HostMarkText says that a range of the field id's text, which is text already, is the
// input method's composition, and has it underlined. An empty range ends it.
func (ui *UI) HostMarkText(_ uihost.Key, id uint64, start, end int) bool {
	w := ui.hostEditing(id)
	if w == nil {
		return false
	}
	ui.hostMarked = hostMark{widget: w, start: start, end: end}
	return true
}

// hostMark is a composition that a host keeps as text.
type hostMark struct {
	widget     *Widget
	start, end int
}

// marked is the mark's range in w's text, if it has one.
func (m hostMark) marked(w *Widget) (start, end int, ok bool) {
	if m.widget == nil || m.widget.ID != w.ID || m.start >= m.end {
		return 0, 0, false
	}
	return m.start, min(m.end, utf8.RuneCountInString(w.Text)), true
}
