package gallery

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Measure the real gallery's layout tree without font rasterisation, GPU work,
// or presentation. Native resize profiling measures those separate costs.
func BenchmarkGalleryResizeLayout(b *testing.B) {
	d, err := New(false)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(d.Close)
	sizes := []fluidui.Rect{{W: 1000, H: 700}, {W: 1200, H: 800}, {W: 1600, H: 1000}, {W: 1400, H: 900}}
	if err := d.UI.Layout(sizes[0]); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	frame := 0
	for b.Loop() {
		if err := d.UI.Layout(sizes[frame%len(sizes)]); err != nil {
			b.Fatal(err)
		}
		frame++
	}
}
