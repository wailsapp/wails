package fluidui

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// Clipboard is supplied by the host. The editing model never opens an operating
// system clipboard itself. Methods run synchronously on the UI goroutine. A host's
// ReadText may have to wait for another program, so read with UI.ReadClipboardText.
type Clipboard interface {
	ReadText() (string, error)
	WriteText(string) error
}

// AsyncClipboard is a Clipboard whose reads finish after the frame that asks for them,
// because the host cannot hear the owner's answer until that frame ends. ReadTextAsync
// returns at once. It calls done exactly once, from any goroutine, with the text or the
// reason there is none, and a read that gets no answer in time is such a reason.
type AsyncClipboard interface {
	Clipboard
	ReadTextAsync(done func(string, error))
}

var ErrClipboardUnavailable = errors.New("text clipboard is unavailable")

// ErrClipboardChanged guards against host callbacks changing the selected field
// while a clipboard request is in progress.
var ErrClipboardChanged = errors.New("text field changed during clipboard operation")

type textEditSnapshot struct {
	text          string
	anchor, caret int
}

type textEditHistory struct {
	text       string
	undo, redo []textEditSnapshot
}

const textUndoLimit = 256

func isSingleLineEditor(w *Widget) bool {
	return w != nil && (w.Kind == InputKind || w.Kind == TimePickerKind)
}

func isTextEditor(w *Widget) bool {
	return w != nil && (isSingleLineEditor(w) || w.Kind == TextareaKind || w.Kind == InputOTPKind)
}

func normalizeSelection(w *Widget) {
	length := len([]rune(w.Text))
	w.selectionAnchor = min(max(0, w.selectionAnchor), length)
	w.cursor = min(max(0, w.cursor), length)
}

func selectionBounds(w *Widget) (start, end int) {
	normalizeSelection(w)
	return min(w.selectionAnchor, w.cursor), max(w.selectionAnchor, w.cursor)
}

// Selection returns the anchor and active caret as rune offsets. A reverse
// selection has anchor > caret; both offsets are clamped to the current text.
func (ui *UI) Selection(id string) (anchor, caret int, ok bool) {
	w := ui.byID[id]
	if !isTextEditor(w) {
		return 0, 0, false
	}
	normalizeSelection(w)
	return w.selectionAnchor, w.cursor, true
}

// CaretBounds is where a focused text field's caret is drawn, in the UI's coordinates,
// for something that has to sit beside it.
func (ui *UI) CaretBounds(id string) (Rect, bool) {
	w := ui.byID[id]
	if w == nil || !isTextEditor(w) {
		return Rect{}, false
	}
	shown := *ui.textDisplay(w)
	shown.Bounds = ui.worldBounds(w)
	return transformedBounds(textCaretBounds(&shown, ui.textPresentationFor(&shown)), ui.widgetMatrix(w, nil)), true
}

// SetSelection sets rune offsets without changing focus or emitting Change.
// Equal offsets place the caret. Out-of-range offsets are clamped.
// Explicit selections can address part of a grapheme; interactive navigation
// and pointer selection use grapheme boundaries (except OTP's rune slots).
func (ui *UI) SetSelection(id string, anchor, caret int) error {
	w := ui.byID[id]
	if !isTextEditor(w) {
		return fmt.Errorf("widget %q is not a text field", id)
	}
	ui.cancelWidgetTextInput(w)
	w.selectionAnchor, w.cursor = anchor, caret
	normalizeSelection(w)
	if w.Kind == InputOTPKind {
		inputOTPSelectCaret(w, false)
	}
	ui.textEditResetColumn(w)
	ui.textEditReveal(w)
	return nil
}

// SelectedText returns selected text in document order, including newlines.
func (ui *UI) SelectedText(id string) string {
	w := ui.byID[id]
	if !isTextEditor(w) {
		return ""
	}
	start, end := selectionBounds(w)
	return string([]rune(w.Text)[start:end])
}

func (ui *UI) editableField(id string) (*Widget, error) {
	w := ui.byID[id]
	if !isTextEditor(w) {
		return nil, fmt.Errorf("widget %q is not a text field", id)
	}
	if !ui.available(w) {
		return nil, fmt.Errorf("text field %q is unavailable", id)
	}
	return w, nil
}

