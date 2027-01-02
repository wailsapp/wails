package fluidui

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// ErrMarkdownSourceUnavailable reports that a selection cannot be copied as
// Markdown because no source range backs one of its lines. This happens only
// for documents whose source mapping was not recorded.
var ErrMarkdownSourceUnavailable = errors.New("markdown source mapping is unavailable for this selection")

func markdownSelectLineForRuns(runs []markdownRun, y, lineHeight float64, brk markdownLineBreak, measure func(string, float64, int, FontFamily) float64, srcStart, srcEnd int, srcOK bool) markdownSelectLine {
	line := markdownSelectLine{y: y, h: lineHeight, breakKind: brk, srcStart: srcStart, srcEnd: srcEnd, srcOK: srcOK}
	var text strings.Builder
	for _, run := range runs {
		if run.text == "" {
			continue
		}
		if len(line.boundaries) == 0 {
			line.boundaries = append(line.boundaries, run.x)
		}
		prefix := ""
		for _, r := range run.text {
			text.WriteRune(r)
			prefix += string(r)
			line.boundaries = append(line.boundaries, run.x+measure(prefix, run.size, run.weight, run.family))
		}
	}
	line.text = text.String()
	if len(line.boundaries) == 0 {
		line.boundaries = append(line.boundaries, 0)
	}
	return line
}

// Selection returns the anchor and active caret as rune offsets into the
// flattened plain text of the document.
func (v *MarkdownView) Selection() (anchor, caret int) {
	if v.layout == nil {
		return 0, 0
	}
	return v.selectionBounds()
}

// SetSelection places the anchor and active caret. Offsets are clamped to the
// current plain text. Selection requires an already measured document; call it
// after layout or from an event callback.
func (v *MarkdownView) SetSelection(anchor, caret int) {
	v.selAnchor, v.selCaret = anchor, caret
	v.selHasGoal = false
	v.clampSelection()
}

// SelectAll selects the complete plain text of the document.
func (v *MarkdownView) SelectAll() {
	if v.layout == nil {
		return
	}
	v.selAnchor, v.selCaret = 0, utf8.RuneCountInString(v.layout.text)
	v.selHasGoal = false
}

// SelectedText returns the selected text in document order. Soft-wrapped
// visual lines are joined; hard breaks and block boundaries remain newlines.
func (v *MarkdownView) SelectedText() string {
	if v.layout == nil {
		return ""
	}
	start, end := v.selectionBounds()
	if start == end {
		return ""
	}
	runes := []rune(v.layout.text)
	return string(runes[start:end])
}

// SelectedMarkdown returns the original normalised Markdown covering the
// selected visual lines. Partial selections expand to the whole source block
// that backs each touched line, so the result is always valid Markdown. The
// boolean is false when any touched line lacks a source range.
func (v *MarkdownView) SelectedMarkdown() (string, bool) {
	if v.layout == nil {
		return "", true
	}
	start, end := v.selectionBounds()
	if start == end {
		return "", true
	}
	srcStart, srcEnd := -1, -1
	for _, line := range v.layout.selectLines {
		lineStart := line.start
		lineEnd := lineStart + utf8.RuneCountInString(line.text)
		if lineEnd <= lineStart || end <= lineStart || start >= lineEnd {
			continue
		}
		if !line.srcOK {
			return "", false
		}
		if srcStart < 0 || line.srcStart < srcStart {
			srcStart = line.srcStart
		}
		if line.srcEnd > srcEnd {
			srcEnd = line.srcEnd
		}
	}
	if srcStart < 0 || srcEnd <= srcStart {
		return "", true
	}
	srcStart = max(0, min(srcStart, len(v.document.source)))
	srcEnd = max(srcStart, min(srcEnd, len(v.document.source)))
	return v.document.source[srcStart:srcEnd], true
}

// CopySelection writes the selected plain text to the host clipboard. An empty
// selection leaves the clipboard unchanged. The viewer never writes HTML.
func (v *MarkdownView) CopySelection() error {
	text := v.SelectedText()
	if text == "" {
		return nil
	}
	if v.ui == nil || v.ui.Clipboard == nil {
		return ErrClipboardUnavailable
	}
	return v.ui.Clipboard.WriteText(text)
}

// CopyMarkdownSelection writes the original Markdown for the touched blocks to
// the host clipboard when source mapping is available.
func (v *MarkdownView) CopyMarkdownSelection() error {
	source, ok := v.SelectedMarkdown()
	if !ok {
		return ErrMarkdownSourceUnavailable
	}
	if source == "" {
		return nil
	}
	if v.ui == nil || v.ui.Clipboard == nil {
		return ErrClipboardUnavailable
	}
	return v.ui.Clipboard.WriteText(source)
}

func (v *MarkdownView) resetSelection() {
	v.selAnchor, v.selCaret = 0, 0
	v.selGoalX, v.selHasGoal = 0, false
	v.selPressed, v.selDragging = false, false
	v.selUnit = textUnitDrag{}
}

