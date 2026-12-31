package fluidui

import (
	"fmt"
	"strings"
	"testing"
)

func terminalNode(t *testing.T, ui *UI, id string) AccessibilityNode {
	t.Helper()
	if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	node := accessibleNode(t, ui, id+"::screen")
	if node.Role != AccessibilityTextArea || node.Text == nil || !node.Text.ReadOnly || !node.Text.Multiline {
		t.Fatalf("%s is not read-only multiline text: %+v", id, node)
	}
	return node
}

func newReadTerminal(t *testing.T, options TerminalOptions) (*UI, *Terminal) {
	t.Helper()
	ui := NewUI()
	options.ID, options.Bounds = "term", Rect{W: 700, H: 300}
	term, err := ui.AddTerminal(options)
	if err != nil {
		t.Fatal(err)
	}
	return ui, term
}

func terminalWrite(t *testing.T, term *Terminal, text string) {
	t.Helper()
	if _, err := term.Write([]byte(text)); err != nil {
		t.Fatal(err)
	}
}

// A terminal paints its cells itself, so without a text of its own a screen
// reader finds nothing in it.
func TestTerminalIsReadByScreenReaders(t *testing.T) {
	ui, term := newReadTerminal(t, TerminalOptions{})
	terminalWrite(t, term, "\x1b[32mbuild\x1b[0m ok\r\n\r\n  漢é x   \r\n$ ")
	node := terminalNode(t, ui, "term")
	if want := "build ok\n\n  漢é x\n$ "; node.Text.Value != want {
		t.Fatalf("text = %q, want %q", node.Text.Value, want)
	}
	if end := len([]rune(node.Text.Value)); node.Text.Caret != end || node.Text.Anchor != end {
		t.Fatalf("caret %d, anchor %d; want the cursor at %d", node.Text.Caret, node.Text.Anchor, end)
	}
	if node.Name != "Terminal" {
		t.Fatalf("name = %q", node.Name)
	}
	if node.Actions&(AccessibilitySetText|AccessibilityReplaceText|AccessibilitySetSelection|AccessibilityCopyText) != 0 {
		t.Fatalf("the screen offers editing: %v", node.Actions)
	}
	if again := terminalNode(t, ui, "term"); again.Text.Content != node.Text.Content {
		t.Fatal("unchanged output was copied again")
	}

	terminalWrite(t, term, "ls\x1b[1;3H")
	moved := terminalNode(t, ui, "term")
	if !strings.HasSuffix(moved.Text.Value, "\n$ ls") || moved.Text.Caret != 2 {
		t.Fatalf("text %q, caret %d", moved.Text.Value, moved.Text.Caret)
	}
	if err := term.Clear(); err != nil {
		t.Fatal(err)
	}
	if cleared := terminalNode(t, ui, "term"); cleared.Text.Value != "" || cleared.Text.Caret != 0 {
		t.Fatalf("after Clear: %q, caret %d", cleared.Text.Value, cleared.Text.Caret)
	}
}

// SGR 8 hides text from view, as a password prompt does; it must not be spoken.
func TestTerminalDoesNotReadConcealedText(t *testing.T) {
	ui, term := newReadTerminal(t, TerminalOptions{})
	terminalWrite(t, term, "key: \x1b[8m漢secret\x1b[28m!")
	got := terminalNode(t, ui, "term").Text.Value
	if want := "key: " + strings.Repeat(" ", 8) + "!"; got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
}

// A held frame (mode 2026) is not drawn, so it is not read either.
func TestTerminalReadsWholeSynchronisedUpdates(t *testing.T) {
	ui, term := newReadTerminal(t, TerminalOptions{})
	terminalWrite(t, term, "stable")
	terminalNode(t, ui, "term")
	terminalWrite(t, term, "\x1b[?2026h\x1b[2J\x1b[Hhalf")
	if got := terminalNode(t, ui, "term").Text.Value; got != "stable" {
		t.Fatalf("text = %q during a synchronised update", got)
	}
	terminalWrite(t, term, " done\x1b[?2026l")
	if got := terminalNode(t, ui, "term").Text.Value; got != "half done" {
		t.Fatalf("text = %q after it", got)
	}
}

// A long scrollback is read in part, around what is on the screen.
func TestScreenReaderReadsALongTerminalAroundTheView(t *testing.T) {
	ui, term := newReadTerminal(t, TerminalOptions{Scrollback: 3000})
	var out strings.Builder
	for i := range 2500 {
		fmt.Fprintf(&out, "\r\nline %d", i)
	}
	terminalWrite(t, term, out.String()[2:])
	node := terminalNode(t, ui, "term")
	lines := strings.Split(node.Text.Value, "\n")
	if len(lines) != terminalReadingRows || lines[0] != "line 1500" || lines[len(lines)-1] != "line 2499" {
		t.Fatalf("%d lines, %q to %q", len(lines), lines[0], lines[len(lines)-1])
	}

	if err := ui.ScrollTo("term", 0, 0); err != nil {
		t.Fatal(err)
	}
	top := terminalNode(t, ui, "term")
	if !strings.HasPrefix(top.Text.Value, "line 0\nline 1\n") || top.Text.Caret != len([]rune(top.Text.Value)) {
		t.Fatalf("scrolled back, text starts %.20q, caret %d", top.Text.Value, top.Text.Caret)
	}

	start := strings.Index(top.Text.Value, "line 500\n")
	request := AccessibilityRequest{ID: top.ID, Action: AccessibilityScrollIntoView, Start: start}
	if !ui.PerformAccessibilityRequest(request) {
		t.Fatal("refused to scroll to a line")
	}
	if got, want := term.Root().ScrollY, 8+500*term.lineH; got != want {
		t.Fatalf("scrolled to %v, want %v", got, want)
	}
}

func TestTerminalNameFollowsLocaleAndCaller(t *testing.T) {
	ui, term := newReadTerminal(t, TerminalOptions{})
	locale, err := NewLocale("ja")
	if err != nil {
		t.Fatal(err)
	}
	ui.SetLocale(locale)
	terminalWrite(t, term, "x")
	if got := terminalNode(t, ui, "term").Name; got != "ターミナル" {
		t.Fatalf("name = %q", got)
	}
}

// The cost a screen reader adds to a frame in which a full window of
// scrollback has changed.
func BenchmarkTerminalReading(b *testing.B) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "term", Bounds: Rect{W: 700, H: 300}})
	if err != nil {
		b.Fatal(err)
	}
	for range 1100 {
		if _, err := term.Write([]byte(strings.Repeat("output ", 11) + "\r\n")); err != nil {
			b.Fatal(err)
		}
	}
	source := terminalReading{term}
	b.ReportAllocs()
	for b.Loop() {
		term.reading.stale = true
		source.AccessibilityText()
	}
}
