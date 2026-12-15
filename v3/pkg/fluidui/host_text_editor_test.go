package fluidui

import (
	"bytes"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

var hostKey uihost.Key

func hostEditorUI(t *testing.T, w *Widget) *UI {
	t.Helper()
	u := NewUI()
	if w.Bounds == (Rect{}) {
		w.Bounds = Rect{20, 30, 200, 36}
	}
	if err := u.Add(w); err != nil {
		t.Fatal(err)
	}
	u.SetHostTextEditing(hostKey, true)
	if err := u.Focus(w.ID); err != nil {
		t.Fatal(err)
	}
	return u
}

func TestHostTextEditorReportsTheFocusedField(t *testing.T) {
	w := &Widget{ID: "name", Kind: InputKind, Text: "héllo 😀"}
	u := hostEditorUI(t, w)
	if err := u.SetSelection("name", 5, 1); err != nil {
		t.Fatal(err)
	}
	e, ok := u.HostTextEditor(hostKey)
	if !ok || e.Text != w.Text || e.Anchor != 5 || e.Caret != 1 || e.Multiline || e.MarkedStart != e.MarkedEnd {
		t.Fatalf("ok=%v editor=%+v", ok, e)
	}
	if e.Bounds != w.Bounds || len(e.Rows) != 1 {
		t.Fatalf("bounds=%+v rows=%d", e.Bounds, len(e.Rows))
	}
	row := e.Rows[0]
	if row.Start != 0 || row.End != utf8.RuneCountInString(w.Text) || len(row.X) != row.End+1 {
		t.Fatalf("row=%+v", row)
	}
	for i := 1; i < len(row.X); i++ {
		if row.X[i] <= row.X[i-1] {
			t.Fatalf("carets do not advance: %v", row.X)
		}
	}
	// The row's carets are where the toolkit puts its own.
	for offset := range row.X {
		_ = u.SetSelection("name", offset, offset)
		if caret, _ := u.CaretBounds("name"); caret.X != row.X[offset] || caret.Y != row.CaretY || caret.H != row.CaretH {
			t.Fatalf("offset %d: caret=%+v row=%+v", offset, caret, row)
		}
	}
}

func TestHostTextEditorIsOnlyForFieldsItCanEdit(t *testing.T) {
	for name, w := range map[string]*Widget{
		"button":   {ID: "x", Kind: ButtonKind, Text: "Go"},
		"otp":      {ID: "x", Kind: InputOTPKind},
		"no caret": {ID: "x", Kind: InputKind, noCaret: true},
	} {
		u := hostEditorUI(t, w)
		if _, ok := u.HostTextEditor(hostKey); ok || u.HostEditsText(hostKey) {
			t.Errorf("%s: the host edits it", name)
		}
	}
	u := hostEditorUI(t, &Widget{ID: "x", Kind: InputKind})
	if !u.HostEditsText(hostKey) {
		t.Fatal("the host does not edit an input")
	}
	u.SetHostTextEditing(hostKey, false)
	if u.HostEditsText(hostKey) {
		t.Fatal("the toolkit's own editing is replaced")
	}
	u.SetHostTextEditing(hostKey, true)
	u.Blur()
	if u.HostEditsText(hostKey) {
		t.Fatal("nothing has focus")
	}
}

func TestHostReplaceTextEditsWithHistoryAndEvents(t *testing.T) {
	var changes []any
	w := &Widget{ID: "name", Kind: InputKind, Text: "one two", OnEvent: func(e Event) {
		if e.Type == Change {
			changes = append(changes, e.Value)
		}
	}}
	u := hostEditorUI(t, w)
	e, _ := u.HostTextEditor(hostKey)
	if !u.HostReplaceText(hostKey, e.ID, 4, 7, "th\nree") || w.Text != "one three" || w.cursor != 9 {
		t.Fatalf("text=%q caret=%d", w.Text, w.cursor)
	}
	if len(changes) != 1 || changes[0] != "one three" {
		t.Fatalf("changes=%v", changes)
	}
	if !u.Undo("name") || w.Text != "one two" {
		t.Fatalf("undo: %q", w.Text)
	}
	// A range that runs past the text, and a field that has gone.
	if !u.HostReplaceText(hostKey, e.ID, 99, 120, "!") || w.Text != "one two!" {
		t.Fatalf("past the end: %q", w.Text)
	}
	if u.HostReplaceText(hostKey, e.ID+1, 0, 1, "x") || u.HostSelectText(hostKey, e.ID+1, 0, 1) || u.HostReplaceText(hostKey, e.ID, 0, 1, "\xff") {
		t.Fatal("an edit that is not the field's was taken")
	}
	w.ReadOnly = true
	if u.HostReplaceText(hostKey, e.ID, 0, 1, "x") || u.HostComposeText(hostKey, e.ID, "x", 1, 1) {
		t.Fatal("a read-only field was edited")
	}
	if !u.HostSelectText(hostKey, e.ID, 0, 3) || u.SelectedText("name") != "one" {
		t.Fatal("a read-only field's text was not selected")
	}
}

func TestHostComposeTextIsMarkedUntilCommitted(t *testing.T) {
	w := &Widget{ID: "name", Kind: InputKind, Text: "ab"}
	u := hostEditorUI(t, w)
	_ = u.SetSelection("name", 1, 1)
	e, _ := u.HostTextEditor(hostKey)
	if !u.HostComposeText(hostKey, e.ID, "にほ", 2, 2) {
		t.Fatal("no composition")
	}
	e, _ = u.HostTextEditor(hostKey)
	if w.Text != "ab" || e.Text != "aにほb" || e.MarkedStart != 1 || e.MarkedEnd != 3 || e.Caret != 3 || len(e.Rows[0].X) != 5 {
		t.Fatalf("text=%q editor=%+v", w.Text, e)
	}
	if !u.HostReplaceText(hostKey, e.ID, 1, 3, "日本") || w.Text != "a日本b" || w.cursor != 3 {
		t.Fatalf("replaced: %q caret=%d", w.Text, w.cursor)
	}
	if !u.HostComposeText(hostKey, e.ID, "x", 1, 1) || !u.HostCommitComposition(hostKey, e.ID) || w.Text != "a日本xb" {
		t.Fatalf("committed: %q", w.Text)
	}
	if u.HostCommitComposition(hostKey, e.ID) || u.HostComposeText(hostKey, e.ID, "", 0, 0) {
		t.Fatal("there was no composition")
	}
	// An edit elsewhere keeps the composition first.
	u.HostComposeText(hostKey, e.ID, "y", 1, 1)
	if !u.HostReplaceText(hostKey, e.ID, 0, 1, "A") || w.Text != "A日本xyb" {
		t.Fatalf("edited elsewhere: %q", w.Text)
	}
}

func TestHostTextEditorPasswordAndRows(t *testing.T) {
	w := &Widget{ID: "secret", Kind: InputKind, Text: "iiiWWW", Password: true}
	u := hostEditorUI(t, w)
	e, _ := u.HostTextEditor(hostKey)
	if !e.Password || e.Text != "iiiWWW" || len(e.Rows[0].X) != 7 {
		t.Fatalf("editor=%+v", e)
	}
	step := e.Rows[0].X[1] - e.Rows[0].X[0]
	for i := 1; i < 7; i++ {
		if got := e.Rows[0].X[i] - e.Rows[0].X[i-1]; got != step {
			t.Fatalf("a password's letters show in its geometry: %v", e.Rows[0].X)
		}
	}

	w = &Widget{ID: "notes", Kind: TextareaKind, Bounds: Rect{0, 0, 200, 80}, Text: "a\nb\nc"}
	u = hostEditorUI(t, w)
	e, _ = u.HostTextEditor(hostKey)
	if !e.Multiline || len(e.Rows) != 3 || e.Rows[1].Start != 2 || e.Rows[1].Y <= e.Rows[0].Y {
		t.Fatalf("rows=%+v", e.Rows)
	}
}

// A finger focuses a field the host edits as it lifts, and selects nothing: what it
// does to the text of a field with focus is the platform's. A drag over one scrolls.
func TestHostTextEditorTouches(t *testing.T) {
	field := &Widget{ID: "name", Kind: InputKind, Bounds: Rect{0, 0, 200, 36}, Text: "hello big world"}
	u := hostEditorUI(t, field)
	u.Blur()
	u.TouchDown(60, 18)
	if u.Focused() != "" {
		t.Fatal("a finger that has only landed focused the field")
	}
	u.TouchMove(62, 19)
	u.TouchUp(62, 19)
	if u.Focused() != "name" || field.cursor != field.selectionAnchor {
		t.Fatalf("focus=%q selection=%d-%d", u.Focused(), field.selectionAnchor, field.cursor)
	}
	u.Blur()
	u.TouchDown(20, 18)
	u.TouchMove(120, 18)
	u.TouchUp(120, 18)
	if u.Focused() != "" || field.cursor != field.selectionAnchor {
		t.Fatalf("a drag over the field: focus=%q selection=%d-%d", u.Focused(), field.selectionAnchor, field.cursor)
	}
	u.TouchDown(60, 18)
	u.CancelPointer()
	u.TouchUp(60, 18)
	if u.Focused() != "" {
		t.Fatal("a cancelled touch focused the field")
	}

	// The toolkit's own editing is as it was.
	u.SetHostTextEditing(hostKey, false)
	u.TouchDown(20, 18)
	if u.Focused() != "name" {
		t.Fatal("a press did not focus the field")
	}
	u.TouchMove(120, 18)
	u.TouchUp(120, 18)
	if field.cursor == field.selectionAnchor {
		t.Fatal("a drag selected nothing")
	}
}

func TestHostTextEditorDragScrolls(t *testing.T) {
	u := NewUI()
	field := &Widget{ID: "name", Kind: InputKind, Bounds: Rect{0, 40, 180, 36}}
	if err := u.Add(&Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{0, 0, 200, 100}, ContentWidth: 200, ContentHeight: 600}); err != nil {
		t.Fatal(err)
	}
	field.Parent = "scroll"
	if err := u.Add(field); err != nil {
		t.Fatal(err)
	}
	u.SetHostTextEditing(hostKey, true)
	u.TouchDown(60, 60)
	u.TouchMove(60, 40)
	u.TouchMove(60, 20)
	u.TouchUp(60, 20)
	w, _ := u.Lookup("scroll")
	if w.ScrollY <= 0 || u.Focused() != "" {
		t.Fatalf("scrolled=%v focus=%q", w.ScrollY, u.Focused())
	}
}

