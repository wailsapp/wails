package fluidui

import (
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
	"github.com/wailsapp/wails/v3/internal/fluidui/skia"
)

func TestComponentPaintOpacityRemainsFractional(t *testing.T) {
	r, _ := themeProbeRenderer(t, NeutralDark())
	ink, _ := r.variant(Destructive, State{Hovered: true})
	want := float32(.6 * .9)
	if got := paintcolor.Alpha(ink); got != want {
		t.Fatalf("nested destructive hover alpha=%g, want %g", got, want)
	}
	ink, _ = r.outlineButtonColors(State{})
	if got := paintcolor.Alpha(ink); math.Abs(float64(got)-float64(r.Theme.Input.A)/255*.3) > 1e-7 {
		t.Fatalf("input alpha reduced to a byte: %g", got)
	}
}

func TestColorInterfaceReachesRendererBackend(t *testing.T) {
	r, probe := themeProbeRenderer(t, NeutralLight())
	ink := color.RGBA64{R: 12345, G: 4567, B: 123, A: 32768}
	r.Fill(Rect{W: 20, H: 20}, 3, ink)
	r.Border(Rect{W: 20, H: 20}, 3, 1, ink)
	r.Text(Rect{W: 100, H: 20}, "precision", 14, 400, ink, false)
	if probe.shapes[0].color != ink || probe.shapes[1].color != ink || probe.text["precision"] != ink {
		t.Fatal("renderer quantised a standard Go colour")
	}
}

func TestSkiaPaintOpacityRetainsThemePrecisionAndRestoresPalette(t *testing.T) {
	// This exercises the Go palette boundary without allocating a native
	// raster surface. Pixel tests separately require the optional Skia library.
	r := &Renderer{Theme: NeutralLight(), skia: &skia.Surface{}}
	key := argb(r.Theme.Primary)
	r.skia.SetPalette(map[uint32]skia.Color{key: {R: .12345, G: .23456, B: .34567, A: 1}})
	before := r.skia.ResolveColor(key)
	r.skiaPaint(alpha(alpha(r.Theme.Primary, .6), .9), func(got uint32) {
		c := r.skia.ResolveColor(got)
		if c.R != before.R || c.G != before.G || c.B != before.B || math.Abs(float64(c.A)-float64(before.A)*.54) > 1e-7 {
			t.Fatalf("palette lost CSS precision: %+v", c)
		}
	})
	if r.skia.ResolveColor(key) != before {
		t.Fatal("paint scope leaked its opacity into the theme")
	}
	ink := color.NRGBA64{R: 12345, G: 45678, B: 23456, A: 321}
	r.skiaPaint(ink, func(got uint32) {
		c := r.skia.ResolveColor(got)
		if math.Abs(float64(c.A)-321./65535) > 1e-7 {
			t.Fatalf("16-bit alpha reduced at reference boundary: %g", c.A)
		}
	})
}
