//go:build linux || darwin || windows

package fluidui

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestEditableRenderingPreservesUnfocusedControls(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		for _, kind := range []Kind{InputKind, TextareaKind} {
			for _, value := range []string{"Wide words wrap around here, again and again.", "", "one\n\ntwo"} {
				if kind == InputKind && strings.Contains(value, "\n") {
					continue
				}
				w := &Widget{ID: "text", Kind: kind, Bounds: Rect{15, 15, 190, 96}, Text: value, Placeholder: "Write something", AllowResize: kind == TextareaKind}
				if kind == InputKind {
					w.Bounds.H = 36
				}
				r.Clear()
				if kind == InputKind {
					r.Input(w.Bounds, value, w.Placeholder, State{})
				} else {
					r.Textarea(w.Bounds, value, w.Placeholder, State{})
				}
				want := append([]byte(nil), r.Image().Pix...)
				ui := NewUI()
				addWidget(t, ui, w)
				r.Clear()
				ui.Draw(r)
				if !bytes.Equal(want, r.Image().Pix) {
					t.Fatalf("%s %q differs from public control rendering", kind, value)
				}
			}
		}
	})
}

func TestPasswordInputMasksRenderedTextButKeepsEditableValue(t *testing.T) {
	r := testSkiaRenderer(t, 400, 100)
	ui := NewUI()
	w := &Widget{ID: "secret", Kind: InputKind, Bounds: Rect{20, 20, 240, 36}, Text: "sëcret", Password: true}
	addWidget(t, ui, w)
	ui.Draw(r)

	want := "••••••"
	if w.Text != "sëcret" {
		t.Fatalf("editable value = %q, want original password", w.Text)
	}
	if got := w.textPresentation.value; got != want {
		t.Fatalf("rendered presentation = %q, want masked value %q", got, want)
	}
	if got := ui.textRenderDisplay(w).Text; got != want {
		t.Fatalf("render copy = %q, want %q", got, want)
	}

	maskedPixels := append([]byte(nil), r.Image().Pix...)
	r.Clear()
	plainUI := NewUI()
	if err := plainUI.Add(&Widget{ID: "secret", Kind: InputKind, Bounds: w.Bounds, Text: want}); err != nil {
		t.Fatal(err)
	}
	plainUI.Draw(r)
	if !bytes.Equal(maskedPixels, r.Image().Pix) {
		t.Fatal("password field pixels differ from rendering the mask glyphs directly")
	}
}

func TestTextPointerUsesMeasuredGlyphWidths(t *testing.T) {
	r := testSkiaRenderer(t, 400, 160)
	ui := NewUI()
	w := &Widget{ID: "text", Kind: InputKind, Bounds: Rect{20, 20, 350, 36}, Text: "WiiiW moving text"}
	addWidget(t, ui, w)
	ui.Draw(r)
	at := func(offset int) float64 {
		width, _ := r.Measure(string([]rune(w.Text)[:offset]), w.textPresentation.fontSize, 400)
		return w.Bounds.X + 13 + width
	}
	ui.PointerDown(at(2), 38)
	if w.cursor != 2 || w.selectionAnchor != 2 {
		t.Fatalf("click caret/anchor = %d/%d, want 2/2", w.cursor, w.selectionAnchor)
	}
	ui.PointerMove(at(7), 38)
	ui.PointerUp(at(7), 38)
	if w.cursor != 7 || w.selectionAnchor != 2 {
		t.Fatalf("drag caret/anchor = %d/%d, want 7/2", w.cursor, w.selectionAnchor)
	}
	ui.PointerDownWithModifiers(at(10), 38, Modifiers{Shift: true})
	ui.PointerUp(at(10), 38)
	if w.cursor != 10 || w.selectionAnchor != 2 {
		t.Fatalf("shift click caret/anchor = %d/%d, want 10/2", w.cursor, w.selectionAnchor)
	}
}