// Copy writes the selection to the host clipboard. An empty selection leaves
// the clipboard unchanged. Disabled and hidden fields are unavailable.
func (ui *UI) Copy(id string) error {
	if _, err := ui.editableField(id); err != nil {
		return err
	}
	text := ui.SelectedText(id)
	if text == "" {
		return nil
	}
	if ui.Clipboard == nil {
		return ErrClipboardUnavailable
	}
	return ui.Clipboard.WriteText(text)
}

// Cut deletes the selection only after the host confirms a successful write.
func (ui *UI) Cut(id string) error {
	w, err := ui.editableField(id)
	if err != nil {
		return err
	}
	if w.ReadOnly {
		return ui.Copy(id)
	}
	ui.settleText(w)
	saved := editSnapshot(w)
	if err := ui.Copy(id); err != nil {
		return err
	}
	if !ui.available(w) || saved != editSnapshot(w) {
		return ErrClipboardChanged
	}
	ui.replaceSelection(w, "")
	return nil
}

// ReadClipboardText calls done on the UI goroutine with the clipboard's text, or the
// reason there is none. With an AsyncClipboard that is after this returns, at a later
// Flush, and with any other it is before.
func (ui *UI) ReadClipboardText(done func(string, error)) {
	if ui.Clipboard == nil {
		done("", ErrClipboardUnavailable)
		return
	}
	if clipboard, ok := ui.Clipboard.(AsyncClipboard); ok {
		clipboard.ReadTextAsync(func(text string, err error) {
			ui.Post(func() { done(text, err) })
		})
		return
	}
	done(ui.Clipboard.ReadText())
}

// Paste reads plain text from the host clipboard, then replaces the selection.
// Inputs discard line breaks; textareas normalise CRLF and CR to LF. With an
// AsyncClipboard the text arrives after Paste returns, and a read that fails then
// emits ClipboardError, as there is no caller left to return it to.
func (ui *UI) Paste(id string) error {
	w, err := ui.editableField(id)
	if err != nil {
		return err
	}
	if w.ReadOnly {
		return nil
	}
	if ui.Clipboard == nil {
		return ErrClipboardUnavailable
	}
	ui.settleText(w)
	if _, async := ui.Clipboard.(AsyncClipboard); async {
		ui.pasteLater(w)
		return nil
	}
	saved := editSnapshot(w)
	text, err := ui.Clipboard.ReadText()
	if err != nil {
		return err
	}
	if !ui.available(w) || saved != editSnapshot(w) {
		return ErrClipboardChanged
	}
	return ui.pasteText(w, text)
}

// pasteLater pastes into w when the read finishes. What was typed meanwhile stays, as the
// text goes in at the caret by then. Only a field that has gone, or that the focus has
// left, refuses it: the person is somewhere else now.
func (ui *UI) pasteLater(w *Widget) {
	focused := ui.focused == w.ID
	ui.ReadClipboardText(func(text string, err error) {
		if ui.byID[w.ID] != w {
			return
		}
		if err == nil && (!ui.available(w) || focused && ui.focused != w.ID) {
			err = ErrClipboardChanged
		}
		if err == nil {
			ui.settleText(w)
			err = ui.pasteText(w, text)
		}
		if err != nil {
			ui.emit(w, ClipboardError, err)
		}
	})
}

func (ui *UI) pasteText(w *Widget, text string) error {
	if handled, err := ui.inputOTPPaste(w, text); handled {
		return err
	}
	text = normalizeInputText(w, text)
	if text != "" {
		ui.replaceSelection(w, text)
	}
	return nil
}

func normalizeInputText(w *Widget, text string) string {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	if isSingleLineEditor(w) || w.Kind == InputOTPKind {
		text = strings.ReplaceAll(text, "\n", "")
	}
	return text
}

func (ui *UI) TextInput(text string) {
	ui.TextInputWithModifiers(text, Modifiers{})
}

// TextInputWithModifiers accepts committed text while keeping shortcut keys out
// of values and select typeahead. AltGr/Option composition is preserved in text
// editors; selects ignore Control, Alt and Meta combinations like the browser.
func (ui *UI) TextInputWithModifiers(text string, mods Modifiers) {
	if text == "" || mods.Meta || mods.Control && !mods.Alt {
		return
	}
	w := ui.byID[ui.focused]
	if (ui.selectMenu != nil || w != nil && w.Kind == SelectKind) && (mods.Control || mods.Alt) {
		return
	}
	if ui.selectMenu != nil {
		ui.selectTypeahead(text)
		return
	}
	if w != nil && ui.available(w) && w.component != nil && w.component.text != nil {
		w.component.text(ui, w, text, mods)
		return
	}
	if w != nil && w.Kind == SelectKind && ui.available(w) {
		ui.closedSelectTypeahead(w, text)
		return
	}
	if !isTextEditor(w) || !ui.available(w) {
		return
	}
	ui.settleText(w)
	text = normalizeInputText(w, text)
	if text != "" {
		ui.replaceSelection(w, text)
	}
}

