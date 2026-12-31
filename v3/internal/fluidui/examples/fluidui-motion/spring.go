package main

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

type springLab struct {
	app       *app
	stiffness float64
	damping   float64
	mass      float64
	from, to  float64
	value     float64
	start     float64
	duration  float64
	solver    *animations.SpringSolver
	done      bool
	canvasID  string
	statusID  string
}

func newSpringLab(a *app) *springLab {
	return &springLab{
		app: a, stiffness: 170, damping: 26, mass: 1,
		from: 0, to: 0, value: 0, start: -1, done: true,
		canvasID: "spring-canvas", statusID: "spring-status",
	}
}

func (l *springLab) spring() animations.Spring {
	return animations.Spring{Stiffness: l.stiffness, Damping: l.damping, Mass: l.mass}
}

func (l *springLab) trigger(now float64) {
	current := l.value
	if l.solver != nil && now >= l.start {
		current, _ = l.solver.Sample(now - l.start)
	}
	if current == l.to {
		// A release at rest still gives the user a fresh run.
	}
	if l.to == 100 {
		l.to = 0
	} else {
		l.to = 100
	}
	l.from = current
	l.value = current
	l.start = now
	l.solver = animations.NewSpringSolver(l.spring(), l.from, l.to, 0)
	l.duration = l.solver.Duration()
	l.done = false
	if l.app.ui.ReducedMotion {
		l.value = l.to
		l.done = true
		l.solver = nil
	}
}

func (l *springLab) step(now float64) bool {
	if l.done || l.solver == nil {
		return false
	}
	if now < l.start {
		return false
	}
	elapsed := now - l.start
	value, _ := l.solver.Sample(elapsed)
	l.value = value
	l.sync(fmt.Sprintf("value %.1f · settle %.2fs", value, l.duration))
	if l.solver.Settled(elapsed) {
		l.value, l.done = l.to, true
		l.sync(fmt.Sprintf("settled at %.0f · %.2fs", l.to, l.duration))
		return true
	}
	return true
}

func (l *springLab) reset() {
	l.stiffness, l.damping, l.mass = 170, 26, 1
	l.from, l.to, l.value = 0, 0, 0
	l.start, l.done, l.solver = -1, true, nil
	l.sync("Idle · press Release")
}

func (l *springLab) sync(text string) {
	if status, ok := l.app.ui.Lookup(l.statusID); ok {
		status.Text = fmt.Sprintf("k=%.0f c=%.0f m=%.1f · %s", l.stiffness, l.damping, l.mass, text)
	}
}

func (l *springLab) paint(r *fluidui.Renderer, b fluidui.Rect) {
	if b.W < 120 || b.H < 90 {
		return
	}
	trackY := b.Y + 34
	start, end := b.X+22, b.X+b.W-22
	r.Fill(fluidui.Rect{X: start, Y: trackY - 1, W: end - start, H: 2}, 1, r.Theme.Border)
	r.Fill(fluidui.Rect{X: start - 2, Y: trackY - 7, W: 4, H: 14}, 2, r.Theme.MutedForeground)
	r.Fill(fluidui.Rect{X: end - 2, Y: trackY - 7, W: 4, H: 14}, 2, r.Theme.MutedForeground)
	value := l.value
	if l.solver != nil && !l.done {
		if elapsed := l.app.ui.AnimationTime - l.start; elapsed >= 0 {
			value, _ = l.solver.Sample(elapsed)
		}
	}
	x := start + (value/100)*(end-start)
	radius := 8.0
	r.Fill(fluidui.Rect{X: x - radius, Y: trackY - radius, W: 2 * radius, H: 2 * radius}, radius, r.Theme.Primary)
	r.Text(fluidui.Rect{X: b.X, Y: b.Y + 2, W: b.W, H: 16}, "spring response", 10, 600, r.Theme.MutedForeground, false)
	r.Text(fluidui.Rect{X: end + 6, Y: trackY - 8, W: 12, H: 16}, "100", 9, 500, r.Theme.MutedForeground, false)

	graphTop, graphBottom := b.Y+66, b.Y+b.H-12
	if l.solver == nil || l.duration <= 0 || graphBottom <= graphTop {
		return
	}
	points := make([][2]float64, 0, 96)
	for i := 0; i < 96; i++ {
		t := l.duration * float64(i) / 95
		v, _ := l.solver.Sample(t)
		// The graph keeps overshoot visible by reserving -20..120.
		ny := 1 - (v+20)/140
		points = append(points, [2]float64{start + (end-start)*float64(i)/95, graphTop + ny*(graphBottom-graphTop)})
	}
	r.Stroke(points, 1.5, r.Theme.Primary)
	targetY := graphTop + (1-(l.to+20)/140)*(graphBottom-graphTop)
	r.Fill(fluidui.Rect{X: start, Y: targetY - 1, W: end - start, H: 1}, 0, r.Theme.MutedForeground)
}

func (l *springLab) section() fluidui.Element {
	canvas := &fluidui.Widget{ID: l.canvasID, Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Height: fluidui.Px(190), NoShrink: true}}
	canvas.Paint = l.paint
	canvas.OnStep = func(u *fluidui.UI, _ *fluidui.Widget) bool { return l.step(u.AnimationTime) }
	slider := func(id, label string, value, low, high, step float64, apply func(float64)) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 3},
			fluidui.Text(label).ID(id+"-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
			fluidui.Slider().ID(id).Position(value).Step(step).OnChange(func(v float64) {
				apply(v)
				l.trigger(l.app.ui.AnimationTime)
			}).Range(low, high),
		).ID(id + "-row")
	}
	controls := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		slider("spring-stiffness", "Stiffness", l.stiffness, 40, 400, 10, func(v float64) { l.stiffness = v }),
		slider("spring-damping", "Damping", l.damping, 5, 60, 1, func(v float64) { l.damping = v }),
		slider("spring-mass", "Mass", l.mass, .5, 3, .1, func(v float64) { l.mass = v }),
	).ID("spring-controls")
	buttons := row("spring-buttons",
		fluidui.Button("Release").ID("spring-release").OnClick(func() { l.trigger(l.app.ui.AnimationTime) }),
		fluidui.Button("Reset").ID("spring-reset").OnClick(l.reset),
	)
	status := fluidui.NewText("Idle · press Release", fluidui.TextProps{Truncate: true}).ID(l.statusID)
	return l.app.sectionElement("spring-panel", "Springs", "Stiffness, damping and mass feed a real damped oscillator with velocity carry and a budgeted settle deadline.", fluidui.Element{Widget: canvas}, controls, buttons, status)
}
