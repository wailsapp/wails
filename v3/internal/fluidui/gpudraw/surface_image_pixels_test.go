//go:build gpu_pixels

package gpudraw

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type surfaceCanvas struct {
	b     *Backend
	r     *fluidui.Renderer
	size  int
	scale float64
}

func newSurfaceCanvas(t *testing.T, logical int, scale float64) *surfaceCanvas {
	t.Helper()
	size := int(float64(logical) * scale)
	b, err := New(size, size, scale, "../assets/Manrope.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, size, size, scale, fluidui.NeutralLight(), b)
	if err != nil {
		b.Close()
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	b.Clear(color.NRGBA{})
	return &surfaceCanvas{b: b, r: r, size: size, scale: scale}
}

// at reads the physical pixel, premultiplied as the target holds it.
func (c *surfaceCanvas) at(x, y int) [4]int {
	pixels := textImagePixels(c.b.Image())
	i := (y*c.size + x) * 4
	return [4]int{int(pixels[i]), int(pixels[i+1]), int(pixels[i+2]), int(pixels[i+3])}
}

func near(a, b [4]int, tolerance int) bool {
	for i := range a {
		if abs(a[i]-b[i]) > tolerance {
			return false
		}
	}
	return true
}

func solidBitmap(t *testing.T, width, height int, c color.NRGBA) *fluidui.Bitmap {
	t.Helper()
	pixels := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			pixels.SetNRGBA(x, y, c)
		}
	}
	bitmap, err := fluidui.NewBitmap(pixels)
	if err != nil {
		t.Fatal(err)
	}
	return bitmap
}

// quadrants is red, green, blue and white from the top left, clockwise: red green /
// white blue.
func quadrants(t *testing.T, width, height int) *fluidui.Bitmap {
	t.Helper()
	pixels := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			switch {
			case x < width/2 && y < height/2:
				pixels.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
			case y < height/2:
				pixels.SetNRGBA(x, y, color.NRGBA{G: 255, A: 255})
			case x < width/2:
				pixels.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			default:
				pixels.SetNRGBA(x, y, color.NRGBA{B: 255, A: 255})
			}
		}
	}
	bitmap, err := fluidui.NewBitmap(pixels)
	if err != nil {
		t.Fatal(err)
	}
	return bitmap
}

func TestSurfaceImageRoundedCorners(t *testing.T) {
	for _, scale := range []float64{1, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			c := newSurfaceCanvas(t, 64, scale)
			box := fluidui.Rect{X: 8, Y: 8, W: 48, H: 48}
			fill := fluidui.BitmapFill(solidBitmap(t, 16, 16, color.NRGBA{R: 255, A: 255}))
			if err := c.r.DrawSurface(box, fluidui.SurfaceStyle{Radius: 16, Fill: fill}); err != nil {
				t.Fatal(err)
			}
			s := func(v float64) int { return int(v * scale) }
			if p := c.at(s(32), s(32)); p != [4]int{255, 0, 0, 255} {
				t.Fatalf("inside the box: %v", p)
			}
			if p := c.at(s(8)+1, s(8)+1); p[3] != 0 {
				t.Fatalf("image escaped its rounded corner: %v", p)
			}
			// the corner's edge is antialiased: the diagonal goes from clear to solid
			// through a covered pixel, as a colour fill's does
			var coverage []int
			for i := 0; i < s(10); i++ {
				coverage = append(coverage, c.at(s(8)+i, s(8)+i)[3])
			}
			partial := false
			for i := 1; i < len(coverage); i++ {
				if coverage[i] < coverage[i-1] {
					t.Fatalf("coverage falls along the corner: %v", coverage)
				}
				partial = partial || coverage[i] > 0 && coverage[i] < 255
			}
			if !partial || coverage[len(coverage)-1] != 255 {
				t.Fatalf("corner is not antialiased: %v", coverage)
			}
		})
	}
}

func TestSurfaceImageShowsColorThroughTransparency(t *testing.T) {
	for _, scale := range []float64{1, 2} {
		c := newSurfaceCanvas(t, 32, scale)
		half := solidBitmap(t, 4, 4, color.NRGBA{R: 255, A: 128})
		box := fluidui.Rect{W: 32, H: 32}
		if err := c.r.DrawSurface(box, fluidui.SurfaceStyle{Fill: fluidui.BitmapFill(half).Over(fluidui.Solid(color.NRGBA{B: 255, A: 255}))}); err != nil {
			t.Fatal(err)
		}
		if p := c.at(c.size/2, c.size/2); !near(p, [4]int{128, 0, 127, 255}, 2) {
			t.Fatalf("scale %v: half red over blue: %v", scale, p)
		}
	}
}

