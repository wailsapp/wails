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

func TestMarkdownTableCellsReachScreenReaders(t *testing.T) {
	ui := NewUI()
	view, err := ui.AddMarkdownView(MarkdownViewOptions{
		ID:   "markdown-table-cells",
		Text: "| Name | Size |\n| :--- | ---: |\n| a.go | **12** |\n| b.go | |",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 520, H: 320}); err != nil {
		t.Fatal(err)
	}
	table := view.tableWidgets[0]
	find := func(key string) AccessibilityNode {
		t.Helper()
		for _, node := range ui.AccessibilityTree() {
			if node.WidgetID == table.ID+"::a11y:"+key {
				return node
			}
		}
		t.Fatalf("no accessibility node %q", key)
		return AccessibilityNode{}
	}
	var owner AccessibilityNode
	for _, node := range ui.AccessibilityTree() {
		if node.WidgetID == table.ID {
			owner = node
		}
	}
	if owner.Role != AccessibilityTable || owner.RowCount != 2 || owner.ColumnCount != 2 {
		t.Fatalf("table = %s with %d rows and %d columns", owner.Role, owner.RowCount, owner.ColumnCount)
	}
	header := find("column:1")
	if header.Role != AccessibilityColumnHeader || header.Name != "Size" || header.ColumnIndex != 1 || header.Parent != owner.ID {
		t.Fatalf("column header = %+v", header)
	}
	row, cell := find("row:0"), find("cell:0:1")
	if row.Role != AccessibilityRow || row.Parent != owner.ID {
		t.Fatalf("row = %+v", row)
	}
	if cell.Role != AccessibilityCell || cell.Name != "12" || cell.Description != "Size" || cell.Parent != row.ID || cell.RowIndex != 0 || cell.ColumnIndex != 1 {
		t.Fatalf("cell = %+v", cell)
	}
	if empty := find("cell:1:1"); empty.Name != "" || empty.RowIndex != 1 {
		t.Fatalf("empty cell = %+v", empty)
	}
	if cell.Offscreen || cell.Bounds.X < header.Bounds.X-.5 || cell.Bounds.Y < header.Bounds.Y+header.Bounds.H-.5 ||
		cell.Bounds.X+cell.Bounds.W > owner.Bounds.X+owner.Bounds.W+.5 || cell.Bounds.Y+cell.Bounds.H > owner.Bounds.Y+owner.Bounds.H+.5 {
		t.Fatalf("cell bounds %+v, header %+v, table %+v", cell.Bounds, header.Bounds, owner.Bounds)
	}
	if !ui.PerformAccessibilityRequest(AccessibilityRequest{ID: cell.ID, Action: AccessibilityFocus}) {
		t.Fatal("focusing a cell was refused")
	}
	if ui.Focused() != table.ID || !find("cell:0:1").Focused || find("cell:1:1").Focused {
		t.Fatalf("focus did not move to the cell; focused widget %q", ui.Focused())
	}
	ui.KeyDown(KeyDown, false)
	if !find("cell:1:1").Focused || find("cell:0:1").Focused {
		t.Fatal("the focused cell did not follow the arrow keys")
	}
	if err = view.SetText("No table now."); err != nil {
		t.Fatal(err)
	}
	if ui.PerformAccessibilityRequest(AccessibilityRequest{ID: cell.ID, Action: AccessibilityFocus}) {
		t.Fatal("a removed cell accepted a request")
	}
}
