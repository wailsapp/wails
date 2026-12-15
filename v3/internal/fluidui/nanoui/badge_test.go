package nanoui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
	"testing"
)

func TestNewBadgeMatchesNanoUIReference(t *testing.T) {
	element := NewBadge("badge", "New", BadgeProps{})
	w := element.Widget
	if w == nil || w.Kind != fluidui.FlexKind || w.Paint == nil {
		t.Fatalf("badge = %#v, want a custom-painted flex pill", w)
	}
	if w.Flex == nil {
		t.Fatal("badge has no flex style")
	}
	padding := w.Flex.Padding
	if padding.Top != BadgePaddingY || padding.Bottom != BadgePaddingY ||
		padding.Left != BadgePaddingX || padding.Right != BadgePaddingX {
		t.Fatalf("padding = %+v, want %d x %d", padding, BadgePaddingX, BadgePaddingY)
	}
	if w.Flex.Direction != fluidui.Row || w.Flex.AlignItems != fluidui.AlignCenter || !w.Flex.NoShrink {
		t.Fatalf("flex = %+v, want a centered, non-shrinking row", w.Flex)
	}
	if BadgeRadius != 10 || BadgeBackgroundOpacity != .15 {
		t.Fatalf("reference constants = radius %v tint %v", BadgeRadius, BadgeBackgroundOpacity)
	}

	if len(element.Children) != 1 {
		t.Fatalf("children = %d, want 1", len(element.Children))
	}
	label := element.Children[0].Widget
	if label == nil || label.Kind != fluidui.TextKind || label.Text != "New" {
		t.Fatalf("label = %#v", label)
	}
	if label.Size != BadgeFontSize || label.Weight != BadgeFontWeight || label.FontFamily != fluidui.SansFont {
		t.Fatalf("label metrics = %g/%d/%q", label.Size, label.Weight, label.FontFamily)
	}
	if label.Flex == nil || label.Flex.Height != fluidui.Px(BadgeFontSize*1.4) || !label.Flex.NoShrink {
		t.Fatalf("label flex = %+v", label.Flex)
	}
	if label.PaintControl == nil {
		t.Fatal("label has no NanoUI painter")
	}
	if label.Accessibility == nil || label.Accessibility.Role != fluidui.AccessibilityPresentation {
		t.Fatalf("label accessibility = %#v, want presentation", label.Accessibility)
	}

	if w.Accessibility == nil || w.Accessibility.Role != fluidui.AccessibilityText {
		t.Fatalf("badge accessibility = %#v, want static text", w.Accessibility)
	}
	if w.Accessibility.Label == nil || *w.Accessibility.Label != "New" {
		t.Fatalf("badge accessible name = %#v", w.Accessibility.Label)
	}
}

func TestBadgePropsOverrideAccessibleNameAndAddDescription(t *testing.T) {
	element := NewBadge("badge", "99+", BadgeProps{
		Label:       "More than 99 items",
		Description: "Unread notification count",
	})
	options := element.Widget.Accessibility
	if options == nil || options.Label == nil || *options.Label != "More than 99 items" {
		t.Fatalf("accessible name = %#v", options)
	}
	if options.Description != "Unread notification count" {
		t.Fatalf("description = %q", options.Description)
	}
	if element.Children[0].Widget.Text != "99+" {
		t.Fatal("accessible override changed the visible label")
	}
}

func TestBadgeVariantsMapToNanoUIThemeTokens(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		for _, tc := range []struct {
			variant BadgeVariant
			want    color.NRGBA
		}{
			{BadgeAccent, theme.Primary},
			{BadgeSuccess, theme.Chart[1]},
			{BadgeWarning, theme.Chart[2]},
			{BadgeDanger, theme.Destructive},
			{BadgeNeutral, theme.MutedForeground},
			{BadgeVariant(99), theme.Primary},
		} {
			if got := badgeInk(theme, tc.variant); got != tc.want {
				t.Fatalf("variant %d ink = %v, want %v", tc.variant, got, tc.want)
			}
			tint := badgeTint(tc.want)
			if tint.A != uint8(math.Round(255*BadgeBackgroundOpacity)) {
				t.Fatalf("variant %d tint alpha = %d", tc.variant, tint.A)
			}
			if tint.R != tc.want.R || tint.G != tc.want.G || tint.B != tc.want.B {
				t.Fatalf("variant %d tint = %v, want the ink channels", tc.variant, tint)
			}
		}
	}
}