func (v *MarkdownView) clampSelection() {
	if v.layout == nil {
		v.resetSelection()
		return
	}
	length := utf8.RuneCountInString(v.layout.text)
	v.selAnchor = min(max(0, v.selAnchor), length)
	v.selCaret = min(max(0, v.selCaret), length)
}

func (v *MarkdownView) selectionBounds() (start, end int) {
	v.clampSelection()
	return min(v.selAnchor, v.selCaret), max(v.selAnchor, v.selCaret)
}

func (v *MarkdownView) selectionAt(x, y float64) int {
	if v.layout == nil || len(v.layout.selectLines) == 0 {
		return 0
	}
	lines := v.layout.selectLines
	index := len(lines) - 1
	for i := range lines {
		if y < lines[i].y+lines[i].h {
			index = i
			break
		}
	}
	// The cells of a table row are level with one another, so of the lines at
	// this height take the last that starts left of the pointer.
	for i := index + 1; i < len(lines); i++ {
		best, line := &lines[index], &lines[i]
		level := line.y == best.y || y >= line.y && y < line.y+line.h
		if start := v.boundaryX(line, 0); level && start <= x && start > v.boundaryX(best, 0) {
			index = i
		}
	}
	line := &lines[index]
	return line.start + markdownNearestBoundary(v.lineBoundaries(line), x)
}

// onSelectLine reports whether y is on a line of text that can be selected,
// rather than on a table, an image or the space between blocks.
func (v *MarkdownView) onSelectLine(y float64) bool {
	if v.layout == nil {
		return false
	}
	for _, line := range v.layout.selectLines {
		if y >= line.y && y < line.y+line.h {
			return true
		}
	}
	return false
}

// unitAt returns the word, or the paragraph, at (x, y), as textUnitAt does for
// a textarea. The lines of a code block are paragraphs of their own.
func (v *MarkdownView) unitAt(x, y float64, paragraph bool) (start, end int) {
	offset := v.selectionAt(x, y)
	index, boundary := v.linePosition(offset)
	line := v.layout.selectLines[index]
	before := boundary > 0 && (boundary == utf8.RuneCountInString(line.text) || x < v.boundaryX(&line, boundary))
	// Only the paragraph under the pointer is divided into words.
	text := []rune(v.layout.text)
	first, last := textUnitAt(&textBoundaries{runes: text}, offset, false, true)
	b := segmentText(string(text[first:last]))
	column := offset - first
	if !before {
		column = b.snap(column, false) // the offset may be inside a grapheme
	}
	start, end = textUnitAt(b, column, before, paragraph)
	return first + start, first + end
}

// dragSelectionTo extends the selection to (x, y), by the unit the press
// selected.
func (v *MarkdownView) dragSelectionTo(x, y float64) {
	if v.selUnit.id == "" || v.layout == nil {
		v.selCaret = v.selectionAt(x, y)
		return
	}
	v.selAnchor, v.selCaret = v.selUnit.selection(v.unitAt(x, y, v.selUnit.paragraph))
	v.clampSelection() // the document may have been replaced since the press
}

func markdownNearestBoundary(boundaries []float64, x float64) int {
	if len(boundaries) == 0 {
		return 0
	}
	if x <= boundaries[0] {
		return 0
	}
	for i := 1; i < len(boundaries); i++ {
		if x < (boundaries[i-1]+boundaries[i])/2 {
			return i - 1
		}
	}
	return len(boundaries) - 1
}

// boundaryX is where a boundary of the line is.
func (v *MarkdownView) boundaryX(line *markdownSelectLine, index int) float64 {
	if line.boundaries != nil {
		index = min(max(0, index), len(line.boundaries)-1)
		return line.boundaries[index]
	}
	if index <= 0 {
		return line.x
	}
	for end := range line.text {
		if index == 0 {
			return line.x + v.measureCode(line.text[:end])
		}
		index--
	}
	return line.x + line.w
}

// lineBoundaries are where all boundaries of the line are.
func (v *MarkdownView) lineBoundaries(line *markdownSelectLine) []float64 {
	if line.boundaries != nil {
		return line.boundaries
	}
	boundaries := []float64{line.x}
	for end := range line.text {
		if end > 0 {
			boundaries = append(boundaries, line.x+v.measureCode(line.text[:end]))
		}
	}
	if line.text != "" {
		boundaries = append(boundaries, line.x+line.w)
	}
	return boundaries
}

func (v *MarkdownView) measureCode(text string) float64 {
	return markdownMeasurement(v.ui)(text, markdownCodeSize, markdownCodeWeight, MonospaceFont)
}