func TestSurfaceImageShowsGradientThroughTransparency(t *testing.T) {
	c := newSurfaceCanvas(t, 32, 1)
	clear := solidBitmap(t, 4, 4, color.NRGBA{})
	gradient := fluidui.LinearFill(90, color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255})
	if err := c.r.DrawSurface(fluidui.Rect{W: 32, H: 32}, fluidui.SurfaceStyle{Fill: fluidui.BitmapFill(clear).Over(gradient)}); err != nil {
		t.Fatal(err)
	}
	if p := c.at(0, 16); p[0] < 240 || p[2] > 15 {
		t.Fatalf("left of the gradient: %v", p)
	}
	if p := c.at(31, 16); p[2] < 240 || p[0] > 15 {
		t.Fatalf("right of the gradient: %v", p)
	}
}

func TestSurfaceColorShowsThroughGradient(t *testing.T) {
	c := newSurfaceCanvas(t, 32, 1)
	scrim := fluidui.LinearFill(180, color.NRGBA{}, color.NRGBA{A: 255}).Over(fluidui.Solid(color.NRGBA{G: 255, A: 255}))
	if err := c.r.DrawSurface(fluidui.Rect{W: 32, H: 32}, fluidui.SurfaceStyle{Fill: scrim}); err != nil {
		t.Fatal(err)
	}
	if p := c.at(16, 0); p[1] < 240 || p[3] != 255 {
		t.Fatalf("top of the scrim shows the colour: %v", p)
	}
	if p := c.at(16, 31); p[1] > 15 || p[3] != 255 {
		t.Fatalf("bottom of the scrim: %v", p)
	}
}

func TestSurfaceImageFits(t *testing.T) {
	red, green, white, blue := [4]int{255, 0, 0, 255}, [4]int{0, 255, 0, 255}, [4]int{255, 255, 255, 255}, [4]int{0, 0, 255, 255}
	clear := [4]int{}
	// a 40x20 box, image 20x20 (or 80x80 to scale down)
	cases := []struct {
		name   string
		fit    fluidui.ImageFit
		size   int
		x, y   float64
		probes map[[2]int][4]int
	}{
		{"fill", fluidui.ImageFill, 20, .5, .5, map[[2]int][4]int{{5, 25}: red, {35, 25}: green, {5, 35}: white, {35, 35}: blue}},
		{"cover", fluidui.ImageCover, 20, .5, .5, map[[2]int][4]int{{5, 25}: red, {35, 25}: green, {5, 35}: white, {35, 35}: blue}}, // (the middle band of a 40x40 image)
		{"cover-top", fluidui.ImageCover, 20, .5, 0, map[[2]int][4]int{{5, 25}: red, {35, 25}: green}},
		{"contain", fluidui.ImageContain, 20, .5, .5, map[[2]int][4]int{{5, 30}: clear, {35, 30}: clear, {12, 25}: red, {28, 25}: green, {12, 35}: white, {28, 35}: blue}},
		{"contain-left", fluidui.ImageContain, 20, 0, .5, map[[2]int][4]int{{5, 25}: red, {15, 25}: green, {35, 30}: clear}},
		{"none", fluidui.ImageNone, 8, .5, .5, map[[2]int][4]int{{5, 30}: clear, {18, 28}: red, {22, 28}: green, {18, 32}: white, {22, 32}: blue}},
		{"scale-down", fluidui.ImageScaleDown, 80, .5, .5, map[[2]int][4]int{{5, 30}: clear, {12, 25}: red, {28, 35}: blue}},
	}
	for _, tc := range cases {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprint(tc.name, "/", scale), func(t *testing.T) {
				c := newSurfaceCanvas(t, 48, scale)
				fill := fluidui.Paint{Image: &fluidui.ImagePaint{Bitmap: quadrants(t, tc.size, tc.size), Fit: tc.fit, X: tc.x, Y: tc.y}}
				if err := c.r.DrawSurface(fluidui.Rect{Y: 20, W: 40, H: 20}, fluidui.SurfaceStyle{Fill: fill}); err != nil {
					t.Fatal(err)
				}
				for at, want := range tc.probes {
					got := c.at(int((float64(at[0])+.5)*scale), int((float64(at[1])+.5)*scale))
					if !near(got, want, 3) {
						t.Errorf("at %v: got %v, want %v", at, got, want)
					}
				}
			})
		}
	}
}

