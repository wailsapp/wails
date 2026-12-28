package fluidui

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

type backspaceState struct {
	Text          string
	Anchor, Caret int
}

type backspaceFixture struct {
	Name string
	backspaceState
	Want backspaceState
}

func TestBackspaceBrowserFixtures(t *testing.T) {
	data, err := os.ReadFile("testdata/text-backspace.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures struct {
		Cases []backspaceFixture
	}
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []Kind{InputKind, TextareaKind} {
		for _, f := range fixtures.Cases {
			t.Run(string(kind)+"/"+f.Name, func(t *testing.T) {
				checkBackspaceFixture(t, kind, f)
			})
		}
	}
}

func checkBackspaceFixture(t *testing.T, kind Kind, f backspaceFixture) {
	t.Helper()
	ui, w := textEditFixture(t, kind, f.Text)
	if err := ui.SetSelection(w.ID, f.Anchor, f.Caret); err != nil {
		t.Fatal(err)
	}
	var events []backspaceState
	w.OnEvent = func(e Event) {
		if e.Type == Change {
			a, c, _ := ui.Selection(w.ID)
			events = append(events, backspaceState{Text: e.Value.(string), Anchor: a, Caret: c})
		}
	}
	check := func(want backspaceState) {
		t.Helper()
		if w.Text != want.Text {
			t.Fatalf("value = %q, want %q", w.Text, want.Text)
		}
		expectSelection(t, ui, want.Anchor, want.Caret)
	}
	ui.KeyDown(KeyBackspace, false)
	check(f.Want)
	if f.Text == f.Want.Text {
		if len(events) != 0 || ui.Undo(w.ID) {
			t.Fatal("no-op Backspace changed history or emitted Change")
		}
		return
	}
	if !ui.Undo(w.ID) {
		t.Fatal("missing undo after Backspace")
	}
	check(f.backspaceState)
	if !ui.Redo(w.ID) {
		t.Fatal("missing redo after Backspace")
	}
	check(f.Want)
	if want := []backspaceState{f.Want, f.backspaceState, f.Want}; !slices.Equal(events, want) {
		t.Fatalf("Change callbacks observed %v, want %v", events, want)
	}
}

func TestBackspacePreservesExplicitRuneSelection(t *testing.T) {
	ui, w := textEditFixture(t, InputKind, "aéz")
	_ = ui.SetSelection(w.ID, 3, 2)
	ui.KeyDown(KeyBackspace, false)
	if w.Text != "aez" {
		t.Fatalf("explicit accent selection removed more than its runes: %q", w.Text)
	}
	if !ui.Undo(w.ID) || w.Text != "aéz" {
		t.Fatal("Undo did not restore the selected accent")
	}
	expectSelection(t, ui, 3, 2)
}

func TestBackspaceCRLFAndInvalidUTF8(t *testing.T) {
	ui, w := textEditFixture(t, TextareaKind, "first\r\nlast")
	_ = ui.SetSelection(w.ID, 7, 7)
	ui.KeyDown(KeyBackspace, false)
	if w.Text != "firstlast" {
		t.Fatalf("Backspace left half of CRLF: %q", w.Text)
	}
	expectSelection(t, ui, 5, 5)
	w.Text = "a\xffz"
	_ = ui.SetSelection(w.ID, 2, 2)
	ui.KeyDown(KeyBackspace, false)
	if w.Text != "az" {
		t.Fatalf("invalid UTF-8 deletion = %q", w.Text)
	}
}

func TestRepeatedBackspaceDeletesWithoutLeavingEmojiFragments(t *testing.T) {
	ui, w := textEditFixture(t, InputKind, "é👩🏽‍💻🇦🇺1️⃣")
	for _, want := range []string{"é👩🏽‍💻🇦🇺", "é👩🏽‍💻", "é", "e", ""} {
		ui.KeyDown(KeyBackspace, false)
		if w.Text != want {
			t.Fatalf("repeated Backspace = %q, want %q", w.Text, want)
		}
	}
}

func FuzzBackwardDeletionStart(f *testing.F) {
	for _, text := range []string{"", "ab", "é", "👩🏽‍💻", "🇦🇧🇨🇩🇪", "1️⃣", "x\ufe0f\U000e0061\U000e007f", "\r\n", "\xff"} {
		f.Add(text, uint(len([]rune(text))))
	}
	f.Fuzz(func(t *testing.T, value string, offset uint) {
		text := []rune(value)
		end := int(offset % uint(len(text)+1))
		start := backwardDeletionStart(text, end)
		if start < 0 || start > end || end > 0 && start == end {
			t.Fatalf("invalid deletion range [%d:%d] in %q", start, end, value)
		}
	})
}
