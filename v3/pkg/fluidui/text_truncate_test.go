package fluidui

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// Each of these is one character made of several runes: a decomposed accent (as
// macOS file names have), a joined emoji, a flag and an Indic syllable.
var clusters = []string{"e\u0301", "👨‍👩‍👧", "🇬🇧", "क्षि"}

func TestShortenedTextKeepsCharactersWhole(t *testing.T) {
	r := responsiveTextRenderer(t, 400, 1, NeutralLight())
	shorteners := map[string]func(text string, width float64) string{
		"text and buttons": func(text string, width float64) string { return r.ellipsize(text, 14, 400, width) },
		"widgets":          func(text string, width float64) string { return fitText(r, text, width, 14, 400) },
		"flow nodes":       func(text string, width float64) string { return fitNodeLabel(r, text, 14, width) },
		"treemap":          func(text string, width float64) string { return chartTreemapFit(r, text, 14, 400, width) },
		"pdf viewer":       func(text string, width float64) string { return fitLabel(r, text, width, 14, 400) },
	}
	for name, shorten := range shorteners {
		for _, cluster := range clusters {
			text := strings.Repeat(cluster, 6)
			full, _ := r.Measure(text, 14, 600)
			for width := 1.0; width < full; width++ {
				shown := shorten(text, width)
				kept := strings.TrimSuffix(shown, "…")
				if kept != text && strings.Repeat(cluster, strings.Count(kept, cluster)) != kept {
					t.Errorf("%s: %q cut to width %v gives %q, which splits %q", name, text, width, shown, cluster)
					break
				}
			}
		}
	}
}

func TestGraphemePrefix(t *testing.T) {
	for _, test := range []struct {
		text  string
		limit int
		want  string
	}{
		{"abc", 5, "abc"},
		{"abc", 2, "ab"},
		{"abc", 0, ""},
		{"ab\r\nc", 3, "ab"},
		{"ae\u0301", 2, "a"},
		{"a👨‍👩‍👧b", 5, "a"},
		{"a👨‍👩‍👧b", 6, "a👨‍👩‍👧"},
	} {
		if got := graphemePrefix(test.text, test.limit); got != test.want {
			t.Errorf("graphemePrefix(%q, %d) = %q, want %q", test.text, test.limit, got, test.want)
		}
	}
}

// Error text can hold bytes that are not UTF-8; offsets must still be into it.
func TestGraphemeEndsOfInvalidText(t *testing.T) {
	const text = "a\xff\xfeé"
	ends := graphemeEnds(text)
	if !slices.IsSorted(ends) || len(ends) == 0 || ends[len(ends)-1] != len(text) {
		t.Fatalf("ends = %v for %d bytes", ends, len(text))
	}
	if got := graphemePrefix(text, 2); !strings.HasPrefix(text, got) || utf8.RuneCountInString(got) > 2 {
		t.Fatalf("prefix = %q", got)
	}
}

func TestFlowNodeInitialIsAWholeCharacter(t *testing.T) {
	for name, want := range map[string]string{
		"database": "D", " éclair": "É", "e\u0301clair": "E\u0301", "ωmega": "Ω", "🇬🇧 office": "🇬🇧", " ": "?",
	} {
		if got := initialNodeIcon(name); got != want {
			t.Errorf("initialNodeIcon(%q) = %q, want %q", name, got, want)
		}
	}
}
