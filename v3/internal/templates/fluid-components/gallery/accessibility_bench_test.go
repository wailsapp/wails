package gallery

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Measure snapshot construction separately from layout, native publication and
// drawing. The complete gallery preserves its actual hierarchy and providers.
func BenchmarkGalleryAccessibilitySnapshot(b *testing.B) {
	d, err := New(true)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(d.Close)
	if err := d.UI.Layout(fluidui.Rect{W: 1100, H: 760}); err != nil {
		b.Fatal(err)
	}
	d.UI.Update(0)
	want := len(d.UI.AccessibilityTree())
	if want < 100 {
		b.Fatalf("incomplete gallery snapshot: %d nodes", want)
	}
	b.ReportAllocs()
	for b.Loop() {
		if got := len(d.UI.AccessibilityTree()); got != want {
			b.Fatalf("snapshot node count changed: %d != %d", got, want)
		}
	}
}
