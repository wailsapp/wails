package gallery

import (
	"fmt"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// toneCurve is a transfer-function editor, not a simulated audio analyser.
// Every plotted sample is evaluated from the three live controls.
type toneCurve struct{ gamma, gain, blend float64 }

func (c *toneCurve) sample(x float64) float64 {
	y := math.Pow(x, c.gamma) * c.gain
	return max(0, min(1, x*(1-c.blend)+y*c.blend))
}

func (d *Demo) curve() fluidui.Element {
	c := &toneCurve{gamma: .65, gain: 1, blend: 1}
	display := fluidui.NewCustom(c.paint).ID("curve-display").WithFlex(fluidui.FlexStyle{Basis: fluidui.Px(440), Grow: 1, MinWidth: fluidui.Px(220), Height: fluidui.Px(174)})
	controls := fluidui.NewFlex(fluidui.FlexStyle{Gap: 18, AlignItems: fluidui.AlignCenter},
		d.curveDial("gamma", "Gamma", .25, 3, c.gamma, func(v float64) { c.gamma = v }),
		d.curveDial("gain", "Gain", .25, 1.5, c.gain, func(v float64) { c.gain = v }),
		d.curveDial("blend", "Blend", 0, 1, c.blend, func(v float64) { c.blend = v })).ID("curve-controls")
	layout := fluidui.FlexStyle{Wrap: fluidui.Wrap, Padding: fluidui.AllEdges(20), Gap: 24, AlignItems: fluidui.AlignCenter}
	return fluidui.NewCard(fluidui.CardProps{Title: "Tone laboratory", Description: "Shape a real transfer curve · drag the dials or use arrow keys", Layout: &layout}, display, controls).ID("curve").
		WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), NoShrink: true})
}

func (d *Demo) curveDial(id, label string, minValue, maxValue, initial float64, change func(float64)) fluidui.Element {
	readout := fluidui.NewText(fmt.Sprintf("%.2f", initial), fluidui.TextProps{Truncate: true}).ID("curve-" + id + "-value")
	readout.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		r.WithOpacity(state.DisabledOpacity(.45), func() {
			r.Fill(w.Bounds, 6, r.Theme.Background)
			r.Border(w.Bounds, 6, 1, r.Theme.Border)
			r.Text(w.Bounds, w.Text, 13, 600, r.Theme.Ring, true)
		})
		return true
	}
	dial := fluidui.NewDial(fluidui.SliderProps{Min: minValue, Max: maxValue, Step: .01, Value: initial, OnChange: func(v float64) {
		change(v)
		readout.Widget.Text = fmt.Sprintf("%.2f", v)
		d.status(fmt.Sprintf("%s: %.2f", label, v))
	}}).ID("curve-" + id).WithTooltip(label + " · drag or use arrow keys").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(88), Height: fluidui.Px(88), NoShrink: true})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(88), Gap: 10, AlignItems: fluidui.AlignCenter, NoShrink: true},
		fluidui.NewText(label, fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("curve-"+id+"-label"), dial,
		readout.WithFlex(fluidui.FlexStyle{Width: fluidui.Px(70), Height: fluidui.Px(26), NoShrink: true})).ID("curve-" + id + "-group")
}

func (c *toneCurve) paint(r *fluidui.Renderer, b fluidui.Rect) {
	r.Fill(b, 6, r.Theme.Background)
	r.Border(b, 6, 1, r.Theme.Border)
	r.Text(fluidui.Rect{X: b.X + 18, Y: b.Y + 8, W: b.W - 36, H: 24}, "Transfer curve", 12, 600, r.Theme.Foreground, false)
	plot := fluidui.Rect{X: b.X + 24, Y: b.Y + 42, W: b.W - 48, H: b.H - 66}
	for i := 0; i <= 4; i++ {
		f := float64(i) / 4
		r.Fill(fluidui.Rect{X: plot.X + plot.W*f, Y: plot.Y, W: 1, H: plot.H}, 0, mixTone(r.Theme.Border, r.Theme.Background, .55))
		r.Fill(fluidui.Rect{X: plot.X, Y: plot.Y + plot.H*f, W: plot.W, H: 1}, 0, mixTone(r.Theme.Border, r.Theme.Background, .55))
	}
	var points [97][2]float64
	for i := range points {
		x := float64(i) / float64(len(points)-1)
		points[i] = [2]float64{plot.X + plot.W*x, plot.Y + plot.H*(1-c.sample(x))}
	}
	area := make([][2]float64, 0, len(points)+2)
	area = append(area, points[:]...)
	area = append(area, [2]float64{plot.X + plot.W, plot.Y + plot.H})
	fill := r.Theme.Primary
	fill.A = 27
	r.Polygon(area, fill)
	outline := make([][2]float64, 0, len(points)*2)
	for _, p := range points {
		outline = append(outline, [2]float64{p[0], p[1] - 1})
	}
	for i := len(points) - 1; i >= 0; i-- {
		outline = append(outline, [2]float64{points[i][0], points[i][1] + 1})
	}
	r.Polygon(outline, r.Theme.Ring)

	label := fluidui.Rect{X: b.X + 18, Y: b.Y + b.H - 21, W: b.W - 36, H: 16}
	r.Text(label, "Input → Output", 11, 500, r.Theme.MutedForeground, true)
}
