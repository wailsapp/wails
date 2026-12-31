package fluidui

import (
	"math"
	"strings"
	"unicode/utf8"
)

// terminalReadingRows is how much of a long scrollback a screen reader is given
// at once, so that each new line of output does not copy the whole history.
const terminalReadingRows = 1000

// terminalReadingCache is the screen as a screen reader last got it, kept until
// the output or the rows around the view change.
type terminalReadingCache struct {
	content *AccessibilityTextContent
	// first and end are the rows of the buffer that content holds.
	first, end int
	caret      int
	stale      bool
}

// terminalReading gives screen readers a Terminal's screen and scrollback. It is
// separate so that the methods of AccessibilityTextSource stay out of
// Terminal's API.
type terminalReading struct{ terminal *Terminal }

// AccessibilityText is the text on the screen and the scrollback around it, with
// the caret at the terminal's cursor.
func (s terminalReading) AccessibilityText() AccessibilityTextSnapshot {
	t := s.terminal
	s.refresh()
	c := &t.reading
	return AccessibilityTextSnapshot{Value: c.content.Value(), Content: c.content, Anchor: c.caret, Caret: c.caret,
		ReadOnly: true, Multiline: true}
}

func (s terminalReading) refresh() {
	t := s.terminal
	c := &t.reading
	// A synchronised update is not drawn until it ends, nor is it read.
	if t.syncFrame != nil {
		if c.content == nil {
			c.content, c.stale = &AccessibilityTextContent{}, true
		}
		return
	}
	first, end := s.rows()
	if c.content != nil && !c.stale && c.first == first && c.end == end {
		return
	}
	var out strings.Builder
	out.Grow((end - first) * (min(t.columns, 80) + 1))
	length, caret := 0, -1
	for row := first; row < end; row++ {
		if row > first {
			out.WriteByte('\n')
			length++
		}
		column := -1
		if row == t.cursorY {
			column = t.cursorX
		}
		written, before := writeSpokenRow(&out, t.lines[row], column)
		if before >= 0 {
			caret = length + before
		}
		length += written
	}
	if caret < 0 {
		// The cursor is outside the rows being read.
		caret = length
		if t.cursorY < first {
			caret = 0
		}
	}
	// Invalid bytes are replaced, which cannot fail to make a payload.
	content, _ := NewAccessibilityTextContent(strings.ToValidUTF8(out.String(), "\ufffd"), nil)
	*c = terminalReadingCache{content: content, first: first, end: end, caret: min(caret, content.length)}
}

// rows is the range of the buffer to read: up to the last output, or around the
// view when it is scrolled further back than that reaches.
func (s terminalReading) rows() (first, end int) {
	t := s.terminal
	end = len(t.lines)
	for end > 0 && end-1 > t.cursorY && terminalRowBlank(t.lines[end-1]) {
		end--
	}
	first = max(0, end-terminalReadingRows)
	if view := max(0, int(math.Floor((t.root.ScrollY-8)/t.lineH))); view < first {
		first = view
		end = min(end, first+terminalReadingRows)
	}
	return first, end
}

// spokenCell is what a screen reader gets for a cell. Concealed text, such as a
// password typed at a prompt, reads as the blanks it is drawn as. The second
// cell of a wide character has nothing of its own.
func spokenCell(cell *terminalCell) string {
	switch {
	case cell.style.conceal:
		return " "
	case cell.continuation:
		return ""
	case cell.text == "":
		return " "
	}
	return cell.text
}

// writeSpokenRow writes a row without its trailing blanks and returns the number
// of characters written. With a cursor column of 0 or more the row is kept as far
// as the cursor, and before is the number of characters ahead of it; otherwise
// before is -1.
func writeSpokenRow(out *strings.Builder, cells []terminalCell, column int) (written, before int) {
	before = -1
	ahead, blanks := 0, 0
	flush := func(n int) {
		for range n {
			out.WriteByte(' ')
		}
		written += n
		blanks -= n
	}
	for i := range cells {
		if i == column {
			before = ahead
		}
		text := spokenCell(&cells[i])
		if text == " " {
			blanks++
			ahead++
			continue
		}
		if text != "" {
			flush(blanks)
			out.WriteString(text)
			count := utf8.RuneCountInString(text)
			written += count
			ahead += count
		}
	}
	if column >= len(cells) {
		before = ahead + column - len(cells)
	}
	if before > written {
		flush(before - written)
	}
	return written, before
}

func terminalRowBlank(cells []terminalCell) bool {
	for i := range cells {
		if text := spokenCell(&cells[i]); text != "" && text != " " {
			return false
		}
	}
	return true
}

// PerformAccessibilityTextRequest scrolls to the line holding the character a
// screen reader asks to see. The screen cannot be selected or changed.
func (s terminalReading) PerformAccessibilityTextRequest(r AccessibilityRequest) bool {
	t := s.terminal
	c := &t.reading
	if r.Action != AccessibilityScrollIntoView || c.content == nil || r.Start < 0 || r.Start > c.content.length {
		return false
	}
	row, offset := c.first, 0
	for _, char := range c.content.Value() {
		if offset == r.Start {
			break
		}
		if char == '\n' {
			row++
		}
		offset++
	}
	top := 8 + float64(row)*t.lineH
	t.ui.scrollIntoView(t.root)
	if view := t.ui.scrollViewport(t.root); top < t.root.ScrollY || top+t.lineH > t.root.ScrollY+view.H {
		return t.ui.ScrollTo(t.root.ID, t.root.ScrollX, top) == nil
	}
	return true
}
