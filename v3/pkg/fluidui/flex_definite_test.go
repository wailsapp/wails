package fluidui

import (
	"math"
	"testing"
)

func TestDefiniteFlexItemMeasuresChildrenOnlyAtAllocation(t *testing.T) {
	ui := NewUI()
	measurements, measuredWidth := 0, 0.
	leaf := &Widget{ID: "leaf", Parent: "panel", Kind: CustomKind}
	leaf.component = &componentHooks{measure: func(_ *UI, _ *Widget, width, _ float64) (float64, float64) {
		measurements++
		measuredWidth = width
		return width, 40
	}}
	root := &Widget{ID: "root", Kind: FlexKind}
	for _, w := range []*Widget{
		root,
		{ID: "panel", Parent: "root", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Basis: Px(200), Grow: 1, Height: Px(120), Padding: AllEdges(10)}},
		leaf,
	} {
		addWidget(t, ui, w)
	}
	ui.flexItems(root, 500, 200)
	if measurements != 0 {
		t.Fatalf("definite parent sizing measured its descendants %d times", measurements)
	}
	layoutAt(t, ui, 500, 200)
	if measurements == 0 || measuredWidth != 480 || leaf.Bounds.W != measuredWidth || leaf.Bounds.H != 40 {
		t.Fatalf("final allocation did not measure the child: calls=%d width=%g bounds=%+v", measurements, measuredWidth, leaf.Bounds)
	}
}

func TestDefiniteFlexItemKeepsGeometry(t *testing.T) {
	for _, tc := range []struct {
		name      string
		direction FlexDirection
		style     FlexStyle
		want      Rect
	}{
		{"dimensions", Row, FlexStyle{Width: Px(80), Height: Px(40)}, Rect{W: 80, H: 40}},
		{"basis-overrides-width", Row, FlexStyle{Basis: Px(80), Width: Px(120), Height: Px(40), AspectRatio: 3}, Rect{W: 80, H: 40}},
		{"basis-and-ratio", Column, FlexStyle{Basis: Px(80), Width: Px(40), AspectRatio: 2}, Rect{W: 40, H: 80}},
		{"percentages", Row, FlexStyle{Basis: Percent(25), Height: Percent(50)}, Rect{W: 100, H: 100}},
		{"limits", Row, FlexStyle{Basis: Px(150), Height: Px(40), MinWidth: Px(80), MaxWidth: Px(100), MinHeight: Px(60), MaxHeight: Px(80)}, Rect{W: 100, H: 60}},
		{"overflow-shrinks", Row, FlexStyle{Basis: Px(500), Height: Px(80)}, Rect{W: 400, H: 80}},
		{"overflow-retained", Row, FlexStyle{Basis: Px(500), Height: Px(80), NoShrink: true}, Rect{W: 500, H: 80}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui := NewUI()
			panel := &Widget{ID: "panel", Parent: "root", Kind: FlexKind, Flex: &tc.style}
			for _, w := range []*Widget{
				{ID: "root", Kind: FlexKind, Flex: &FlexStyle{Direction: tc.direction}},
				panel,
				{ID: "overflow", Parent: "panel", Kind: ButtonKind, Flex: &FlexStyle{Width: Px(600), Height: Px(300), NoShrink: true}},
			} {
				addWidget(t, ui, w)
			}
			layoutAt(t, ui, 400, 200)
			if panel.Bounds != tc.want {
				t.Fatalf("panel = %+v, want %+v", panel.Bounds, tc.want)
			}
			if overflow := ui.byID["overflow"].Bounds; overflow.W != 600 || overflow.H != 300 {
				t.Fatalf("definite parent changed overflowing child size: %+v", overflow)
			}
		})
	}
}

func TestDefiniteFlexItemKeepsComponentMeasurement(t *testing.T) {
	for _, kind := range []Kind{FlexKind, CustomKind} {
		t.Run(string(kind), func(t *testing.T) {
			ui := NewUI()
			calls := 0
			child := &Widget{ID: "child", Parent: "root", Kind: kind, Flex: &FlexStyle{Width: Px(80), Height: Px(40)}}
			child.component = &componentHooks{measure: func(_ *UI, _ *Widget, width, height float64) (float64, float64) {
				calls++
				if width != 80 || height != 40 {
					t.Fatalf("component allocation = %g,%g", width, height)
				}
				return width, height
			}}
			addWidget(t, ui, &Widget{ID: "root", Kind: FlexKind})
			addWidget(t, ui, child)
			layoutAt(t, ui, 400, 200)
			if calls == 0 {
				t.Fatal("definite size skipped component measurement")
			}
		})
	}
}

func TestFlexItemMeasuresUnresolvedDimensions(t *testing.T) {
	for _, tc := range []struct {
		name        string
		style       FlexStyle
		main, cross float64
	}{
		{"auto-main", FlexStyle{Height: Px(40)}, 400, 200},
		{"auto-cross", FlexStyle{Basis: Px(80)}, 400, 200},
		{"indefinite-main-percent", FlexStyle{Basis: Percent(50), Height: Px(40)}, math.Inf(1), 200},
		{"indefinite-cross-percent", FlexStyle{Basis: Px(80), Height: Percent(50)}, 400, math.Inf(1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui := NewUI()
			calls := 0
			ui.MeasureWidget = func(*Widget) (float64, float64) { calls++; return 50, 20 }
			root := &Widget{ID: "root", Kind: FlexKind}
			for _, w := range []*Widget{
				root,
				{ID: "panel", Parent: "root", Kind: FlexKind, Flex: &tc.style},
				{ID: "leaf", Parent: "panel", Kind: ButtonKind},
			} {
				addWidget(t, ui, w)
			}
			ui.flexItems(root, tc.main, tc.cross)
			if calls == 0 {
				t.Fatal("unresolved container dimension skipped intrinsic measurement")
			}
		})
	}
}
