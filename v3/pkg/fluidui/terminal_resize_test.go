package fluidui

import "testing"

func TestTerminalResizeKeepsRedrawnPromptAtTop(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "term", Bounds: Rect{W: 1280, H: 800}, Columns: 120, Rows: 32,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("$ ")); err != nil {
		t.Fatal(err)
	}

	for _, geometry := range [][2]int{{101, 26}, {112, 29}, {86, 22}, {120, 32}} {
		if err := term.Resize(geometry[0], geometry[1]); err != nil {
			t.Fatal(err)
		}
		if _, err := term.Write([]byte("\r\x1b[K\r$ ")); err != nil {
			t.Fatal(err)
		}
		if term.cursorY != 0 {
			t.Fatalf("prompt moved to row %d after resize to %dx%d", term.cursorY, geometry[0], geometry[1])
		}
		if got := terminalRowText(term.lines[0]); got != "$ " {
			t.Fatalf("prompt row after resize to %dx%d = %q, want %q", geometry[0], geometry[1], got, "$ ")
		}
		for row := 1; row < len(term.lines); row++ {
			if got := terminalRowText(term.lines[row]); got != "" {
				t.Fatalf("resize redraw left unexpected text on row %d: %q", row, got)
			}
		}
	}
}

func TestTerminalResizeKeepsBothAlternateScreenBuffersInSync(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "resize-buffers", Columns: 12, Rows: 4})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("main screen\x1b[?47hALT SCREEN\x1b[?47l")); err != nil {
		t.Fatal(err)
	}
	if err := term.Resize(8, 3); err != nil {
		t.Fatal(err)
	}
	if term.altScreen == nil || len(term.altScreen.lines) < term.rows {
		t.Fatalf("cached alternate buffer has %d rows after resize, want at least %d", len(term.altScreen.lines), term.rows)
	}
	for row, line := range term.altScreen.lines {
		if len(line) > term.columns {
			t.Fatalf("cached alternate row %d has %d columns after resize, want at most %d", row, len(line), term.columns)
		}
	}
	if _, err := term.Write([]byte("\x1b[?47h")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "ALT SCRE" {
		t.Fatalf("alternate contents after resize = %q, want truncated text %q", got, "ALT SCRE")
	}
	if err := term.Resize(15, 6); err != nil {
		t.Fatal(err)
	}
	if term.mainScreen == nil || len(term.mainScreen.lines) < term.rows {
		t.Fatalf("cached main buffer has %d rows after active-alt resize, want at least %d", len(term.mainScreen.lines), term.rows)
	}
	for row, line := range term.mainScreen.lines {
		if len(line) > term.columns {
			t.Fatalf("cached main row %d has %d columns after resize, want at most %d", row, len(line), term.columns)
		}
	}
	if _, err := term.Write([]byte("\x1b[?47l")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "main scr" {
		t.Fatalf("main contents after resize = %q, want %q", got, "main scr")
	}
}

func TestTerminalResizeResetsInvalidVerticalMarginsBeforeCursorMovement(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "resize-margins", Columns: 10, Rows: 5})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("a\r\nb\r\nc\r\nd\r\ne\x1b[2;4r\x1b[5;1H")); err != nil {
		t.Fatal(err)
	}
	if err := term.Resize(10, 2); err != nil {
		t.Fatal(err)
	}
	if term.marginTop != 0 || term.marginBottom != 0 {
		t.Fatalf("invalid resized margins = %d..%d, want full-screen margins", term.marginTop, term.marginBottom)
	}
	if _, err := term.Write([]byte("\x1b[A")); err != nil {
		t.Fatal(err)
	}
	if want := term.screenTop(); term.cursorY != want {
		t.Fatalf("CUU after resize stopped at row %d, want screen top row %d", term.cursorY, want)
	}
	if _, err := term.Write([]byte("\x1b[1;2r")); err != nil {
		t.Fatal(err)
	}
	if err := term.Resize(10, 1); err != nil {
		t.Fatal(err)
	}
	if term.marginTop != 0 || term.marginBottom != 0 {
		t.Fatalf("single-row resize left invalid margins = %d..%d", term.marginTop, term.marginBottom)
	}
}

func terminalRowText(line []terminalCell) string {
	var text string
	for _, cell := range line {
		if !cell.continuation {
			text += cell.text
		}
	}
	return text
}
