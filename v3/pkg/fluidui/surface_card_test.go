package fluidui

import (
	"image/color"
	"testing"
)

// An outline container with its own Surface draws that surface instead of the
// theme's card. Painting the card as well covered the surface's fill.
func TestOutlineContainerSurfaceReplacesCard(t *testing.T) {
	red := color.NRGBA{R: 255, A: 255}
	for _, test := range []struct {
		name    string
		surface *SurfaceStyle
		want    func(color.RGBA) bool
	}{
		{"surface", &SurfaceStyle{Radius: 4, Fill: Paint{Color: red}}, func(c color.RGBA) bool { return c.R > 240 && c.G < 16 && c.B < 16 }},
		{"card", nil, func(c color.RGBA) bool { return c.R > 200 && c.G > 200 && c.B > 200 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			ui := NewUI()
			addWidget(t, ui, &Widget{ID: "root", Kind: FlexKind, Flex: &FlexStyle{Padding: AllEdges(10)}})
			addWidget(t, ui, &Widget{ID: "card", Parent: "root", Kind: FlexKind, Variant: Outline, Surface: test.surface, Flex: &FlexStyle{Width: Px(120), Height: Px(60)}})
			if err := ui.Layout(Rect{W: 200, H: 100}); err != nil {
				t.Fatal(err)
			}
			r, err := NewRenderer(200, 100, 1, NeutralLight())
			if err != nil {
				t.Skip(err)
			}
			defer r.Close()
			ui.DrawPrepared(r)
			if got := r.Image().RGBAAt(70, 40); !test.want(got) {
				t.Fatalf("centre pixel = %v", got)
			}
		})
	}
}