// ReplaceText puts text in place of the runes from start to end of a text field,
// whether or not it has focus, as typing over a selection would: one undo step,
// the caret after the new text, and a Change. Offsets are clamped to the text.
func (ui *UI) ReplaceText(id string, start, end int, text string) error {
	w, err := ui.editableField(id)
	if err != nil {
		return err
	}
	if w.ReadOnly {
		return fmt.Errorf("text field %q is read-only", id)
	}
	ui.settleText(w)
	length := len([]rune(w.Text))
	start = min(max(0, start), length)
	end = min(max(start, end), length)
	ui.replaceTextRange(w, start, end, normalizeInputText(w, text))
	return nil
}

func editSnapshot(w *Widget) textEditSnapshot {
	normalizeSelection(w)
	return textEditSnapshot{w.Text, w.selectionAnchor, w.cursor}
}

func editHistory(w *Widget) *textEditHistory {
	if w.editHistory == nil || w.editHistory.text != w.Text {
		// Widget.Text is public; an external assignment invalidates snapshots
		// that refer to a previous document instead of silently undoing it.
		w.editHistory = &textEditHistory{text: w.Text}
	}
	return w.editHistory
}

func appendEditSnapshot(stack []textEditSnapshot, value textEditSnapshot) []textEditSnapshot {
	if len(stack) == textUndoLimit {
		copy(stack, stack[1:])
		stack[len(stack)-1] = value
		return stack
	}
	return append(stack, value)
}

func (ui *UI) replaceSelection(w *Widget, text string) {
	start, end := selectionBounds(w)
	ui.replaceTextRange(w, start, end, text)
}

func (ui *UI) replaceTextRange(w *Widget, start, end int, text string) {
	if w.ReadOnly {
		return
	}
	saved := editSnapshot(w)
	ui.cancelWidgetTextInput(w)
	if editSnapshot(w) != saved || ui.byID[w.ID] != w || !ui.available(w) {
		return
	}
	old, added := []rune(w.Text), []rune(text)
	if w.Kind == InputOTPKind {
		var valid bool
		added, valid = inputOTPInsertion(w, start, end, added)
		if !valid {
			return
		}
	}
	next := make([]rune, 0, len(old)-(end-start)+len(added))
	next = append(next, old[:start]...)
	next = append(next, added...)
	next = append(next, old[end:]...)
	value := string(next)
	ui.commitTextEdit(w, value, start+len(added))
}

func (ui *UI) commitTextEdit(w *Widget, value string, caret int) {
	if w.ReadOnly {
		return
	}
	// The ways in settle first, so this is a change that arrived since. The edit
	// goes, as it was made from older text and raising it would overwrite the change.
	if ui.textBehind(w) {
		ui.settleText(w)
		return
	}
	oldValue := w.Text
	changed := value != w.Text
	if changed {
		history := editHistory(w)
		history.undo = appendEditSnapshot(history.undo, editSnapshot(w))
		history.redo = nil
		history.text = value
	}
	w.Text = value
	w.cursor = caret
	w.selectionAnchor = w.cursor
	if w.Kind == InputOTPKind {
		inputOTPSelectCaret(w, false)
	}
	ui.textEditResetColumn(w)
	ui.textEditReveal(w)
	if changed {
		ui.emit(w, Change, w.Text)
		ui.inputOTPComplete(w, oldValue, value)
	}
}

// Undo restores the previous text and directional selection. It returns false
// when no edit is available, the field is disabled/hidden, or Text was replaced
// externally. Each TextInput/Paste/Cut/delete operation is one undo step.
func (ui *UI) Undo(id string) bool { return ui.restoreEdit(id, false) }

// Redo reapplies the next undone edit. A new edit discards the redo branch.
func (ui *UI) Redo(id string) bool { return ui.restoreEdit(id, true) }

