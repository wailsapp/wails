package transitioneditor

import (
	"fmt"
	"math"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

func springOf(t fluidui.Transition) *animations.Spring {
	if t.Spring != nil {
		return t.Spring
	}
	return defaultSpring()
}

// response uses the same pure animation solvers as the runtime. The preview is
// static; editing it never starts an idle animation or asks for its own frames.
func response(t fluidui.Transition) (points [][2]float64, duration float64) {
	duration = t.Duration
	var solver *animations.SpringSolver
	if t.Spring != nil {
		solver = animations.NewSpringSolver(*t.Spring, 0, 1, 0)
		duration = solver.Duration()
	}
	for i := 0; i <= 64; i++ {
		x := float64(i) / 64
		v := x
		if solver != nil {
			v, _ = solver.Sample(x * duration)
		} else if duration == 0 {
			v = 1
		} else {
			switch t.Easing {
			case fluidui.EaseOut:
				v = animations.PowerOut(3)(x)
			case fluidui.EaseInOut:
				v = animations.SmoothStep(x)
			}
		}
		points = append(points, [2]float64{x, v})
	}
	return points, duration
}

func (e *Editor) paintCurve(r *fluidui.Renderer, b fluidui.Rect) {
	t, _ := e.timing(e.selected)
	points, duration := response(t)
	r.Fill(b, 6, r.Theme.Background)
	plot := fluidui.Rect{X: b.X + 12, Y: b.Y + 12, W: max(1, b.W-24), H: max(1, b.H-40)}
	// Leave room above the destination to make modest spring overshoot visible.
	maximum := 1.1
	for _, point := range points {
		maximum = max(maximum, point[1]+.05)
	}
	baseline := plot.Y + plot.H - plot.H/maximum
	r.Fill(fluidui.Rect{X: plot.X, Y: baseline, W: plot.W, H: 1}, 0, r.Theme.Border)
	r.Fill(fluidui.Rect{X: plot.X, Y: plot.Y + plot.H, W: plot.W, H: 1}, 0, r.Theme.Border)
	for i, point := range points {
		points[i] = [2]float64{plot.X + point[0]*plot.W, plot.Y + plot.H - point[1]/maximum*plot.H}
	}
	r.Stroke(points, 1.5, r.Theme.Primary)
	r.Text(fluidui.Rect{X: b.X + 12, Y: b.Y + b.H - 24, W: 50, H: 18}, "0 ms", 11, 400, r.Theme.MutedForeground, false)
	label := fmt.Sprintf("%g ms", math.Round(duration*1000))
	if t.Spring != nil {
		label = "≈ " + label
	}
	r.Text(fluidui.Rect{X: b.X + b.W - 100, Y: b.Y + b.H - 24, W: 88, H: 18}, label, 11, 400, r.Theme.MutedForeground, false)
}

func (e *Editor) paintCode(r *fluidui.Renderer, b fluidui.Rect) {
	r.Fill(b, 6, r.Theme.Background)
	r.Clip(b.Inset(8), 0, func() {
		r.WithFontFamily(fluidui.MonospaceFont, func() {
			for i, line := range strings.Split(e.Code(), "\n") {
				r.Text(fluidui.Rect{X: b.X + 8, Y: b.Y + 8 + float64(i)*17, W: max(0, b.W-16), H: 17}, line, 11, 400, r.Theme.MutedForeground, false)
			}
		})
	})
}
