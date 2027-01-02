package fluidui

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// tenPerRune makes widths easy to read: every rune is ten units wide.
func tenPerRune(text string, _ float64, _ int, _ FontFamily) float64 {
	return 10 * float64(utf8.RuneCountInString(text))
}

func markdownWrappedLines(spans []markdownInline, width float64) []string {
	c := &markdownLayoutContext{layout: &markdownLayout{}, measure: tenPerRune}
	c.inline(spans, 0, 0, width, 14, 21, 400)
	var lines []string
	for _, line := range c.layout.lines {
		var b strings.Builder
		for _, run := range line.runs {
			b.WriteString(run.text)
		}
		lines = append(lines, b.String())
	}
	return lines
}

func TestMarkdownWrapsWhereTheScriptAllows(t *testing.T) {
	plain := func(text string) []markdownInline { return []markdownInline{{text: text, linkIndex: -1}} }
	tests := []struct {
		name  string
		spans []markdownInline
		width float64
		want  []string
	}{
		{"Japanese after a Latin word fills the first line", plain("Go 言語は楽しいです"), 60, []string{"Go 言語は", "楽しいです"}},
		{"a line does not start with a full stop", plain("言語は楽しい。"), 60, []string{"言語は楽し", "い。"}},
		{"a hyphenated word breaks after its hyphen", plain("a well-known fact"), 80, []string{"a well-", "known ", "fact"}},
		{"punctuation stays with the bold word before it", []markdownInline{
			{text: "say ", linkIndex: -1}, {text: "hello", bold: true, linkIndex: -1}, {text: ", all", linkIndex: -1},
		}, 90, []string{"say ", "hello, ", "all"}},
		{"a long word is not cut inside a grapheme", plain("e\u0301e\u0301e\u0301"), 30, []string{"e\u0301", "e\u0301", "e\u0301"}},
		{"a flag stays whole", plain("🇬🇧🇯🇵"), 30, []string{"🇬🇧", "🇯🇵"}},
		{"a word with nowhere to break still fits", plain("abcdefgh"), 30, []string{"abc", "def", "gh"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := markdownWrappedLines(test.spans, test.width); !slices.Equal(got, test.want) {
				t.Fatalf("lines = %q, want %q", got, test.want)
			}
		})
	}
}

// A word split only by the wrapper is still drawn and selected as one run.
func TestMarkdownKeepsAWordOnOneLineInOneRun(t *testing.T) {
	c := &markdownLayoutContext{layout: &markdownLayout{}, measure: tenPerRune}
	c.inline([]markdownInline{{text: "言語は well-known", linkIndex: -1}}, 0, 0, 400, 14, 21, 400)
	var runs []string
	for _, run := range c.layout.lines[0].runs {
		runs = append(runs, run.text)
	}
	if want := []string{"言語は", " ", "well-known"}; !slices.Equal(runs, want) {
		t.Fatalf("runs = %q, want %q", runs, want)
	}
}

func TestMarkdownCodeIsNotCutInsideAGrapheme(t *testing.T) {
	source := "a🇬🇧e\u0301"
	measure := func(text string) float64 { return tenPerRune(text, 13, 400, MonospaceFont) }
	var got []string
	for _, chunk := range wrapMarkdownCode(source, measure(source), 20, measure) {
		if !strings.HasPrefix(source[chunk.start:], chunk.text) {
			t.Fatalf("chunk %q does not start at byte %d", chunk.text, chunk.start)
		}
		got = append(got, chunk.text)
	}
	if want := []string{"a", "🇬🇧", "e\u0301"}; !slices.Equal(got, want) {
		t.Fatalf("chunks = %q, want %q", got, want)
	}
}

// Runs made of several parts are measured whole, as they are drawn, and what
// follows them moves to match.
func TestMarkdownRunsOfSeveralPartsAreMeasuredWhole(t *testing.T) {
	kerned := func(text string, size float64, weight int, family FontFamily) float64 {
		return tenPerRune(text, size, weight, family) - float64(utf8.RuneCountInString(text)-1)
	}
	c := &markdownLayoutContext{layout: &markdownLayout{}, measure: kerned}
	c.inline([]markdownInline{{text: "well-known a-b c", linkIndex: -1}}, 0, 0, 400, 14, 21, 400)
	at := 0.0
	for _, run := range c.layout.lines[0].runs {
		if want := kerned(run.text, 14, 400, SansFont); run.x != at || run.w != want {
			t.Fatalf("run %q at %g wide %g, want at %g wide %g", run.text, run.x, run.w, at, want)
		}
		at += run.w
	}
}
