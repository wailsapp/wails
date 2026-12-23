package fluidui

import (
	"image/color"
	"testing"
)

// highlightRecorder keeps what is filled, so a test can see the marks behind the text.
type highlightRecorder struct {
	*recordingGPU
	fills   []Rect
	colours []color.Color
}

func (g *highlightRecorder) Fill(b Rect, radius float64, c color.Color) {
	g.fills = append(g.fills, b)
	g.colours = append(g.colours, c)
	g.recordingGPU.Fill(b, radius, c)
}

func drawnFills(t *testing.T, app *UI) *highlightRecorder {
	t.Helper()
	backend := &highlightRecorder{recordingGPU: &recordingGPU{width: 400, height: 200, scale: 1, opacity: 1}}
	r, err := newGPURenderer(400, 200, 1, NeutralLight(), backend)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	app.Draw(r)
	return backend
}

func TestTextHighlightsAreDrawnBehindTheTextWithoutFocus(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "source", Kind: TextareaKind, Text: "one two\nthree two", Bounds: Rect{X: 10, Y: 10, W: 300, H: 120}}
	addWidget(t, app, w)
	plain := len(drawnFills(t, app).fills)

	w.TextHighlights = []TextHighlight{{Start: 4, End: 7}, {Start: 14, End: 17, Strong: true}}
	drawn := drawnFills(t, app)
	if got := len(drawn.fills) - plain; got != 2 {
		t.Fatalf("%d more fills for two marks", got)
	}
	p := app.textPresentationFor(w)
	var marks []Rect
	var colours []color.Color
	for i, fill := range drawn.fills {
		if fill.H == p.lineHeight && fill.W < 100 {
			marks, colours = append(marks, fill), append(colours, drawn.colours[i])
		}
	}
	if len(marks) != 2 {
		t.Fatalf("marks %v", marks)
	}
	first, second := p.rows[0], p.rows[1]
	origin := w.Bounds.X + p.insets.Left
	if want := (Rect{origin + first.x(4), w.Bounds.Y + p.insets.Top, first.x(7) - first.x(4), p.lineHeight}); marks[0] != want {
		t.Errorf("first mark %v, want %v", marks[0], want)
	}
	if want := (Rect{origin + second.x(14), w.Bounds.Y + p.insets.Top + p.lineHeight, second.x(17) - second.x(14), p.lineHeight}); marks[1] != want {
		t.Errorf("second mark %v, want %v", marks[1], want)
	}
	if colours[0] == colours[1] {
		t.Error("the strong mark is drawn like the others")
	}
}

func TestTextHighlightsOutsideTheTextAreNotDrawn(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "source", Kind: TextareaKind, Text: "short", Bounds: Rect{X: 10, Y: 10, W: 300, H: 120}}
	addWidget(t, app, w)
	plain := len(drawnFills(t, app).fills)
	w.TextHighlights = []TextHighlight{{Start: 40, End: 44}, {Start: 3, End: 3}, {Start: 4, End: 2}, {Start: -6, End: -2}}
	if got := len(drawnFills(t, app).fills); got != plain {
		t.Fatalf("%d fills, %d without marks", got, plain)
	}
	w.TextHighlights = []TextHighlight{{Start: -3, End: 99}}
	if got := len(drawnFills(t, app).fills); got != plain+1 {
		t.Fatalf("a mark wider than the text drew %d fills", got-plain)
	}
}

func TestTextHighlightsMarkASingleLineInput(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "field", Kind: InputKind, Text: "find me", Bounds: Rect{X: 10, Y: 10, W: 200, H: 36}}
	addWidget(t, app, w)
	plain := len(drawnFills(t, app).fills)
	w.TextHighlights = []TextHighlight{{Start: 5, End: 7}}
	if got := len(drawnFills(t, app).fills); got != plain+1 {
		t.Fatalf("%d more fills", got-plain)
	}
}

func TestReplaceTextIsOneUndoStepWithoutFocus(t *testing.T) {
	app := NewUI()
	other := &Widget{ID: "other", Kind: InputKind, Bounds: Rect{Y: 120, W: 200, H: 36}}
	changes := 0
	w := &Widget{ID: "source", Kind: TextareaKind, Text: "héllo wörld, héllo", Bounds: Rect{W: 300, H: 100}, OnEvent: func(ev Event) {
		if ev.Type == Change {
			changes++
		}
	}}
	addWidget(t, app, w)
	addWidget(t, app, other)
	if err := app.Focus("other"); err != nil {
		t.Fatal(err)
	}
	if err := app.SetSelection("source", 2, 3); err != nil {
		t.Fatal(err)
	}
	if err := app.ReplaceText("source", 6, 11, "there"); err != nil {
		t.Fatal(err)
	}
	if w.Text != "héllo there, héllo" || changes != 1 || app.Focused() != "other" {
		t.Fatalf("text %q, %d changes, focus %q", w.Text, changes, app.Focused())
	}
	if anchor, caret, _ := app.Selection("source"); anchor != 11 || caret != 11 {
		t.Fatalf("caret %d/%d, want it after the new text", anchor, caret)
	}
	// Nothing in place of a run takes it out, which typed text cannot do.
	if err := app.ReplaceText("source", 11, 99, ""); err != nil {
		t.Fatal(err)
	}
	if w.Text != "héllo there" {
		t.Fatalf("text %q", w.Text)
	}
	if !app.Undo("source") || w.Text != "héllo there, héllo" {
		t.Fatalf("one undo gave %q", w.Text)
	}
	if !app.Undo("source") || w.Text != "héllo wörld, héllo" {
		t.Fatalf("two undos gave %q", w.Text)
	}
	if anchor, caret, _ := app.Selection("source"); anchor != 2 || caret != 3 {
		t.Fatalf("undo left the selection at %d/%d", anchor, caret)
	}
	if app.Undo("source") {
		t.Fatal("there was a third step")
	}
	if !app.Redo("source") || w.Text != "héllo there, héllo" {
		t.Fatalf("redo gave %q", w.Text)
	}
}

func TestReplaceTextClampsAndRefuses(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "field", Kind: InputKind, Text: "abc", Bounds: Rect{W: 200, H: 36}}
	addWidget(t, app, w)
	addWidget(t, app, &Widget{ID: "label", Kind: TextKind, Text: "abc", Bounds: Rect{Y: 40, W: 200, H: 20}})
	if err := app.ReplaceText("field", -4, 1, "x\ny"); err != nil || w.Text != "xybc" {
		t.Fatalf("text %q, error %v: offsets are clamped and an Input takes no newline", w.Text, err)
	}
	if err := app.ReplaceText("field", 3, 1, "!"); err != nil || w.Text != "xyb!c" {
		t.Fatalf("text %q, error %v: an end before the start is the start", w.Text, err)
	}
	if err := app.ReplaceText("label", 0, 1, "x"); err == nil {
		t.Error("a label is not a text field")
	}
	if err := app.ReplaceText("missing", 0, 1, "x"); err == nil {
		t.Error("there is no such field")
	}
	w.ReadOnly = true
	if err := app.ReplaceText("field", 0, 1, "x"); err == nil || w.Text != "xyb!c" {
		t.Errorf("a read-only field changed to %q, error %v", w.Text, err)
	}
	w.ReadOnly, w.Disabled = false, true
	if err := app.ReplaceText("field", 0, 1, "x"); err == nil || w.Text != "xyb!c" {
		t.Errorf("a disabled field changed to %q, error %v", w.Text, err)
	}
}
