package fluiduidemo

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
	"time"
)

// CPU update/layout work only; font rasterisation and GPU submission are separate.
func BenchmarkTransitionStudioFrame(b *testing.B) {
	d, err := NewTransitions(true)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(d.Close)
	view := fluidui.Rect{W: 1440, H: 1000}
	if err := d.UI.Layout(view); err != nil {
		b.Fatal(err)
	}
	d.UI.Update(0)
	b.ReportAllocs()
	frame := 0
	for b.Loop() {
		d.UI.Update(time.Duration(frame) * time.Second / 60)
		if frame%18 == 0 {
			d.transitions.selectNav((frame / 18) % 3)
		}
		if frame%30 == 0 {
			d.transitions.togglePane(true)
		}
		if frame%45 == 0 {
			d.transitions.reorder()
		}
		if err := d.UI.Layout(view); err != nil {
			b.Fatal(err)
		}
		frame++
	}
}
