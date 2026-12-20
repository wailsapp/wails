//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"math"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestProgressPaintsReferenceTrackAndAccentFill(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{
		{"light", Light()},
		{"dark", Dark()},
	} {
		for _, value := range []float64{0, .25, .5, 1} {
			name := tc.name + "/" + map[float64]string{0: "empty", .25: "quarter", .5: "half", 1: "complete"}[value]
			t.Run(name, func(t *testing.T) {
				gpu, bounds := paintProgressForTest(t, tc.theme, value, false)
				wantFills := 2
				if value == 0 {
					wantFills = 1
				}
				if len(gpu.fills) != wantFills {
					t.Fatalf("fills = %#v, want %d", gpu.fills, wantFills)
				}
				track := gpu.fills[0]
				if track.bounds != bounds || track.radius != bounds.H/2 || track.ink != tc.theme.Muted {
					t.Fatalf("track = %+v, want %+v radius %g ink %v", track, bounds, bounds.H/2, tc.theme.Muted)
				}
				if value == 0 {
					return
				}
				fill := gpu.fills[1]
				want := fluidui.Rect{X: bounds.X, Y: bounds.Y, W: bounds.W * value, H: bounds.H}
				if !rectAlmostEqual(fill.bounds, want) || fill.radius != bounds.H/2 || fill.ink != tc.theme.Primary {
					t.Fatalf("fill = %+v, want %+v radius %g ink %v", fill, want, bounds.H/2, tc.theme.Primary)
				}
			})
		}
	}
}

func TestProgressEasesTowardNewValue(t *testing.T) {
	view := fluidui.NewUI()
	bar := NewProgress("progress-anim", ProgressProps{Value: 0})
	root := fluidui.NewFlex("root", fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}, bar)
	if err := view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 200, H: 20}); err != nil {
		t.Fatal(err)
	}
	bounds, ok := view.Bounds("progress-anim")
	if !ok || bounds.W != 200 {
		t.Fatalf("progress bounds = %+v, present=%t", bounds, ok)
	}
	view.Update(0)
	bar.Widget.Value = 1
	view.Update(0)
	if width := progressPaintWidth(t, Light(), bar.Widget, false); width != 0 {
		t.Fatalf("width at retarget = %g, want 0", width)
	}
	view.Update(110 * time.Millisecond)
	want := 200 * (1 - math.Pow(1-.5, 3)) // EaseOut at half the duration.
	if width := progressPaintWidth(t, Light(), bar.Widget, false); math.Abs(width-want) > 1e-9 {
		t.Fatalf("width halfway = %g, want %g", width, want)
	}
	view.Update(time.Duration(ProgressAnimationDuration * float64(time.Second)))
	if width := progressPaintWidth(t, Light(), bar.Widget, false); math.Abs(width-200) > 1e-9 {
		t.Fatalf("width settled = %g, want 200", width)
	}
}

func TestProgressReducedMotionJumpsToTarget(t *testing.T) {
	view := fluidui.NewUI()
	view.ReducedMotion = true
	bar := NewProgress("progress-reduced", ProgressProps{Value: 0})
	root := fluidui.NewFlex("root", fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}, bar)
	if err := view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 200, H: 20}); err != nil {
		t.Fatal(err)
	}
	bar.Widget.Value = 1
	view.Update(0)
	if width := progressPaintWidth(t, Light(), bar.Widget, false); math.Abs(width-200) > 1e-9 {
		t.Fatalf("width = %g, want an immediate 200", width)
	}
}

func TestProgressDisabledPaintsAtHalfOpacity(t *testing.T) {
	gpu, bounds := paintProgressForTest(t, Dark(), .68, true)
	if len(gpu.opacities) != 1 || gpu.opacities[0] != ProgressDisabledOpacity {
		t.Fatalf("opacities = %#v, want one %g layer", gpu.opacities, ProgressDisabledOpacity)
	}
	if len(gpu.fills) != 2 || gpu.fills[1].bounds.W != bounds.W*.68 {
		t.Fatalf("disabled progress lost its value geometry: %#v", gpu.fills)
	}
}

func paintProgressForTest(t *testing.T, theme fluidui.Theme, value float64, disabled bool) (*progressRecordingGPU, fluidui.Rect) {
	t.Helper()
	bar := NewProgress("progress", ProgressProps{Value: value, Disabled: disabled})
	bounds := fluidui.Rect{X: 10, Y: 20, W: 200, H: ProgressHeight}
	bar.Widget.Bounds = bounds
	gpu := &progressRecordingGPU{}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 260, 60, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(renderer.Close)
	state := fluidui.ControlState{State: fluidui.State{Disabled: disabled}}
	if !bar.Widget.PaintControl(renderer, bar.Widget, state) {
		t.Fatal("progress painter deferred to the default paint")
	}
	return gpu, bounds
}

func progressPaintWidth(t *testing.T, theme fluidui.Theme, w *fluidui.Widget, disabled bool) float64 {
	t.Helper()
	gpu := &progressRecordingGPU{}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 260, 60, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(renderer.Close)
	w.PaintControl(renderer, w, fluidui.ControlState{State: fluidui.State{Disabled: disabled}})
	if len(gpu.fills) < 2 {
		return 0
	}
	return gpu.fills[len(gpu.fills)-1].bounds.W
}
