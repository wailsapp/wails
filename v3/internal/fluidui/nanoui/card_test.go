package nanoui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"image/color"
	"testing"
)

func TestThemesUseNanoUIPalette(t *testing.T) {
	light, dark := Light(), Dark()
	if light.Dark || !dark.Dark {
		t.Fatalf("theme modes: light.Dark=%v dark.Dark=%v", light.Dark, dark.Dark)
	}
	if light.Radius != 12 || dark.Radius != 12 {
		t.Fatalf("radii: light=%v dark=%v", light.Radius, dark.Radius)
	}
	for _, tc := range []struct {
		name           string
		theme          fluidui.Theme
		background     color.NRGBA
		card           color.NRGBA
		foreground     color.NRGBA
		muted          color.NRGBA
		primary, ring  color.NRGBA
		expectedRadius float64
	}{
		{"light", light, fluidui.RGB(0xf5f5f7), fluidui.RGB(0xffffff), fluidui.RGB(0x1d1d1f), fluidui.RGB(0x6e6e73), fluidui.RGB(0x0a84ff), fluidui.RGB(0x0a84ff), 12},
		{"dark", dark, fluidui.RGB(0x1c1c1e), fluidui.RGB(0x2c2c2e), fluidui.RGB(0xf5f5f7), fluidui.RGB(0x98989d), fluidui.RGB(0x0a84ff), fluidui.RGB(0x0a84ff), 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.theme.Background != tc.background || tc.theme.Card != tc.card {
				t.Fatalf("background/card tokens: %v/%v", tc.theme.Background, tc.theme.Card)
			}
			if tc.theme.Foreground != tc.foreground || tc.theme.MutedForeground != tc.muted {
				t.Fatalf("text tokens: %v/%v", tc.theme.Foreground, tc.theme.MutedForeground)
			}
			if tc.theme.CardForeground != tc.theme.Foreground {
				t.Fatalf("card foreground %v does not follow foreground %v", tc.theme.CardForeground, tc.theme.Foreground)
			}
			if tc.theme.Primary != tc.primary || tc.theme.Ring != tc.ring {
				t.Fatalf("accent tokens: %v/%v", tc.theme.Primary, tc.theme.Ring)
			}
			if tc.theme.Radius != tc.expectedRadius {
				t.Fatalf("radius = %v", tc.theme.Radius)
			}
			if err := tc.theme.Validate(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCardDefaultsFollowReference(t *testing.T) {
	card := NewCard("card", CardProps{})
	if card.Widget.Kind != fluidui.FlexKind {
		t.Fatalf("kind = %q", card.Widget.Kind)
	}
	style := card.Widget.Flex
	if style == nil {
		t.Fatal("card has no flex style")
	}
	if style.Direction != fluidui.Column {
		t.Fatalf("direction = %v", style.Direction)
	}
	if style.Padding != fluidui.AllEdges(CardPadding) {
		t.Fatalf("padding = %#v", style.Padding)
	}
	if style.MinWidth != fluidui.Px(0) {
		t.Fatalf("min width = %#v", style.MinWidth)
	}
	if card.Widget.Paint == nil {
		t.Fatal("card has no surface painter")
	}
	if card.Widget.Accessibility == nil || card.Widget.Accessibility.Role != fluidui.AccessibilityGroup {
		t.Fatalf("accessibility = %#v", card.Widget.Accessibility)
	}
}

func TestCardUsesSuppliedLayoutAndAccessibility(t *testing.T) {
	layout := fluidui.FlexStyle{Direction: fluidui.Row, Gap: 4, Padding: fluidui.AllEdges(8)}
	card := NewCard("card", CardProps{Layout: &layout, Label: "Summary", Description: "Project totals"})
	if *card.Widget.Flex != layout {
		t.Fatalf("layout = %#v", *card.Widget.Flex)
	}
	a := card.Widget.Accessibility
	if a.Label == nil || *a.Label != "Summary" || a.Description != "Project totals" {
		t.Fatalf("accessibility = %#v", a)
	}
}

func TestCardAccessibilitySemantics(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewCard("card", CardProps{Label: "Summary", Description: "Project totals",
		Layout: &fluidui.FlexStyle{Width: fluidui.Px(200), Height: fluidui.Px(80)}})); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 240, H: 120}); err != nil {
		t.Fatal(err)
	}
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID != "card" {
			continue
		}
		if node.Role != fluidui.AccessibilityGroup || node.Name != "Summary" || node.Description != "Project totals" {
			t.Fatalf("node = %#v", node)
		}
		return
	}
	t.Fatal("card is missing from the accessibility tree")
}

func TestCardRendersThemeSurface(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
		card  color.NRGBA
		bg    color.NRGBA
	}{
		{"light", Light(), fluidui.RGB(0xffffff), fluidui.RGB(0xf5f5f7)},
		{"dark", Dark(), fluidui.RGB(0x2c2c2e), fluidui.RGB(0x1c1c1e)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view, img := renderCard(t, tc.theme)
			card, ok := view.Bounds("card")
			if !ok {
				t.Fatal("missing card bounds")
			}
			center := pixelAt(img, int(card.X+card.W/2), int(card.Y+card.H/2))
			if center != tc.card {
				t.Fatalf("card center = %v, want %v", center, tc.card)
			}
			corner := pixelAt(img, 1, 1)
			if corner != tc.bg {
				t.Fatalf("background = %v, want %v", corner, tc.bg)
			}
		})
	}
}

