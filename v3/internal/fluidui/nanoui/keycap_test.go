package nanoui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
	"testing"
)

type keycapBorderDraw struct {
	bounds fluidui.Rect
	radius float64
	width  float64
	ink    color.NRGBA
}

// keycapRecordingGPU adds border observation to the shared fill/text recorder.
type keycapRecordingGPU struct {
	recordingGPU
	borders []keycapBorderDraw
}

func (g *keycapRecordingGPU) Border(b fluidui.Rect, radius, width float64, ink color.Color) {
	g.borders = append(g.borders, keycapBorderDraw{
		bounds: b, radius: radius, width: width,
		ink: color.NRGBAModel.Convert(ink).(color.NRGBA),
	})
}

func TestNewKeycapMatchesNanoUIReference(t *testing.T) {
	element := NewKeycap("keycap", "⌘P", KeycapProps{})
	w := element.Widget
	if w == nil || w.Kind != fluidui.FlexKind || w.Paint == nil {
		t.Fatalf("keycap = %#v, want a custom-painted flex keycap", w)
	}
	if w.Flex == nil {
		t.Fatal("keycap has no flex style")
	}
	padding := w.Flex.Padding
	if padding.Top != KeycapPaddingY || padding.Bottom != KeycapPaddingY ||
		padding.Left != KeycapPaddingX || padding.Right != KeycapPaddingX {
		t.Fatalf("padding = %+v, want %d x %d", padding, KeycapPaddingX, KeycapPaddingY)
	}
	if w.Flex.Direction != fluidui.Row || w.Flex.Justify != fluidui.JustifyCenter ||
		w.Flex.AlignItems != fluidui.AlignCenter || !w.Flex.NoShrink {
		t.Fatalf("flex = %+v, want a centered, non-shrinking row", w.Flex)
	}
	if w.Flex.MinWidth != fluidui.Px(KeycapMinWidth) {
		t.Fatalf("min width = %+v, want %d", w.Flex.MinWidth, KeycapMinWidth)
	}
	if KeycapFontSize != 10.5 || KeycapFontWeight != 500 || KeycapRadius != 4 ||
		KeycapMinWidth != 18 || KeycapBackgroundOpacity != .06 || KeycapBorderOpacity != .12 {
		t.Fatalf("reference constants changed: size %v weight %d radius %v min %v fill %v border %v",
			KeycapFontSize, KeycapFontWeight, KeycapRadius, KeycapMinWidth,
			KeycapBackgroundOpacity, KeycapBorderOpacity)
	}

	if len(element.Children) != 1 {
		t.Fatalf("children = %d, want 1", len(element.Children))
	}
	label := element.Children[0].Widget
	if label == nil || label.Kind != fluidui.TextKind || label.Text != "⌘P" {
		t.Fatalf("label = %#v", label)
	}
	if label.Size != KeycapFontSize || label.Weight != KeycapFontWeight || label.FontFamily != fluidui.SansFont {
		t.Fatalf("label metrics = %g/%d/%q", label.Size, label.Weight, label.FontFamily)
	}
	if label.Flex == nil || label.Flex.Height != fluidui.Px(KeycapFontSize*1.4) || !label.Flex.NoShrink {
		t.Fatalf("label flex = %+v", label.Flex)
	}
	if label.PaintControl == nil {
		t.Fatal("label has no NanoUI painter")
	}
	if label.Accessibility == nil || label.Accessibility.Role != fluidui.AccessibilityPresentation {
		t.Fatalf("label accessibility = %#v, want presentation", label.Accessibility)
	}

	if w.Accessibility == nil || w.Accessibility.Role != fluidui.AccessibilityText {
		t.Fatalf("keycap accessibility = %#v, want static text", w.Accessibility)
	}
	if w.Accessibility.Label == nil || *w.Accessibility.Label != "⌘P" {
		t.Fatalf("keycap accessible name = %#v", w.Accessibility.Label)
	}
}

