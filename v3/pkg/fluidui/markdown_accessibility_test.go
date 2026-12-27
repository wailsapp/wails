package fluidui

import "testing"

// A screen reader speaks the label it is given, so it must be the text on
// screen rather than the Markdown source.
func TestMarkdownIsReadAsTextNotSource(t *testing.T) {
	for _, c := range []struct{ name, source, want string }{
		{"inline styles", "Some **bold**, *italic*, ~~struck~~ and `code`.", "Some bold, italic, struck and code."},
		{"headings and paragraphs", "# Title\n\nFirst line\nsame paragraph.\n\nSubtitle\n--------", "Title\nFirst line same paragraph.\nSubtitle"},
		{"links and images", "See [the guide](https://example.com/a/b) ![a red kite](kite.png)", "See the guide a red kite"},
		{"lists", "- one\n- two\n\n3. three\n4. four", "• one\n• two\n3. three\n4. four"},
		{"nested list", "- one\n  - inner", "• one\n• inner"},
		{"tasks", "- [x] done\n- [ ] to do", "☑ done\n☐ to do"},
		{"quote and rule", "> quoted **text**\n\n---\n\nafter", "quoted text\nafter"},
		{"code block", "```go\nx := a ** b\n```", "x := a ** b"},
		{"table", "| Name | Size |\n|------|-----:|\n| **a** | 1 |", "Name, Size\na, 1"},
		{"escapes and entities", `\*not bold\* &amp; more`, "*not bold* & more"},
		{"empty", "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			ui := NewUI()
			view, err := ui.AddMarkdownView(MarkdownViewOptions{ID: "md", Text: "before"})
			if err != nil {
				t.Fatal(err)
			}
			// Replacing the text, as a streamed reply does, renames the view.
			if err := view.SetText(c.source); err != nil {
				t.Fatal(err)
			}
			if err := ui.Layout(Rect{W: 600, H: 400}); err != nil {
				t.Fatal(err)
			}
			for _, node := range ui.AccessibilityTree() {
				if node.WidgetID == "md::content" {
					if node.Name != c.want {
						t.Fatalf("name = %q, want %q", node.Name, c.want)
					}
					return
				}
			}
			t.Fatal("the document is not in the accessibility tree")
		})
	}
}

func TestMarkdownElementIsReadAsText(t *testing.T) {
	ui := NewUI()
	if err := ui.AddTree(NewMarkdownView(MarkdownViewOptions{Text: "**Hello**", AutoHeight: true}).ID("md")); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	if got := accessibilityNode(t, ui, "md::content").Name; got != "Hello" {
		t.Fatalf("name = %q, want %q", got, "Hello")
	}
}