func TestSurfaceImageTiles(t *testing.T) {
	for _, scale := range []float64{1, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			tile := quadrants(t, 8, 8)
			c := newSurfaceCanvas(t, 48, scale)
			if err := c.r.DrawSurface(fluidui.Rect{W: 40, H: 40}, fluidui.SurfaceStyle{Fill: fluidui.TileFill(tile)}); err != nil {
				t.Fatal(err)
			}
			red, blue := [4]int{255, 0, 0, 255}, [4]int{0, 0, 255, 255}
			for ty := range 5 {
				for tx := range 5 {
					s := func(v int) int { return int((float64(v) + .5) * scale) }
					if p := c.at(s(tx*8+2), s(ty*8+2)); !near(p, red, 3) {
						t.Fatalf("tile %d,%d top left: %v", tx, ty, p)
					}
					if p := c.at(s(tx*8+6), s(ty*8+6)); !near(p, blue, 3) {
						t.Fatalf("tile %d,%d bottom right: %v", tx, ty, p)
					}
				}
			}
			// the seam reads the next tile's edge, not a neighbour in an atlas or nothing
			for y := 0; y < c.size*40/48; y++ {
				for _, x := range []float64{7.5, 8.5, 15.5, 16.5} {
					if p := c.at(int(x*scale), y); p[3] != 255 {
						t.Fatalf("seam at %v,%d is not opaque: %v", x, y, p)
					}
				}
			}
			if scale == 1 {
				if p := c.at(8, 2); p != red {
					t.Fatalf("a 1:1 tile is not exact at its seam: %v", p)
				}
				if p := c.at(7, 2); p != [4]int{0, 255, 0, 255} {
					t.Fatalf("a 1:1 tile is not exact at its seam: %v", p)
				}
			}
		})
	}
}

// A texel read from past the image is whatever the texture holds there, usually
// nothing. Under an opaque tile anything but its own colour is that, so every pixel is
// compared, across seams that fall at every multiple of the tile's side.
func TestSurfaceTileHasNoSeams(t *testing.T) {
	ink, under := color.NRGBA{R: 0xf3, G: 0x40, B: 0x20, A: 255}, color.NRGBA{B: 255, A: 255}
	for _, scale := range []float64{1, 2} {
		for _, side := range []int{3, 7, 16, 24, 31} {
			t.Run(fmt.Sprint(scale, "/", side), func(t *testing.T) {
				c := newSurfaceCanvas(t, 256, scale)
				fill := fluidui.TileFill(solidBitmap(t, side, side, ink)).Over(fluidui.Solid(under))
				if err := c.r.DrawSurface(fluidui.Rect{W: 256, H: 256}, fluidui.SurfaceStyle{Fill: fill}); err != nil {
					t.Fatal(err)
				}
				pixels := textImagePixels(c.b.Image())
				for i := 0; i < len(pixels); i += 4 {
					if [4]byte(pixels[i:i+4]) != [4]byte{ink.R, ink.G, ink.B, 255} {
						t.Fatalf("pixel %d,%d: %v", i/4%c.size, i/4/c.size, pixels[i:i+4])
					}
				}
			})
		}
	}
}

func TestSurfaceImageRepeatsOnOneAxis(t *testing.T) {
	for _, tc := range []struct {
		repeat fluidui.ImageRepeat
		across bool
		down   bool
	}{{fluidui.NoRepeat, false, false}, {fluidui.RepeatX, true, false}, {fluidui.RepeatY, false, true}, {fluidui.Repeat, true, true}} {
		c := newSurfaceCanvas(t, 32, 1)
		fill := fluidui.TileFill(solidBitmap(t, 8, 8, color.NRGBA{R: 255, A: 255})).Repeat(tc.repeat)
		if err := c.r.DrawSurface(fluidui.Rect{W: 32, H: 32}, fluidui.SurfaceStyle{Fill: fill}); err != nil {
			t.Fatal(err)
		}
		if p := c.at(4, 4); p[0] != 255 {
			t.Fatalf("%d: first tile: %v", tc.repeat, p)
		}
		if got := c.at(24, 4)[3] != 0; got != tc.across {
			t.Fatalf("%d: across = %v", tc.repeat, got)
		}
		if got := c.at(4, 24)[3] != 0; got != tc.down {
			t.Fatalf("%d: down = %v", tc.repeat, got)
		}
	}
}

