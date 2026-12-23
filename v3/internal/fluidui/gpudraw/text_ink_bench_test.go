package gpudraw

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

// Exercise the offscreen labels measured in the gallery resize diagnostic:
// changing row widths, stable text, and a retained frame that must be redrawn.
// GPU submission is disabled; native gallery timing measures the whole window.
func BenchmarkResizeClippedTextInk(b *testing.B) {
	backend, err := New(1100, 760, 1, "../assets/Inter.ttf")
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(backend.Close)
	backend.clips = []clip{{box: fluidui.Rect{W: 1100, H: 100}}}
	labels := make([]string, 300)
	for i := range labels {
		labels[i] = fmt.Sprintf("Gallery row %03d — application controls", i)
	}
	var record Recording
	frame := 0
	b.ReportAllocs()
	for b.Loop() {
		backend.Record(&record, false)
		backend.dry = true
		width := float64(960+(frame*17)%340) / 3
		for _, label := range labels {
			backend.Text(fluidui.Rect{X: 12, Y: 200, W: width, H: 24}, label, 14, 400, color.NRGBA{A: 255}, false, 0)
		}
		backend.StopRecording()
		frame++
	}
}
