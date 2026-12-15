package fluidui

import (
	"strings"
	"testing"
)

func TestTextViewDocumentAndScrolling(t *testing.T) {
	ui := NewUI()
	source := "one\r\n\ttwo\n"
	v, err := ui.AddTextView(TextViewOptions{ID: "text", Text: source, LineNumbers: true, Bounds: Rect{W: 160, H: 80}})
	if err != nil {
		t.Fatal(err)
	}
	if v.Text() != source || len(v.lines) != 3 {
		t.Fatal("document was normalized")
	}
	if err = v.SetText(strings.Repeat("line\n", 500)); err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 200, H: 100}); err != nil {
		t.Fatal(err)
	}
	if err = ui.Focus("text"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnd, false)
	for range 120 {
		ui.StepScroll(1.0 / 120)
	}
	if v.Root().ScrollY < 10000 {
		t.Fatal("keyboard scroll did not reach end")
	}
	if err = v.SetText("short"); err != nil {
		t.Fatal(err)
	}
	if v.Root().ScrollX != 0 || v.Root().ScrollY != 0 {
		t.Fatal("new document inherited old offsets")
	}
	if err = ui.Remove("text"); err != nil {
		t.Fatal(err)
	}
	if err = v.SetText("stale"); err == nil {
		t.Fatal("removed text view accepted mutation")
	}
}
