package fluidui

import (
	"image/color"
	"slices"
	"testing"
)

func TestDefaultButtonHoverWithOmittedVariant(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		for _, variant := range []Variant{"", Default} {
			for _, disabled := range []bool{false, true} {
				r, gpu := themeProbeRenderer(t, theme)
				ui := NewUI()
				bounds := Rect{20, 20, 100, 32}
				button := idButton("button", "Help").Variant(variant).WithBounds(bounds)
				button.Widget.Disabled = disabled
				if err := ui.AddTree(button); err != nil {
					t.Fatal(err)
				}
				ui.PointerMove(70, 36)
				ui.Draw(r)
				var background color.Color = theme.Primary
				if !disabled {
					background = alpha(background, .9)
				}
				if !slices.Contains(gpu.shapes, themeShape{bounds, theme.Corner(RadiusMD), background}) {
					t.Fatalf("dark=%v variant=%q disabled=%v: default button did not paint the expected primary color", theme.Dark, variant, disabled)
				}
			}
		}
	}
}
