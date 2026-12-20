package nanoui

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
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
