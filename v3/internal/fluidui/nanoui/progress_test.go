package nanoui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"testing"
	"time"
)

type progressRecordingGPU struct {
	recordingGPU
	opacities []float64
}

func (g *progressRecordingGPU) Opacity(value float64, draw func()) {
	g.opacities = append(g.opacities, value)
	draw()
}

func TestNewProgressMatchesNanoUIProportions(t *testing.T) {
	bar := NewProgress("progress", ProgressProps{Value: .4, Label: "Upload progress"})
	w := bar.Widget
	if w == nil || w.Kind != fluidui.ProgressKind {
		t.Fatalf("progress kind = %#v, want native progress", w)
	}
	if w.PaintControl == nil || w.OnStep == nil {
		t.Fatal("progress has no NanoUI painter or value transition")
	}
	if w.Flex == nil || w.Flex.Width != fluidui.Percent(100) || w.Flex.Height != fluidui.Px(ProgressHeight) || !w.Flex.NoShrink {
		t.Fatalf("progress flex = %#v, want a full-width 6 px track", w.Flex)
	}
	if ProgressHeight != 6 || ProgressRadius != 3 {
		t.Fatalf("reference metrics changed: height %d radius %d", ProgressHeight, ProgressRadius)
	}
	if w.Min != 0 || w.Max != 1 || w.Value != .4 {
		t.Fatalf("progress range = %g–%g value %g, want 0–1 and 0.4", w.Min, w.Max, w.Value)
	}
	if w.Accessibility == nil || w.Accessibility.Label == nil || *w.Accessibility.Label != "Upload progress" {
		t.Fatalf("progress accessibility = %#v, want the label as its name", w.Accessibility)
	}
}

func TestProgressValueIsClamped(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   float64
		want float64
	}{
		{"empty", 0, 0},
		{"partial", .35, .35},
		{"complete", 1, 1},
		{"below", -.6, 0},
		{"above", 1.6, 1},
		{"negative infinity", math.Inf(-1), 0},
		{"positive infinity", math.Inf(1), 1},
		{"not a number", math.NaN(), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bar := NewProgress("progress", ProgressProps{Value: tc.in})
			if bar.Widget.Value != tc.want {
				t.Fatalf("value = %g, want %g", bar.Widget.Value, tc.want)
			}
		})
	}
}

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

func TestProgressExposesProgressAccessibility(t *testing.T) {
	view := fluidui.NewUI()
	bar := NewProgress("progress-a11y", ProgressProps{
		Value:       1.4,
		Label:       "Upload progress",
		Description: "Files copied to the server",
	})
	if err := view.AddTree(bar); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 240, H: 40}); err != nil {
		t.Fatal(err)
	}
	var node *fluidui.AccessibilityNode
	nodes := view.AccessibilityTree()
	for i := range nodes {
		if nodes[i].WidgetID == "progress-a11y" {
			node = &nodes[i]
			break
		}
	}
	if node == nil {
		t.Fatal("progress is missing from the accessibility tree")
	}
	if node.Role != fluidui.AccessibilityProgress || node.Name != "Upload progress" ||
		node.Description != "Files copied to the server" {
		t.Fatalf("progress node = %#v", *node)
	}
	if node.Range == nil || *node.Range != (fluidui.AccessibilityRange{Min: 0, Max: 1, Value: 1}) {
		t.Fatalf("progress range = %#v, want the clamped 0–1 value", node.Range)
	}
	if node.Actions != 0 {
		t.Fatalf("display-only progress actions = %v, want none", node.Actions)
	}
}

func TestProgressDemoSectionsIncludeEveryState(t *testing.T) {
	for _, tc := range []struct {
		name string
		tree fluidui.Element
		ids  []string
	}{
		{
			name: "demo",
			tree: NewDemo(),
			ids: []string{
				"progress-empty", "progress-partial", "progress-active", "progress-complete",
				"progress-disabled", "progress-clamped-low", "progress-clamped-high", "progress-narrow",
				// Earlier port sections remain in the shared demo.
				"text-scale-large", "switch-off", "image-contain",
			},
		},
		{
			name: "showcase",
			tree: NewShowcase(),
			ids: []string{
				"nanoui-progress-empty", "nanoui-progress-partial", "nanoui-progress-active", "nanoui-progress-complete",
				"nanoui-progress-disabled", "nanoui-progress-clamped-low", "nanoui-progress-clamped-high", "nanoui-progress-narrow",
				// Earlier port sections remain in the native demo window.
				"nanoui-switch-off", "nanoui-image-contain", "nanoui-text-title",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := fluidui.NewUI()
			if err := view.AddTree(tc.tree); err != nil {
				t.Fatal(err)
			}
			if err := view.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
				t.Fatal(err)
			}
			for _, id := range tc.ids {
				widget, ok := view.Lookup(id)
				if !ok {
					t.Fatalf("%s is missing", id)
				}
				if widget.Kind == fluidui.ProgressKind && (widget.PaintControl == nil || widget.OnStep == nil) {
					t.Fatalf("%s has no NanoUI painter or transition", id)
				}
				bounds, ok := view.Bounds(id)
				if !ok || bounds.W <= 0 || bounds.H <= 0 {
					t.Fatalf("%s bounds = %+v, present=%t", id, bounds, ok)
				}
				if widget.Kind == fluidui.ProgressKind && bounds.H != ProgressHeight {
					t.Fatalf("%s height = %g, want %d", id, bounds.H, ProgressHeight)
				}
			}
		})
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
