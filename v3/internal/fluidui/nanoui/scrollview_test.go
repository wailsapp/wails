package nanoui

import (
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestThemesMatchNanoUIReference(t *testing.T) {
	light, dark := Light(), Dark()
	for name, theme := range map[string]fluidui.Theme{"light": light, "dark": dark} {
		if err := theme.Validate(); err != nil {
			t.Fatalf("%s theme: %v", name, err)
		}
	}
	if light.Background != fluidui.RGB(0xf5f5f7) || light.Card != fluidui.RGB(0xffffff) ||
		light.Foreground != fluidui.RGB(0x1d1d1f) || light.Primary != fluidui.RGB(0x0a84ff) ||
		light.MutedForeground != fluidui.RGB(0x6e6e73) {
		t.Fatalf("light palette does not match NanoUI: %+v", light)
	}
	if dark.Background != fluidui.RGB(0x1c1c1e) || dark.Card != fluidui.RGB(0x2c2c2e) ||
		dark.Foreground != fluidui.RGB(0xf5f5f7) || dark.Primary != fluidui.RGB(0x0a84ff) ||
		dark.MutedForeground != fluidui.RGB(0x98989d) {
		t.Fatalf("dark palette does not match NanoUI: %+v", dark)
	}
	if light.Dark || !dark.Dark || light.Radius != Radius || dark.Radius != Radius {
		t.Fatal("theme mode or radius does not match NanoUI")
	}
	for name, theme := range map[string]fluidui.Theme{"light": light, "dark": dark} {
		for label, ink := range map[string]color.NRGBA{"foreground": theme.Foreground, "muted": theme.MutedForeground} {
			if ratio := contrast(ink, theme.Background); ratio < 4.5 {
				t.Fatalf("%s %s contrast %.2f is below 4.5", name, label, ratio)
			}
		}
	}
}

func TestNewScrollViewUsesNativeScrollArea(t *testing.T) {
	child := fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Px(120), Height: fluidui.Px(400)}).ID("child")
	element := NewScrollView("scroll", ScrollViewProps{
		ContentWidth: 180, ContentHeight: 600,
		Offset:    fluidui.ScrollOffset{X: 12, Y: 34},
		FadeWidth: 16,
		Disabled:  true,
		Label:     "Messages", Description: "Recent messages",
		OnScroll: func(fluidui.ScrollOffset) {},
	}, child)

	w := element.Widget
	if w.Kind != fluidui.ScrollAreaKind {
		t.Fatalf("kind = %v, want ScrollAreaKind", w.Kind)
	}
	if w.ScrollArea == nil || w.ScrollArea.FadeWidth != 16 ||
		w.ScrollArea.VerticalElasticity != fluidui.ScrollElasticAutomatic ||
		w.ScrollArea.HorizontalElasticity != fluidui.ScrollElasticAutomatic {
		t.Fatalf("scroll options = %+v", w.ScrollArea)
	}
	if w.ContentWidth != 180 || w.ContentHeight != 600 || w.ScrollX != 12 || w.ScrollY != 34 || !w.Disabled {
		t.Fatalf("scroll configuration was not preserved: %+v", w)
	}
	if w.Accessibility == nil || w.Accessibility.Role != fluidui.AccessibilityGroup ||
		w.Accessibility.Label == nil || *w.Accessibility.Label != "Messages" ||
		w.Accessibility.Description != "Recent messages" {
		t.Fatalf("accessibility = %+v", w.Accessibility)
	}
	if len(element.Children) != 1 || element.Children[0].Widget != child.Widget {
		t.Fatal("children were not retained")
	}
}

func TestScrollViewBehaviorAndEdgeStates(t *testing.T) {
	view, _ := scrollFixture(t, ScrollViewProps{ContentHeight: 600}, false)
	view.Wheel(10, 10, 0, 90)
	view.StepScroll(1)
	state := scrollState(t, view, "scroll")
	if state.Offset.Y <= 0 || state.Offset.Y > 600-120 {
		t.Fatalf("wheel offset = %+v", state.Offset)
	}

	view.Wheel(10, 10, 0, 100000)
	view.StepScroll(1)
	state = scrollState(t, view, "scroll")
	if state.Offset.Y != 480 {
		t.Fatalf("bottom edge = %g, want 480", state.Offset.Y)
	}

	if err := view.Focus("scroll"); err != nil {
		t.Fatal(err)
	}
	view.KeyDown(fluidui.KeyHome, false)
	view.StepScroll(1)
	if state = scrollState(t, view, "scroll"); state.Offset.Y != 0 {
		t.Fatalf("home edge = %g, want 0", state.Offset.Y)
	}
	view.KeyDown(fluidui.KeyEnd, false)
	view.StepScroll(1)
	if state = scrollState(t, view, "scroll"); state.Offset.Y != 480 {
		t.Fatalf("end edge = %g, want 480", state.Offset.Y)
	}
}

