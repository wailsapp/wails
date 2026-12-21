package fluidui

import (
	"strings"
	"testing"
)

func TestTextareaLineNumbersPreserveEditingGeometry(t *testing.T) {
	app := NewUI()
	editor := idNewTextarea("sql", TextareaProps{Value: "SELECT name, client, budget FROM projects;\nWHERE budget > 100;", LineNumbers: true}).WithBounds(Rect{X: 20, Y: 20, W: 180, H: 100})
	if err := app.AddTree(editor); err != nil {
		t.Fatal(err)
	}
	w, _ := app.Lookup("sql")
	p := app.textPresentationFor(w)
	if p.gutterWidth <= 0 || len(p.rows) < 3 {
		t.Fatalf("missing gutter or wrapping: gutter=%g rows=%d", p.gutterWidth, len(p.rows))
	}
	// The gutter shifts both painted text and pointer-to-caret coordinates.
	x := w.Bounds.X + p.insets.Left
	app.PointerDown(x, w.Bounds.Y+p.insets.Top+p.lineHeight/2)
	app.PointerUp(x, w.Bounds.Y+p.insets.Top+p.lineHeight/2)
	anchor, caret, _ := app.Selection("sql")
	if anchor != 0 || caret != 0 {
		t.Fatalf("first text position selected %d/%d", anchor, caret)
	}
	if err := app.SetSelection("sql", len([]rune(w.Text)), len([]rune(w.Text))); err != nil {
		t.Fatal(err)
	}
	p.revealCaret(w)
	if p.scrollY <= 0 {
		t.Fatal("caret did not scroll the wrapped editor")
	}
	app.TextInput("\nORDER BY name;")
	if !strings.HasSuffix(w.Text, "\nORDER BY name;") {
		t.Fatalf("editing with gutter changed text incorrectly: %q", w.Text)
	}
	before := p.gutterWidth
	w.Text = strings.Repeat("x\n", 100)
	p = app.textPresentationFor(w)
	if p.gutterWidth <= before {
		t.Fatal("gutter did not grow for three-digit source lines")
	}
	w.LineNumbers = false
	p = app.textPresentationFor(w)
	if p.gutterWidth != 0 || p.insets.Left != 13 {
		t.Fatal("disabling line numbers retained the gutter")
	}
}

func TestLineNumbersDoNotAffectSingleLineInput(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "input", Kind: InputKind, Text: "query", LineNumbers: true, Bounds: Rect{W: 200, H: 32}}
	if err := app.Add(w); err != nil {
		t.Fatal(err)
	}
	if p := app.textPresentationFor(w); p.gutterWidth != 0 || p.insets.Left != 13 {
		t.Fatalf("input unexpectedly has a gutter: %+v", p)
	}
}
