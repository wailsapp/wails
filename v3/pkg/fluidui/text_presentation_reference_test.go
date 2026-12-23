//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package fluidui

import (
	"bytes"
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
