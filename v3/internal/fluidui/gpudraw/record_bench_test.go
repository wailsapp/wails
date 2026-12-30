package gpudraw

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

// The CPU cost of recording a call, on the context-free Backend fixture: Fill as it is
// submitted, and as it is recorded dry. No GPU work is included.
func BenchmarkRecordFill(b *testing.B) {
	rects := make([]fluidui.Rect, 1000)
	for i := range rects {
		rects[i] = fluidui.Rect{X: float64(i % 40 * 20), Y: float64(i / 40 * 20), W: 18, H: 18}
	}
	fill := color.NRGBA{R: 40, G: 90, B: 200, A: 255}
	b.Run("submitted", func(b *testing.B) {
		backend := &Backend{scale: 2, width: 1600, height: 1200, shared: &resources{}}
		for range b.N {
			for _, r := range rects {
				backend.Fill(r, 4, fill)
			}
			backend.vertices, backend.indices = backend.vertices[:0], backend.indices[:0]
		}
	})
	b.Run("recorded dry", func(b *testing.B) {
		backend := &Backend{scale: 2, width: 1600, height: 1200, shared: &resources{}}
		var rec Recording
		for range b.N {
			backend.Record(&rec, true)
			for _, r := range rects {
				backend.Fill(r, 4, fill)
			}
			backend.StopRecording()
		}
	})
	b.Run("clipped and recorded dry", func(b *testing.B) {
		backend := &Backend{scale: 2, width: 1600, height: 1200, shared: &resources{}}
		var rec Recording
		for range b.N {
			backend.Record(&rec, true)
			for _, r := range rects {
				backend.Clip(r, 2, func() { backend.Fill(r, 4, fill) })
			}
			backend.StopRecording()
		}
	})
}
