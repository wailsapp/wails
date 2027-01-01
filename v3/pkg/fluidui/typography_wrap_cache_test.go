package fluidui

import (
	"strings"
	"testing"
)

// narrowWrapView is a column narrow enough that its text wraps, in Typography and in a
// custom widget's MeasureWrappedText, measured as measure sets up.
func narrowWrapView(t *testing.T, measure func(*UI)) *UI {
	t.Helper()
	text := "one two three four five six seven eight nine ten eleven twelve"
	note := &Widget{ID: "note", Parent: "column", Kind: CustomKind, Text: text}
	note.MeasureWrappedText(10, 400, 14, Edges{})
	view := NewUI()
	measure(view)
	if err := view.AddWidgets(&Widget{ID: "column", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Width: Px(200), Height: Px(400)}}, note); err != nil {
		t.Fatal(err)
	}
	if err := view.AddTree(Element{Widget: &Widget{ID: "prose-holder", Parent: "column", Kind: FlexKind, Flex: &FlexStyle{Direction: Column}}, Children: []Element{
		idNewTypography("prose", text, TypographyProps{}),
	}}); err != nil {
		t.Fatal(err)
	}
	return view
}

func measures(trace []string) int {
	n := 0
	for _, entry := range trace {
		if strings.HasPrefix(entry, "measure:") {
			n++
		}
	}
	return n
}

// With the renderer's own measurer a wrap is kept from one layout to the next, so long
// text is not wrapped again each frame because something else moved. A text scale
// change is a different measurement, and wraps again.
func TestRendererMeasuredWrapsAreKeptAcrossLayouts(t *testing.T) {
	r, gpu := newDocumentScopeRenderer()
	view := narrowWrapView(t, func(ui *UI) { ui.SetRendererMeasurer(r) })
	bounds := Rect{W: 200, H: 400}
	if err := view.Layout(bounds); err != nil {
		t.Fatal(err)
	}
	first := view.byID["note"].Bounds
	if first.H <= 14 {
		t.Fatalf("the text did not wrap: %+v", first)
	}
	if measures(gpu.trace) == 0 {
		t.Fatal("nothing was measured")
	}
	gpu.trace = nil
	if err := view.Layout(bounds); err != nil {
		t.Fatal(err)
	}
	if n := measures(gpu.trace); n != 0 {
		t.Fatalf("a second layout measured %d times", n)
	}
	if view.byID["note"].Bounds != first {
		t.Fatalf("kept wrap laid out differently: %+v, was %+v", view.byID["note"].Bounds, first)
	}

	if err := r.SetTextScale(2); err != nil {
		t.Fatal(err)
	}
	gpu.trace = nil
	if err := view.Layout(bounds); err != nil {
		t.Fatal(err)
	}
	if measures(gpu.trace) == 0 {
		t.Fatal("a new text scale did not measure again")
	}
	if view.byID["note"].Bounds.H <= first.H {
		t.Fatalf("larger text did not take more lines: %+v, was %+v", view.byID["note"].Bounds, first)
	}
}

// Any other measurer may change what it answers without changing itself, so its wraps
// last one layout.
func TestCustomMeasuredWrapsLastOneLayout(t *testing.T) {
	calls, wide := 0, 6.
	view := narrowWrapView(t, func(ui *UI) {
		ui.MeasureWidget = func(w *Widget) (float64, float64) {
			calls++
			return float64(len(w.Text)) * wide, 14
		}
	})
	bounds := Rect{W: 200, H: 400}
	if err := view.Layout(bounds); err != nil {
		t.Fatal(err)
	}
	first := view.byID["note"].Bounds
	calls = 0
	wide = 12 // the same function now measures wider
	if err := view.Layout(bounds); err != nil {
		t.Fatal(err)
	}
	if calls == 0 {
		t.Fatal("a second layout did not measure with the custom measurer")
	}
	if view.byID["note"].Bounds.H <= first.H {
		t.Fatalf("wider measurements were not used: %+v, was %+v", view.byID["note"].Bounds, first)
	}
}
