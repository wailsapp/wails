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

// BenchmarkTableText exercises glyph placement and clipping for a scrolled
// viewport with nested window, list and row clips. Exclude driver submission.
func BenchmarkTableText(b *testing.B) {
	backend, err := New(1100, 760, 1, "../assets/Inter.ttf")
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(backend.Close)
	backend.dry = true
	labels := make([]string, 320)
	for i := range labels {
		labels[i] = fmt.Sprintf("Item %06d", i)
	}
	b.ReportAllocs()
	for b.Loop() {
		backend.Clip(fluidui.Rect{W: 1100, H: 760}, 0, func() {
			backend.Clip(fluidui.Rect{Y: 32, W: 1050, H: 656}, 4, func() {
				for row := range 32 {
					y := float64(row * 22)
					backend.Clip(fluidui.Rect{Y: y, W: 1050, H: 22}, 0, func() {
						for col := range 10 {
							backend.Text(fluidui.Rect{X: float64(col * 104), Y: y, W: 100, H: 22}, labels[row*10+col], 13, 400, color.NRGBA{A: 255}, false, 0)
						}
					})
				}
			})
		})
	}
}
