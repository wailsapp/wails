package fluidui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/syntax"
)

type terminalSyntaxClipboard struct{ text string }

func (c *terminalSyntaxClipboard) ReadText() (string, error) { return c.text, nil }
func (c *terminalSyntaxClipboard) WriteText(text string) error {
	c.text = text
	return nil
}

func TestTerminalSyntaxHighlightPreservesCopiedSource(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "term", Bounds: Rect{W: 640, H: 400}, Columns: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	const source = "package demo"
	if _, err := term.Write([]byte("\x1b]777;fluidui;cat;go\a" + source + "\x1b]777;fluidui;end\a")); err != nil {
		t.Fatal(err)
	}

	if got := terminalRowText(term.lines[0]); got != source {
		t.Fatalf("rendered terminal text = %q, want %q", got, source)
	}
	for column := 0; column < len("package"); column++ {
		if term.lines[0][column].syntaxKind != syntax.Keyword {
			t.Fatalf("column %d syntax kind = %v, want keyword", column, term.lines[0][column].syntaxKind)
		}
	}
	for column := len("package "); column < len(source); column++ {
		if term.lines[0][column].syntaxKind != 0 {
			t.Fatalf("identifier column %d unexpectedly has syntax kind %v", column, term.lines[0][column].syntaxKind)
		}
	}

	clipboard := &terminalSyntaxClipboard{}
	ui.Clipboard = clipboard
	term.selection = terminalSelection{anchorRow: 0, anchorCol: 0, activeRow: 0, activeCol: len(source) - 1, active: true}
	if !term.CopySelection() {
		t.Fatal("copy selection failed")
	}
	if clipboard.text != source {
		t.Fatalf("copied source = %q, want unchanged plain text %q", clipboard.text, source)
	}
}
