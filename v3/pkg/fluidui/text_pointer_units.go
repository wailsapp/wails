package fluidui

import "math"

// A double-click in a textarea or the rich text editor selects the word under
// the pointer, and a triple-click its paragraph. A drag held after either
// selects further by whole words or paragraphs.

// textUnitDrag is the selection such a press made, while its button is held.
type textUnitDrag struct {
	id         string // the widget pressed, or "" for an ordinary selection
	start, end int    // the word or paragraph pressed
	paragraph  bool
	moved      bool
}

// drags reports whether the pointer has left the press at (x, y). Until it has,
// the selection stays as the press made it, even if showing the caret scrolled
// other text under the pointer.
func (d *textUnitDrag) drags(c textClickState, x, y float64) bool {
	d.moved = d.moved || math.Abs(x-c.x) > textDoubleClickDistance || math.Abs(y-c.y) > textDoubleClickDistance
	return d.moved
}

// selection returns the anchor and caret that cover the pressed unit and the
// unit from start to end, now under the pointer.
func (d textUnitDrag) selection(start, end int) (anchor, caret int) {
	if start < d.start {
		return d.end, start
	}
	return d.start, max(end, d.end)
}

// textUnitAt returns the word, or the paragraph, at the caret offset nearest
// the pointer. before says the pointer is on the grapheme ahead of that offset
// rather than the one after it. An empty line has no word.
func textUnitAt(b *textBoundaries, offset int, before, paragraph bool) (start, end int) {
	offset = max(0, min(len(b.runes), offset))
	if paragraph {
		start, end = offset, offset
		for start > 0 && b.runes[start-1] != '\n' {
			start--
		}
		for end < len(b.runes) && b.runes[end] != '\n' {
			end++
		}
		return start, end
	}
	if before && offset > 0 {
		offset = b.snap(offset-1, false)
	}
	if offset >= len(b.runes) || b.runes[offset] == '\n' || b.runes[offset] == '\r' {
		return offset, offset
	}
	return wordRange(b, offset)
}

// textRowPointer returns the caret offset nearest (x, y) in a textarea, and
// whether the pointer is on the grapheme before it on the same row.
func (ui *UI) textRowPointer(w *Widget, x, y float64) (offset int, before bool) {
	offset = ui.textCaretAt(w, x, y)
	p := ui.textPresentationFor(w)
	row := p.rows[p.caretRow]
	x, _ = ui.inputPoint(w, x, y)
	x += p.scrollX - ui.worldBounds(w).X - p.insets.Left
	return offset, offset > row.start && (offset == row.end || x < row.x(offset))
}

// textUnitPress selects the word, or on a third press the paragraph, under a
// press in a textarea.
func (ui *UI) textUnitPress(w *Widget, x, y float64, clicks int) {
	offset, before := ui.textRowPointer(w, x, y)
	d := textUnitDrag{id: w.ID, paragraph: clicks > 2}
	d.start, d.end = textUnitAt(textBoundariesFor(w), offset, before, d.paragraph)
	ui.textUnit = d
	w.selectionAnchor, w.cursor = d.start, d.end
}

func (ui *UI) textUnitMove(w *Widget, x, y float64) {
	if !ui.textUnit.drags(ui.textClick, x, y) {
		return
	}
	offset, before := ui.textRowPointer(w, x, y)
	b := textBoundariesFor(w)
	start, end := textUnitAt(b, offset, before, ui.textUnit.paragraph)
	anchor, caret := ui.textUnit.selection(start, end)
	// the text may have been replaced since the press
	w.selectionAnchor, w.cursor = min(anchor, len(b.runes)), min(caret, len(b.runes))
	ui.textEditReveal(w)
}

// unitAt is textUnitAt for the editor's layout, at (x, y) in the editor. It
// reads only the block under the pointer.
func (e *RichTextEditor) unitAt(x, y float64, paragraph bool) (start, end int) {
	line, offset := e.lineOffsetAt(x, y)
	before := false
	if len(line.runs) > 0 {
		first, lastRun := line.runs[0].offset, line.runs[len(line.runs)-1]
		last := lastRun.offset + len(lastRun.advances) - 1
		for _, run := range line.runs {
			if i := offset - run.offset; i > 0 && i < len(run.advances) {
				before = offset > first && (offset == last || x < run.x+run.advances[i])
				break
			}
		}
	}
	index, column := e.document.Location(offset)
	base := e.document.Start(index)
	start, end = textUnitAt(segmentText(e.blockText(index)), column, before, paragraph)
	return base + start, base + end
}
