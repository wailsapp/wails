package fluidui

import (
	"iter"
	"sort"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/segmenter"
)

// textBoundaries keeps rune offsets at extended grapheme boundaries. The public
// selection API can still address individual runes; interactive caret stops do
// not split combining sequences, flags or joined emoji.
// Widget caches share these snapshots without mutating their rune/stop slices;
// a changed value replaces the snapshot, including during component edits.
type textBoundaries struct {
	value string
	runes []rune
	stops []int
	// breaks marks the offsets a line may end at.
	breaks []bool
}

func segmentText(value string) *textBoundaries {
	b := &textBoundaries{value: value, runes: []rune(value), stops: []int{0}}
	var s segmenter.Segmenter
	s.Init(b.runes)
	for it := s.GraphemeIterator(); it.Next(); {
		g := it.Grapheme()
		b.stops = append(b.stops, g.Offset+len(g.Text))
	}
	const maxInt = int(^uint(0) >> 1)
	n := len(b.runes)
	if n >= maxInt {
		panic("fluidui: text too large")
	}
	b.breaks = make([]bool, n+1)
	for it := s.LineIterator(); it.Next(); {
		line := it.Line()
		b.breaks[line.Offset+len(line.Text)] = true
	}
	return b
}

func textBoundariesFor(w *Widget) *textBoundaries {
	if w.textBoundaries == nil || w.textBoundaries.value != w.Text {
		w.textBoundaries = segmentText(w.Text)
	}
	return w.textBoundaries
}

func (b *textBoundaries) snap(at int, forward bool) int {
	at = max(0, min(len(b.runes), at))
	i := sort.SearchInts(b.stops, at)
	if !forward && b.stops[i] != at {
		i--
	}
	return b.stops[i]
}

func textCaretStop(w *Widget, at int, forward bool) int {
	if w.Kind == InputOTPKind {
		return max(0, min(len([]rune(w.Text)), at))
	}
	return textBoundariesFor(w).snap(at, forward)
}

// paragraphs omits LF and CRLF from the displayed rows while retaining offsets
// in the original text, including the empty row after a final newline.
func (b *textBoundaries) paragraphs() iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		start := 0
		for i, ch := range b.runes {
			if ch != '\n' {
				continue
			}
			end := i
			if end > start && b.runes[end-1] == '\r' {
				end--
			}
			if !yield(start, end) {
				return
			}
			start = i + 1
		}
		yield(start, len(b.runes))
	}
}

// lineBreak ends a row at the last place the Unicode line breaking algorithm
// (UAX #14) allows one that fits: after spaces and hyphens, between Chinese and
// Japanese characters, but not before their closing punctuation. A word with no
// such place is cut between graphemes; a row always keeps at least one of them,
// even when it is wider than the field.
func (b *textBoundaries) lineBreak(start, end int, width float64, measure func(string) float64) int {
	previous, opportunity := start, start
	for i := sort.SearchInts(b.stops, start) + 1; i < len(b.stops) && b.stops[i] <= end; i++ {
		next := b.stops[i]
		if measure(string(b.runes[start:b.hangingEnd(start, next, end)])) > width && previous > start {
			if opportunity > start {
				return opportunity
			}
			return previous
		}
		if b.breaks[next] {
			opportunity = next
		}
		previous = next
	}
	return end
}

// hangingEnd is where the part of the row [start,next) that has to fit ends.
// Spaces before more text hang past the edge. Of those that end a paragraph only
// one does, so that spaces being typed wrap and the caret stays in the field.
func (b *textBoundaries) hangingEnd(start, next, end int) int {
	solid := next
	for solid > start && b.runes[solid-1] == ' ' {
		solid--
	}
	if solid == next {
		return next
	}
	for after := next; after < end; after++ {
		if b.runes[after] != ' ' {
			return solid
		}
	}
	return next - 1
}

func (b *textBoundaries) rowStops(start, end int) []int {
	return b.stops[sort.SearchInts(b.stops, start) : sort.SearchInts(b.stops, end)+1]
}

func wrapMeasuredText(text string, width float64, measure func(string) float64) []string {
	b := segmentText(text)
	var lines []string
	for start, end := range b.paragraphs() {
		if start == end {
			lines = append(lines, "")
		}
		for start < end {
			stop := b.lineBreak(start, end, width, measure)
			lines = append(lines, string(b.runes[start:stop]))
			start = stop
		}
	}
	return lines
}
