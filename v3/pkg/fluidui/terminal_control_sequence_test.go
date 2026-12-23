package fluidui

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestTerminalExecutesC0ControlsInsideCSIWithoutCorruptingSequence(t *testing.T) {
	// This mirrors the four-identical-rows check in vttest 2.7's cursor
	// control sequence test: embedded BS, CR, and VT must execute while the
	// pending CSI parameters and final byte remain intact.
	const want = "A B C D E F G H I"
	newTerminal := func(id string) *Terminal {
		t.Helper()
		ui := NewUI()
		term, err := ui.AddTerminal(TerminalOptions{
			ID: id, Bounds: Rect{W: 800, H: 480}, Columns: 80, Rows: 24,
		})
		if err != nil {
			t.Fatal(err)
		}
		return term
	}
	checkRow := func(t *testing.T, term *Terminal, row int, name string) {
		t.Helper()
		if got := strings.TrimRight(terminalFixedRowText(term.lines[row], term.columns), " "); got != want {
			t.Fatalf("%s row = %q, want %q", name, got, want)
		}
	}

	t.Run("backspace inside CUF", func(t *testing.T) {
		term := newTerminal("c0-backspace-csi")
		var output strings.Builder
		for letter := 'A'; letter <= 'I'; letter++ {
			output.WriteRune(letter)
			output.WriteString("\x1b[2\bC")
		}
		if _, err := term.Write([]byte(output.String())); err != nil {
			t.Fatal(err)
		}
		checkRow(t, term, 0, "embedded BS/CUF")
	})

	t.Run("carriage return inside CUF", func(t *testing.T) {
		term := newTerminal("c0-return-csi")
		var output strings.Builder
		output.WriteString("A ")
		for letter := 'B'; letter <= 'I'; letter++ {
			advance := int(letter-'A') * 2
			output.WriteString("\x1b[")
			output.WriteString(strconv.Itoa(advance))
			output.WriteString("\rC")
			output.WriteRune(letter)
		}
		if _, err := term.Write([]byte(output.String())); err != nil {
			t.Fatal(err)
		}
		checkRow(t, term, 0, "embedded CR/CUF")
	})

	t.Run("vertical tab inside CUU", func(t *testing.T) {
		term := newTerminal("c0-vtab-csi")
		var output strings.Builder
		for letter := 'A'; letter <= 'I'; letter++ {
			output.WriteRune(letter)
			output.WriteString(" \x1b[1\vA")
		}
		if _, err := term.Write([]byte(output.String())); err != nil {
			t.Fatal(err)
		}
		checkRow(t, term, 0, "embedded VT/CUU")
	})

	t.Run("backspace inside ESC intermediate sequence", func(t *testing.T) {
		term := newTerminal("c0-backspace-esc")
		if _, err := term.Write([]byte("\x1b#\b8")); err != nil {
			t.Fatal(err)
		}
		for row := 0; row < term.rows; row++ {
			if got := terminalFixedRowText(term.lines[row], term.columns); got != strings.Repeat("E", term.columns) {
				t.Fatalf("DECALN row %d = %q, want all E characters", row, strings.TrimRight(got, " "))
			}
		}
	})
}

func TestTerminalDECCOLMChangesPTYGeometryAndClearsTheScreen(t *testing.T) {
	ui := NewUI()
	var resized [][2]int
	var responses []string
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "deccolm", Columns: 100, Rows: 24,
		OnResize:   func(columns, rows int) { resized = append(resized, [2]int{columns, rows}) },
		OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("stale screen\x1b[?3h\x1b[?3$p")); err != nil {
		t.Fatal(err)
	}
	if term.columns != 132 || term.cursorX != 0 || term.cursorY != 0 {
		t.Fatalf("DECCOLM set produced geometry/cursor %dx%d at %d,%d, want 132x24 at origin", term.columns, term.rows, term.cursorX, term.cursorY)
	}
	if got := terminalFixedRowText(term.lines[0], term.columns); strings.TrimSpace(got) != "" {
		t.Fatalf("DECCOLM set did not clear the current screen: %q", got)
	}
	if len(resized) != 1 || resized[0] != [2]int{132, 24} {
		t.Fatalf("DECCOLM set resize callback = %#v, want [[132 24]]", resized)
	}
	if len(responses) != 1 || responses[0] != "\x1b[?3;1$y" {
		t.Fatalf("DECRQM for DECCOLM = %#v, want enabled status", responses)
	}
	if _, err := term.Write([]byte("again\x1b[?3l")); err != nil {
		t.Fatal(err)
	}
	if term.columns != 80 || term.cursorX != 0 || term.cursorY != 0 {
		t.Fatalf("DECCOLM reset produced geometry/cursor %dx%d at %d,%d, want 80x24 at origin", term.columns, term.rows, term.cursorX, term.cursorY)
	}
	if len(resized) != 2 || resized[1] != [2]int{80, 24} {
		t.Fatalf("DECCOLM reset resize callback = %#v, want second size [80 24]", resized)
	}
}

func TestTerminalDECCOLMPrivateSaveAndRISRestoreGeometry(t *testing.T) {
	ui := NewUI()
	var resized []int
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "deccolm-restore", Columns: 80, Rows: 24,
		OnResize: func(columns, _ int) { resized = append(resized, columns) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?3h\x1b[?3s\x1b[?3l\x1b[?3r")); err != nil {
		t.Fatal(err)
	}
	if term.columns != 132 || !term.columnMode132 {
		t.Fatalf("restored DECCOLM state = %dx%d enabled=%t, want 132 columns enabled", term.columns, term.rows, term.columnMode132)
	}
	if _, err := term.Write([]byte("\x1bc")); err != nil {
		t.Fatal(err)
	}
	if term.columns != 80 || term.columnMode132 {
		t.Fatalf("RIS left DECCOLM state = %dx%d enabled=%t, want 80 columns disabled", term.columns, term.rows, term.columnMode132)
	}
	if got, want := resized, []int{132, 80, 132, 80}; !reflect.DeepEqual(got, want) {
		t.Fatalf("DECCOLM resize trace = %v, want %v", got, want)
	}
}