func TestTextSelectionHighlightStaysInsideField(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		ui := NewUI()
		w := &Widget{ID: "text", Kind: InputKind, Bounds: Rect{20, 20, 180, 36}, Text: "           "}
		addWidget(t, ui, w)
		ui.setFocus(w, false)
		if err := ui.SetSelection(w.ID, 0, 0); err != nil {
			t.Fatal(err)
		}
		r.Clear()
		ui.Draw(r)
		before := r.Image()
		if err := ui.SetSelection(w.ID, 1, 9); err != nil {
			t.Fatal(err)
		}
		r.Clear()
		ui.Draw(r)
		after := r.Image()
		different := 0
		for y := 0; y < after.Bounds().Dy(); y++ {
			for x := 0; x < after.Bounds().Dx(); x++ {
				if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
					different++
					if !w.Bounds.Inset(1).Contains(float64(x), float64(y)) {
						t.Fatalf("selection changed pixel outside field at %d,%d", x, y)
					}
				}
			}
		}
		if different < 100 {
			t.Fatalf("selection changed only %d pixels", different)
		}
	})
}

func TestTextWrappingSharesRenderingAndCaretGeometry(t *testing.T) {
	r := testSkiaRenderer(t, 400, 240)
	ui := NewUI()
	w := &Widget{ID: "text", Kind: TextareaKind, Bounds: Rect{20, 20, 146, 190}, Text: "Width changes wrap these words.\n\nAnother paragraph with WWW iii."}
	addWidget(t, ui, w)
	ui.Draw(r)
	check := func() {
		t.Helper()
		p := w.textPresentation
		want := r.WrapText(w.Text, w.Bounds.W-26, p.fontSize, 400)
		if len(p.rows) != len(want) {
			t.Fatalf("visual rows %d, renderer lines %d", len(p.rows), len(want))
		}
		value := []rune(w.Text)
		for index, row := range p.rows {
			if got := string(value[row.start:row.end]); got != want[index] {
				t.Fatalf("row %d = %q, want %q", index, got, want[index])
			}
			mid := (row.start + row.end) / 2
			if got := ui.textCaretAt(w, w.Bounds.X+13+row.x(mid), w.Bounds.Y+9+(float64(index)+.5)*p.lineHeight-p.scrollY); got != mid {
				t.Fatalf("row %d hit = %d, want %d", index, got, mid)
			}
		}
	}
	check()
	w.Bounds.W = 230
	ui.Draw(r)
	check()
}

func TestTextVerticalNavigationKeepsVisualColumn(t *testing.T) {
	r := testSkiaRenderer(t, 400, 240)
	ui := NewUI()
	w := &Widget{ID: "text", Kind: TextareaKind, Bounds: Rect{20, 20, 180, 180}, Text: "iiiiWWWW\nx\niiiiWWWW\nwords that wrap into many visual rows here"}
	addWidget(t, ui, w)
	ui.Draw(r)
	ui.setFocus(w, false)
	if err := ui.SetSelection(w.ID, 6, 6); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyDown, false)
	ui.KeyDown(KeyDown, false)
	if want := len([]rune("iiiiWWWW\nx\n")) + 6; w.cursor != want {
		t.Fatalf("caret = %d after short row, want %d", w.cursor, want)
	}
	p := w.textPresentation
	line := len(p.rows) - 2
	if err := ui.SetSelection(w.ID, p.rows[line].start+1, p.rows[line].start+1); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnd, false)
	if w.cursor != p.rows[line].end || p.rowAt(w.cursor) != line {
		t.Fatalf("End moved from visual row %d to %d, caret %d", line, p.rowAt(w.cursor), w.cursor)
	}
}