func TestSurfaceImageUnderBorderAndInsetShadow(t *testing.T) {
	c := newSurfaceCanvas(t, 32, 1)
	style := fluidui.SurfaceStyle{Fill: fluidui.BitmapFill(solidBitmap(t, 4, 4, color.NRGBA{R: 255, A: 255})), BorderWidth: 2,
		Border: fluidui.Solid(color.NRGBA{G: 255, A: 255}), Shadows: []fluidui.BoxShadow{{Inset: true, Spread: 4, Color: color.NRGBA{B: 255, A: 255}}}}
	if err := c.r.DrawSurface(fluidui.Rect{W: 32, H: 32}, style); err != nil {
		t.Fatal(err)
	}
	if p := c.at(0, 16); p != [4]int{0, 255, 0, 255} {
		t.Fatalf("border goes over the image: %v", p)
	}
	if p := c.at(4, 16); p != [4]int{0, 0, 255, 255} {
		t.Fatalf("inset shadow goes over the image: %v", p)
	}
	if p := c.at(16, 16); p != [4]int{255, 0, 0, 255} {
		t.Fatalf("middle shows the image: %v", p)
	}
}

func TestSurfaceImageFade(t *testing.T) {
	c := newSurfaceCanvas(t, 32, 1)
	fill := fluidui.BitmapFill(solidBitmap(t, 4, 4, color.NRGBA{R: 255, A: 255})).Over(fluidui.Solid(color.NRGBA{B: 255, A: 255}))
	fill.Image.Fade = .5
	if err := c.r.DrawSurface(fluidui.Rect{W: 32, H: 32}, fluidui.SurfaceStyle{Fill: fill}); err != nil {
		t.Fatal(err)
	}
	if p := c.at(16, 16); !near(p, [4]int{128, 0, 127, 255}, 2) {
		t.Fatalf("half faded: %v", p)
	}
}

// checker alternates black and white pixels, the worst thing to reduce.
func checker(t *testing.T, size int) *fluidui.Bitmap {
	t.Helper()
	pixels := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			c := color.NRGBA{A: 255}
			if (x+y)&1 == 0 {
				c = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
			}
			pixels.SetNRGBA(x, y, c)
		}
	}
	bitmap, err := fluidui.NewBitmap(pixels)
	if err != nil {
		t.Fatal(err)
	}
	return bitmap
}

func TestSurfaceImageLargeInSmallBox(t *testing.T) {
	big := checker(t, 2048)
	c := newSurfaceCanvas(t, 64, 1)
	// sliding the box by fractions of a pixel is what makes an unfiltered image shimmer
	var lowest, highest = 255, 0
	for i := range 8 {
		c.b.Clear(color.NRGBA{})
		if err := c.r.DrawSurface(fluidui.Rect{X: float64(i) / 8, W: 48, H: 48}, fluidui.SurfaceStyle{Fill: fluidui.BitmapFill(big)}); err != nil {
			t.Fatal(err)
		}
		for _, at := range [][2]int{{10, 10}, {24, 24}, {33, 17}, {40, 40}} {
			v := c.at(at[0], at[1])[0]
			lowest, highest = min(lowest, v), max(highest, v)
		}
	}
	// a checker averages to mid grey, whichever pixels a sample lands on
	if lowest < 118 || highest > 138 {
		t.Fatalf("reduced checker ranges from %d to %d", lowest, highest)
	}
	uploads := c.b.Stats().TextureUploads
	pixels := c.b.Stats().TextureUploadPixels
	if uploads != 1 {
		t.Fatalf("uploads = %d, want one across eight draws", uploads)
	}
	if limit := uint64(128 * 128); pixels > limit {
		t.Fatalf("uploaded %d pixels for a 48 pixel box, more than %d", pixels, limit)
	}
}

func TestSurfaceImageUploadsOnce(t *testing.T) {
	c := newSurfaceCanvas(t, 32, 1)
	bitmap := quadrants(t, 16, 16)
	for range 30 {
		if err := c.r.DrawSurface(fluidui.Rect{W: 32, H: 32}, fluidui.SurfaceStyle{Fill: fluidui.BitmapFill(bitmap)}); err != nil {
			t.Fatal(err)
		}
	}
	if uploads := c.b.Stats().TextureUploads; uploads != 1 {
		t.Fatalf("uploads = %d, want one", uploads)
	}
}

