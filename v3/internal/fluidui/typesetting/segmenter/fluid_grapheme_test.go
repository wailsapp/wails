package segmenter

import (
	"slices"
	"strings"
	"testing"
)

// Rule GB11 must apply to an emoji that directly follows another one, as well as
// to the first: the Unicode conformance file has no case for it.
func TestJoinedEmojiAfterAnotherEmoji(t *testing.T) {
	for _, text := range [][]string{
		{"👨\u200d👩\u200d👧", "👨\u200d👩\u200d👧", "👨\u200d👩\u200d👧"},
		{"👩\u200d💻", "👩\u200d💻"},
		{"😀", "🏳️\u200d🌈"},
		{"👍🏽", "👩🏽\u200d💻"},
		{"a", "👩\u200d💻", "b", "😀", "👩\u200d💻"},
	} {
		var s Segmenter
		s.Init([]rune(strings.Join(text, "")))
		var got []string
		for it := s.GraphemeIterator(); it.Next(); {
			got = append(got, string(it.Grapheme().Text))
		}
		if !slices.Equal(got, text) {
			t.Errorf("graphemes = %q, want %q", got, text)
		}
	}
}