func TestDisabledScrollViewIgnoresInput(t *testing.T) {
	view, _ := scrollFixture(t, ScrollViewProps{ContentHeight: 600, Disabled: true}, false)
	if err := view.Focus("scroll"); err == nil {
		t.Fatal("disabled scroll view accepted focus")
	}
	view.Wheel(10, 10, 0, 400)
	view.StepScroll(1)
	if state := scrollState(t, view, "scroll"); state.Offset.Y != 0 {
		t.Fatalf("disabled wheel changed offset to %g", state.Offset.Y)
	}
}

func TestScrollViewReportsAccessibilityState(t *testing.T) {
	view, _ := scrollFixture(t, ScrollViewProps{
		ContentHeight: 600, Label: "Messages", Description: "Recent messages",
	}, false)
	node := accessibilityNode(t, view, "scroll")
	if node.Role != fluidui.AccessibilityGroup || node.Name != "Messages" || node.Description != "Recent messages" || node.Disabled {
		t.Fatalf("accessibility node = %+v", node)
	}
	widget, ok := view.Lookup("scroll")
	if !ok {
		t.Fatal("scroll view was not registered")
	}
	widget.Disabled = true
	if node = accessibilityNode(t, view, "scroll"); !node.Disabled {
		t.Fatal("disabled state was not reported")
	}
}

func TestScrollViewCallbackSeesCommittedOffset(t *testing.T) {
	var offsets []fluidui.ScrollOffset
	view, _ := scrollFixture(t, ScrollViewProps{
		ContentHeight: 600,
		OnScroll:      func(offset fluidui.ScrollOffset) { offsets = append(offsets, offset) },
	}, false)
	view.Wheel(10, 10, 0, 120)
	view.StepScroll(1)
	if len(offsets) == 0 {
		t.Fatal("OnScroll was not called")
	}
	last := offsets[len(offsets)-1]
	if last != (fluidui.ScrollOffset{X: 0, Y: scrollState(t, view, "scroll").Offset.Y}) {
		t.Fatalf("callback saw %+v, current state %+v", last, scrollState(t, view, "scroll").Offset)
	}
}

func TestDemoMountsAndDraws(t *testing.T) {
	r, err := testrender.New(900, 900, 1, Light())
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	view := fluidui.NewUI()
	view.SetSkin(Skin())
	if err := view.AddTree(NewDemo()); err != nil {
		t.Fatal(err)
	}
	view.MeasureWidget = r.MeasureWidget
	if err := view.Layout(fluidui.Rect{W: 900, H: 900}); err != nil {
		t.Fatal(err)
	}
	view.Draw(r)
	for _, id := range []string{
		"scroll-view-normal", "scroll-view-focus", "scroll-view-disabled",
		"scroll-view-active", "scroll-view-bottom",
	} {
		if node := accessibilityNode(t, view, id); node.Role != fluidui.AccessibilityGroup {
			t.Fatalf("%s accessibility node = %+v", id, node)
		}
	}
}

func scrollFixture(t *testing.T, props ScrollViewProps, focus bool) (*fluidui.UI, fluidui.Element) {
	t.Helper()
	content := fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Px(200), Height: fluidui.Px(600)}).ID("content")
	element := NewScrollView("scroll", props, content).WithBounds(fluidui.Rect{W: 200, H: 120})
	view := fluidui.NewUI()
	view.SetSkin(Skin())
	if err := view.AddTree(element); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 200, H: 120}); err != nil {
		t.Fatal(err)
	}
	if focus {
		if err := view.Focus("scroll"); err != nil {
			t.Fatal(err)
		}
	}
	return view, element
}

func scrollState(t *testing.T, view *fluidui.UI, id string) fluidui.ScrollState {
	t.Helper()
	state, err := view.ScrollState(id)
	if err != nil {
		t.Fatal(err)
	}
	return state
}

func accessibilityNode(t *testing.T, view *fluidui.UI, id string) fluidui.AccessibilityNode {
	t.Helper()
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID == id {
			return node
		}
	}
	t.Fatalf("missing accessibility node %q", id)
	return fluidui.AccessibilityNode{}
}

type imageRGBA struct {
	Pix           []byte
	width, height int
}

func (i *imageRGBA) RGBAAt(x, y int) color.RGBA {
	if x < 0 || y < 0 || x >= i.width || y >= i.height {
		return color.RGBA{}
	}
	index := (y*i.width + x) * 4
	return color.RGBA{R: i.Pix[index], G: i.Pix[index+1], B: i.Pix[index+2], A: i.Pix[index+3]}
}

func contrast(a, b color.NRGBA) float64 {
	high, low := luminance(a), luminance(b)
	if high < low {
		high, low = low, high
	}
	return (high + .05) / (low + .05)
}

func luminance(c color.NRGBA) float64 {
	channel := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= .03928 {
			return x / 12.92
		}
		return math.Pow((x+.055)/1.055, 2.4)
	}
	return .2126*channel(c.R) + .7152*channel(c.G) + .0722*channel(c.B)
}
