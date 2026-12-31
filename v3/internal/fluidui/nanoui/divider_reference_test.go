//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestDividerPaintsThemeBorderAtDevicePixels(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{
		{"light", Light()},
		{"dark", Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gpu := &recordingGPU{}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, 240, 120, 2, tc.theme, gpu)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()

			NewDivider("divider").Widget.Paint(r, fluidui.Rect{X: 10.3, Y: 20.7, W: 100, H: 1})
			if len(gpu.fills) != 1 {
				t.Fatalf("divider fills = %d, want 1", len(gpu.fills))
			}
			got := gpu.fills[0]
			// At 2x both edges snap to half-logical-pixel boundaries.
			want := fluidui.Rect{X: 10.5, Y: 20.5, W: 100, H: 1}
			if !rectAlmostEqual(got.bounds, want) {
				t.Fatalf("divider bounds = %+v, want %+v", got.bounds, want)
			}
			if got.radius != 0 || got.ink != tc.theme.Border {
				t.Fatalf("divider paint = radius %g ink %v, want square %v", got.radius, got.ink, tc.theme.Border)
			}
		})
	}
}

func TestVerticalDividerPaintsOnePixelWide(t *testing.T) {
	gpu := &recordingGPU{}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 240, 120, 1, Light(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	NewVerticalDivider("divider").Widget.Paint(r, fluidui.Rect{X: 40, Y: 10, W: 1, H: 80})
	if len(gpu.fills) != 1 {
		t.Fatalf("vertical divider fills = %d, want 1", len(gpu.fills))
	}
	got := gpu.fills[0]
	want := fluidui.Rect{X: 40, Y: 10, W: 1, H: 80}
	if !rectAlmostEqual(got.bounds, want) {
		t.Fatalf("vertical divider bounds = %+v, want %+v", got.bounds, want)
	}
	if got.ink != Light().Border {
		t.Fatalf("vertical divider ink = %v, want border %v", got.ink, Light().Border)
	}
}

func rectAlmostEqual(a, b fluidui.Rect) bool {
	const epsilon = 1e-9
	return math.Abs(a.X-b.X) < epsilon && math.Abs(a.Y-b.Y) < epsilon &&
		math.Abs(a.W-b.W) < epsilon && math.Abs(a.H-b.H) < epsilon
}
