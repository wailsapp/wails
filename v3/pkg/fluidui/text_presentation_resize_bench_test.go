//go:build linux || darwin || windows

package fluidui

import (
	"strings"
	"testing"
)

// This measures editor preparation with Cairo/Pango's real font measurements.
// It excludes drawing, GPU submission, window presentation and input latency.
func BenchmarkEditorResizePreparation(b *testing.B) {
	for _, tc := range []struct{ name, text string }{
		{"short", "Wide WWW and narrow iii words wrap at each editor width."},
		{"long", strings.Repeat("A paragraph with wide WWW, narrow iii, cafe\u0301 and words that wrap.\n", 32)},
	} {
		for _, mode := range []struct {
			name             string
			inputBeforePaint bool
		}{{"direct", false}, {"input-before-paint", true}} {
			b.Run(tc.name+"/"+mode.name, func(b *testing.B) {
				if err := RegisterFont("../../internal/fluidui/assets/Inter.ttf"); err != nil {
					b.Fatal(err)
				}
				r, err := NewRenderer(640, 240, 1, NeutralLight())
				if err != nil {
					b.Fatal(err)
				}
				defer r.Close()
				ui := NewUI()
				w := &Widget{ID: "editor", Kind: TextareaKind, Bounds: Rect{20, 20, 180, 120}, Text: tc.text}
				if err := ui.Add(w); err != nil {
					b.Fatal(err)
				}
				for _, width := range []float64{180, 360, 180, 360} {
					w.Bounds.W = width
					if mode.inputBeforePaint {
						// Input needs current numeric geometry before a renderer is
						// available, so this provisional layout remains necessary.
						ui.textPresentationFor(w)
					}
					ui.prepareTextPresentation(r, width)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					width := float64(180 + (i%2)*180)
					w.Bounds.W = width
					if mode.inputBeforePaint {
						// Input needs current numeric geometry before a renderer is
						// available, so this provisional layout remains necessary.
						ui.textPresentationFor(w)
					}
					ui.prepareTextPresentation(r, width)
				}
			})
		}
	}
}
