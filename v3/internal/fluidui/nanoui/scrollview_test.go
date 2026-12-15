package nanoui

import (
	"bytes"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
	"testing"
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
	child := fluidui.NewFlex("child", fluidui.FlexStyle{Width: fluidui.Px(120), Height: fluidui.Px(400)})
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

func TestScrollbarRenderingMatchesReferenceStates(t *testing.T) {
	for name, theme := range map[string]fluidui.Theme{"light": Light(), "dark": Dark()} {
		t.Run(name+"/normal", func(t *testing.T) {
			image, _ := drawScroll(t, theme, true, false)
			background := color.RGBA(theme.Background)
			if got := image.RGBAAt(202, 20); got == background {
				t.Fatal("skin did not paint the scrollbar thumb")
			}
			if got := image.RGBAAt(200, 20); got != background {
				t.Fatalf("thumb leaked into the native 7px edge: %v", got)
			}
			if got := image.RGBAAt(205, 20); got != background {
				t.Fatalf("thumb is wider than 4px: %v", got)
			}
			want := blend(theme.Background, theme.MutedForeground, .5)
			got := image.RGBAAt(202, 20)
			if distance(got, want) > 4 {
				t.Fatalf("thumb color = %v, want about %v", got, want)
			}
		})
		t.Run(name+"/unskinned", func(t *testing.T) {
			image, _ := drawScroll(t, theme, false, false)
			if got := image.RGBAAt(200, 20); got == color.RGBA(theme.Background) {
				t.Fatal("unskinned native thumb did not fill its 7px edge")
			}
		})
		t.Run(name+"/focused", func(t *testing.T) {
			plain, _ := drawScroll(t, theme, true, false)
			focused, _ := drawScroll(t, theme, true, true)
			if bytes.Equal(plain.Pix, focused.Pix) {
				t.Fatal("focus ring did not change the rendered view")
			}
			background := color.RGBA(theme.Background)
			if plain.RGBAAt(6, 84) != background {
				t.Fatal("unfocused view painted a ring")
			}
			if focused.RGBAAt(6, 84) == background {
				t.Fatal("focused view did not paint the system accent ring")
			}
		})
	}
}

func TestDemoMountsAndDraws(t *testing.T) {
	r, err := fluidui.NewRenderer(900, 900, 1, Light())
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
	content := fluidui.NewFlex("content", fluidui.FlexStyle{Width: fluidui.Px(200), Height: fluidui.Px(600)})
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

func drawScroll(t *testing.T, theme fluidui.Theme, skinned, focused bool) (*imageRGBA, *fluidui.UI) {
	t.Helper()
	r, err := fluidui.NewRenderer(240, 220, 1, theme)
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	content := fluidui.NewFlex("content", fluidui.FlexStyle{Width: fluidui.Px(200), Height: fluidui.Px(900)})
	element := NewScrollView("scroll", ScrollViewProps{ContentHeight: 900}, content).
		WithBounds(fluidui.Rect{X: 8, Y: 8, W: 200, H: 160})
	view := fluidui.NewUI()
	if skinned {
		view.SetSkin(Skin())
	}
	if err := view.AddTree(element); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 240, H: 220}); err != nil {
		t.Fatal(err)
	}
	if focused {
		if err := view.Focus("scroll"); err != nil {
			t.Fatal(err)
		}
	}
	r.Clear()
	view.Draw(r)
	Pix := append([]byte(nil), r.Image().Pix...)
	return &imageRGBA{Pix: Pix, width: 240, height: 220}, view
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

func blend(background, foreground color.NRGBA, alpha float64) color.RGBA {
	a := alpha * float64(foreground.A) / 255
	channel := func(back, front uint8) uint8 {
		return uint8(math.Round(float64(front)*a + float64(back)*(1-a)))
	}
	return color.RGBA{R: channel(background.R, foreground.R), G: channel(background.G, foreground.G), B: channel(background.B, foreground.B), A: 255}
}

func distance(a, b color.RGBA) int {
	diff := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return max(diff(a.R, b.R), max(diff(a.G, b.G), diff(a.B, b.B)))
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