func TestKeycapPropsOverrideAccessibleNameAndAddDescription(t *testing.T) {
	element := NewKeycap("keycap", "⌘S", KeycapProps{
		Label:       "Save document",
		Description: "Unavailable until the document changes",
		Disabled:    true,
	})
	options := element.Widget.Accessibility
	if options == nil || options.Label == nil || *options.Label != "Save document" {
		t.Fatalf("accessible name = %#v", options)
	}
	if options.Description != "Unavailable until the document changes" {
		t.Fatalf("description = %q", options.Description)
	}
	if element.Children[0].Widget.Text != "⌘S" {
		t.Fatal("accessible override changed the visible label")
	}
}

func TestShortcutLabelFollowsPlatformConvention(t *testing.T) {
	for _, tc := range []struct {
		name     string
		shortcut string
		mac      bool
		want     string
	}{
		{"mac symbols", "⌘⇧M", true, "⌘⇧M"},
		{"mac text", "⌘I switches.", true, "⌘I switches."},
		{"words collapse modifiers", "⌘⇧M", false, "Ctrl+Shift+M"},
		{"repeated control", "⌘⌃=", false, "Ctrl+="},
		{"option", "⌥⌘Esc", false, "Alt+Ctrl+Esc"},
		{"inline text", "⌘I switches.", false, "Ctrl+I switches."},
		{"already words", "Ctrl+Shift+M", false, "Ctrl+Shift+M"},
		{"plain keys", "Esc", false, "Esc"},
		{"empty", "", false, ""},
	} {
		if got := shortcutLabel(tc.shortcut, tc.mac); got != tc.want {
			t.Fatalf("%s: shortcutLabel(%q, %t) = %q, want %q", tc.name, tc.shortcut, tc.mac, got, tc.want)
		}
	}
}

func TestNewShortcutKeycapUsesHostPlatformLabel(t *testing.T) {
	element := NewShortcutKeycap("keycap", "⌘⇧M", KeycapProps{Label: "Mute conversation"})
	want := ShortcutLabel("⌘⇧M")
	if got := element.Children[0].Widget.Text; got != want {
		t.Fatalf("visible label = %q, want %q", got, want)
	}
	if options := element.Widget.Accessibility; options == nil || options.Label == nil || *options.Label != "Mute conversation" {
		t.Fatalf("accessible name = %#v", options)
	}
}

func TestKeycapPaintsSurfaceBorderAndMutedInk(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		gpu := &keycapRecordingGPU{}
		renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 240, 120, 1, theme, gpu)
		if err != nil {
			t.Fatal(err)
		}

		element := NewKeycap("keycap", "⌘P", KeycapProps{})
		bounds := fluidui.Rect{X: 12, Y: 20, W: 44, H: 16.7}
		element.Widget.Paint(renderer, bounds)
		if len(gpu.fills) != 1 || len(gpu.borders) != 1 {
			t.Fatalf("fill/border draws = %d/%d, want 1/1", len(gpu.fills), len(gpu.borders))
		}
		fill := gpu.fills[0]
		if fill.bounds != bounds || fill.radius != KeycapRadius {
			t.Fatalf("fill = %+v", fill)
		}
		if want := keycapSurface(theme, false); fill.ink != want {
			t.Fatalf("fill ink = %v, want %v", fill.ink, want)
		}
		border := gpu.borders[0]
		if border.bounds != bounds || border.radius != KeycapRadius || border.width != KeycapBorderWidth {
			t.Fatalf("border = %+v", border)
		}
		if want := keycapBorder(theme, false); border.ink != want {
			t.Fatalf("border ink = %v, want %v", border.ink, want)
		}

		label := element.Children[0]
		textBounds := fluidui.Rect{X: 16, Y: 21, W: 36, H: 14.7}
		label.Widget.Bounds = textBounds
		if !label.Widget.PaintControl(renderer, label.Widget, fluidui.ControlState{}) {
			t.Fatal("keycap label painter declined to paint")
		}
		if len(gpu.texts) != 1 {
			t.Fatalf("text draws = %d, want 1", len(gpu.texts))
		}
		draw := gpu.texts[0]
		if draw.bounds != textBounds || draw.text != "⌘P" || draw.size != KeycapFontSize ||
			draw.weight != KeycapFontWeight || draw.center {
			t.Fatalf("text = %+v", draw)
		}
		if draw.ink != theme.MutedForeground {
			t.Fatalf("text ink = %v, want muted %v", draw.ink, theme.MutedForeground)
		}
		renderer.Close()
	}
}