func TestBadgePaintsReferencePill(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		for _, variant := range []BadgeVariant{BadgeAccent, BadgeSuccess, BadgeWarning, BadgeDanger, BadgeNeutral} {
			gpu := &recordingGPU{}
			renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 240, 120, 1, theme, gpu)
			if err != nil {
				t.Fatal(err)
			}

			element := NewBadge("badge", "New", BadgeProps{Variant: variant})
			bounds := fluidui.Rect{X: 12, Y: 20, W: 64, H: 19.4}
			element.Widget.Paint(renderer, bounds)
			if len(gpu.fills) != 1 {
				t.Fatalf("variant %d fill draws = %d, want 1", variant, len(gpu.fills))
			}
			fill := gpu.fills[0]
			if fill.bounds != bounds || fill.radius != BadgeRadius {
				t.Fatalf("variant %d fill = %+v", variant, fill)
			}
			want := badgeTint(badgeInk(theme, variant))
			if fill.ink != want {
				t.Fatalf("variant %d fill ink = %v, want %v", variant, fill.ink, want)
			}

			label := element.Children[0]
			textBounds := fluidui.Rect{X: 20, Y: 22, W: 48, H: 15.4}
			label.Widget.Bounds = textBounds
			if !label.Widget.PaintControl(renderer, label.Widget, fluidui.ControlState{}) {
				t.Fatal("badge label painter declined to paint")
			}
			if len(gpu.texts) != 1 {
				t.Fatalf("variant %d text draws = %d, want 1", variant, len(gpu.texts))
			}
			draw := gpu.texts[0]
			if draw.bounds != textBounds || draw.text != "New" || draw.size != BadgeFontSize ||
				draw.weight != BadgeFontWeight || draw.center {
				t.Fatalf("variant %d text = %+v", variant, draw)
			}
			if draw.ink != badgeInk(theme, variant) {
				t.Fatalf("variant %d text ink = %v, want %v", variant, draw.ink, badgeInk(theme, variant))
			}
			renderer.Close()
		}
	}
}

func TestBadgeAutoMeasuresCompactSingleLinePill(t *testing.T) {
	renderer, err := fluidui.NewRenderer(320, 160, 1, Light())
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(renderer.Close)

	badge := NewBadge("badge", "Awaiting review", BadgeProps{})
	view := fluidui.NewUI()
	view.MeasureWidget = renderer.MeasureWidget
	root := fluidui.NewFlex("root", fluidui.FlexStyle{
		Width: fluidui.Percent(100), Height: fluidui.Percent(100), Padding: fluidui.AllEdges(20), AlignItems: fluidui.AlignStart,
	}, badge)
	root.Widget.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) { r.Fill(bounds, 0, r.Theme.Background) }
	if err := view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 320, H: 160}); err != nil {
		t.Fatal(err)
	}

	bounds, ok := view.Bounds("badge")
	if !ok {
		t.Fatal("badge has no layout bounds")
	}
	wantHeight := BadgeFontSize*1.4 + 2*BadgePaddingY
	if math.Abs(bounds.H-wantHeight) > .01 {
		t.Fatalf("height = %g, want %g", bounds.H, wantHeight)
	}
	textWidth, _ := renderer.Measure("Awaiting review", BadgeFontSize, BadgeFontWeight)
	wantWidth := textWidth + 2*BadgePaddingX
	if math.Abs(bounds.W-wantWidth) > .01 {
		t.Fatalf("width = %g, want %g", bounds.W, wantWidth)
	}

	label, ok := view.Bounds("badge::text")
	if !ok {
		t.Fatal("badge label has no layout bounds")
	}
	if label.X < bounds.X+BadgePaddingX-.01 || label.X+label.W > bounds.X+bounds.W-BadgePaddingX+.01 {
		t.Fatalf("label %+v is outside badge %+v", label, bounds)
	}
	if label.Y < bounds.Y+BadgePaddingY-.01 || label.Y+label.H > bounds.Y+bounds.H-BadgePaddingY+.01 {
		t.Fatalf("label %+v is outside badge %+v", label, bounds)
	}
}

