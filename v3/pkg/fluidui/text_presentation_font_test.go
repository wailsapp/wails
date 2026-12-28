package fluidui

import (
	"math"
	"testing"
)

func TestEditorCaretUsesRenderedFont(t *testing.T) {
	for _, kind := range []Kind{InputKind, TextareaKind} {
		t.Run(string(kind), func(t *testing.T) {
			ui := NewUI()
			parent := &Widget{ID: "parent", Kind: FlexKind, Bounds: Rect{W: 600, H: 300}, FontFamily: MonospaceFont}
			w := &Widget{ID: "editor", Parent: parent.ID, Kind: kind, Bounds: Rect{X: 20, Y: 20, W: 400, H: 100}, Text: "iiii WWWW"}
			addWidget(t, ui, parent)
			addWidget(t, ui, w)
			gpu := &styledRecordingGPU{recordingGPU: recordingGPU{width: 900, height: 400, scale: 1, opacity: 1}}
			r, err := newGPURenderer(900, 400, 1, NeutralDark(), gpu)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			if err = ui.Focus(w.ID); err != nil {
				t.Fatal(err)
			}
			for _, family := range []FontFamily{MonospaceFont, SansFont, MonospaceFont} {
				parent.FontFamily = family
				ui.DrawPrepared(r)
				ui.KeyDown(KeyEnd, false)
				p := w.textPresentation
				var advance, prefix float64
				r.WithFontFamily(family, func() {
					advance, _ = r.Measure(w.Text, p.fontSize, 400)
					prefix, _ = r.Measure("ii", p.fontSize, 400)
				})
				want := w.Bounds.X + p.insets.Left + advance
				if got := textCaretBounds(w, p).X; math.Abs(got-want) > .01 {
					t.Fatalf("%s end caret x=%g, rendered text ends at %g", family, got, want)
				}
				if got := ui.textCaretAt(w, w.Bounds.X+p.insets.Left+prefix, w.Bounds.Y+p.insets.Top+1); got != 2 {
					t.Fatalf("%s click at second glyph placed caret at %d", family, got)
				}
			}
			w.Bounds.W = 76 // 50 pixels of content: five monospace glyphs.
			ui.DrawPrepared(r)
			if kind == TextareaKind {
				for _, row := range w.textPresentation.rows {
					if row.end-row.start > 5 {
						t.Fatalf("wrapping used a different font from rendering: bounds=%+v row=%+v", w.Bounds, row)
					}
				}
			}
		})
	}
}