func TestTextFieldsScrollToCaretAndWheel(t *testing.T) {
	r := testSkiaRenderer(t, 400, 240)
	ui := NewUI()
	input := &Widget{ID: "input", Kind: InputKind, Bounds: Rect{20, 20, 120, 36}, Text: strings.Repeat("wide text ", 8)}
	area := &Widget{ID: "area", Kind: TextareaKind, Bounds: Rect{20, 80, 180, 100}, Text: strings.Repeat("another line\n", 20)}
	addWidget(t, ui, input)
	addWidget(t, ui, area)
	ui.Draw(r)
	ui.setFocus(input, false)
	ui.textEditReveal(input)
	ui.Draw(r)
	if input.textPresentation.scrollX <= 0 {
		t.Fatal("long input did not reveal ending caret")
	}
	ui.KeyDown(KeyHome, false)
	if input.textPresentation.scrollX != 0 {
		t.Fatal("Home did not reveal input start")
	}
	ui.setFocus(area, false)
	ui.textEditReveal(area)
	ui.Draw(r)
	p := area.textPresentation
	if p.scrollY <= 0 {
		t.Fatal("textarea did not reveal ending caret")
	}
	old := p.scrollY
	ui.Wheel(40, 100, 0, -40)
	if math.Abs(p.scrollY-(old-40)) > .001 {
		t.Fatalf("wheel offset = %f, want %f", p.scrollY, old-40)
	}
	ui.Draw(r)
	if math.Abs(p.scrollY-(old-40)) > .001 {
		t.Fatal("drawing snapped wheel scroll back to caret")
	}
	ui.KeyDownWithModifiers(KeyHome, Modifiers{Control: true})
	if p.scrollY != 0 {
		t.Fatal("document Home did not reveal first row")
	}
}

func TestTextSelectionAutoscrollContinuesOutsideField(t *testing.T) {
	r := testSkiaRenderer(t, 400, 240)
	ui := NewUI()
	w := &Widget{ID: "area", Kind: TextareaKind, Bounds: Rect{20, 20, 160, 100}, Text: strings.Repeat("scroll this line\n", 30)}
	addWidget(t, ui, w)
	ui.Draw(r)
	ui.PointerDown(34, 31)
	ui.PointerMove(80, 180)
	before := w.textPresentation.scrollY
	for range 30 {
		ui.StepTextSelection(1.0 / 60)
	}
	if w.textPresentation.scrollY <= before+100 {
		t.Fatalf("stationary selection scrolled from %f to %f", before, w.textPresentation.scrollY)
	}
	if w.cursor <= w.selectionAnchor {
		t.Fatal("autoscroll did not extend selection")
	}
	ui.PointerUp(80, 180)
	before = w.textPresentation.scrollY
	ui.StepTextSelection(.05)
	if w.textPresentation.scrollY != before {
		t.Fatal("selection kept scrolling after pointer release")
	}
}

func TestTextCaretGeometrySurvivesRendererReplacement(t *testing.T) {
	r, err := NewRenderer(300, 100, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	ui := NewUI()
	w := &Widget{ID: "text", Kind: InputKind, Bounds: Rect{20, 20, 250, 36}, Text: "a wide W and iii"}
	addWidget(t, ui, w)
	ui.Draw(r)
	width, _ := r.Measure("a wide W", w.textPresentation.fontSize, 400)
	r.Close()
	// Native adapters may replace a surface on resize before the next input
	// event. Hit testing must use plain cached numbers, never the closed canvas.
	ui.PointerDown(w.Bounds.X+13+width, 38)
	ui.PointerUp(w.Bounds.X+13+width, 38)
	if w.cursor != len([]rune("a wide W")) {
		t.Fatalf("caret after closing renderer = %d", w.cursor)
	}
	ui.TextInput("!")
	if w.Text != "a wide W! and iii" {
		t.Fatalf("edit between renderer replacements = %q", w.Text)
	}
	next, err := NewRenderer(600, 200, 2, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	ui.Draw(next)
	if p := w.textPresentation; p.scale != 2 || p.value != w.Text || !p.measured {
		t.Fatalf("replacement renderer did not refresh geometry: %+v", p)
	}
}