func (v *MarkdownView) linePosition(offset int) (index, boundary int) {
	if v.layout == nil || len(v.layout.selectLines) == 0 {
		return 0, 0
	}
	lines := v.layout.selectLines
	for i := range lines {
		length := utf8.RuneCountInString(lines[i].text)
		start := lines[i].start
		if offset <= start+length {
			return i, min(max(0, offset-start), length)
		}
		if i+1 < len(lines) && offset < lines[i+1].start {
			return i, length
		}
	}
	last := len(lines) - 1
	return last, utf8.RuneCountInString(lines[last].text)
}

func (v *MarkdownView) setCaret(offset int, extend bool) {
	if !extend {
		v.selAnchor = offset
	}
	v.selCaret = offset
	v.clampSelection()
}

func (v *MarkdownView) moveCaretVertical(delta int, extend bool) {
	if v.layout == nil || len(v.layout.selectLines) == 0 {
		return
	}
	index, boundary := v.linePosition(v.selCaret)
	if !extend {
		v.selAnchor = v.selCaret
	}
	if !v.selHasGoal {
		v.selGoalX = v.boundaryX(&v.layout.selectLines[index], boundary)
		v.selHasGoal = true
	}
	target := min(max(0, index+delta), len(v.layout.selectLines)-1)
	line := v.layout.selectLines[target]
	v.setCaret(line.start+markdownNearestBoundary(v.lineBoundaries(&line), v.selGoalX), extend)
}

func (v *MarkdownView) key(ui *UI, w *Widget, key Key, mods Modifiers) bool {
	if v.layout == nil || v.content == nil || w.ID != v.content.ID || ui.focused != w.ID {
		return false
	}
	if mods.Control || mods.Meta {
		switch key {
		case KeyA:
			if mods.Shift || mods.Alt {
				return false
			}
			v.SelectAll()
			return true
		case KeyC:
			var err error
			if mods.Shift {
				err = v.CopyMarkdownSelection()
			} else {
				err = v.CopySelection()
			}
			if err != nil {
				ui.emit(w, ClipboardError, err)
			}
			return true
		}
	}
	length := utf8.RuneCountInString(v.layout.text)
	switch key {
	case KeyLeft, KeyRight:
		start, end := v.selectionBounds()
		position := v.selCaret
		if !mods.Shift && start != end {
			position = start
			if key == KeyRight {
				position = end
			}
			v.setCaret(position, false)
			v.selHasGoal = false
			return true
		}
		if key == KeyLeft {
			position--
		} else {
			position++
		}
		v.setCaret(min(max(0, position), length), mods.Shift)
		v.selHasGoal = false
		return true
	case KeyUp, KeyDown, KeyPageUp, KeyPageDown:
		delta := 1
		switch key {
		case KeyUp:
			delta = -1
		case KeyPageUp:
			delta = -10
		case KeyPageDown:
			delta = 10
		}
		v.moveCaretVertical(delta, mods.Shift)
		return true
	case KeyHome, KeyEnd:
		start, end := v.selectionBounds()
		if !mods.Shift && start != end {
			v.setCaret(start, false)
			if key == KeyEnd {
				v.setCaret(end, false)
			}
			v.selHasGoal = false
			return true
		}
		position := 0
		if key == KeyEnd {
			position = length
		}
		if !(mods.Control || mods.Meta) {
			index, _ := v.linePosition(v.selCaret)
			line := v.layout.selectLines[index]
			if key == KeyHome {
				position = line.start
			} else {
				position = line.start + utf8.RuneCountInString(line.text)
			}
		}
		v.setCaret(position, mods.Shift)
		v.selHasGoal = false
		return true
	case KeyEscape:
		v.selAnchor = v.selCaret
		v.selHasGoal = false
		return true
	}
	return false
}

func (v *MarkdownView) paintSelection(r *Renderer, origin Rect) {
	if v.layout == nil {
		return
	}
	start, end := v.selectionBounds()
	if start == end {
		return
	}
	for _, line := range v.layout.selectLines {
		lineStart := line.start
		lineEnd := lineStart + utf8.RuneCountInString(line.text)
		if lineEnd <= lineStart || end <= lineStart || start >= lineEnd {
			continue
		}
		a := max(start, lineStart) - lineStart
		b := min(end, lineEnd) - lineStart
		x1, x2 := v.boundaryX(&line, a), v.boundaryX(&line, b)
		if x2 <= x1 {
			continue
		}
		r.Fill(Rect{X: origin.X + x1, Y: origin.Y + line.y, W: x2 - x1, H: line.h}, 0, alpha(r.Theme.Primary, .24))
	}
}

func (v *MarkdownView) paintCaret(r *Renderer, origin Rect) {
	if v.layout == nil || v.content == nil || v.ui == nil || v.ui.focused != v.content.ID {
		return
	}
	index, boundary := v.linePosition(v.selCaret)
	if index < 0 || index >= len(v.layout.selectLines) {
		return
	}
	line := v.layout.selectLines[index]
	x := v.boundaryX(&line, boundary)
	r.Fill(Rect{X: origin.X + x, Y: origin.Y + line.y + 2, W: 1, H: max(1, line.h-4)}, 0, r.Theme.Primary)
}