func TestSurfaceImageUploadsAgainAfterADeviceReset(t *testing.T) {
	c := newSurfaceCanvas(t, 32, 1)
	bitmap := solidBitmap(t, 4, 4, color.NRGBA{R: 255, A: 255})
	draw := func() {
		t.Helper()
		if err := c.r.DrawSurface(fluidui.Rect{W: 32, H: 32}, fluidui.SurfaceStyle{Fill: fluidui.BitmapFill(bitmap)}); err != nil {
			t.Fatal(err)
		}
	}
	draw()
	c.b.InvalidateGraphicsResources()
	if len(c.b.shared.images.textures) != 0 {
		t.Fatal("a reset kept textures the device has lost")
	}
	c.b.Clear(color.NRGBA{})
	draw()
	if uploads := c.b.Stats().TextureUploads; uploads != 2 {
		t.Fatalf("uploads = %d, want one on each side of the reset", uploads)
	}
	if p := c.at(16, 16); p != [4]int{255, 0, 0, 255} {
		t.Fatalf("after the reset: %v", p)
	}
}

func TestSurfaceImageIgnoredWhenFadedOrNil(t *testing.T) {
	c := newSurfaceCanvas(t, 32, 1)
	for _, fill := range []fluidui.Paint{fluidui.BitmapFill(nil), {Image: &fluidui.ImagePaint{Bitmap: quadrants(t, 4, 4), Fade: 1}}} {
		if err := c.r.DrawSurface(fluidui.Rect{W: 32, H: 32}, fluidui.SurfaceStyle{Fill: fill}); err != nil {
			t.Fatal(err)
		}
	}
	if p := c.at(16, 16); p != [4]int{} {
		t.Fatalf("drew something: %v", p)
	}
}

// browserGradient is what CSS computes for a linear gradient at this pixel centre.
func browserLinear(angle, width, height, x, y float64) float64 {
	sin, cos := math.Sincos(angle * math.Pi / 180)
	length := math.Abs(width*sin) + math.Abs(height*cos)
	return ((x-width/2)*sin-(y-height/2)*cos)/length + .5
}

