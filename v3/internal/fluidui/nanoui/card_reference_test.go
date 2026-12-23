//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"image"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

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

func pixelAt(img *image.RGBA, x, y int) color.NRGBA {
	i := img.PixOffset(x, y)
	return color.NRGBA{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2], A: img.Pix[i+3]}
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
