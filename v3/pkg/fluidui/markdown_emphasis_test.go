package fluidui

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// markedMarkdown writes each span with the styles it carries, so that a test
// can state a whole line's parse in one string.
func markedMarkdown(source string) string {
	var out strings.Builder
	for _, span := range parseMarkdownInline(source) {
		marks := ""
		if span.bold {
			marks += "b"
		}
		if span.italic {
			marks += "i"
		}
		if span.strike {
			marks += "s"
		}
		if span.code {
			marks += "c"
		}
		if span.link != "" {
			marks += "l"
		}
		if marks == "" {
			out.WriteString(span.text)
			continue
		}
		out.WriteString("<" + marks + ":" + span.text + ">")
	}
	return out.String()
}

func TestMarkdownEmphasisFollowsCommonMark(t *testing.T) {
	for source, want := range map[string]string{
		// Delimiters that are only characters.
		"2 * 3 * 4 = 24":          "2 * 3 * 4 = 24",
		"a ** b ** c":             "a ** b ** c",
		"use *.go and *.md files": "use *.go and *.md files",
		"**unclosed and *also":    "**unclosed and *also",
		"a_b_c and snake_case_":   "a_b_c and snake_case_",
		"_foo_bar":                "_foo_bar",
		"x ~~ y ~~ z":             "x ~~ y ~~ z",
		"~one~ and ~~~three~~~":   "~one~ and ~~~three~~~",
		"see `a*` and b*":         "see <c:a*> and b*",
		// Emphasis.
		"*a* _b_ **c** __d__ ~~e~~": "<i:a> <i:b> <b:c> <b:d> <s:e>",
		"***both*** end":            "<bi:both> end",
		"**bold _and italic_** end": "<b:bold ><bi:and italic> end",
		"*a **b** c*":               "<i:a ><bi:b><i: c>",
		"**a *b* c**":               "<b:a ><bi:b><b: c>",
		"*foo**bar*":                "<i:foo**bar>",
		"foo*bar*baz":               "foo<i:bar>baz",
		"**a** **b**":               "<b:a> <b:b>",
		"*(see [the docs](u))*":     "<i:(see ><il:the docs><i:)>",
		"***a** b*":                 "<bi:a><i: b>",
		"*a ***b***":                "*a <bi:b>",
		"line *one\ntwo* end":       "line <i:one two> end",
		// Chinese and Japanese have no spaces around the delimiters.
		"これは**重要。**です": "これは<b:重要。>です",
		"中文**（括号）**中文": "中文<b:（括号）>中文",
	} {
		if got := markedMarkdown(source); got != want {
			t.Errorf("%q\n got %q\nwant %q", source, got, want)
		}
	}
}

// A streamed reply is parsed again with every token, so a long run of
// delimiters that never pair must not cost the square of its length.
func TestMarkdownUnpairedDelimitersStayCheap(t *testing.T) {
	source := strings.Repeat("a* _b ~~c ", 20000)
	started := time.Now()
	parseMarkdownInline(source)
	if took := time.Since(started); took > 2*time.Second {
		t.Fatalf("parsing %d bytes took %v", len(source), took)
	}
}

// A rich text document's spans often end in a space, which must not leave the
// emphasis markers beside it unpaired when the document is read back.
func TestRichTextMarkdownRoundTripsSpacesAtTheEndOfASpan(t *testing.T) {
	in := RichTextDocument{Blocks: []RichTextBlock{{Kind: RichTextParagraph, Spans: []RichTextSpan{
		{Text: "bold ", Marks: RichTextBold}, {Text: "plain ~~not struck~~"},
		{Text: " italic", Marks: RichTextItalic}, {Text: " ", Marks: RichTextStrike}, {Text: "end"},
	}}}}
	source := in.Markdown()
	out := ParseRichTextMarkdown(source)
	var text, marked strings.Builder
	for _, span := range out.Blocks[0].Spans {
		text.WriteString(span.Text)
		if span.Marks != 0 {
			marked.WriteString("[" + span.Text + "]")
		}
	}
	if want := "bold plain ~~not struck~~ italic end"; text.String() != want {
		t.Fatalf("text = %q, want %q (from %q)", text.String(), want, source)
	}
	if want := "[bold][italic]"; marked.String() != want {
		t.Fatalf("marked = %q, want %q (from %q)", marked.String(), want, source)
	}
}

// Emphasis that ends in punctuation and runs into a word, or starts with it
// against one, must still pair when it is read back.
func TestRichTextMarkdownRoundTripsEmphasisBesidePunctuation(t *testing.T) {
	spans := []RichTextSpan{
		{Text: "Note:", Marks: RichTextBold}, {Text: "read this, x"},
		{Text: "(twice)", Marks: RichTextItalic}, {Text: "s, a"}, {Text: "-b-", Marks: RichTextStrike}, {Text: "c"},
	}
	source := RichTextDocument{Blocks: []RichTextBlock{{Kind: RichTextParagraph, Spans: spans}}}.Markdown()
	var got []RichTextSpan
	for _, span := range ParseRichTextMarkdown(source).Blocks[0].Spans {
		got = append(got, RichTextSpan{Text: span.Text, Marks: span.Marks})
	}
	if !reflect.DeepEqual(got, spans) {
		t.Fatalf("%q read back as %+v", source, got)
	}
}
