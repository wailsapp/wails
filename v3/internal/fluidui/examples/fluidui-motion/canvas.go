package main

import (
	"fmt"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

func (a *app) paintEasings(r *fluidui.Renderer, b fluidui.Rect) {
	if b.W < 120 || b.H < 120 {
		return
	}
	type entry struct {
		name string
		ease animations.Easing
	}
	entries := []entry{
		{"linear", animations.Linear},
		{"ease-in-out", animations.EaseInOut},
		{"ease-out", animations.EaseOut},
		{"back-out", animations.BackOut(1.70158)},
		{"elastic-out", animations.ElasticOut(1, .3)},
		{"bounce-out", animations.BounceOut},
		{"steps(5,end)", animations.Steps(5, animations.StepJumpEnd)},
		{"cubic(.2,.8,.2,1)", animations.CubicBezier(.2, .8, .2, 1)},
	}
	progress := math.Mod(a.ui.AnimationTime/2.6, 1)
	if a.ui.ReducedMotion {
		progress = .55
	}
	progress = 1 - math.Abs(2*progress-1)
	labelWidth := 92.0
	if b.W < 340 {
		labelWidth = 76
	}
	start, end := b.X+labelWidth, b.X+b.W-52
	rowHeight := (b.H - 12) / float64(len(entries))
	for i, e := range entries {
		y := b.Y + 8 + float64(i)*rowHeight + rowHeight/2
		nameSize := 10.0
		if b.W > 420 {
			nameSize = 11
		}
		r.Text(fluidui.Rect{X: b.X, Y: y - 8, W: labelWidth - 8, H: 16}, e.name, nameSize, 500, r.Theme.MutedForeground, false)
		r.Fill(fluidui.Rect{X: start, Y: y - 1, W: end - start, H: 2}, 1, r.Theme.Border)
		value := e.ease(progress)
		// Keep overshoot visible but inside the lane.
		value = math.Max(-.08, math.Min(1.08, value))
		x := start + value*(end-start)
		radius := 5.0
		if b.W < 340 {
			radius = 4
		}
		r.Fill(fluidui.Rect{X: x - radius, Y: y - radius, W: 2 * radius, H: 2 * radius}, radius, r.Theme.Primary)
		r.Text(fluidui.Rect{X: end + 10, Y: y - 8, W: 38, H: 16}, fmt.Sprintf("%.2f", value), 10, 500, r.Theme.MutedForeground, true)
	}
	r.Text(fluidui.Rect{X: b.X, Y: b.Y + b.H - 13, W: b.W, H: 12}, "ping-pong progress", 9, 500, r.Theme.MutedForeground, false)
}

func paintFilterSwatch(r *fluidui.Renderer, b fluidui.Rect) {
	if b.W <= 0 || b.H <= 0 {
		return
	}
	r.Fill(b, 8, r.Theme.Muted)
	bands := []struct {
		c     uint32
		width float64
	}{
		{0xf97316, .22}, {0x38bdf8, .22}, {0x22c55e, .2}, {0xeab308, .18}, {0xec4899, .18},
	}
	x := b.X + 6
	for _, band := range bands {
		w := (b.W - 12) * band.width
		r.Fill(fluidui.Rect{X: x, Y: b.Y + 6, W: w, H: b.H - 12}, 6, fluidui.RGB(band.c))
		x += w
	}
}
