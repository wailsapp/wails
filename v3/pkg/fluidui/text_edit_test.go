package fluidui

import (
	"errors"
	"reflect"
	"testing"
)

type testTextClipboard struct {
	text     string
	readErr  error
	writeErr error
	writes   int
	onRead   func()
	onWrite  func()
}

func (c *testTextClipboard) ReadText() (string, error) {
	if c.onRead != nil {
		c.onRead()
	}
	return c.text, c.readErr
}

func (c *testTextClipboard) WriteText(text string) error {
	c.writes++
	if c.onWrite != nil {
		c.onWrite()
	}
	if c.writeErr == nil {
		c.text = text
	}
	return c.writeErr
}

func textEditFixture(t *testing.T, kind Kind, text string) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	w := &Widget{ID: "edit", Kind: kind, Text: text, Bounds: Rect{0, 0, 240, 100}}
	addWidget(t, ui, w)
	ui.KeyDown(KeyTab, false)
	return ui, w
}

func expectSelection(t *testing.T, ui *UI, anchor, caret int) {
	t.Helper()
	a, c, ok := ui.Selection("edit")
	if !ok || a != anchor || c != caret {
		t.Fatalf("selection = (%d, %d, %v), want (%d, %d, true)", a, c, ok, anchor, caret)
	}
}

func TestTextSelectionUnicodeAndReverseReplacement(t *testing.T) {
	ui, w := textEditFixture(t, InputKind, "a界🦊z")
	if err := ui.SetSelection(w.ID, 3, 1); err != nil {
		t.Fatal(err)
	}
	if selected := ui.SelectedText(w.ID); selected != "界🦊" {
		t.Fatalf("selected %q", selected)
	}
	var changes []string
	w.OnEvent = func(e Event) {
		if e.Type == Change {
			expectSelection(t, ui, 2, 2)
			if e.Value != w.Text {
				t.Fatal("Change callback observed stale text")
			}
			changes = append(changes, e.Value.(string))
		}
	}
	ui.TextInput("日")
	if w.Text != "a日z" || !reflect.DeepEqual(changes, []string{"a日z"}) {
		t.Fatalf("text=%q changes=%v", w.Text, changes)
	}
	w.OnEvent = nil
	if !ui.Undo(w.ID) || w.Text != "a界🦊z" {
		t.Fatalf("undo restored %q", w.Text)
	}
	expectSelection(t, ui, 3, 1)
	if !ui.Redo(w.ID) || w.Text != "a日z" {
		t.Fatalf("redo restored %q", w.Text)
	}
	expectSelection(t, ui, 2, 2)
}

func TestTextSelectionShiftAndCollapse(t *testing.T) {
	ui, w := textEditFixture(t, InputKind, "a界🦊z")
	ui.KeyDown(KeyLeft, true)
	ui.KeyDown(KeyLeft, true)
	expectSelection(t, ui, 4, 2)
	ui.KeyDown(KeyRight, false)
	expectSelection(t, ui, 4, 4)
	ui.KeyDown(KeyHome, true)
	expectSelection(t, ui, 4, 0)
	ui.KeyDown(KeyLeft, false)
	expectSelection(t, ui, 0, 0)
	ui.KeyDown(KeyEnd, true)
	ui.KeyDown(KeyDelete, false)
	if w.Text != "" {
		t.Fatalf("selected delete left %q", w.Text)
	}
	expectSelection(t, ui, 0, 0)
}

func TestTextSelectionCrossesLines(t *testing.T) {
	ui, w := textEditFixture(t, TextareaKind, "ab\n界🦊\nz")
	if err := ui.SetSelection(w.ID, 1, 1); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyDown, true)
	expectSelection(t, ui, 1, 4)
	ui.KeyDown(KeyEnd, true)
	if selected := ui.SelectedText(w.ID); selected != "b\n界🦊" {
		t.Fatalf("multiline selection %q", selected)
	}
	ui.TextInput("X\r\nY")
	if w.Text != "aX\nY\nz" {
		t.Fatalf("multiline replacement %q", w.Text)
	}
	if err := ui.KeyDownWithModifiers(KeyHome, Modifiers{Control: true, Shift: true}); err != nil {
		t.Fatal(err)
	}
	expectSelection(t, ui, 4, 0)
	if err := ui.KeyDownWithModifiers(KeyEnd, Modifiers{Control: true, Shift: true}); err != nil {
		t.Fatal(err)
	}
	expectSelection(t, ui, 4, 6)
}

func TestTextWordNavigationAndDeletionUndoCaret(t *testing.T) {
	ui, w := textEditFixture(t, InputKind, "hello 世界 one")
	ctrl := Modifiers{Control: true}
	_ = ui.KeyDownWithModifiers(KeyLeft, ctrl)
	expectSelection(t, ui, 9, 9)
	_ = ui.KeyDownWithModifiers(KeyLeft, Modifiers{Control: true, Shift: true})
	if selected := ui.SelectedText(w.ID); selected != "世界 " {
		t.Fatalf("word selection = %q", selected)
	}
	ui.KeyDown(KeyRight, false)
	_ = ui.KeyDownWithModifiers(KeyBackspace, ctrl)
	if w.Text != "hello one" {
		t.Fatalf("word deletion = %q", w.Text)
	}
	if !ui.Undo(w.ID) {
		t.Fatal("word deletion had no undo")
	}
	expectSelection(t, ui, 9, 9)
	ui.KeyDown(KeyDelete, false)
	if w.Text != "hello 世界 ne" {
		t.Fatalf("Delete = %q", w.Text)
	}
	ui.Undo(w.ID)
	expectSelection(t, ui, 9, 9)
}

