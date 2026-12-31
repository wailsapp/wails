package fluidui

import (
	"math/rand"
	"strings"
	"testing"
)

// sameRichMarkdownBlocks reports how d reads back from its Markdown, if not as
// written.
func sameRichMarkdownBlocks(t *testing.T, d RichTextDocument) {
	t.Helper()
	source := d.Markdown()
	got := ParseRichTextMarkdown(source)
	describe := func(d RichTextDocument) string {
		var out strings.Builder
		for _, b := range d.Normalized().Blocks {
			var text strings.Builder
			for _, s := range b.Spans {
				text.WriteString(s.Text)
			}
			level := 0
			if b.Kind == RichTextHeading {
				level = b.Level
			}
			out.WriteString(string(b.Kind) + " " + string(rune('0'+level)) + string(rune('0'+b.Indent)))
			if b.Ordered {
				out.WriteString(" ordered")
			}
			if b.Checked {
				out.WriteString(" checked")
			}
			out.WriteString(" " + strings.ReplaceAll(text.String(), "\t", `\t`) + "\n")
		}
		return out.String()
	}
	if want, have := describe(d), describe(got); want != have {
		t.Errorf("Markdown %q reads back as\n%s\nwant\n%s", source, have, want)
	}
}

func richBlock(kind RichTextBlockKind, text string) RichTextBlock {
	b := RichTextBlock{Kind: kind, Spans: []RichTextSpan{{Text: text}}}
	if kind == RichTextHeading {
		b.Level = 2
	}
	return b
}

// Text that looks like a block marker stays text.
func TestRichTextMarkdownRoundTripsTextLikeABlockMarker(t *testing.T) {
	texts := []string{
		"1986. A great year", "42) Answer", "# not a heading", "## nor this", "#",
		"- not a list", "+ nor this", "-\tnor with a tab", "- - -", "---", "===",
		"    not code", "\tnor this", " one space",
		"AT&T &amp; &copy; &#96; a & b",
	}
	for _, kind := range []RichTextBlockKind{RichTextParagraph, RichTextQuote, RichTextList, RichTextTask, RichTextHeading} {
		for _, text := range texts {
			sameRichMarkdownBlocks(t, RichTextDocument{Blocks: []RichTextBlock{richBlock(kind, text)}})
		}
	}
	for _, text := range []string{"C #", "issue ##", "#", "###", "F#", "trailing ", " leading"} {
		sameRichMarkdownBlocks(t, RichTextDocument{Blocks: []RichTextBlock{richBlock(RichTextHeading, text)}})
	}
}

// A paragraph after a list was read as the rest of its last item.
func TestRichTextMarkdownEndsAList(t *testing.T) {
	for _, kind := range []RichTextBlockKind{RichTextList, RichTextTask} {
		sameRichMarkdownBlocks(t, RichTextDocument{Blocks: []RichTextBlock{
			richBlock(kind, "one"), richBlock(kind, "two"),
			richBlock(RichTextParagraph, "After the list."),
		}})
	}
}

// A code block is one document block a line, and one fence in Markdown.
func TestRichTextMarkdownWritesACodeBlockAsOneFence(t *testing.T) {
	d := ParseRichTextMarkdown("```\nfunc main() {\n\n\tprintln()\n}\n```\n\ndone")
	if got, want := d.Markdown(), "```\nfunc main() {\n\n\tprintln()\n}\n```\n\ndone\n\n"; got != want {
		t.Errorf("Markdown() = %q, want %q", got, want)
	}
	// A fence inside the code does not close the block.
	sameRichMarkdownBlocks(t, ParseRichTextMarkdown("````\n```\ncode\n```\n````"))
}

// Indentation that Markdown cannot express does not turn text into code.
func TestRichTextMarkdownKeepsIndentedTextText(t *testing.T) {
	for _, kind := range []RichTextBlockKind{RichTextParagraph, RichTextList} {
		b := richBlock(kind, "text")
		b.Indent = 3
		source := RichTextDocument{Blocks: []RichTextBlock{b}}.Markdown()
		got := ParseRichTextMarkdown(source).Blocks
		if len(got) != 1 || got[0].Kind != kind {
			t.Errorf("Markdown %q reads back as %+v, want one %s", source, got, kind)
		}
	}
}

func TestRichTextMarkdownRoundTripsMixedBlocks(t *testing.T) {
	kinds := []RichTextBlockKind{RichTextParagraph, RichTextHeading, RichTextQuote, RichTextList, RichTextTask, RichTextCodeBlock}
	words := []string{"a", "1.", "2)", "-", "+", "#", "=", "|", " ", "&", "amp;", ".", "```"}
	random := rand.New(rand.NewSource(1))
	for range 20000 {
		var d RichTextDocument
		indent := -1
		for range 1 + random.Intn(4) {
			var text strings.Builder
			for range 1 + random.Intn(5) {
				text.WriteString(words[random.Intn(len(words))])
			}
			b := richBlock(kinds[random.Intn(len(kinds))], text.String())
			// Spaces at the end of a line, and blank lines, are not kept.
			if b.Kind != RichTextCodeBlock && b.Kind != RichTextHeading {
				b.Spans[0].Text = strings.TrimRight(b.Spans[0].Text, " ") + "z"
			}
			if b.Kind == RichTextHeading && strings.TrimSpace(b.Spans[0].Text) == "" {
				b.Spans[0].Text = "z"
			}
			if b.Kind == RichTextList || b.Kind == RichTextTask {
				indent = random.Intn(indent + 2)
				b.Indent = indent
				b.Ordered = b.Kind == RichTextList && random.Intn(2) == 0
				b.Checked = b.Kind == RichTextTask && random.Intn(2) == 0
			} else {
				indent = -1
			}
			d.Blocks = append(d.Blocks, b)
		}
		sameRichMarkdownBlocks(t, d)
		if t.Failed() {
			return
		}
	}
}
