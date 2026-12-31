package fluidui

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

// One column a character, so a width is a number of characters.
func columns(s string) float64 { return float64(utf8.RuneCountInString(s)) }

func TestWrappingBreaksWhereTheScriptAllows(t *testing.T) {
	for _, test := range []struct {
		name, text string
		width      float64
		lines      []string
	}{
		{"a line that just fits keeps its last word", "aaa bbb ccc", 7, []string{"aaa bbb ", "ccc"}},
		{"several spaces hang", "aaa bbb   ccc", 7, []string{"aaa bbb   ", "ccc"}},
		{"after a hyphen", "a well-known fact", 8, []string{"a well-", "known ", "fact"}},
		{"Japanese after a Latin word", "Go 言語は速いです", 7, []string{"Go 言語は速", "いです"}},
		{"no line starts with a full stop", "これは本です。次", 6, []string{"これは本で", "す。次"}},
		{"no line starts with a closing bracket", "彼は「本」と言う", 4, []string{"彼は", "「本」と", "言う"}},
		{"a non-breaking space holds", "see 100\u00a0km", 8, []string{"see ", "100\u00a0km"}},
		{"a word wider than the line is cut", "abcdefgh ij", 3, []string{"abc", "def", "gh ", "ij"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := wrapMeasuredText(test.text, test.width, columns)
			if !reflect.DeepEqual(got, test.lines) {
				t.Errorf("wrapped %q at %v to %q, want %q", test.text, test.width, got, test.lines)
			}
			if joined := strings.Join(got, ""); joined != test.text {
				t.Errorf("wrapping lost text: %q", joined)
			}
		})
	}
}

// Spaces typed at the end of a field wrap rather than leave it, so the caret stays
// in sight; only the first may hang.
func TestWrappingSpacesAtTheEndOfAParagraph(t *testing.T) {
	for _, test := range []struct {
		text  string
		width float64
		lines []string
	}{
		{"aaa bbb ", 7, []string{"aaa bbb "}},
		{"abc     ", 3, []string{"abc ", "    "}},
		{"aaa bbb    ", 7, []string{"aaa ", "bbb    "}},
	} {
		if got := wrapMeasuredText(test.text, test.width, columns); !reflect.DeepEqual(got, test.lines) {
			t.Errorf("wrapped %q to %q, want %q", test.text, got, test.lines)
		}
	}
}
