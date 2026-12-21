package fluidui

import (
	"errors"
	"testing"
)

// laterClipboard answers a read when the test says so, as a host does after its frame.
type laterClipboard struct {
	reads []func(string, error)
}

func (c *laterClipboard) ReadText() (string, error) {
	panic("a read from an AsyncClipboard must not wait")
}
func (c *laterClipboard) WriteText(string) error { return nil }
func (c *laterClipboard) ReadTextAsync(done func(string, error)) {
	c.reads = append(c.reads, done)
}

func (c *laterClipboard) answer(t *testing.T, text string, err error) {
	t.Helper()
	if len(c.reads) != 1 {
		t.Fatalf("%d reads waiting, want 1", len(c.reads))
	}
	done := c.reads[0]
	c.reads = nil
	done(text, err)
}

func laterField(t *testing.T) (*UI, *laterClipboard, *[]error) {
	t.Helper()
	ui := NewUI()
	clipboard := &laterClipboard{}
	ui.Clipboard = clipboard
	failures := &[]error{}
	if err := ui.AddTree(idInput("field"), idInput("other")); err != nil {
		t.Fatal(err)
	}
	fieldOf(t, ui, "field").OnEvent = func(e Event) {
		if e.Type == ClipboardError {
			*failures = append(*failures, e.Value.(error))
		}
	}
	if err := ui.Focus("field"); err != nil {
		t.Fatal(err)
	}
	return ui, clipboard, failures
}

func fieldOf(t *testing.T, ui *UI, id string) *Widget {
	t.Helper()
	w, ok := ui.Lookup(id)
	if !ok {
		t.Fatalf("no widget %q", id)
	}
	return w
}

func TestPasteFromAnAsyncClipboardWaitsForNothing(t *testing.T) {
	ui, clipboard, failures := laterField(t)
	if err := ui.KeyDownWithModifiers(KeyV, Modifiers{Control: true}); err != nil {
		t.Fatal(err)
	}
	if got := fieldOf(t, ui, "field").Text; got != "" {
		t.Fatalf("pasted %q before the read finished", got)
	}
	clipboard.answer(t, "héllo 日本語 🙂", nil)
	if got := fieldOf(t, ui, "field").Text; got != "" {
		t.Fatalf("pasted %q off the UI goroutine", got)
	}
	ui.Flush()
	if got := fieldOf(t, ui, "field").Text; got != "héllo 日本語 🙂" {
		t.Fatalf("field = %q", got)
	}
	if len(*failures) != 0 {
		t.Fatalf("failures: %v", *failures)
	}
}

func TestAFailedAsyncReadReachesTheField(t *testing.T) {
	ui, clipboard, failures := laterField(t)
	fieldOf(t, ui, "field").Text = "kept"
	if err := ui.Paste("field"); err != nil {
		t.Fatal(err)
	}
	late := errors.New("the owner did not answer")
	clipboard.answer(t, "", late)
	ui.Flush()
	if got := fieldOf(t, ui, "field").Text; got != "kept" {
		t.Fatalf("field = %q", got)
	}
	if len(*failures) != 1 || !errors.Is((*failures)[0], late) {
		t.Fatalf("failures: %v", *failures)
	}
}

func TestTextTypedDuringAnAsyncReadStays(t *testing.T) {
	ui, clipboard, failures := laterField(t)
	if err := ui.Paste("field"); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("ab")
	clipboard.answer(t, "CD", nil)
	ui.Flush()
	if got := fieldOf(t, ui, "field").Text; got != "abCD" {
		t.Fatalf("field = %q", got)
	}
	if len(*failures) != 0 {
		t.Fatalf("failures: %v", *failures)
	}
}

func TestAnAsyncReadDoesNotFollowTheFocus(t *testing.T) {
	ui, clipboard, failures := laterField(t)
	if err := ui.Paste("field"); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus("other"); err != nil {
		t.Fatal(err)
	}
	clipboard.answer(t, "late", nil)
	ui.Flush()
	if got := fieldOf(t, ui, "field").Text; got != "" {
		t.Fatalf("field = %q", got)
	}
	if got := fieldOf(t, ui, "other").Text; got != "" {
		t.Fatalf("other = %q", got)
	}
	if len(*failures) != 1 || !errors.Is((*failures)[0], ErrClipboardChanged) {
		t.Fatalf("failures: %v", *failures)
	}
}

func TestAnAsyncReadOutlivesItsField(t *testing.T) {
	ui, clipboard, failures := laterField(t)
	if err := ui.Paste("field"); err != nil {
		t.Fatal(err)
	}
	if err := ui.Remove("field"); err != nil {
		t.Fatal(err)
	}
	clipboard.answer(t, "late", nil)
	ui.Flush()
	if len(*failures) != 0 {
		t.Fatalf("failures: %v", *failures)
	}
}

func TestReadClipboardTextOnASynchronousClipboard(t *testing.T) {
	ui := NewUI()
	var got string
	var failure error
	ui.ReadClipboardText(func(text string, err error) { got, failure = text, err })
	if !errors.Is(failure, ErrClipboardUnavailable) {
		t.Fatalf("no clipboard: %v", failure)
	}
	ui.Clipboard = &syncTestClipboard{"now"}
	ui.ReadClipboardText(func(text string, err error) { got, failure = text, err })
	if got != "now" || failure != nil {
		t.Fatalf("read %q, %v", got, failure)
	}
}

type syncTestClipboard struct{ text string }

func (c *syncTestClipboard) ReadText() (string, error) { return c.text, nil }
func (c *syncTestClipboard) WriteText(text string) error {
	c.text = text
	return nil
}

// laterRichClipboard answers ReadFormatsAsync when the test says so.
type laterRichClipboard struct {
	laterClipboard
	formats []func(string, []byte, error)
}

func (c *laterRichClipboard) ReadFormats([]string) (string, []byte, error) {
	panic("a read from an AsyncRichClipboard must not wait")
}
func (c *laterRichClipboard) WriteFormats(map[string][]byte) error { return nil }
func (c *laterRichClipboard) ReadFormatsAsync(_ []string, done func(string, []byte, error)) {
	c.formats = append(c.formats, done)
}

func TestRichPasteFromAnAsyncClipboard(t *testing.T) {
	ui := NewUI()
	clipboard := &laterRichClipboard{}
	ui.Clipboard = clipboard
	editor, err := ui.AddRichTextEditor(RichTextEditorOptions{ID: "editor", Bounds: Rect{W: 480, H: 260}})
	if err != nil {
		t.Fatal(err)
	}
	var failures []error
	editor.content.OnEvent = func(e Event) {
		if e.Type == ClipboardError {
			failures = append(failures, e.Value.(error))
		}
	}
	if err := editor.paste(); err != nil {
		t.Fatal(err)
	}
	if len(clipboard.formats) != 1 {
		t.Fatalf("%d reads waiting", len(clipboard.formats))
	}
	clipboard.formats[0]("text/plain", []byte("rich 日本語"), nil)
	ui.Flush()
	if got := editor.Document().PlainText(); got != "rich 日本語" {
		t.Fatalf("document = %q", got)
	}

	clipboard.formats = nil
	if err := editor.paste(); err != nil {
		t.Fatal(err)
	}
	late := errors.New("the owner did not answer")
	clipboard.formats[0]("", nil, late)
	ui.Flush()
	if len(failures) != 1 || !errors.Is(failures[0], late) {
		t.Fatalf("failures: %v", failures)
	}
}
