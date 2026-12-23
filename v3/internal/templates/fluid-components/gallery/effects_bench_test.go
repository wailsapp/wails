package gallery

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Isolate current-state derivation without layout, rasterisation or host pacing.
// Whole native resize and scrolling measurements remain the acceptance test.
func BenchmarkGalleryStepEffects(b *testing.B) {
	d, err := New(false)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(d.Close)
	if err := d.UI.Layout(fluidui.Rect{W: 1100, H: 760}); err != nil {
		b.Fatal(err)
	}
	d.UI.StepEffects()
	d.UI.AnimationTime = 10
	d.UI.StepEffects()
	b.ReportAllocs()
	for b.Loop() {
		d.UI.AnimationTime += 1.0 / 60
		d.UI.StepEffects()
	}
}
