package fluidui

import "net/url"

// Attributes returns the style new text receives at the current selection.
func (e *RichTextEditor) Attributes() RichTextAttributes { return e.typingAttributes }

// Format applies a style change to the selection or to subsequent typing.
// The callback runs for selected characters. It must not mutate the editor.
func (e *RichTextEditor) Format(change func(*RichTextAttributes)) bool {
	if e == nil || e.readOnly || change == nil {
		return false
	}
	start, end := e.selectionBounds()
	if start == end {
		change(&e.typingAttributes)
		e.typingAttributes = normalizeRichTextAttributes(e.typingAttributes)
		return true
	}

	first, from := e.document.Location(start)
	last, to := e.document.Location(end)
	e.recordSnapshot()
	for i := first; i <= last; i++ {
		chars := richTextBlockChars(e.document.Block(i))
		a, b := 0, len(chars)
		if i == first {
			a = from
		}
		if i == last {
			b = to
		}
		for j := a; j < b; j++ {
			change(&chars[j].attributes)
			chars[j].attributes = normalizeRichTextAttributes(chars[j].attributes)
		}
		block := e.document.Block(i)
		block.Spans = richTextCharsSpan(chars)
		e.document.Set(i, block)
	}
	e.dirty = true
	e.emitChange()
	return true
}

// FormatParagraphs changes every paragraph touched by the selection as one undo step.
func (e *RichTextEditor) FormatParagraphs(change func(*RichTextBlock)) bool {
	if e == nil || e.readOnly || change == nil {
		return false
	}
	start, end := e.selectionBounds()

	first, _ := e.document.Location(start)
	last, col := e.document.Location(end)
	if last > first && col == 0 {
		last--
	}
	e.recordSnapshot()
	for i := first; i <= last; i++ {
		block := e.document.Block(i)
		block.Spans = append([]RichTextSpan(nil), block.Spans...)
		change(&block)
		e.document.Set(i, normalizeRichTextBlock(block))
	}
	e.dirty = true
	e.emitChange()
	return true
}

func (e *RichTextEditor) SetHeading(level int) bool {
	if level < 0 || level > 6 {
		return false
	}
	return e.FormatParagraphs(func(b *RichTextBlock) {
		b.Kind = RichTextHeading
		b.Level = level
		if level == 0 {
			b.Kind = RichTextParagraph
		}
	})
}
func (e *RichTextEditor) SetAlignment(a RichTextAlignment) bool {
	if a > RichTextAlignEnd {
		return false
	}
	return e.FormatParagraphs(func(b *RichTextBlock) { b.Align = a })
}
func (e *RichTextEditor) Indent(levels int) bool {
	return e.FormatParagraphs(func(b *RichTextBlock) { b.Indent += levels })
}
func (e *RichTextEditor) SetTaskList() bool { return e.SetBlockKind(RichTextTask) }
func (e *RichTextEditor) ToggleTask(index int) bool {
	if e == nil || e.readOnly || index < 0 || index >= e.document.Len() || e.document.Block(index).Kind != RichTextTask {
		return false
	}
	e.recordSnapshot()
	block := e.document.Block(index)
	block.Checked = !block.Checked
	e.document.Set(index, block)
	e.dirty = true
	e.emitChange()
	return true
}

// SetLink sets a web or mail link. Unsafe schemes are rejected even when a host supplies OnLink.
func (e *RichTextEditor) SetLink(link string) bool {
	if link != "" && !safeRichTextLink(link) {
		return false
	}
	return e.Format(func(a *RichTextAttributes) { a.Link = link })
}
func safeRichTextLink(link string) bool {
	u, err := url.Parse(link)
	if err != nil {
		return false
	}
	return ((u.Scheme == "http" || u.Scheme == "https") && u.Host != "") || (u.Scheme == "mailto" && u.Opaque != "")
}
func (e *RichTextEditor) attributesAtCaret(offset int) RichTextAttributes {
	if offset <= 0 {
		return RichTextAttributes{}
	}
	a := e.attributesAt(offset - 1)
	// Link and attachment identities do not extend when typing at their boundary.
	if offset >= e.document.Length() || e.attributesAt(offset).Link != a.Link {
		a.Link = ""
	}
	a.Attachment = RichTextAttachment{}
	return a
}
func (e *RichTextEditor) attributesAt(offset int) RichTextAttributes {

	i, col := e.document.Location(offset)
	chars := richTextBlockChars(e.document.Block(i))
	if col >= 0 && col < len(chars) {
		return chars[col].attributes
	}
	return RichTextAttributes{}
}

// InsertAttachment inserts one selectable object. ResolveAttachment supplies its pixels.
func (e *RichTextEditor) InsertAttachment(attachment RichTextAttachment) bool {
	if e == nil || e.readOnly || attachment == (RichTextAttachment{}) {
		return false
	}
	a := normalizeRichTextAttributes(RichTextAttributes{Attachment: attachment})
	start, end := e.selectionBounds()
	e.recordSnapshot()
	e.typingAttributes = a
	e.replaceRange(start, end, "\ufffc", 0)
	e.typingAttributes = RichTextAttributes{}
	return true
}

// ReplaceSelection inserts plain text in the current typing style as one undo step.
func (e *RichTextEditor) ReplaceSelection(text string) bool {
	if e == nil || e.readOnly {
		return false
	}
	start, end := e.selectionBounds()
	if start == end && text == "" {
		return false
	}
	e.recordSnapshot()
	return e.replaceRange(start, end, text, e.typingMarks)
}
func (e *RichTextEditor) ReadOnly() bool { return e == nil || e.readOnly }
func (e *RichTextEditor) SetReadOnly(readOnly bool) {
	if e != nil {
		e.cancelComposition()
		e.readOnly = readOnly
	}
}