func TestCardSurfaceStyleMatchesReference(t *testing.T) {
	for _, tc := range []struct {
		name        string
		theme       fluidui.Theme
		shadowAlpha uint8
	}{
		{"light", Light(), 31},
		{"dark", Dark(), 102},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backend := &recordingBackend{}
			renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 16, 16, 1, tc.theme, backend)
			if err != nil {
				t.Fatal(err)
			}
			paintCard(renderer, fluidui.Rect{X: 0, Y: 0, W: 180, H: 110})
			style := backend.surface
			if style.Fill.Color != tc.theme.Card {
				t.Fatalf("fill = %v, want %v", style.Fill.Color, tc.theme.Card)
			}
			if style.Radius != 12 {
				t.Fatalf("radius = %v", style.Radius)
			}
			if len(style.Shadows) != 1 {
				t.Fatalf("shadows = %#v", style.Shadows)
			}
			shadow := style.Shadows[0]
			if shadow.Y != CardShadowOffsetY || shadow.Blur != CardShadowBlur || shadow.Color.A != tc.shadowAlpha {
				t.Fatalf("shadow = %#v", shadow)
			}
		})
	}
}

func TestCardContentKeepsReferenceInset(t *testing.T) {
	view, _ := renderCardWithChild(t, Light())
	card, _ := view.Bounds("card")
	child, ok := view.Bounds("child")
	if !ok {
		t.Fatal("missing child bounds")
	}
	if child.X != card.X+CardPadding || child.Y != card.Y+CardPadding {
		t.Fatalf("child origin = (%v,%v), card = %v", child.X, child.Y, card)
	}
}

func renderCard(t *testing.T, theme fluidui.Theme) (*fluidui.UI, *image.RGBA) {
	t.Helper()
	return draw(t, theme, NewCard("card", CardProps{
		Layout: &fluidui.FlexStyle{Width: fluidui.Px(180), Height: fluidui.Px(110), MinWidth: fluidui.Px(0), Padding: fluidui.AllEdges(CardPadding)},
	}))
}

func renderCardWithChild(t *testing.T, theme fluidui.Theme) (*fluidui.UI, *image.RGBA) {
	t.Helper()
	card := NewCard("card", CardProps{
		Layout: &fluidui.FlexStyle{Width: fluidui.Px(180), Height: fluidui.Px(110), MinWidth: fluidui.Px(0), Padding: fluidui.AllEdges(CardPadding)},
	}, fluidui.NewText("child", "Content", fluidui.TextProps{Size: 13}))
	return draw(t, theme, card)
}

func draw(t *testing.T, theme fluidui.Theme, card fluidui.Element) (*fluidui.UI, *image.RGBA) {
	t.Helper()
	renderer, err := fluidui.NewRenderer(320, 240, 1, theme)
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(renderer.Close)
	view := fluidui.NewUI()
	view.MeasureWidget = renderer.MeasureWidget
	root := fluidui.NewFlex("root", fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100),
		Padding: fluidui.AllEdges(20), AlignItems: fluidui.AlignStart}, card)
	root.Widget.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) { r.Fill(bounds, 0, r.Theme.Background) }
	if err := view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	view.Draw(renderer)
	return view, renderer.Image()
}

func pixelAt(img *image.RGBA, x, y int) color.NRGBA {
	i := img.PixOffset(x, y)
	return color.NRGBA{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2], A: img.Pix[i+3]}
}

type recordingBackend struct{ surface fluidui.SurfaceStyle }

func (*recordingBackend) Close()                                                              {}
func (*recordingBackend) Clear(color.Color)                                                   {}
func (*recordingBackend) Fill(fluidui.Rect, float64, color.Color)                             {}
func (*recordingBackend) Border(fluidui.Rect, float64, float64, color.Color)                  {}
func (*recordingBackend) Clip(fluidui.Rect, float64, func())                                  {}
func (*recordingBackend) Opacity(float64, func())                                             {}
func (*recordingBackend) Outside(fluidui.Rect, float64, func())                               {}
func (*recordingBackend) Portal(func())                                                       {}
func (*recordingBackend) Measure(string, float64, int) (float64, float64)                     { return 0, 0 }
func (*recordingBackend) Text(fluidui.Rect, string, float64, int, color.Color, bool, float64) {}
func (*recordingBackend) Line([][2]float64, float64, color.Color)                             {}
func (*recordingBackend) Polygon([][2]float64, color.Color)                                   {}
func (*recordingBackend) Shadow(fluidui.Rect, float64, float64, color.Color)                  {}
func (*recordingBackend) Bitmap(*image.RGBA, fluidui.Rect, fluidui.Rect)                      {}
func (*recordingBackend) NewLayer(int, int) (uihost.Backend[fluidui.Rect], error)             { return nil, nil }
func (*recordingBackend) DrawLayer(uihost.Backend[fluidui.Rect], fluidui.Rect, fluidui.Rect) error {
	return nil
}
func (*recordingBackend) Flush() {}
func (b *recordingBackend) DrawSurface(_ fluidui.Rect, style fluidui.SurfaceStyle) bool {
	b.surface = style
	return true
}
