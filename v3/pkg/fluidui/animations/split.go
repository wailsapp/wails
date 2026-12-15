package animations

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/segmenter"
)

// SplitMode selects how text is divided for per-unit animation.
type SplitMode uint8

const (
	// SplitNone leaves text as one unit.
	SplitNone SplitMode = iota
	// SplitGraphemes separates extended grapheme clusters, so emoji, flags and
	// combining marks stay intact.
	SplitGraphemes
	// SplitWords separates words, attaching following whitespace to the word
	// that precedes it so line-breaking stays natural.
	SplitWords
	// SplitLines separates lines, keeping the newline with its line.
	SplitLines
)

// Unit is a byte range in the split string.
type Unit struct {
	Start, End int
	Text       string
}

// Split divides text without changing it. Concatenating every Unit.Text
// reproduces the input exactly. An empty string yields no units.
func Split(text string, mode SplitMode) []Unit {
	if text == "" {
		return nil
	}
	switch mode {
	case SplitGraphemes:
		return splitGraphemes(text)
	case SplitWords:
		return splitWords(text)
	case SplitLines:
		return splitLines(text)
	default:
		return []Unit{{Start: 0, End: len(text), Text: text}}
	}
}

// UnitCount returns the number of animation units without allocating the full
// slice where possible.
func UnitCount(text string, mode SplitMode) int {
	switch mode {
	case SplitGraphemes:
		var s segmenter.Segmenter
		s.Init([]rune(text))
		n := 0
		for it := s.GraphemeIterator(); it.Next(); {
			n++
		}
		return n
	case SplitWords:
		return len(splitWords(text))
	case SplitLines:
		return len(splitLines(text))
	default:
		if text == "" {
			return 0
		}
		return 1
	}
}

func splitGraphemes(text string) []Unit {
	runes := []rune(text)
	byteOffsets := make([]int, len(runes)+1)
	at := 0
	for i, r := range runes {
		byteOffsets[i] = at
		at += utf8.RuneLen(r)
	}
	byteOffsets[len(runes)] = at
	var s segmenter.Segmenter
	s.Init(runes)
	units := make([]Unit, 0, len(runes))
	for it := s.GraphemeIterator(); it.Next(); {
		g := it.Grapheme()
		start := byteOffsets[g.Offset]
		end := byteOffsets[min(len(runes), g.Offset+len(g.Text))]
		units = append(units, Unit{Start: start, End: end, Text: text[start:end]})
	}
	return units
}

func splitWords(text string) []Unit {
	units := make([]Unit, 0, len(text)/4+1)
	start := -1
	spaceStart := -1
	for i, r := range text {
		space := unicode.IsSpace(r)
		switch {
		case !space && start < 0:
			// Leading whitespace belongs to the first word so concatenating
			// every unit still reproduces the input exactly.
			if i > 0 {
				start = 0
			} else {
				start = i
			}
			spaceStart = -1
		case space && start >= 0 && spaceStart < 0:
			spaceStart = i
		case !space && spaceStart >= 0:
			// The whitespace belongs to the previous word, matching natural
			// line breaking; begin the next unit at this rune.
			units = append(units, Unit{Start: start, End: i, Text: text[start:i]})
			start, spaceStart = i, -1
		}
	}
	if start >= 0 {
		end := len(text)
		units = append(units, Unit{Start: start, End: end, Text: text[start:end]})
	}
	// A string of only whitespace still animates as one unit rather than
	// silently rendering nothing.
	if len(units) == 0 {
		units = append(units, Unit{Start: 0, End: len(text), Text: text})
	}
	return units
}

func splitLines(text string) []Unit {
	units := make([]Unit, 0, strings.Count(text, "\n")+1)
	start := 0
	for i := 0; i < len(text); i++ {
		if text[i] != '\n' {
			continue
		}
		units = append(units, Unit{Start: start, End: i + 1, Text: text[start : i+1]})
		start = i + 1
	}
	if start < len(text) {
		units = append(units, Unit{Start: start, End: len(text), Text: text[start:]})
	}
	if len(units) == 0 {
		units = append(units, Unit{Start: 0, End: len(text), Text: text})
	}
	return units
}

// Stagger returns the delay for unit index given a per-unit interval and an
// optional direction (-1 reverses the order). Index is clamped to nonnegative.
func Stagger(index int, each float64, direction int) float64 {
	if index < 0 {
		index = 0
	}
	if each < 0 {
		each = 0
	}
	if direction < 0 {
		return -float64(index) * each
	}
	return float64(index) * each
}

// StaggerTimes returns delay*index intervals for count units.
func StaggerTimes(count int, each, delay float64) []float64 {
	if count <= 0 {
		return nil
	}
	times := make([]float64, count)
	for i := range times {
		times[i] = delay + float64(i)*max(0, each)
	}
	return times
}

// StaggerDelays maps a count to normalized stagger fractions. It is convenient
// for CSS-style plans where the total stagger is known: the last unit starts at
// fraction, the first at zero.
func StaggerFractions(count int, fraction float64) []float64 {
	if count <= 0 {
		return nil
	}
	out := make([]float64, count)
	if count == 1 {
		return out
	}
	for i := range out {
		out[i] = fraction * float64(i) / float64(count-1)
	}
	return out
}
