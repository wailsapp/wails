package fluidui

import (
	"fmt"
	"strconv"
	"unicode/utf8"
)

// AccessibilityText publishes the editor's committed document, formatting and
// selection. Geometry is in window logical coordinates, including transforms.
func (e *RichTextEditor) AccessibilityText() AccessibilityTextSnapshot {
	if e == nil || !e.registered() {
		return AccessibilityTextSnapshot{ReadOnly: true, Multiline: true}
	}
	if e.accessibilityRoot != e.document.root {
		result := AccessibilityTextSnapshot{Value: e.PlainText(), Multiline: true}
		offset := 0
		for _, block := range e.document.All() {
			for _, span := range block.Spans {
				end := offset + utf8.RuneCountInString(span.Text)
				if span.Marks == 0 && span.Attributes == (RichTextAttributes{}) && block.Kind != RichTextHeading && block.Kind != RichTextCodeBlock {
					offset = end
					continue
				}
				attrs := map[string]string{}
				if span.Marks.Has(RichTextBold) {
					attrs["weight"] = "700"
				}
				if span.Marks.Has(RichTextItalic) {
					attrs["style"] = "italic"
				}
				if span.Marks.Has(RichTextUnderline) {
					attrs["underline"] = "single"
				}
				if span.Marks.Has(RichTextStrike) {
					attrs["strikethrough"] = "true"
				}
				if span.Marks.Has(RichTextCode) || block.Kind == RichTextCodeBlock {
					attrs["family-name"] = string(MonospaceFont)
				}
				s := span.Attributes
				if s.Weight != 0 {
					attrs["weight"] = strconv.Itoa(s.Weight)
				}
				if s.Size != 0 {
					attrs["size"] = strconv.FormatFloat(s.Size, 'f', -1, 64)
				}
				if s.Family != "" {
					attrs["family-name"] = string(s.Family)
				}
				if s.Color.A != 0 {
					attrs["fg-color"] = fmt.Sprintf("%d,%d,%d", s.Color.R, s.Color.G, s.Color.B)
				}
				if s.Link != "" {
					attrs["link"] = s.Link
				}
				if block.Kind == RichTextHeading {
					attrs["heading-level"] = strconv.Itoa(block.Level)
				}
				result.Runs = append(result.Runs, AccessibilityTextRun{Start: offset, End: end, Attributes: attrs})
				offset = end
			}
			offset++
		}

		if content, err := NewAccessibilityTextContent(result.Value, result.Runs); err == nil {
			result.Content = content
			result.Runs = nil
		}
		e.accessibilityRoot = e.document.root
		e.accessibilityTextCache = result
	}
	result := e.accessibilityTextCache
	result.Anchor, result.Caret = e.Selection()
	result.ReadOnly = e.readOnly
	// The accessibility value is committed text; preedit and stale layout do not
	// describe positions in that document. Publish geometry after layout settles.
	if e.layout != nil && !e.dirty && (e.composition == nil || !e.composition.Valid()) {
		n := e.document.Length()
		origin := e.ui.worldBounds(e.content)
		matrix := e.ui.widgetMatrix(e.content, nil)
		for _, line := range e.layout.lines {
			for _, run := range line.runs {
				for i := 1; i < len(run.advances); i++ {
					if run.offset+i > n {
						break
					}
					b := Rect{X: origin.X + run.x + run.advances[i-1], Y: origin.Y + line.y, W: run.advances[i] - run.advances[i-1], H: line.h}
					result.Boxes = append(result.Boxes, AccessibilityTextBox{Start: run.offset + i - 1, End: run.offset + i, Bounds: transformedBounds(b, matrix)})
				}
			}
		}
	}
	return result
}

func (e *RichTextEditor) PerformAccessibilityTextRequest(request AccessibilityRequest) bool {
	if !e.registered() {
		return false
	}
	n := e.document.Length()
	valid := request.Start >= 0 && request.Start <= n && request.End >= 0 && request.End <= n
	switch request.Action {
	case AccessibilityCopyText, AccessibilityCutText, AccessibilityPasteText:
		if !valid || request.Start > request.End || e.readOnly && request.Action != AccessibilityCopyText {
			return false
		}
		anchor, caret, revision := e.anchor, e.caret, e.revision
		e.anchor, e.caret = request.Start, request.End
		var err error
		if request.Action == AccessibilityPasteText {
			err = e.paste()
		} else {
			err = e.copySelection(request.Action == AccessibilityCutText)
		}
		if (request.Action == AccessibilityCopyText || err != nil) && e.registered() && e.revision == revision && e.anchor == request.Start && e.caret == request.End {
			e.anchor, e.caret = anchor, caret
		}
		if err != nil {
			e.ui.emit(e.content, ClipboardError, err)
		}
		return err == nil
	case AccessibilityScrollIntoView:
		if request.Start < 0 || request.Start > n {
			return false
		}
		e.revealOffset(request.Start)
		return true
	case AccessibilitySetSelection:
		return valid && e.SetSelection(request.Start, request.End) == nil
	case AccessibilitySetText:
		if e.readOnly || !utf8.ValidString(request.Text) {
			return false
		}
		e.recordSnapshot()
		return e.replaceRange(0, n, request.Text, 0)
	case AccessibilityReplaceText:
		if e.readOnly || !valid || request.Start > request.End || !utf8.ValidString(request.Text) {
			return false
		}
		e.recordSnapshot()
		return e.replaceRange(request.Start, request.End, request.Text, e.typingMarks)
	}
	return false
}
