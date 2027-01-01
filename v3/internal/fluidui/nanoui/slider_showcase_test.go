package nanoui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestShowcaseIncludesSliderStatesAndAccessibleEndpoints(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"nanoui-slider-interactive", "nanoui-slider-focused", "nanoui-slider-disabled",
		"nanoui-slider-minimum", "nanoui-slider-maximum",
	} {
		assertShowcaseSlider(t, view, id)
	}
	disabled, _ := view.Lookup("nanoui-slider-disabled")
	if !disabled.Disabled {
		t.Fatal("disabled example is interactive")
	}
	if err := view.Focus("nanoui-slider-focused"); err != nil {
		t.Fatal(err)
	}
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID == "nanoui-slider-focused" && node.Focused {
			return
		}
	}
	t.Fatal("focused example is absent from the accessible focus state")
}

func assertShowcaseSlider(t *testing.T, view *fluidui.UI, id string) {
	t.Helper()
	widget, ok := view.Lookup(id)
	if !ok || widget.Kind != fluidui.SliderKind || widget.PaintControl == nil {
		t.Fatalf("%s missing, not native or not NanoUI-painted", id)
	}
	bounds, ok := view.Bounds(id)
	if !ok || bounds.W <= 0 || bounds.H != SliderHeight {
		t.Fatalf("%s bounds = %+v, present=%t", id, bounds, ok)
	}
}

func TestDemoIncludesSliderSection(t *testing.T) {
	section := SliderDemoSection()
	if section.ID != "slider" || section.Content.Widget == nil {
		t.Fatalf("slider section = %+v", section)
	}
	sectionFound := false
	for _, candidate := range []DemoSection{
		TextDemoSection(), LabelDemoSection(), HeadingDemoSection(), IconDemoSection(),
		ScrollViewDemoSection(), RichTextDemoSection(), SliderDemoSection(), ImageDemoSection(),
	} {
		if candidate.ID == section.ID {
			sectionFound = true
		}
	}
	if !sectionFound {
		t.Fatal("slider omitted from dedicated demo section registry")
	}
}

func TestShowcaseSliderShowsBothRangeEndpoints(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(sliderShowcaseSection()); err != nil {
		t.Fatal(err)
	}
	minimum, _ := view.Lookup("nanoui-slider-minimum")
	maximum, _ := view.Lookup("nanoui-slider-maximum")
	if minimum.Value != minimum.Min || maximum.Value != maximum.Max {
		t.Fatalf("edge values = %v/%v for ranges [%v,%v] and [%v,%v]", minimum.Value, maximum.Value, minimum.Min, minimum.Max, maximum.Min, maximum.Max)
	}
}