func TestKeycapDisabledQuietsEveryLayer(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		if got, want := keycapSurface(theme, true), keycapAlpha(theme.Foreground, KeycapBackgroundOpacity*KeycapDisabledOpacity); got != want {
			t.Fatalf("disabled surface = %v, want %v", got, want)
		}
		if got, want := keycapBorder(theme, true), keycapAlpha(theme.Foreground, KeycapBorderOpacity*KeycapDisabledOpacity); got != want {
			t.Fatalf("disabled border = %v, want %v", got, want)
		}
		if got, want := keycapInk(KeycapProps{Disabled: true})(theme), keycapAlpha(theme.MutedForeground, KeycapDisabledOpacity); got != want {
			t.Fatalf("disabled ink = %v, want %v", got, want)
		}
		if keycapInk(KeycapProps{})(theme) != theme.MutedForeground {
			t.Fatal("enabled ink must stay at full muted strength")
		}
	}
}

func TestKeycapAutoMeasuresSquareMinimumAndGrowsWithLabel(t *testing.T) {
	renderer, err := fluidui.NewRenderer(480, 160, 1, Light())
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(renderer.Close)

	single := NewKeycap("single", "P", KeycapProps{})
	wide := NewKeycap("wide", "Ctrl+Shift+M", KeycapProps{})
	view := fluidui.NewUI()
	view.MeasureWidget = renderer.MeasureWidget
	root := fluidui.NewFlex("root", fluidui.FlexStyle{
		Width: fluidui.Percent(100), Height: fluidui.Percent(100), Padding: fluidui.AllEdges(20),
		AlignItems: fluidui.AlignStart, Gap: 8,
	}, single, wide)
	root.Widget.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) { r.Fill(bounds, 0, r.Theme.Background) }
	if err := view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 480, H: 160}); err != nil {
		t.Fatal(err)
	}

	singleBounds, ok := view.Bounds("single")
	if !ok {
		t.Fatal("single keycap has no layout bounds")
	}
	wantHeight := KeycapFontSize*1.4 + 2*KeycapPaddingY
	if math.Abs(singleBounds.H-wantHeight) > .01 {
		t.Fatalf("height = %g, want %g", singleBounds.H, wantHeight)
	}
	if singleBounds.W < KeycapMinWidth-.01 {
		t.Fatalf("width = %g, want at least %d", singleBounds.W, KeycapMinWidth)
	}
	label, ok := view.Bounds("single::text")
	if !ok {
		t.Fatal("single keycap label has no layout bounds")
	}
	if math.Abs((label.X+label.W/2)-(singleBounds.X+singleBounds.W/2)) > .01 {
		t.Fatalf("label %+v is not centered in keycap %+v", label, singleBounds)
	}

	wideBounds, ok := view.Bounds("wide")
	if !ok {
		t.Fatal("wide keycap has no layout bounds")
	}
	textWidth, _ := renderer.Measure("Ctrl+Shift+M", KeycapFontSize, KeycapFontWeight)
	wantWidth := math.Max(KeycapMinWidth, textWidth+2*KeycapPaddingX)
	if math.Abs(wideBounds.W-wantWidth) > .01 {
		t.Fatalf("wide width = %g, want %g", wideBounds.W, wantWidth)
	}
	if wideBounds.W <= singleBounds.W {
		t.Fatalf("wide keycap %g did not grow past single %g", wideBounds.W, singleBounds.W)
	}
}

