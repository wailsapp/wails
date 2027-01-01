package fluidui

import (
	"sort"
	"strings"
	"unicode/utf8"
)

// Shortened text is cut between what a reader sees as characters (extended
// grapheme clusters), never between runes: that would take the accent off a
// letter, leave a joined emoji as a different one or halve a flag.

// longestPrefix returns the longest prefix of text, whole characters only, that
// fits accepts, or "" when it accepts none. fits must accept every prefix shorter
// than one it accepts.
func longestPrefix(text string, fits func(prefix string) bool) string {
	ends := graphemeEnds(text)
	n := sort.Search(len(ends), func(i int) bool { return !fits(text[:ends[i]]) })
	if n == 0 {
		return ""
	}
	return text[:ends[n-1]]
}

// graphemePrefix returns the whole characters of text that lie within its first
// limit runes.
func graphemePrefix(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	prefix := ""
	for _, end := range graphemeEnds(text) {
		if limit -= utf8.RuneCountInString(text[len(prefix):end]); limit < 0 {
			break
		}
		prefix = text[:end]
	}
	return prefix
}

// graphemeEnds returns the byte offset just past each character of text.
func graphemeEnds(text string) []int {
	// In ASCII every byte is a character, apart from CR LF. Labels are shortened
	// as they are painted, so this is worth not segmenting.
	ascii := !strings.ContainsRune(text, '\r')
	for i := 0; ascii && i < len(text); i++ {
		ascii = text[i] < utf8.RuneSelf
	}
	if ascii {
		ends := make([]int, len(text))
		for i := range ends {
			ends[i] = i + 1
		}
		return ends
	}
	b := segmentText(text)
	ends := make([]int, 0, len(b.stops)-1)
	offset, at := 0, 0
	for _, stop := range b.stops[1:] {
		// Count bytes in text itself: an invalid byte is one rune of one byte
		// there, but three bytes once converted back.
		for ; at < stop; at++ {
			_, size := utf8.DecodeRuneInString(text[offset:])
			offset += size
		}
		ends = append(ends, offset)
	}
	return ends
}
