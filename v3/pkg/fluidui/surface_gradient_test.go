package fluidui

import (
	"image/color"
	"math"
	"testing"
)

var (
	gradientRed   = color.NRGBA{R: 255, A: 255}
	gradientBlue  = color.NRGBA{B: 255, A: 255}
	gradientWhite = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
)

func TestGradientPositionFollowsCSS(t *testing.T) {
	near := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-9 {
			t.Fatalf("%s: got %g, want %g", name, got, want)
		}
	}
	const w, h = 200., 100.
	for _, c := range []struct {
		name     string
		angle    float64
		x, y, at float64
	}{
		{"0 runs up: the bottom is the start", 0, 50, 100, 0},
		{"0 runs up: the top is the end", 0, 50, 0, 1},
		{"90 runs right: the left is the start", 90, 0, 50, 0},
		{"90 runs right: the right is the end", 90, 200, 50, 1},
		{"180 runs down: the top is the start", 180, 50, 0, 0},
		{"270 runs left: the right is the start", 270, 200, 50, 0},
		{"45 reaches the bottom left corner", 45, 0, 100, 0},
		{"45 reaches the top right corner", 45, 200, 0, 1},
		{"135 reaches the top left corner", 135, 0, 0, 0},
		{"135 reaches the bottom right corner", 135, 200, 100, 1},
		{"the centre of any angle is half way", 33, 100, 50, .5},
	} {
		near(c.name, gradientPosition(&Gradient{Kind: AngledGradient, X0: c.angle}, w, h)(c.x, c.y), c.at)
	}
	linear := gradientPosition(&Gradient{Kind: LinearGradient, X0: .25, X1: .75}, w, h)
	near("a linear gradient starts at its first point", linear(50, 10), 0)
	near("and ends at its second", linear(150, 90), 1)
	near("and goes on past it", linear(200, 0), 1.5)
	radial := RadialFill(gradientRed, gradientBlue).Gradient
	position := gradientPosition(radial, w, h)
	near("RadialFill starts at the centre", position(100, 50), 0)
	near("and reaches the corners", position(200, 100), 1)
	near("as an ellipse: the side is the same on both axes", position(200, 50), position(100, 100))
	circle := gradientPosition(&Gradient{Kind: CircleGradient, X0: .5, Y0: .5, X1: 1}, w, h)
	near("a circle reaches the corners", circle(200, 100), 1)
	near("a circle is round", circle(150, 50), circle(100, 100))
}

func TestGradientInkMixesPremultipliedColors(t *testing.T) {
	ink := func(t2 float64, colors ...color.Color) color.RGBA {
		g := LinearFill(90, colors...).Gradient
		out := gradientInk(gradientInks(g.Stops), t2)
		byte8 := func(v float64) uint8 { return uint8(v*255 + .5) }
		return color.RGBA{byte8(out[0]), byte8(out[1]), byte8(out[2]), byte8(out[3])}
	}
	// Half way to a transparent black is half of the red, with no black in it: this is
	// what Cairo's own gradients get wrong.
	if got, want := ink(.5, gradientRed, color.NRGBA{}), (color.RGBA{128, 0, 0, 128}); got != want {
		t.Fatalf("red to transparent: got %v, want %v", got, want)
	}
	if got, want := ink(.25, gradientRed, gradientBlue), (color.RGBA{191, 0, 64, 255}); got != want {
		t.Fatalf("a quarter of the way: got %v, want %v", got, want)
	}
	stops := []color.Color{gradientRed, Stop(.5, gradientRed), Stop(.5, gradientBlue), gradientBlue}
	if got := ink(.499, stops...); got != (color.RGBA{255, 0, 0, 255}) {
		t.Fatalf("before a hard stop: got %v", got)
	}
	if got := ink(.5, stops...); got != (color.RGBA{0, 0, 255, 255}) {
		t.Fatalf("at a hard stop: got %v", got)
	}
	placed := []color.Color{Stop(.25, gradientRed), Stop(.75, gradientBlue)}
	if got := ink(.1, placed...); got != (color.RGBA{255, 0, 0, 255}) {
		t.Fatalf("before the first stop: got %v", got)
	}
	if got := ink(.9, placed...); got != (color.RGBA{0, 0, 255, 255}) {
		t.Fatalf("after the last stop: got %v", got)
	}
}

func TestAVastGradientStaysASensibleSize(t *testing.T) {
	bitmap := gradientBitmap(LinearFill(90, gradientRed, gradientBlue).Gradient, Rect{W: 1e6, H: 1e6}, 2)
	width, height := bitmap.Size()
	if width*height > gradientPixelLimit*11/10 {
		t.Fatalf("a %dx%d picture", width, height)
	}
}