func TestClipboardFailurePreservesTextSelectionAndUndo(t *testing.T) {
	ui, w := textEditFixture(t, InputKind, "hello 界")
	failure := errors.New("clipboard busy")
	clipboard := &testTextClipboard{writeErr: failure}
	ui.Clipboard = clipboard
	_ = ui.SetSelection(w.ID, 7, 6)
	var errorsSeen []error
	w.OnEvent = func(e Event) {
		if e.Type == ClipboardError {
			errorsSeen = append(errorsSeen, e.Value.(error))
		}
		if e.Type == Change {
			t.Fatal("failed clipboard operation changed text")
		}
	}
	if err := ui.Cut(w.ID); !errors.Is(err, failure) {
		t.Fatalf("Cut error = %v", err)
	}
	if w.Text != "hello 界" || ui.Undo(w.ID) {
		t.Fatal("failed cut changed the text or history")
	}
	expectSelection(t, ui, 7, 6)
	if err := ui.KeyDownWithModifiers(KeyX, Modifiers{Control: true}); !errors.Is(err, failure) {
		t.Fatalf("shortcut error = %v", err)
	}
	if !reflect.DeepEqual(errorsSeen, []error{failure}) {
		t.Fatalf("clipboard error events = %v", errorsSeen)
	}
	clipboard.readErr = failure
	if err := ui.Paste(w.ID); !errors.Is(err, failure) {
		t.Fatalf("Paste error = %v", err)
	}
	expectSelection(t, ui, 7, 6)
}

func TestClipboardCutPasteAndShortcutUndo(t *testing.T) {
	ui, w := textEditFixture(t, InputKind, "hello 界")
	clipboard := &testTextClipboard{}
	ui.Clipboard = clipboard
	_ = ui.SetSelection(w.ID, 7, 6)
	if err := ui.Cut(w.ID); err != nil {
		t.Fatal(err)
	}
	if clipboard.text != "界" || w.Text != "hello " {
		t.Fatalf("clipboard=%q text=%q", clipboard.text, w.Text)
	}
	clipboard.text = "🦊\r\nGo\r!"
	_ = ui.KeyDownWithModifiers(KeyV, Modifiers{Control: true})
	if w.Text != "hello 🦊Go!" {
		t.Fatalf("input paste = %q", w.Text)
	}
	_ = ui.KeyDownWithModifiers(KeyZ, Modifiers{Control: true})
	if w.Text != "hello " {
		t.Fatalf("paste undo = %q", w.Text)
	}
	_ = ui.KeyDownWithModifiers(KeyZ, Modifiers{Control: true, Shift: true})
	if w.Text != "hello 🦊Go!" {
		t.Fatalf("paste redo = %q", w.Text)
	}
	_ = ui.KeyDownWithModifiers(KeyA, Modifiers{Meta: true})
	expectSelection(t, ui, 0, 10)
	ui.TextInput("new")
	if ui.Redo(w.ID) {
		t.Fatal("new edit retained obsolete redo branch")
	}
}

func TestClipboardHostMutationDoesNotDeleteNewText(t *testing.T) {
	ui, w := textEditFixture(t, TextareaKind, "original")
	_ = ui.SetSelection(w.ID, 0, 8)
	clipboard := &testTextClipboard{onWrite: func() { w.Text = "external" }}
	ui.Clipboard = clipboard
	if err := ui.Cut(w.ID); !errors.Is(err, ErrClipboardChanged) {
		t.Fatalf("Cut with changed document = %v", err)
	}
	if w.Text != "external" {
		t.Fatalf("Cut changed callback's document to %q", w.Text)
	}
	clipboard.onWrite = nil
	clipboard.onRead = func() { w.Disabled = true }
	if err := ui.Paste(w.ID); !errors.Is(err, ErrClipboardChanged) {
		t.Fatalf("Paste into newly disabled field = %v", err)
	}
}

func TestTextEditingUnavailableAndExternalText(t *testing.T) {
	ui, w := textEditFixture(t, InputKind, "first")
	ui.TextInput("!")
	w.Disabled = true
	_ = ui.SetSelection(w.ID, 0, len([]rune(w.Text)))
	ui.TextInput("ignored")
	ui.KeyDown(KeyBackspace, false)
	if ui.Undo(w.ID) || w.Text != "first!" {
		t.Fatal("disabled focused field changed")
	}
	clipboard := &testTextClipboard{}
	ui.Clipboard = clipboard
	if err := ui.Cut(w.ID); err == nil || clipboard.writes != 0 {
		t.Fatal("disabled field copied or cut text")
	}
	w.Disabled = false
	w.Text = "new document"
	if ui.Undo(w.ID) || ui.Redo(w.ID) {
		t.Fatal("external assignment retained stale history")
	}
	_ = ui.SetSelection(w.ID, -10, 999)
	expectSelection(t, ui, 0, 12)
	if _, _, ok := ui.Selection("missing"); ok {
		t.Fatal("missing widget reports a selection")
	}
	if err := ui.SetSelection("missing", 0, 0); err == nil {
		t.Fatal("missing widget accepted a selection")
	}
}