func (ui *UI) restoreEdit(id string, redo bool) bool {
	w, err := ui.editableField(id)
	if err != nil || w.ReadOnly {
		return false
	}
	ui.cancelWidgetTextInput(w)
	history := editHistory(w)
	from, to := &history.undo, &history.redo
	if redo {
		from, to = to, from
	}
	if len(*from) == 0 {
		return false
	}
	current := editSnapshot(w)
	saved := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	*to = appendEditSnapshot(*to, current)
	w.Text, w.selectionAnchor, w.cursor = saved.text, saved.anchor, saved.caret
	history.text = w.Text
	ui.textEditResetColumn(w)
	ui.textEditReveal(w)
	ui.emit(w, Change, w.Text)
	ui.inputOTPComplete(w, current.text, saved.text)
	return true
}

func (ui *UI) editShortcut(w *Widget, key Key, modifiers Modifiers) (bool, error) {
	if (!modifiers.Control && !modifiers.Meta) || modifiers.Alt {
		return false, nil
	}
	switch key {
	case KeyA:
		return true, ui.SetSelection(w.ID, 0, len([]rune(w.Text)))
	case KeyC:
		return true, ui.Copy(w.ID)
	case KeyX:
		return true, ui.Cut(w.ID)
	case KeyV:
		return true, ui.Paste(w.ID)
	case KeyZ:
		if modifiers.Shift {
			ui.Redo(w.ID)
		} else {
			ui.Undo(w.ID)
		}
		return true, nil
	case KeyY:
		ui.Redo(w.ID)
		return true, nil
	}
	return false, nil
}

func (ui *UI) editKey(w *Widget, key Key, modifiers Modifiers) error {
	ui.settleText(w)
	if handled, err := ui.editShortcut(w, key, modifiers); handled {
		return err
	}
	if w.Kind == TimePickerKind && ui.timePickerKey(w, key, modifiers) {
		return nil
	}
	normalizeSelection(w)
	if key != KeyUp && key != KeyDown {
		ui.textEditResetColumn(w)
	}
	switch key {
	case KeyBackspace, KeyDelete:
		ui.deleteText(w, key, modifiers)
	case KeyEnter:
		if w.Kind == TextareaKind {
			ui.replaceSelection(w, "\n")
		} else {
			ui.emit(w, Commit, w.Text)
			ui.pressDialogDefault(w)
		}
	case KeyEscape:
		ui.setFocus(nil, false)
	case KeyLeft, KeyRight, KeyHome, KeyEnd, KeyUp, KeyDown:
		w.cursor = ui.moveTextCaret(w, key, modifiers)
		if !modifiers.Shift {
			w.selectionAnchor = w.cursor
		}
		ui.textEditReveal(w)
	}
	return nil
}

func (ui *UI) moveTextCaret(w *Widget, key Key, modifiers Modifiers) int {
	text := []rune(w.Text)
	start, end := selectionBounds(w)
	if !modifiers.Shift && start != end {
		if key == KeyLeft {
			return textCaretStop(w, start, false)
		}
		if key == KeyRight {
			return textCaretStop(w, end, true)
		}
	}
	switch key {
	case KeyLeft, KeyRight:
		if modifiers.Meta && !modifiers.Control {
			return ui.textEditHomeEnd(w, key == KeyRight)
		}
		if modifiers.Control || modifiers.Alt {
			next := wordBoundary(textBoundariesFor(w), w.cursor, key == KeyRight)
			return textCaretStop(w, next, key == KeyRight)
		}
		if key == KeyLeft {
			return textCaretStop(w, w.cursor-1, false)
		}
		return textCaretStop(w, w.cursor+1, true)
	case KeyHome, KeyEnd:
		if isSingleLineEditor(w) || w.Kind == InputOTPKind || modifiers.Control || modifiers.Meta {
			if key == KeyHome {
				return 0
			}
			return len(text)
		}
		return ui.textEditHomeEnd(w, key == KeyEnd)
	case KeyUp, KeyDown:
		if w.Kind == TextareaKind {
			if modifiers.Meta {
				if key == KeyUp {
					return 0
				}
				return len(text)
			}
			delta := 1
			if key == KeyUp {
				delta = -1
			}
			return ui.textEditVertical(w, delta)
		}
	}
	return w.cursor
}

