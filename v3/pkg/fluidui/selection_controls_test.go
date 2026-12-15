package fluidui

import (
	"image/color"
	"math"
	"testing"
)

type selectionControlGPU struct {
	*recordingGPU
	thumb  Rect
	points [][2]float64
	stroke float64
}

func (g *selectionControlGPU) Fill(b Rect, _ float64, _ color.Color) { g.thumb = b }
func (g *selectionControlGPU) Line(points [][2]float64, width float64, _ color.Color) {
	g.points, g.stroke = points, width
}

func TestSwitchThumbFitsTrackAndReachesBothEnds(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		for _, scale := range []float64{1, 2} {
			r, base := gpuRoutingRenderer(t, 300, 200, scale, theme)
			g := &selectionControlGPU{recordingGPU: base}
			r.gpu = g
			for _, b := range []Rect{{10, 20, 32, 18}, {10, 20, 24, 14}, {10, 20, 44, 24}, {10, 20, 80, 32}, {10, 20, 18, 24}} {
				for _, amount := range []float64{0, .25, .5, .75, 1} {
					r.Switch(b, State{Progress: &InteractionProgress{Checked: amount}})
					thumb := g.thumb
					if thumb.W != thumb.H || thumb.X < b.X+1 || thumb.X+thumb.W > b.X+b.W-1 || thumb.Y < b.Y+1 || thumb.Y+thumb.H > b.Y+b.H-1 {
						t.Fatalf("track %+v progress %g: thumb escaped inset: %+v", b, amount, thumb)
					}
					if thumb.Y+thumb.H/2 != b.Y+b.H/2 || thumb.H != min(b.W, b.H)-2 {
						t.Fatalf("track %+v: thumb not fitted and centered: %+v", b, thumb)
					}
					left, right := thumb.X-b.X, b.X+b.W-thumb.X-thumb.W
					if (amount == 0 && left != 1) || (amount == 1 && right != 1) || (amount == .5 && left != right) {
						t.Fatalf("track %+v progress %g: incorrect travel: %+v", b, amount, thumb)
					}
				}
			}
		}
	}
}

func TestCheckboxCheckmarkScalesAndCenters(t *testing.T) {
	for _, scale := range []float64{1, 2} {
		r, base := gpuRoutingRenderer(t, 300, 200, scale, NeutralLight())
		g := &selectionControlGPU{recordingGPU: base}
		r.gpu = g
		for _, b := range []Rect{{10, 20, 16, 16}, {10, 20, 22, 22}, {10, 20, 32, 32}, {10, 20, 40, 22}} {
			r.Checkbox(b, State{Checked: true})
			if len(g.points) != 3 {
				t.Fatalf("missing checkmark: %v", g.points)
			}
			// The original 24-unit glyph spans x=4..20, symmetric around its center.
			if math.Abs((g.points[0][0]+g.points[2][0])/2-(b.X+b.W/2)) > 1e-9 {
				t.Fatalf("checkmark is off-center in %+v: %v", b, g.points)
			}
			if math.Abs(g.stroke-(min(b.W, b.H)-2)/12) > 1e-9 {
				t.Fatalf("checkmark did not scale in %+v: stroke %g", b, g.stroke)
			}
			g.points = nil
			r.Checkbox(b, State{})
			if len(g.points) != 0 {
				t.Fatal("unchecked checkbox drew a checkmark")
			}
		}
	}
}
