package fluidui

import (
	"image/color"
	"testing"
)

// A morph that changes a part of a panel takes that part from the skin. Without this, a
// morph of a Card's radius would run and show nothing.
func TestAMorphTakesThePartsItChanges(t *testing.T) {
	base := SurfaceStyle{Radius: 8, Fill: Solid(ColorCard), BorderWidth: 1, Border: Solid(ColorBorder)}
	for name, test := range map[string]struct {
		change func(*SurfaceStyle)
		want   SurfaceParts
	}{
		"nothing": {func(*SurfaceStyle) {}, 0},
		"radius":  {func(s *SurfaceStyle) { s.Radius = 24 }, SurfaceRadius},
		"fill":    {func(s *SurfaceStyle) { s.Fill = Solid(ColorMuted) }, SurfaceFill},
		"border":  {func(s *SurfaceStyle) { s.BorderWidth = 2 }, SurfaceBorder},
		"ink":     {func(s *SurfaceStyle) { s.Border = Solid(ColorPrimary) }, SurfaceBorder},
		"shadow":  {func(s *SurfaceStyle) { s.Shadows = Elevation(2) }, SurfaceShadow},
		"gradient": {func(s *SurfaceStyle) { s.Fill = LinearFill(90, ColorCard, ColorMuted) },
			SurfaceFill},
	} {
		t.Run(name, func(t *testing.T) {
			after := base
			test.change(&after)
			if got := surfaceChanges(&base, &after); got != test.want {
				t.Fatalf("%b, want %b", got, test.want)
			}
		})
	}
}

func TestAnEqualGradientIsNoChange(t *testing.T) {
	a := SurfaceStyle{Fill: LinearFill(90, ColorCard, ColorMuted)}
	b := SurfaceStyle{Fill: LinearFill(90, ColorCard, ColorMuted)}
	if got := surfaceChanges(&a, &b); got != 0 {
		t.Fatalf("%b", got)
	}
}

// A colour changing to a gradient is that gradient, in one colour, from the first frame: if
// it stayed under it too, a translucent colour would show twice.
func TestAColorBecomingAGradientPaintsOnce(t *testing.T) {
	glass := color.NRGBA{R: 255, A: 128}
	gradient := LinearFill(90, color.NRGBA{B: 255, A: 255}, color.NRGBA{G: 255, A: 255})
	start := blendPaint(Solid(glass), gradient, 0)
	if start.Color.A != 0 || start.Gradient.Stops[0].Color != glass || start.Gradient.Stops[1].Color != glass {
		t.Fatalf("%+v", start)
	}
	end := blendPaint(gradient, Solid(glass), 1)
	if end.Color.A != 0 || end.Gradient.Stops[0].Color != glass {
		t.Fatalf("%+v", end)
	}
	over := gradient.Over(Solid(glass))
	if kept := blendPaint(over, over, .5); kept.Color != glass {
		t.Fatalf("a colour under a gradient on both sides stays: %+v", kept)
	}
}
