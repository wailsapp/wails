//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package fluidui

import (
	"image"
	"image/color"
	"testing"
)

func gradientRenderer(t *testing.T, width, height int, scale float64) *Renderer {
	t.Helper()
	r, err := NewRenderer(width, height, scale, NeutralLight())
	if err != nil {
		t.Skip("no Cairo here: ", err)
	}
	t.Cleanup(r.Close)
	theme := r.Theme
	theme.Background = gradientWhite
	r.Theme = theme
	r.Clear()
	return r
}

func expectPixel(t *testing.T, img *image.RGBA, x, y int, want color.RGBA, within int) {
	t.Helper()
	got := img.RGBAAt(x, y)
	for _, pair := range [][2]uint8{{got.R, want.R}, {got.G, want.G}, {got.B, want.B}, {got.A, want.A}} {
		if diff := int(pair[0]) - int(pair[1]); diff > within || diff < -within {
			t.Fatalf("pixel %d,%d: got %v, want %v", x, y, got, want)
		}
	}
}

func TestSurfacePaintsAGradientWithNoGPU(t *testing.T) {
	r := gradientRenderer(t, 100, 40, 1)
	style := SurfaceStyle{Fill: LinearFill(90, gradientRed, gradientBlue)}
	if err := r.DrawSurface(Rect{W: 100, H: 40}, style); err != nil {
		t.Fatal(err)
	}
	img := r.Image()
	expectPixel(t, img, 0, 20, color.RGBA{254, 0, 1, 255}, 2)
	expectPixel(t, img, 49, 20, color.RGBA{128, 0, 127, 255}, 2)
	expectPixel(t, img, 99, 20, color.RGBA{1, 0, 254, 255}, 2)
}

func TestARadialGradientReachesTheCornersWithNoGPU(t *testing.T) {
	r := gradientRenderer(t, 100, 100, 2)
	style := SurfaceStyle{Fill: RadialFill(gradientRed, gradientBlue)}
	if err := r.DrawSurface(Rect{W: 50, H: 50}, style); err != nil {
		t.Fatal(err)
	}
	img := r.Image()
	expectPixel(t, img, 50, 50, color.RGBA{255, 0, 0, 255}, 3)
	expectPixel(t, img, 0, 0, color.RGBA{0, 0, 255, 255}, 3)
	// A side is 1/√2 of the way to a corner.
	expectPixel(t, img, 99, 50, color.RGBA{75, 0, 180, 255}, 4)
}

func TestATransparentGradientShowsWhatIsUnderItWithNoGPU(t *testing.T) {
	r := gradientRenderer(t, 100, 20, 1)
	style := SurfaceStyle{Fill: LinearFill(90, gradientRed, color.NRGBA{})}
	if err := r.DrawSurface(Rect{W: 100, H: 20}, style); err != nil {
		t.Fatal(err)
	}
	img := r.Image()
	// Half of the red over white. Mixing straight colors gives a dark rose here.
	expectPixel(t, img, 50, 10, color.RGBA{255, 129, 129, 255}, 2)
	expectPixel(t, img, 99, 10, color.RGBA{255, 254, 254, 255}, 3)
}

func TestAGradientIsOverThePaintsColorWithNoGPU(t *testing.T) {
	r := gradientRenderer(t, 100, 20, 1)
	fill := LinearFill(90, gradientRed, color.NRGBA{}).Over(Solid(gradientBlue))
	if err := r.DrawSurface(Rect{W: 100, H: 20}, SurfaceStyle{Fill: fill}); err != nil {
		t.Fatal(err)
	}
	expectPixel(t, r.Image(), 99, 10, color.RGBA{2, 0, 253, 255}, 4)
}

func TestAGradientKeepsTheBoxRoundedWithNoGPU(t *testing.T) {
	r := gradientRenderer(t, 60, 60, 1)
	style := SurfaceStyle{Radius: 30, Fill: LinearFill(90, gradientRed, gradientRed)}
	if err := r.DrawSurface(Rect{W: 60, H: 60}, style); err != nil {
		t.Fatal(err)
	}
	img := r.Image()
	expectPixel(t, img, 1, 1, color.RGBA{255, 255, 255, 255}, 0)
	expectPixel(t, img, 30, 30, color.RGBA{255, 0, 0, 255}, 0)
}

func TestABorderTakesAGradientWithNoGPU(t *testing.T) {
	r := gradientRenderer(t, 100, 40, 1)
	style := SurfaceStyle{BorderWidth: 4, Border: LinearFill(90, gradientRed, gradientBlue)}
	if err := r.DrawSurface(Rect{W: 100, H: 40}, style); err != nil {
		t.Fatal(err)
	}
	img := r.Image()
	expectPixel(t, img, 1, 20, color.RGBA{254, 0, 1, 255}, 4)
	expectPixel(t, img, 98, 20, color.RGBA{1, 0, 254, 255}, 4)
	expectPixel(t, img, 50, 1, color.RGBA{127, 0, 128, 255}, 4)
	expectPixel(t, img, 50, 20, color.RGBA{255, 255, 255, 255}, 0) // the inside stays open
	expectPixel(t, img, 5, 20, color.RGBA{255, 255, 255, 255}, 0)  // and the stroke is its width
}

func TestAGradientFollowsTheBoxAtAnOffset(t *testing.T) {
	r := gradientRenderer(t, 120, 60, 2)
	style := SurfaceStyle{Fill: LinearFill(180, gradientRed, gradientBlue)}
	if err := r.DrawSurface(Rect{X: 20, Y: 10, W: 20, H: 20}, style); err != nil {
		t.Fatal(err)
	}
	img := r.Image()
	expectPixel(t, img, 50, 20, color.RGBA{254, 0, 1, 255}, 4)
	expectPixel(t, img, 50, 59, color.RGBA{1, 0, 254, 255}, 4)
	expectPixel(t, img, 38, 40, color.RGBA{255, 255, 255, 255}, 0)
	expectPixel(t, img, 82, 40, color.RGBA{255, 255, 255, 255}, 0)
}
