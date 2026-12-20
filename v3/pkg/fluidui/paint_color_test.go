package fluidui

import (
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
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