func TestKeycapRendersInBothThemes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{
		{"light", Light()},
		{"dark", Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view, img := draw(t, tc.theme, NewKeycap("keycap", "⌘P", KeycapProps{}))
			bounds, ok := view.Bounds("keycap")
			if !ok {
				t.Fatal("keycap has no layout bounds")
			}
			// Sample inside the rounded rect, past the 1 px border.
			x, y := int(bounds.X+4), int(bounds.Y+bounds.H/2)
			got := pixelAt(img, x, y)
			want := composite(keycapSurface(tc.theme, false), tc.theme.Background)
			if !colorsClose(got, want, 1) {
				t.Fatalf("surface pixel = %v, want %v over %v", got, want, tc.theme.Background)
			}
			if got == tc.theme.Background {
				t.Fatal("keycap painted no fill")
			}
		})
	}
}

func TestKeycapExposesStaticTextAndIsNotFocusable(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewKeycap("keycap", "⌘P", KeycapProps{
		Label:       "Open command palette",
		Description: "Keyboard shortcut",
	})); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 240, H: 80}); err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID == "keycap::text" {
			t.Fatalf("visual label leaked into the accessibility tree: %#v", node)
		}
		if node.WidgetID != "keycap" {
			continue
		}
		found = true
		if node.Role != fluidui.AccessibilityText || node.Name != "Open command palette" ||
			node.Description != "Keyboard shortcut" {
			t.Fatalf("node = %#v", node)
		}
	}
	if !found {
		t.Fatal("keycap is missing from the accessibility tree")
	}
	if err := view.Focus("keycap"); err == nil {
		t.Fatal("static keycap accepted keyboard focus")
	}
	if view.Focused() != "" {
		t.Fatalf("focus moved to %q", view.Focused())
	}
}

func TestShowcaseAndDemoIncludeKeycapStates(t *testing.T) {
	showcase := fluidui.NewUI()
	if err := showcase.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := showcase.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"nanoui-keycap-command", "nanoui-keycap-palette", "nanoui-keycap-save",
		"nanoui-keycap-mute", "nanoui-keycap-force-quit", "nanoui-keycap-copy",
		"nanoui-keycap-normal", "nanoui-keycap-disabled-save", "nanoui-keycap-disabled-undo",
		"nanoui-keycap-single", "nanoui-keycap-empty", "nanoui-keycap-long", "nanoui-keycap-word",
	} {
		widget, ok := showcase.Lookup(id)
		if !ok || widget.Kind != fluidui.FlexKind || widget.Paint == nil {
			t.Fatalf("%s missing or not a NanoUI keycap", id)
		}
		if widget.Accessibility == nil || widget.Accessibility.Role != fluidui.AccessibilityText {
			t.Fatalf("%s accessibility = %#v", id, widget.Accessibility)
		}
		if bounds, ok := showcase.Bounds(id); !ok || bounds.W <= 0 || bounds.H <= 0 {
			t.Fatalf("%s bounds = %+v, present=%t", id, bounds, ok)
		}
	}
	if _, ok := showcase.Lookup("nanoui-keycap-empty::text"); !ok {
		t.Fatal("empty keycap lost its label slot")
	}

	demo := fluidui.NewUI()
	if err := demo.AddTree(NewDemo()); err != nil {
		t.Fatal(err)
	}
	if err := demo.Layout(fluidui.Rect{W: 900, H: 900}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"keycap-demo-command", "keycap-demo-palette", "keycap-demo-mute",
		"keycap-demo-normal", "keycap-demo-disabled-save", "keycap-demo-empty",
		"keycap-demo-long", "keycap-demo-word",
	} {
		if _, ok := demo.Lookup(id); !ok {
			t.Fatalf("%s is missing from the demo", id)
		}
	}
}
