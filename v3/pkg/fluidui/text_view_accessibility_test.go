package fluidui

import (
	"strings"
	"testing"
)

func textViewNode(t *testing.T, ui *UI, id string) AccessibilityNode {
	t.Helper()
	if err := ui.Layout(Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	node := accessibilityNode(t, ui, id+"::lines")
	if node.Role != AccessibilityTextArea || node.Text == nil || !node.Text.ReadOnly || !node.Text.Multiline {
		t.Fatalf("%s is not read-only multiline text: %+v", id, node)
	}
	return node
}

// A text view paints its lines itself, so without a text of its own a screen
// reader finds nothing in it.
func TestTextViewIsReadByScreenReaders(t *testing.T) {
	ui := NewUI()
	view, err := ui.AddTextView(TextViewOptions{ID: "log", Text: "first\r\n\tsecond\xff", Bounds: Rect{W: 300, H: 200}})
	if err != nil {
		t.Fatal(err)
	}
	node := textViewNode(t, ui, "log")
	if want := "first\n    second\ufffd"; node.Text.Value != want {
		t.Fatalf("text = %q, want %q", node.Text.Value, want)
	}
	if node.Actions&(AccessibilitySetText|AccessibilityReplaceText|AccessibilitySetSelection) != 0 {
		t.Fatalf("a preview offers editing: %v", node.Actions)
	}
	if err := view.SetText("changed"); err != nil {
		t.Fatal(err)
	}
	if got := textViewNode(t, ui, "log").Text.Value; got != "changed" {
		t.Fatalf("text = %q after SetText", got)
	}
}

func TestDiffViewIsReadByScreenReaders(t *testing.T) {
	ui := NewUI()
	_, err := ui.AddDiffView(DiffViewOptions{ID: "diff", Bounds: Rect{W: 300, H: 200}, Diff: TextDiff{Lines: []DiffLine{
		{Kind: DiffDelete, Before: 1, Text: "old\n"},
		{Kind: DiffInsert, After: 1, Text: "new\n"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := textViewNode(t, ui, "diff").Text.Value, "1   - old\n  1 + new"; got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
}

func TestToolCallOutputIsReadByScreenReaders(t *testing.T) {
	ui := NewUI()
	if err := ui.AddTree(NewToolCall(ToolCallProps{Name: "Read", Output: "package main", Open: true}).ID("call")); err != nil {
		t.Fatal(err)
	}
	if got := textViewNode(t, ui, "call::output::text").Text.Value; got != "package main" {
		t.Fatalf("output = %q", got)
	}
}

func TestScreenReaderScrollsATextViewToALine(t *testing.T) {
	ui := NewUI()
	view, err := ui.AddTextView(TextViewOptions{ID: "log", Text: strings.Repeat("é\n", 100) + "end", Bounds: Rect{W: 300, H: 200}})
	if err != nil {
		t.Fatal(err)
	}
	node := textViewNode(t, ui, "log")
	// The line at rune 100 is the 51st.
	request := AccessibilityRequest{ID: node.ID, Action: AccessibilityScrollIntoView, Start: 100}
	if !ui.PerformAccessibilityRequest(request) {
		t.Fatal("refused to scroll to a line")
	}
	if got := view.Root().ScrollY; got != 8+50*22 {
		t.Fatalf("scrolled to %v", got)
	}
}
