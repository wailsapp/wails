package fluidui

import "unicode/utf8"

type richTextComposition struct {
	editor        *RichTextEditor
	base, display richDocument
	revision      uint64
	anchor, caret int
	value         TextComposition
	displayCaret  int
	ended         bool
}

func (e *RichTextEditor) BeginComposition() TextCompositionSession {
	if e == nil || e.readOnly || !e.registered() {
		return nil
	}
	if e.composition != nil {
		e.composition.Cancel()
	}
	c := &richTextComposition{editor: e, base: e.document, display: e.document, revision: e.revision, anchor: e.anchor, caret: e.caret, displayCaret: e.caret}
	e.composition = c
	return c
}
func (c *richTextComposition) Valid() bool {
	return c != nil && !c.ended && c.editor.registered() && !c.editor.readOnly && c.editor.revision == c.revision && c.editor.anchor == c.anchor && c.editor.caret == c.caret
}
func (e *RichTextEditor) displayDocument() richDocument {
	if c := e.composition; c != nil && c.Valid() {
		return c.display
	}
	return e.document
}
func (e *RichTextEditor) displayCaret() int {
	if c := e.composition; c != nil && c.Valid() {
		return c.displayCaret
	}
	return e.caret
}
func (c *richTextComposition) Context() (TextInputContext, bool) {
	if !c.Valid() {
		return TextInputContext{}, false
	}
	e := c.editor
	text := []rune(c.base.PlainText())
	start, end := min(c.anchor, c.caret), max(c.anchor, c.caret)
	if e.dirty || e.layout == nil {
		width := e.content.Bounds.W
		if width <= 0 {
			width = 640
		}
		e.buildLayout(e.ui, width)
		e.dirty = false
	}
	bounds := e.ui.worldBounds(e.content)
	if index, x, ok := e.caretLine(); ok {
		line := e.layout.lines[index]
		bounds = Rect{X: bounds.X + x, Y: bounds.Y + line.y, W: 1, H: line.h}
	}
	bounds = transformedBounds(bounds, e.ui.widgetMatrix(e.content, nil))
	return TextInputContext{Before: string(text[:start]), After: string(text[end:]), CaretBounds: bounds}, true
}
func (c *richTextComposition) Update(value TextComposition) bool {
	if !c.Valid() || !utf8.ValidString(value.Text) {
		return false
	}
	n := utf8.RuneCountInString(value.Text)
	value.SelectionStart = min(n, max(0, value.SelectionStart))
	value.SelectionEnd = min(n, max(0, value.SelectionEnd))
	if value == c.value {
		return false
	}
	c.value = value
	e := c.editor
	copy := *e
	copy.document = c.base
	copy.ui = nil
	copy.onChange = nil
	copy.composition = nil
	start, end := min(c.anchor, c.caret), max(c.anchor, c.caret)
	copy.replaceRange(start, end, value.Text, e.typingMarks)
	c.display = copy.document
	c.displayCaret = start + value.SelectionEnd
	e.dirty = true
	e.ui.emit(e.content, CompositionChange, value)
	return true
}
func (c *richTextComposition) Commit(value TextInputCommit) bool {
	if !c.Valid() || !utf8.ValidString(value.Before+value.Text+value.After) {
		return false
	}
	e := c.editor
	before := []rune(c.base.PlainText())
	after := []rune(value.Before + value.Text + value.After)
	prefix := 0
	for prefix < len(before) && prefix < len(after) && before[prefix] == after[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(before)-prefix && suffix < len(after)-prefix && before[len(before)-1-suffix] == after[len(after)-1-suffix] {
		suffix++
	}
	c.ended = true
	e.composition = nil
	e.dirty = true
	if prefix < len(before)-suffix || prefix < len(after)-suffix {
		e.recordSnapshot()
		e.replaceRangeCaret(prefix, len(before)-suffix, string(after[prefix:len(after)-suffix]), e.typingMarks, utf8.RuneCountInString(value.Before+value.Text))
	}
	e.anchor = utf8.RuneCountInString(value.Before + value.Text)
	e.caret = e.anchor
	e.revealOffset(e.caret)
	e.ui.emit(e.content, CompositionChange, TextComposition{})
	return true
}
func (c *richTextComposition) Cancel() {
	if c == nil || c.ended {
		return
	}
	c.ended = true
	e := c.editor
	if e.composition == c {
		e.composition = nil
		e.dirty = true
		if c.value != (TextComposition{}) && e.registered() {
			e.ui.emit(e.content, CompositionChange, TextComposition{})
		}
	}
}

func (e *RichTextEditor) cancelComposition() {
	if e.composition == nil {
		return
	}
	if e.ui != nil {
		e.ui.cancelWidgetTextInput(e.content)
	}
	if e.composition != nil {
		e.composition.Cancel()
	}
}