func (ui *UI) deleteText(w *Widget, key Key, modifiers Modifiers) {
	start, end := selectionBounds(w)
	if start == end {
		text := []rune(w.Text)
		target := w.cursor
		if modifiers.Meta && !modifiers.Control {
			target = ui.textEditHomeEnd(w, key == KeyDelete)
		} else if modifiers.Control || modifiers.Alt {
			target = wordBoundary(textBoundariesFor(w), w.cursor, key == KeyDelete)
		} else if key == KeyBackspace {
			target, end = textBackspaceRange(w)
		} else {
			target = min(len(text), w.cursor+1)
		}
		start, end = min(end, target), max(end, target)
		if key == KeyDelete || modifiers.Control || modifiers.Alt || modifiers.Meta {
			start, end = textCaretStop(w, start, false), textCaretStop(w, end, true)
		}
	}
	ui.replaceTextRange(w, start, end, "")
}

// wordBoundary groups letters/numbers/marks (including Unicode words), spaces,
// and punctuation separately. Chinese and Japanese have no spaces between
// words, so each Han ideograph is a word, as Unicode's default word boundaries
// have it, and runs of hiragana and of katakana are words. It steps over whole
// graphemes, each of the class of its first rune, so the variation selector of
// an emoji does not count as a letter. Offsets remain runes, not UTF-8 bytes;
// one inside a grapheme counts the whole grapheme.
func wordBoundary(b *textBoundaries, at int, forward bool) int {
	stops := b.stops
	at = max(0, min(len(b.runes), at))
	i := sort.SearchInts(stops, at)
	space := func(i int) bool { return unicode.IsSpace(b.runes[stops[i]]) }
	last := len(stops) - 1
	if forward {
		if stops[i] != at {
			i--
		}
		if i < last && !space(i) {
			for i++; i < last && wordJoins(b, i); {
				i++
			}
		}
		for i < last && space(i) {
			i++
		}
		return stops[i]
	}
	for i > 0 && space(i-1) {
		i--
	}
	if i > 0 {
		for i--; i > 0 && wordJoins(b, i); {
			i--
		}
	}
	return stops[i]
}

// wordRange returns the word, run of spaces or run of punctuation that holds
// the grapheme starting at rune at, which is inside the text. It does not cross
// lines.
func wordRange(b *textBoundaries, at int) (start, end int) {
	newline := func(i int) bool { r := b.runes[b.stops[i]]; return r == '\n' || r == '\r' }
	joins := func(i int) bool { return wordJoins(b, i) && !newline(i) && !newline(i-1) }
	i := sort.SearchInts(b.stops, at)
	first, last := i, i+1
	for first > 0 && joins(first) {
		first--
	}
	for last < len(b.stops)-1 && joins(last) {
		last++
	}
	return b.stops[first], b.stops[last]
}

// graphemeClass is the class of grapheme i. A mark that lengthens or repeats a
// kana or an ideograph takes the class of what it follows.
func graphemeClass(b *textBoundaries, i int) int {
	first := func(i int) rune { return b.runes[b.stops[i]] }
	for j := i; j >= 0 && wordExtender(first(j)); j-- {
		if j > 0 && !wordExtender(first(j-1)) {
			if c := wordClass(first(j - 1)); c >= wordHan {
				return c
			}
		}
	}
	return wordClass(first(i))
}

// wordJoins reports whether grapheme i is part of the same word as the one
// before.
func wordJoins(b *textBoundaries, i int) bool {
	c := graphemeClass(b, i)
	return c == graphemeClass(b, i-1) && (c != wordHan || wordExtender(b.runes[b.stops[i]]))
}

// The classes of wordClass. Those from wordHan up are of scripts written
// without spaces between words.
const (
	wordSpace = iota
	wordLetters
	wordPunctuation
	wordHan
	wordHiragana
	wordKatakana
)

func wordClass(r rune) int {
	if unicode.IsSpace(r) {
		return wordSpace
	}
	if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || r == '_' {
		switch {
		case unicode.Is(unicode.Han, r):
			return wordHan
		case unicode.Is(unicode.Hiragana, r):
			return wordHiragana
		case unicode.Is(unicode.Katakana, r):
			return wordKatakana
		}
		return wordLetters
	}
	return wordPunctuation
}

// wordExtender reports whether r continues the kana or ideograph before it: the
// long vowel marks, which Unicode gives no script, and the ideographic
// iteration mark, as in 人々.
func wordExtender(r rune) bool {
	return r == 'ー' || r == 'ｰ' || r == '々'
}