func TestHostTextEditorDragScrollsItsOwnText(t *testing.T) {
	field := &Widget{ID: "notes", Kind: TextareaKind, Bounds: Rect{0, 0, 200, 60}, Text: "a\nb\nc\nd\ne\nf\ng\nh"}
	u := hostEditorUI(t, field)
	u.TouchDown(60, 50)
	u.TouchMove(60, 40)
	u.TouchMove(60, 20)
	u.TouchUp(60, 20)
	if p := u.textPresentationFor(field); p.scrollY <= 0 {
		t.Fatalf("scrolled=%v", p.scrollY)
	}
	if field.cursor != field.selectionAnchor {
		t.Fatal("a drag selected text")
	}
}

// The host's controls draw the caret and the selection, and the toolkit the line under
// a composition that the host keeps as text.
func TestHostTextEditorDrawing(t *testing.T) {
	w := &Widget{ID: "name", Kind: InputKind, Text: "hello"}
	u := hostEditorUI(t, w)
	draw := func() []byte {
		// What is drawn goes over what was there, so each is drawn afresh.
		r, err := NewRenderer(300, 100, 1, NeutralLight())
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		u.Draw(r)
		return bytes.Clone(r.Image().Pix)
	}
	// The focus ring arrives first.
	for i := range 60 {
		u.Update(time.Duration(i) * 50 * time.Millisecond)
		draw()
	}
	plain := draw()
	if !bytes.Equal(plain, draw()) {
		t.Fatal("the field is still changing")
	}
	e, _ := u.HostTextEditor(hostKey)
	u.HostSelectText(hostKey, e.ID, 0, 5)
	if !bytes.Equal(plain, draw()) {
		t.Fatal("the toolkit drew the host's selection")
	}
	u.HostSelectText(hostKey, e.ID, 5, 5)
	if !u.HostMarkText(hostKey, e.ID, 1, 4) || bytes.Equal(plain, draw()) {
		t.Fatal("a composition has no line")
	}
	u.HostMarkText(hostKey, e.ID, 0, 0)
	if !bytes.Equal(plain, draw()) {
		t.Fatal("a composition that ended has its line")
	}
	if u.HostMarkText(hostKey, e.ID+1, 1, 4) {
		t.Fatal("another field's composition")
	}
	u.SetHostTextEditing(hostKey, false)
	if bytes.Equal(plain, draw()) {
		t.Fatal("the toolkit's own editing has no caret")
	}
}
