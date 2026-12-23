package fluidui

import (
	"math"
	"testing"
)

func TestSurfaceRejectsMalformedStyles(t *testing.T) {
	for _, style := range []SurfaceStyle{
		{Radius: math.NaN()}, {BorderWidth: -1}, {Shadows: []BoxShadow{{Blur: -1}}},
		{Fill: Paint{Gradient: &Gradient{Stops: []ColorStop{{Offset: .8}, {Offset: .2}}}}},
		{Fill: Paint{Gradient: &Gradient{Kind: RadialGradient, Stops: []ColorStop{{}, {Offset: 1}}}}},
	} {
		ui := NewUI()
		if err := ui.Add(&Widget{ID: "surface", Kind: FlexKind, Surface: &style}); err == nil {
			t.Fatalf("accepted invalid style: %+v", style)
		}
	}
}

func TestTransformInverse(t *testing.T) {
	b := Rect{13, 27, 160, 90}
	for _, transform := range []Transform{{}, {X: 11, Y: -17, ScaleX: 1.2, ScaleY: .7, Rotation: .6, OriginX: .5, OriginY: 1}, {ScaleX: -1, OriginX: .5}} {
		x, y := transform.Point(b, 21, 49)
		x, y = transform.InversePoint(b, x, y)
		if math.Abs(x-21) > 1e-9 || math.Abs(y-49) > 1e-9 {
			t.Fatalf("inverse mismatch %g %g", x, y)
		}
	}
}
