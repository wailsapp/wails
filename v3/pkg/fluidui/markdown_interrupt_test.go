package fluidui

import "testing"

// Hard-wrapped prose can start a line with a number and a full stop. As in
// CommonMark, only a list numbered from 1 may interrupt a paragraph.
func TestMarkdownNumberDoesNotInterruptAParagraph(t *testing.T) {
	for _, source := range []string{
		"The best year was\n1986. A great year.",
		"Call extension\n42) for help.",
		"- The best year was\n  1986. A great year.",
	} {
		document := parseMarkdown(source)
		blocks := document.blocks
		if len(blocks) == 1 && blocks[0].kind == markdownList {
			blocks = blocks[0].items[0].blocks
		}
		if len(blocks) != 1 || blocks[0].kind != markdownParagraph {
			t.Errorf("%q: %d blocks, want one paragraph", source, len(blocks))
		}
	}
}

func TestMarkdownListsThatStillStart(t *testing.T) {
	for source, start := range map[string]int{
		"Steps:\n1. Build\n2. Run":   1,
		"Steps:\n\n3. Build\n4. Run": 3,
		"# Steps\n3. Build\n4. Run":  3,
		"3. Build\n4. Run":           3,
	} {
		blocks := parseMarkdown(source).blocks
		last := blocks[len(blocks)-1]
		if last.kind != markdownList || last.start != start || len(last.items) != 2 {
			t.Errorf("%q: got %+v, want a list of two from %d", source, last, start)
		}
	}
}
