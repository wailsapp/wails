package fluidui

import (
	"reflect"
	"testing"
	"unicode/utf8"
)

// A word too wide for its line breaks after its last "@" or "/" that fits,
// else after other punctuation, and only then at a letter; text that breaks
// between words, and words that fit, are unchanged.
func TestLongWordsBreakAtTheirPunctuation(t *testing.T) {
	measure := func(s string) float64 { return float64(utf8.RuneCountInString(s)) * 7 }
	for _, c := range []struct {
		name  string
		text  string
		runes int // the line's width, in characters
		want  []string
	}{
		{"an email breaks after its @", "katherine.johnson@example.com", 22, []string{"katherine.johnson@", "example.com"}},
		{"an email narrower than its name breaks at a dot", "katherine.johnson@example.com", 14, []string{"katherine.", "johnson@", "example.com"}},
		{"a web address breaks after its last slash that fits", "example.com/tenants/katherine", 22, []string{"example.com/tenants/", "katherine"}},
		{"@ and / come before a later dot", "ab@cd.ef.gh.ij", 12, []string{"ab@", "cd.ef.gh.ij"}},
		{"a hyphen or underscore breaks too", "unit_reference-number", 16, []string{"unit_reference-", "number"}},
		{"a word without punctuation breaks at a letter", "abcdefghijklmnop", 10, []string{"abcdefghij", "klmnop"}},
		{"words wrap between themselves as before", "ada.lovelace@example.com is late", 25, []string{"ada.lovelace@example.com ", "is late"}},
		{"a word that fits its own line moves down whole", "to katherine@example.com", 21, []string{"to ", "katherine@example.com"}},
		{"punctuation at the start never empties a line", "@abcdefghijkl", 8, []string{"@abcdefg", "hijkl"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := wrapMeasuredText(c.text, float64(c.runes)*7, measure); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("%q at %d characters: %q; want %q", c.text, c.runes, got, c.want)
			}
		})
	}
}
