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
}

func segmentText(value string) *textBoundaries {
	b := &textBoundaries{value: value, runes: []rune(value), stops: []int{0}}
	var s segmenter.Segmenter
	s.Init(b.runes)
	for it := s.GraphemeIterator(); it.Next(); {
		g := it.Grapheme()
		b.stops = append(b.stops, g.Offset+len(g.Text))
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

// lineBreak always retains at least one whole grapheme, even when that grapheme is
// wider than the field. Spaces retain the existing word-wrap preference; a word
// too wide for its line breaks at its punctuation first (text_word_breaks.go).
func (b *textBoundaries) lineBreak(start, end int, width float64, measure func(string) float64) int {
	previous, space := start, start
	var marks wordBreakMarks
	for i := sort.SearchInts(b.stops, start) + 1; i < len(b.stops) && b.stops[i] <= end; i++ {
		next := b.stops[i]
		if measure(string(b.runes[start:next])) > width && previous > start {
			if space > start {
				return space
			}
			if at := marks.best(start); at > start {
				return at
			}
			return previous
		}
		if b.runes[previous] == ' ' {
			space = next
		} else {
			marks.note(b.runes[next-1], next)
		}
		previous = next
	}
	return end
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
