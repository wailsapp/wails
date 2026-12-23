//go:build ios

package wailsui

import (
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// editorSurface is a surface with a focused field, and what its editor was last shown.
func editorSurface(t *testing.T, field *fluidui.Widget) (*surface, *fluidui.UI, func() mobileEditor) {
	t.Helper()
	useFakeIOS(t)
	last := ""
	iosCalls.setEditor = func(_ unsafe.Pointer, _ uintptr, editor string) { last = editor }
	toolkit := fluidui.NewUI()
	field.Bounds = fluidui.Rect{X: 10, Y: 10, W: 200, H: 36}
	if err := toolkit.Add(field); err != nil {
		t.Fatal(err)
	}
	s, err := newIOSSurface(t, Options{NewSession: func(Metrics) (Session, error) {
		return Session{Game: &pageGame{page: color.NRGBA{A: 255}}, Accessibility: toolkit}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := toolkit.Focus(field.ID); err != nil {
		t.Fatal(err)
	}
	s.frame()
	return s, toolkit, func() (e mobileEditor) {
		if last != "" {
			if err := json.Unmarshal([]byte(last), &e); err != nil {
				t.Fatal(err)
			}
		}
		return e
	}
}

// newTestCString is text as Objective-C passes it.
func newTestCString(text string) unsafe.Pointer {
	b := append([]byte(text), 0)
	return unsafe.Pointer(&b[0])
}

func TestIOSEditorEditsTheField(t *testing.T) {
	field := &fluidui.Widget{ID: "name", Kind: fluidui.InputKind, Text: "a😀b"}
	s, toolkit, shown := editorSurface(t, field)
	h, id := uintptr(s.handle), shown().ID
	if id == 0 || shown().Text != "a😀b" {
		t.Fatalf("shown=%+v", shown())
	}
	text := newTestCString("é")
	callExport(wailsuiEditReplace, h, id, 1, 3, text) // the emoji, in UTF-16 units
	if field.Text != "aéb" || shown().Text != "aéb" || shown().Start != 2 {
		t.Fatalf("text=%q shown=%+v", field.Text, shown())
	}
	callExport(wailsuiEditSelect, h, id, 3, 1)
	if toolkit.SelectedText("name") != "éb" || shown().Start != 1 || shown().End != 3 {
		t.Fatalf("selected=%q shown=%+v", toolkit.SelectedText("name"), shown())
	}
	callExport(wailsuiEditCompose, h, id, newTestCString("に"), 1, 1)
	if shown().Text != "aに" || shown().MarkedStart != 1 || shown().MarkedEnd != 2 || field.Text != "aéb" {
		t.Fatalf("composing: text=%q shown=%+v", field.Text, shown())
	}
	callExport(wailsuiEditCommit, h, id)
	if field.Text != "aに" || shown().MarkedStart != shown().MarkedEnd {
		t.Fatalf("committed: %q shown=%+v", field.Text, shown())
	}
	s.schedule.queued.Store(false)
	callExport(wailsuiEditReplace, h, id, 0, 0, text)
	if !s.schedule.queued.Load() {
		t.Fatal("an edit asked for no frame")
	}

	// Keys the field leaves to the content.
	callExport(wailsuiEditKey, h, 40) // Return
	callExport(wailsuiEditKey, h, 9999)
	if n := len(s.input); n == 0 || s.input[n-1].Kind != "key" {
		t.Fatalf("input=%+v", s.input)
	}

	// The person puts the keyboard away.
	callExport(wailsuiEditBlur, h, id+1)
	if toolkit.Focused() != "name" {
		t.Fatal("another field's keyboard")
	}
	callExport(wailsuiEditBlur, h, id)
	if toolkit.Focused() != "" || shown().ID != 0 {
		t.Fatalf("focus=%q shown=%+v", toolkit.Focused(), shown())
	}
	before := field.Text
	callExport(wailsuiEditReplace, h, id, 0, 1, text)
	s.stop()
	none := uintptr(0)
	callExport(wailsuiEditReplace, none, id, 0, 1, text)
	callExport(wailsuiEditSelect, none, id, 0, 1)
	callExport(wailsuiEditCompose, none, id, text, 0, 1)
	callExport(wailsuiEditCommit, none, id)
	callExport(wailsuiEditKey, none, 40)
	callExport(wailsuiEditBlur, none, id)
	if field.Text != before {
		t.Fatalf("edited without focus: %q", field.Text)
	}
}

// runEditorEndToEnd edits a field through the real view, as UIKit does, on the main
// thread. focus is the surface's interface, with nothing focused.
func runEditorEndToEnd(s *surface, toolkit *fluidui.UI) error {
	field := &fluidui.Widget{ID: "field", Kind: fluidui.InputKind, Bounds: fluidui.Rect{X: 10, Y: 50, W: 150, H: 36}, Text: "hello big world"}
	if err := toolkit.Add(field); err != nil {
		return err
	}
	if err := toolkit.Focus("field"); err != nil {
		return err
	}
	s.frame()
	view, class := objc.ID(uintptr(s.view)), objc.GetClass("WailsuiEditor")
	find := func() objc.ID {
		subviews := view.Send(objc.RegisterName("subviews"))
		for i := range objc.Send[uint](subviews, objc.RegisterName("count")) {
			if v := subviews.Send(objc.RegisterName("objectAtIndex:"), i); objc.Send[bool](v, objc.RegisterName("isKindOfClass:"), class) {
				return v
			}
		}
		return 0
	}
	editor := find()
	if editor == 0 {
		return errors.New("a focused field has no editor")
	}
	ns := func(text string) objc.ID {
		return objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), text)
	}
	send := func(selector string, args ...any) { objc.Send[struct{}](editor, objc.RegisterName(selector), args...) }
	check := func(what, text string, start, end int) error {
		anchor, caret, _ := toolkit.Selection("field")
		if field.Text != text || min(anchor, caret) != start || max(anchor, caret) != end {
			return fmt.Errorf("%s: text=%q selection=%d-%d", what, field.Text, anchor, caret)
		}
		return nil
	}
	send("selectAll:", objc.ID(0))
	if err := check("select all", "hello big world", 0, 15); err != nil {
		return err
	}
	send("insertText:", ns("a"))
	for range 20 {
		send("insertText:", ns("b")) // as fast as a text replacement types
	}
	if err := check("typed", "abbbbbbbbbbbbbbbbbbbb", 21, 21); err != nil {
		return err
	}
	send("deleteBackward")
	if err := check("deleted", "abbbbbbbbbbbbbbbbbbb", 20, 20); err != nil {
		return err
	}
	// The caret is where the toolkit has it, in the view's coordinates.
	at := editor.Send(objc.RegisterName("endOfDocument"))
	caret := objc.Send[cgRect](editor, objc.RegisterName("caretRectForPosition:"), at)
	want, _ := toolkit.CaretBounds("field")
	if caret.x != want.X-10-1 || caret.y != want.Y-50 || caret.h != want.H {
		return fmt.Errorf("caret=%+v want=%+v", caret, want)
	}
	send("selectAll:", objc.ID(0))
	send("cut:", objc.ID(0))
	if err := check("cut", "", 0, 0); err != nil {
		return err
	}
	// A password is not copied, and text that cannot be edited is not changed.
	field.Text, field.Password = "hunter2", true
	s.frame()
	s.syncEditor()
	send("selectAll:", objc.ID(0))
	can := func(selector string) bool {
		return objc.Send[bool](editor, objc.RegisterName("canPerformAction:withSender:"), objc.RegisterName(selector), objc.ID(0))
	}
	if can("copy:") || can("cut:") {
		return errors.New("a password can be copied")
	}
	field.Password, field.ReadOnly = false, true
	s.syncEditor()
	if !can("copy:") || can("cut:") || can("paste:") {
		return errors.New("a read-only field's menu")
	}
	send("insertText:", ns("x"))
	if field.Text != "hunter2" {
		return fmt.Errorf("a read-only field was edited: %q", field.Text)
	}
	toolkit.Blur()
	s.frame()
	if find() != 0 {
		return errors.New("a field without focus has an editor")
	}
	return toolkit.Remove("field")
}
