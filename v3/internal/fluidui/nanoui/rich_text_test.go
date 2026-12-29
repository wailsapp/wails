package nanoui

import (
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type richTextDraw struct {
	bounds fluidui.Rect
	text   string
	size   float64
	weight int
	family fluidui.FontFamily
	italic bool
	ink    color.NRGBA
}

// richTextGPU records rich-text drawing and provides deterministic text
// measurement without a native graphics device.
type richTextGPU struct {
	*recordingGPU
	family   fluidui.FontFamily
	italic   bool
	texts    []richTextDraw
	measures []string
}

func (g *richTextGPU) Measure(text string, size float64, weight int) (float64, float64) {
	g.measures = append(g.measures, text)
	factor := .52
	if g.family == fluidui.MonospaceFont {
		factor = .6
	}
	return float64(len([]rune(text))) * size * factor, size * 1.2
}

func (g *richTextGPU) Text(b fluidui.Rect, text string, size float64, weight int, ink color.Color, _ bool, _ float64) {
	g.texts = append(g.texts, richTextDraw{
		bounds: b, text: text, size: size, weight: weight,
		family: g.family, italic: g.italic,
		ink: color.NRGBAModel.Convert(ink).(color.NRGBA),
	})
}

func (g *richTextGPU) WithFontFamily(family fluidui.FontFamily, draw func()) {
	previous := g.family
	g.family = family
	defer func() { g.family = previous }()
	draw()
}

func (g *richTextGPU) WithTextDirection(fluidui.Direction, func()) {}

func (g *richTextGPU) WithItalic(italic bool, draw func()) {
	previous := g.italic
	g.italic = italic
	defer func() { g.italic = previous }()
	draw()
}

func TestNewRichTextRetainsPresentationAndAccessibility(t *testing.T) {
	element := NewRichText("rich", "Read the log", RichTextProps{
		Label: "Build output", Description: "A short status line",
	})
	widget := element.Widget
	if widget.Kind != fluidui.CustomKind {
		t.Fatalf("kind = %q, want custom typography leaf", widget.Kind)
	}
	if widget.Text != "Read the log" {
		t.Fatalf("text = %q", widget.Text)
	}
	if widget.PaintControl == nil || widget.OnPointer == nil || widget.OnKey == nil {
		t.Fatal("rich text is missing paint or selection input")
	}
	accessibility := widget.Accessibility
	if accessibility == nil || accessibility.Role != fluidui.AccessibilityText ||
		accessibility.Label == nil || *accessibility.Label != "Build output" ||
		accessibility.Description != "A short status line" {
		t.Fatalf("accessibility = %#v", accessibility)
	}

	view := fluidui.NewUI()
	if err := view.AddTree(element.WithFlex(fluidui.FlexStyle{Width: fluidui.Px(240)})); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 320, H: 120}); err != nil {
		t.Fatal(err)
	}
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID != "rich" {
			continue
		}
		if node.Role != fluidui.AccessibilityText || node.Name != "Build output" {
			t.Fatalf("node = %#v", node)
		}
		return
	}
	t.Fatal("rich text is missing from the accessibility tree")
}

func TestRichTextSpanRetainsTextSpanModel(t *testing.T) {
	span := RichTextSpan{Start: 2, End: 5, Color: fluidui.RGB(0xabcdef), Weight: 600}
	converted := span.TextSpan()
	if converted.Start != 2 || converted.End != 5 || converted.Color != fluidui.RGB(0xabcdef) {
		t.Fatalf("TextSpan = %+v", converted)
	}
}

func TestRichTextDemoSectionIncludesEveryState(t *testing.T) {
	view := fluidui.NewUI()
	view.SetSkin(Skin())
	if err := view.AddTree(NewDemo()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 1000, H: 760}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"rich-text-basic", "rich-text-wrap", "rich-text-selection", "rich-text-syntax"} {
		widget, ok := view.Lookup(id)
		if !ok || widget.PaintControl == nil {
			t.Fatalf("%s is missing or is not a rich-text leaf", id)
		}
		if _, ok := view.Bounds(id); !ok {
			t.Fatalf("%s has no layout bounds", id)
		}
	}
	for _, id := range []string{
		"rich-text-card-basic", "rich-text-card-wrap", "rich-text-card-selection", "rich-text-card-syntax",
		"scroll-view-normal", "scroll-view-focus", "scroll-view-disabled",
	} {
		if _, ok := view.Lookup(id); !ok {
			t.Fatalf("%s is missing from the shared demo", id)
		}
		if _, ok := view.Bounds(id); !ok {
			t.Fatalf("%s has no layout bounds", id)
		}
	}
}

func TestShowcaseIncludesRichTextAndExistingSections(t *testing.T) {
	view := fluidui.NewUI()
	view.SetSkin(Skin())
	if err := view.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"nanoui-rich-text-basic", "nanoui-rich-text-selection", "nanoui-rich-text-wrap", "nanoui-rich-text-syntax",
	} {
		widget, ok := view.Lookup(id)
		if !ok || widget.PaintControl == nil {
			t.Fatalf("%s is missing or is not a rich-text leaf", id)
		}
		if _, ok := view.Bounds(id); !ok {
			t.Fatalf("%s has no layout bounds", id)
		}
	}
	for _, id := range []string{
		"nanoui-card-overview", "nanoui-card-tokens",
		"scroll-view-normal", "scroll-view-bottom",
		"nanoui-divider-horizontal", "nanoui-divider-vertical",
	} {
		if _, ok := view.Lookup(id); !ok {
			t.Fatalf("%s is missing from the showcase", id)
		}
		if _, ok := view.Bounds(id); !ok {
			t.Fatalf("%s has no layout bounds", id)
		}
	}
}
