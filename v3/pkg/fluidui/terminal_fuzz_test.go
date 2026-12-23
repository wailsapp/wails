package fluidui

import (
	"reflect"
	"strings"
	"testing"
)

func FuzzTerminalPasteThenBackspace(f *testing.F) {
	f.Add("paste then edit", uint8(3))
	f.Add("two  spaces", uint8(5))
	f.Add("こんにちは🙂", uint8(2))
	f.Fuzz(func(t *testing.T, pasted string, backspaces uint8) {
		var clean []rune
		for _, r := range pasted {
			if r >= 0x20 && r <= 0x7e && len(clean) < 50 {
				clean = append(clean, r)
			}
		}
		pasted = string(clean)
		backspaces %= 65
		var events []string
		var line []rune
		ui := NewUI()
		var term *Terminal
		var err error
		term, err = ui.AddTerminal(TerminalOptions{
			ID: "term", Bounds: Rect{W: 640, H: 400}, Columns: 72, Rows: 18,
			OnInput: func(value string) {
				events = append(events, value)
				for _, r := range value {
					if r == '\x7f' || r == '\b' {
						if len(line) != 0 {
							line = line[:len(line)-1]
						}
					} else if r >= 0x20 && r <= 0x7e {
						line = append(line, r)
					}
				}
				_, _ = term.Write([]byte("\r\x1b[2K" + string(line)))
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := ui.Layout(Rect{W: 640, H: 400}); err != nil {
			t.Fatal(err)
		}
		if !ui.FocusWidget(term.Root().ID) {
			t.Fatal("could not focus terminal")
		}

		ui.TextInput(pasted)
		ui.KeyDownWithModifiers(KeySpace, Modifiers{})
		ui.TextInput(" ")
		for range backspaces {
			ui.KeyDownWithModifiers(KeyBackspace, Modifiers{})
		}

		inputOffset := 0
		if pasted != "" {
			if len(events) == 0 || events[0] != pasted {
				t.Fatalf("paste dispatch changed: got %q", events)
			}
			inputOffset = 1
		}
		want := inputOffset + 1 + int(backspaces)
		if len(events) != want || events[inputOffset] != " " {
			t.Fatalf("paste/key dispatch duplicated or lost input: got %q, want paste then one space and %d backspaces", events, backspaces)
		}
		for _, value := range events[inputOffset+1:] {
			if value != "\x7f" {
				t.Fatalf("backspace emitted %q, want DEL", value)
			}
		}
		var rendered strings.Builder
		for _, cell := range term.lines[0] {
			if !cell.continuation {
				rendered.WriteString(cell.text)
			}
		}
		if rendered.String() != string(line) {
			t.Fatalf("backspace redraw left stale cells: got %q want %q", rendered.String(), string(line))
		}
		if _, err := term.Write([]byte("\x1b[?1049h" + pasted + "\x1b[?1049l")); err != nil {
			t.Fatal(err)
		}
	})
}

func FuzzTerminalOutputChunksAndResize(f *testing.F) {
	f.Add([]byte("\x1b[?1049h\x1b[0;7m nano \x1b[m\x1b[?1049l"), uint8(1), uint8(2))
	f.Add([]byte("plain text\r\n\x1b[31mred\x1b[0m"), uint8(4), uint8(6))
	f.Add([]byte("UTF-8: \xc3\xa9 | \x1b%@Latin-1: caf\xe9 | \x1b%GUTF-8: \xc3\xb1"), uint8(1), uint8(3))
	f.Add([]byte("\x1b[2\bC\x1b[3\rC\x1b[1\vA\x1b#\b8"), uint8(1), uint8(2))
	f.Fuzz(func(t *testing.T, output []byte, chunkSize, geometry uint8) {
		if len(output) > 4096 {
			output = output[:4096]
		}
		chunk := int(chunkSize%127) + 1
		newTerminal := func(id string) (*UI, *Terminal) {
			ui := NewUI()
			term, err := ui.AddTerminal(TerminalOptions{ID: id, Bounds: Rect{W: 640, H: 400}, Columns: 72, Rows: 18, Scrollback: 32})
			if err != nil {
				t.Fatal(err)
			}
			return ui, term
		}
		ui, term := newTerminal("chunked")
		wholeUI, whole := newTerminal("whole")
		if _, err := whole.Write(output); err != nil {
			t.Fatal(err)
		}
		for offset := 0; offset < len(output); offset += chunk {
			end := min(len(output), offset+chunk)
			if _, err := term.Write(output[offset:end]); err != nil {
				t.Fatal(err)
			}
		}
		columns := 20 + int(geometry%100)
		rows := 5 + int((geometry/2)%40)
		if err := term.Resize(columns, rows); err != nil {
			t.Fatal(err)
		}
		if err := whole.Resize(columns, rows); err != nil {
			t.Fatal(err)
		}
		if err := ui.Layout(Rect{W: 640, H: 400}); err != nil {
			t.Fatal(err)
		}
		if err := wholeUI.Layout(Rect{W: 640, H: 400}); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(term.lines, whole.lines) {
			t.Fatalf("%d-byte writes rendered different cells than one write", chunk)
		}
		if !reflect.DeepEqual(term.lineFormats, whole.lineFormats) ||
			term.cursorX != whole.cursorX || term.cursorY != whole.cursorY ||
			term.partialLine != whole.partialLine || term.wrap != whole.wrap ||
			term.utf8Mode != whole.utf8Mode ||
			term.marginTop != whole.marginTop || term.marginBottom != whole.marginBottom ||
			term.marginLeft != whole.marginLeft || term.marginRight != whole.marginRight ||
			term.leftRightMarginMode != whole.leftRightMarginMode || term.originMode != whole.originMode ||
			term.root.ScrollX != whole.root.ScrollX || term.root.ScrollY != whole.root.ScrollY ||
			!reflect.DeepEqual(term.mainScreen, whole.mainScreen) {
			t.Fatalf("%d-byte writes produced different cursor, margin, alternate-screen or viewport state", chunk)
		}
		if len(term.lines) > terminalMaxCells/columns || term.cursorX < 0 || term.cursorX >= columns {
			t.Fatalf("terminal state out of bounds: lines=%d cursor=(%d,%d) geometry=%dx%d", len(term.lines), term.cursorX, term.cursorY, columns, rows)
		}
		for row, line := range term.lines {
			if len(line) > columns {
				t.Fatalf("row %d has %d cells for %d columns", row, len(line), columns)
			}
		}
	})
}
