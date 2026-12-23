package fluidui

import "testing"

// GitHub task list items: "[ ]", "[x]" or "[X]" then whitespace start an
// item with a box; anything else stays text.
func TestMarkdownTaskListItems(t *testing.T) {
	doc := parseMarkdown("- [ ] to do\n- [x] done\n- [X] also done\n- [y] not a task\n- [ ]\n- [x]tight\n1. [x] numbered\n")
	if len(doc.blocks) != 2 || doc.blocks[0].kind != markdownList || doc.blocks[1].kind != markdownList {
		t.Fatalf("blocks: %+v", doc.blocks)
	}
	want := []struct {
		task markdownTask
		text string
	}{
		{markdownTaskOpen, "to do"}, {markdownTaskDone, "done"}, {markdownTaskDone, "also done"},
		{markdownNoTask, "[y] not a task"}, {markdownNoTask, "[ ]"}, {markdownNoTask, "[x]tight"},
	}
	items := doc.blocks[0].items
	if len(items) != len(want) {
		t.Fatalf("%d items, want %d", len(items), len(want))
	}
	for i, w := range want {
		if items[i].task != w.task || len(items[i].blocks) != 1 || items[i].blocks[0].text != w.text {
			t.Errorf("item %d: task %d %+v, want %d %q", i, items[i].task, items[i].blocks, w.task, w.text)
		}
	}
	if it := doc.blocks[1].items[0]; it.task != markdownTaskDone || it.blocks[0].text != "numbered" {
		t.Errorf("ordered task: %+v", it)
	}

	// As on GitHub, what follows the marker is paragraph text, never a
	// heading, list or rule; and the marker may end its line.
	doc = parseMarkdown("- [ ] # x\n- [x] ---\n- [x] - dash\n- [X] 1) x\n- [x]\n  next line\n")
	items = doc.blocks[0].items
	for i, w := range []string{"# x", "---", "- dash", "1) x", "next line"} {
		if i >= len(items) || items[i].task != markdownTaskDone && i > 0 || len(items[i].blocks) != 1 ||
			items[i].blocks[0].kind != markdownParagraph || items[i].blocks[0].text != w {
			t.Errorf("item %d: %+v, want a task reading %q", i, items, w)
		}
	}
	if items[0].task != markdownTaskOpen {
		t.Errorf("item 0 is not an open task: %+v", items[0])
	}
}

// The rich-text editor's Markdown keeps tasks, ticks and their exact text
// through export and import, whatever the text looks like.
func TestRichTextTasksRoundTripThroughMarkdown(t *testing.T) {
	texts := []string{"# x", "- dash", "1) x", "---", "plain", "**bold** start"}
	var in RichTextDocument
	for i, text := range texts {
		in.Blocks = append(in.Blocks, RichTextBlock{Kind: RichTextTask, Checked: i%2 == 0, Spans: []RichTextSpan{{Text: text}}})
	}
	out := ParseRichTextMarkdown(in.Markdown())
	if len(out.Blocks) != len(texts) {
		t.Fatalf("%d blocks back from %q, want %d", len(out.Blocks), in.Markdown(), len(texts))
	}
	for i, b := range out.Blocks {
		if b.Kind != RichTextTask || b.Checked != (i%2 == 0) || blockText(b) != texts[i] {
			t.Errorf("block %d: %s checked=%v %q, want a task checked=%v %q", i, b.Kind, b.Checked, blockText(b), i%2 == 0, texts[i])
		}
	}
}

// A task item gets a box where its bullet would be, and no bullet.
func TestMarkdownTaskListLayout(t *testing.T) {
	ui := NewUI()
	view, err := ui.AddMarkdownView(MarkdownViewOptions{ID: "tasks", Text: "- [x] done\n- [ ] to do\n- plain", Bounds: Rect{W: 400, H: 200}})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 400, H: 200}); err != nil {
		t.Fatal(err)
	}
	var kinds []markdownBoxKind
	for _, b := range view.layout.boxes {
		if b.kind == markdownBoxTaskOpen || b.kind == markdownBoxTaskDone {
			kinds = append(kinds, b.kind)
		}
	}
	if len(kinds) != 2 || kinds[0] != markdownBoxTaskDone || kinds[1] != markdownBoxTaskOpen {
		t.Fatalf("task boxes: %v", kinds)
	}
	bullets := 0
	for _, line := range view.layout.lines {
		for _, run := range line.runs {
			if run.text == "•" {
				bullets++
			}
			if run.text == "[x]" || run.text == "[" {
				t.Fatalf("the marker was drawn as text: %q", run.text)
			}
		}
	}
	if bullets != 1 {
		t.Fatalf("%d bullets, want 1 (for the plain item)", bullets)
	}
}

func blockText(b RichTextBlock) string {
	out := ""
	for _, s := range b.Spans {
		out += s.Text
	}
	return out
}
