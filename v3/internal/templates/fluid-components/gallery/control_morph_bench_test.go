package gallery

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Include Update: resize-responsive demo controls can perform layout there too.
// This measures CPU work only; nativeperf covers GPU and host presentation.
func BenchmarkControlMorphGalleryResize(b *testing.B) {
	d, err := New(false)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(d.Close)
	d.UI.ReducedMotion = true
	sizes := []fluidui.Rect{{W: 1000, H: 700}, {W: 1200, H: 800}, {W: 1600, H: 1000}, {W: 1400, H: 900}}
	if err := d.UI.Layout(sizes[0]); err != nil {
		b.Fatal(err)
	}
	d.UI.Update(0)
	b.ReportAllocs()
	frame := 1
	for b.Loop() {
		if err := d.UI.Layout(sizes[frame%len(sizes)]); err != nil {
			b.Fatal(err)
		}
		d.UI.Update(time.Duration(frame) * time.Second / 60)
		frame++
	}
}
