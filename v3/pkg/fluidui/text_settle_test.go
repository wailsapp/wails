package fluidui

import (
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func focusedField(t *testing.T, value Ref[string]) *UI {
	t.Helper()
	view := mountTree(t, idInput("title").BindValue(value))
	if err := view.Focus("title"); err != nil {
		t.Fatal(err)
	}
	return view
}

// A key pressed in the moment between Set and the frame that shows it: the change a
// control raises must not be built from the text it held before.
func TestAKeystrokeBeforeAPostedChangeStartsFromTheChange(t *testing.T) {
	title := NewProperty("Buy milk")
	view := focusedField(t, title)
	title.Set("")
	view.TextInput("S")
	if got := title.Get(); got != "S" {
		t.Fatalf("the change was built from the old text: %q", got)
	}
	if got := widget(t, view, "title").Text; got != "S" {
		t.Fatalf("the field shows %q", got)
	}
}

func TestAKeystrokeAfterAHeldChangeStartsFromTheChange(t *testing.T) {
	title := NewProperty("old")
	view := focusedField(t, title)
	title.Set("new")
	view.Flush()
	if got := widget(t, view, "title").Text; got != "old" {
		t.Fatalf("a focused field keeps its text until the next edit: %q", got)
	}
	view.TextInput("!")
	if got := title.Get(); got != "new!" {
		t.Fatalf("got %q", got)
	}
}

func TestAChangeFromAnotherGoroutineIsNotLost(t *testing.T) {
	title := NewProperty("old")
	view := focusedField(t, title)
	var wait sync.WaitGroup
	wait.Add(1)
	go func() {
		defer wait.Done()
		title.Set("new")
	}()
	wait.Wait()
	view.TextInput("!")
	if got := title.Get(); got != "new!" {
		t.Fatalf("got %q", got)
	}
}

func TestEveryEditSettlesFirst(t *testing.T) {
	for _, test := range []struct {
		name string
		edit func(*UI) error
		want string
	}{
		{"backspace", func(view *UI) error { return view.KeyDownWithModifiers(KeyBackspace, Modifiers{}) }, "ne"},
		{"paste", func(view *UI) error { return view.Paste("title") }, "new+"},
		{"cut", func(view *UI) error { return view.Cut("title") }, "new"},
	} {
		t.Run(test.name, func(t *testing.T) {
			title := NewProperty("old")
			view := focusedField(t, title)
			view.Clipboard = &stubClipboard{text: "+"}
			title.Set("new")
			if err := test.edit(view); err != nil {
				t.Fatal(err)
			}
			if got := title.Get(); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

type stubClipboard struct {
	text string
	read func()
}

func (c *stubClipboard) ReadText() (string, error) {
	if c.read != nil {
		c.read()
	}
	return c.text, nil
}
func (c *stubClipboard) WriteText(text string) error { c.text = text; return nil }

// The last line of defence: a change that arrives after the edit began.
func TestAnEditOvertakenByAChangeIsDropped(t *testing.T) {
	title := NewProperty("old")
	view := focusedField(t, title)
	view.Clipboard = &stubClipboard{text: "+", read: func() { title.Set("new") }}
	if err := view.Paste("title"); err != nil && !errors.Is(err, ErrClipboardChanged) {
		t.Fatal(err)
	}
	if got := title.Get(); got != "new" {
		t.Fatalf("an edit of older text overwrote the value: %q", got)
	}
	if got := widget(t, view, "title").Text; got != "new" {
		t.Fatalf("the field shows %q", got)
	}
}

// Text input on macOS arrives with the document around the caret, which is older.
func TestACompositionKeepsOnlyWhatWasTyped(t *testing.T) {
	title := NewProperty("old")
	view := focusedField(t, title)
	session := view.BeginTextInput()
	if session == nil {
		t.Fatal("no text input session")
	}
	context, ok := session.Context()
	if !ok {
		t.Fatal("no context")
	}
	title.Set("new")
	if !session.Commit(TextInputCommit{Before: context.Before, Text: "!", After: context.After}) {
		t.Fatal("the commit was refused")
	}
	if got := title.Get(); got != "new!" {
		t.Fatalf("got %q", got)
	}
}

// What the control writes itself is not a change to catch up with, even if the Ref
// gives back something else: typing "1." into a number must leave the point there.
func TestAMappedFieldKeepsTypingThroughItsOwnWrites(t *testing.T) {
	number := NewProperty(0.0)
	text := Mapped[float64, string](number, func(value float64) string {
		return strconv.FormatFloat(value, 'f', -1, 64)
	}, func(value string) float64 {
		parsed, _ := strconv.ParseFloat(strings.TrimSpace(value), 64)
		return parsed
	})
	view := focusedField(t, text)
	if err := view.SetSelection("title", 0, 1); err != nil {
		t.Fatal(err)
	}
	for _, r := range "1.5" {
		view.TextInput(string(r))
		view.Flush()
	}
	if got := widget(t, view, "title").Text; got != "1.5" {
		t.Fatalf("typing was interrupted: %q", got)
	}
	if number.Get() != 1.5 {
		t.Fatal(number.Get())
	}
}

func TestTypingInTheMiddleStaysInTheMiddle(t *testing.T) {
	title := NewProperty("ad")
	view := focusedField(t, title)
	if err := view.SetSelection("title", 1, 1); err != nil {
		t.Fatal(err)
	}
	view.TextInput("b")
	view.Flush()
	view.TextInput("c")
	if got := title.Get(); got != "abcd" {
		t.Fatalf("got %q", got)
	}
}

// The tester's report: New clears a struct, and the next field typed in is one of its
// fields, focused before the widget has heard.
func TestAFieldOfAClearedStructIsNotAppendedTo(t *testing.T) {
	type note struct{ ID, Title string }
	current := NewProperty(note{ID: "1", Title: "Buy milk and eggs"})
	title := FieldOf(current, func(n *note) *string { return &n.Title })
	view := focusedField(t, title)
	current.Set(note{})
	view.TextInput("Second")
	if got := current.Get(); got != (note{Title: "Second"}) {
		t.Fatalf("got %+v", got)
	}
}
