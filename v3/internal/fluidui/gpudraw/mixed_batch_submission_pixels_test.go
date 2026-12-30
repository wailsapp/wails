//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

func TestMixedGlyphBatchReducesSubmissions(t *testing.T) {
	b, err := NewWithOptions(256, 160, 1, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	layer, err := b.NewLayer(256, 160)
	if err != nil {
		t.Fatal(err)
	}
	reference := layer.(*Backend)
	defer reference.Close()
	draw := func(target *Backend, separate bool) {
		for i := 0; i < 64; i++ {
			box := fluidui.Rect{X: float64(i%8) * 30, Y: float64(i/8) * 18, W: 26, H: 16}
			target.Fill(box, 3, color.NRGBA{R: 40, G: 80, B: 140, A: 180})
			if separate {
				target.Flush()
			}
			target.Text(box, "A", 12, 400, color.NRGBA{R: 230, G: 240, B: 250, A: 220}, false, 0)
			if separate {
				target.Flush()
			}
		}
		target.Flush()
	}
	b.Clear(color.NRGBA{})
	draw(b, true) // Warm glyph coverage before counting steady submissions.
	b.Clear(color.NRGBA{})
	b.ResetStats()
	draw(b, false)
	actualCalls := b.Stats().DrawCalls
	actual := textImagePixels(b.Image())
	reference.Clear(color.NRGBA{})
	reference.ResetStats()
	draw(reference, true)
	referenceCalls := reference.Stats().DrawCalls
	if !bytes.Equal(actual, textImagePixels(reference.Image())) {
		t.Fatal("mixed batch changed primitive blending or order")
	}
	if actualCalls != 1 || referenceCalls != 128 {
		t.Fatalf("submissions mixed=%d separate=%d, want1/128", actualCalls, referenceCalls)
	}
	t.Logf("submissions: %d mixed, %d separate", actualCalls, referenceCalls)
}