func TestBadgeRendersTintedPillInBothThemes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{
		{"light", Light()},
		{"dark", Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view, img := draw(t, tc.theme, NewBadge("badge", "New", BadgeProps{}))
			bounds, ok := view.Bounds("badge")
			if !ok {
				t.Fatal("badge has no layout bounds")
			}
			x, y := int(bounds.X+4), int(bounds.Y+bounds.H/2)
			got := pixelAt(img, x, y)
			want := composite(badgeTint(badgeInk(tc.theme, BadgeAccent)), tc.theme.Background)
			if !colorsClose(got, want, 1) {
				t.Fatalf("pill pixel = %v, want tinted %v over %v", got, want, tc.theme.Background)
			}
			if got == tc.theme.Background {
				t.Fatal("badge painted no tint")
			}
		})
	}
}

func TestBadgeExposesStaticTextAndIsNotFocusable(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewBadge("badge", "New", BadgeProps{
		Label:       "New feature",
		Description: "Added in this release",
	})); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 240, H: 80}); err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID == "badge::text" {
			t.Fatalf("visual label leaked into the accessibility tree: %#v", node)
		}
		if node.WidgetID != "badge" {
			continue
		}
		found = true
		if node.Role != fluidui.AccessibilityText || node.Name != "New feature" ||
			node.Description != "Added in this release" {
			t.Fatalf("node = %#v", node)
		}
	}
	if !found {
		t.Fatal("badge is missing from the accessibility tree")
	}
	if err := view.Focus("badge"); err == nil {
		t.Fatal("static badge accepted keyboard focus")
	}
	if view.Focused() != "" {
		t.Fatalf("focus moved to %q", view.Focused())
	}
}

func TestShowcaseAndDemoIncludeBadgeStates(t *testing.T) {
	showcase := fluidui.NewUI()
	if err := showcase.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := showcase.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"nanoui-badge-accent", "nanoui-badge-success", "nanoui-badge-warning",
		"nanoui-badge-danger", "nanoui-badge-neutral", "nanoui-badge-count-one",
		"nanoui-badge-count-many", "nanoui-badge-count-total", "nanoui-badge-long",
		"nanoui-badge-empty", "nanoui-badge-described",
	} {
		widget, ok := showcase.Lookup(id)
		if !ok || widget.Kind != fluidui.FlexKind || widget.Paint == nil {
			t.Fatalf("%s missing or not a NanoUI badge", id)
		}
		if widget.Accessibility == nil || widget.Accessibility.Role != fluidui.AccessibilityText {
			t.Fatalf("%s accessibility = %#v", id, widget.Accessibility)
		}
		if bounds, ok := showcase.Bounds(id); !ok || bounds.W <= 0 || bounds.H <= 0 {
			t.Fatalf("%s bounds = %+v, present=%t", id, bounds, ok)
		}
	}
	if _, ok := showcase.Lookup("nanoui-badge-empty::text"); !ok {
		t.Fatal("empty badge lost its label slot")
	}

	demo := fluidui.NewUI()
	if err := demo.AddTree(NewDemo()); err != nil {
		t.Fatal(err)
	}
	if err := demo.Layout(fluidui.Rect{W: 900, H: 900}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"badge-demo-accent", "badge-demo-success", "badge-demo-count-many", "badge-demo-long", "badge-demo-empty"} {
		if _, ok := demo.Lookup(id); !ok {
			t.Fatalf("%s is missing from the demo", id)
		}
	}
}

func composite(source, destination color.NRGBA) color.NRGBA {
	alpha := float64(source.A) / 255
	channel := func(s, d uint8) uint8 {
		return uint8(math.Round(float64(s)*alpha + float64(d)*(1-alpha)))
	}
	return color.NRGBA{
		R: channel(source.R, destination.R),
		G: channel(source.G, destination.G),
		B: channel(source.B, destination.B),
		A: 255,
	}
}

func colorsClose(a, b color.NRGBA, tolerance int) bool {
	difference := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return difference(a.R, b.R) <= tolerance && difference(a.G, b.G) <= tolerance &&
		difference(a.B, b.B) <= tolerance && difference(a.A, b.A) <= tolerance
}