func TestAngledGradientFollowsCSSInEveryBoxShape(t *testing.T) {
	for _, angle := range []float64{0, 45, 90, 135, 180, 200, 270, 315} {
		for _, box := range [][2]float64{{64, 64}, {96, 24}, {24, 96}} {
			c := newSurfaceCanvas(t, 96, 1)
			fill := fluidui.LinearFill(angle, color.NRGBA{A: 255}, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			if err := c.r.DrawSurface(fluidui.Rect{W: box[0], H: box[1]}, fluidui.SurfaceStyle{Fill: fill}); err != nil {
				t.Fatal(err)
			}
			for _, at := range [][2]int{{1, 1}, {int(box[0]) - 2, 1}, {1, int(box[1]) - 2}, {int(box[0]) - 2, int(box[1]) - 2}, {int(box[0]) / 2, int(box[1]) / 2}} {
				want := browserLinear(angle, box[0], box[1], float64(at[0])+.5, float64(at[1])+.5) * 255
				if got := float64(c.at(at[0], at[1])[0]); math.Abs(got-want) > 2 {
					t.Errorf("%vdeg in %v at %v: got %v, want %.1f", angle, box, at, got, want)
				}
			}
		}
	}
}

func TestGradientStopPositions(t *testing.T) {
	c := newSurfaceCanvas(t, 100, 1)
	fill := fluidui.LinearFill(90, color.NRGBA{R: 255, A: 255}, fluidui.Stop(.2, color.NRGBA{G: 255, A: 255}), fluidui.Stop(.2, color.NRGBA{B: 255, A: 255}), color.NRGBA{A: 255})
	if err := c.r.DrawSurface(fluidui.Rect{W: 100, H: 100}, fluidui.SurfaceStyle{Fill: fill}); err != nil {
		t.Fatal(err)
	}
	// pixel 10's centre is 10.5, which is 52.5% of the way to the stop at 20
	if p := c.at(10, 50); !near(p, [4]int{121, 134, 0, 255}, 3) {
		t.Fatalf("half way to the second stop: %v", p)
	}
	if p := c.at(19, 50); p[1] < 230 {
		t.Fatalf("just before the hard stop: %v", p)
	}
	if p := c.at(20, 50); p[2] < 245 {
		t.Fatalf("just after the hard stop: %v", p)
	}
	if p := c.at(60, 50); !near(p, [4]int{0, 0, 127, 255}, 3) {
		t.Fatalf("half way to the last stop: %v", p)
	}
}

func TestRadialGradientReachesTheCorners(t *testing.T) {
	c := newSurfaceCanvas(t, 96, 1)
	fill := fluidui.RadialFill(color.NRGBA{A: 255}, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	if err := c.r.DrawSurface(fluidui.Rect{W: 96, H: 48}, fluidui.SurfaceStyle{Fill: fill}); err != nil {
		t.Fatal(err)
	}
	if p := c.at(48, 24); p[0] > 8 {
		t.Fatalf("center: %v", p)
	}
	if p := c.at(0, 0); p[0] < 245 {
		t.Fatalf("corner: %v", p)
	}
	// the ellipse has the box's shape, so a pixel's value is its normalised distance
	// from the centre over the normalised radius, measured at the pixel's centre
	for _, at := range [][2]int{{24, 24}, {48, 12}, {72, 36}} {
		dx, dy := (float64(at[0])+.5-48)/96, (float64(at[1])+.5-24)/48
		want := 255 * math.Hypot(dx, dy) / (math.Sqrt2 / 2)
		if p := c.at(at[0], at[1]); math.Abs(float64(p[0])-want) > 3 {
			t.Fatalf("at %v: %v, want %.1f", at, p, want)
		}
	}
}

func TestCircleGradientIsRoundInAWideBox(t *testing.T) {
	c := newSurfaceCanvas(t, 96, 1)
	fill := fluidui.Paint{Gradient: &fluidui.Gradient{Kind: fluidui.CircleGradient, X0: .5, Y0: .5, X1: 1, Stops: []fluidui.ColorStop{
		fluidui.Stop(0, color.NRGBA{A: 255}), fluidui.Stop(1, color.NRGBA{R: 255, G: 255, B: 255, A: 255})}}}
	if err := c.r.DrawSurface(fluidui.Rect{W: 96, H: 48}, fluidui.SurfaceStyle{Fill: fill}); err != nil {
		t.Fatal(err)
	}
	across, down := c.at(48+16, 24)[0], c.at(48, 24+16)[0]
	if abs(across-down) > 3 {
		t.Fatalf("same distance, different values: %d across, %d down", across, down)
	}
	want := 16 / math.Hypot(48, 24) * 255
	if math.Abs(float64(across)-want) > 4 {
		t.Fatalf("at 16px from the centre: %d, want %.1f", across, want)
	}
}

func TestThemeColorsResolveAtDraw(t *testing.T) {
	c := newSurfaceCanvas(t, 32, 1)
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		if err := c.r.SetTheme(theme); err != nil {
			t.Fatal(err)
		}
		c.b.Clear(color.NRGBA{})
		style := fluidui.SurfaceStyle{Fill: fluidui.LinearFill(90, fluidui.ColorPrimary, fluidui.ColorPrimary).Over(fluidui.Solid(fluidui.ColorBackground))}
		if err := c.r.DrawSurface(fluidui.Rect{W: 32, H: 32}, style); err != nil {
			t.Fatal(err)
		}
		want := theme.Primary
		if p := c.at(16, 16); !near(p, [4]int{int(want.R), int(want.G), int(want.B), 255}, 2) {
			t.Fatalf("got %v, want %v", p, want)
		}
	}
}

func TestSolidSurfaceMatchesGeneralShader(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		c := newSurfaceCanvas(t, 64, scale)
		b := c.b
		style := fluidui.SurfaceStyle{Radius: 9, Fill: fluidui.Solid(color.NRGBA{R: 130, G: 50, A: 178}), BorderWidth: 1.5, Border: fluidui.Solid(color.NRGBA{B: 230, A: 156})}
		draw := func() []byte {
			b.Clear(color.NRGBA{R: 38, G: 48, B: 58, A: 255})
			b.Clip(fluidui.Rect{X: 5, Y: 3, W: 54, H: 55}, 4, func() {
				if !b.DrawSurface(fluidui.Rect{X: 3.5, Y: 4.25, W: 54, H: 48}, style) {
					t.Fatal("surface rejected")
				}
			})
			return textImagePixels(b.Image())
		}
		got := draw()
		if b.shared.surface != nil {
			t.Fatal("plain panel compiled surface shader")
		}
		// An invisible shadow selects the general path with the same output.
		style.Shadows = []fluidui.BoxShadow{{Blur: 4}}
		want := draw()
		if b.shared.surface == nil {
			t.Fatal("reference did not exercise the surface shader")
		}
		for i, x := range got {
			if d := int(x) - int(want[i]); d > 1 || d < -1 {
				t.Fatalf("scale=%g byte %d: got %d, want %d", scale, i, x, want[i])
			}
		}
	}
}
