package main

import (
	"fmt"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

type builderLab struct {
	app            *app
	timeline       *animations.Timeline
	barIDs         []string
	staggerIDs     []string
	opacity        map[string]*float64
	lastTime       float64
	path           animations.MotionPath
	pathTimeline   *animations.Timeline
	pathProps      animations.Props
	pathActive     bool
	pathLast       float64
	draw           animations.DrawPath
	drawProgress   float64
	textProgress   float64
	scrollTimeline *animations.Timeline
	scrollTrigger  animations.ScrollTrigger
	scrollOffset   float64
	scrollX        float64
	scrollProgress float64
}

func newBuilderLab(a *app) *builderLab {
	l := &builderLab{
		app:        a,
		barIDs:     []string{"lab-bar-a", "lab-bar-b", "lab-bar-c", "lab-bar-d"},
		staggerIDs: []string{"lab-card-0", "lab-card-1", "lab-card-2", "lab-card-3", "lab-card-4", "lab-card-5"},
		opacity:    map[string]*float64{},
		path: animations.MotionPath{
			Points:     []animations.Point{{X: 20, Y: 110}, {X: 120, Y: 30}, {X: 230, Y: 120}, {X: 330, Y: 40}, {X: 420, Y: 100}},
			AutoRotate: true,
		},
		draw:          animations.DrawPath{Points: []animations.Point{{X: 20, Y: 110}, {X: 120, Y: 30}, {X: 230, Y: 120}, {X: 330, Y: 40}, {X: 420, Y: 100}}},
		scrollTrigger: animations.ScrollTrigger{Start: 0, End: 400, Clamp: true},
	}
	for _, id := range append(append([]string{}, l.barIDs...), l.staggerIDs...) {
		value := 1.0
		l.opacity[id] = &value
	}
	l.timeline = animations.NewTimeline()
	l.timeline.FromTo(0, func(p animations.Props) { l.apply(0, p) }, animations.NewProps().WithX(-50), animations.NewProps().WithX(50), animations.TweenVars{
		Duration: .5, Ease: animations.CubicOut,
		Hooks: animations.SequenceHooks{
			Start:    func() { l.app.setStatus("Timeline onStart: track A") },
			Complete: func() { l.app.setStatus("Timeline onComplete: track A") },
		},
	})
	l.timeline.FromTo("<", func(p animations.Props) { l.apply(1, p) }, animations.NewProps().WithX(-60), animations.NewProps().WithX(60), animations.TweenVars{Duration: .55, Ease: animations.QuadInOut})
	l.timeline.FromTo(">-0.1", func(p animations.Props) { l.apply(2, p) }, animations.NewProps().WithX(-40), animations.NewProps().WithX(40), animations.TweenVars{Duration: .5, Ease: animations.BackOut(animations.BackOvershoot)})
	l.timeline.Label("stagger")
	l.timeline.FromTo("+=0.1", func(p animations.Props) { l.apply(3, p) }, animations.NewProps().WithX(-30), animations.NewProps().WithX(30), animations.TweenVars{Duration: .45, Ease: animations.SineInOut})
	l.timeline.Stagger("stagger", len(l.staggerIDs), func(index int, p animations.Props) { l.applyStagger(index, p) },
		animations.NewProps().WithY(16).WithOpacity(.2).WithScale(.92), animations.NewProps().WithY(0).WithOpacity(1),
		animations.TweenVars{Duration: .35, Ease: animations.BackOut(animations.BackOvershoot)},
		animations.StaggerSpec{Each: .07, From: animations.StaggerCenter})

	l.scrollTimeline = animations.NewTimeline()
	l.scrollTimeline.FromTo(0, func(p animations.Props) {
		resolved := p.Resolved()
		l.scrollX, l.scrollProgress = resolved.X, resolved.X/100
	}, animations.NewProps().WithX(0), animations.NewProps().WithX(100), animations.TweenVars{Duration: 1, Ease: animations.Linear})
	return l
}

func (l *builderLab) apply(index int, p animations.Props) {
	if index < 0 || index >= len(l.barIDs) {
		return
	}
	l.setTransform(l.barIDs[index], p)
}

func (l *builderLab) applyStagger(index int, p animations.Props) {
	if index < 0 || index >= len(l.staggerIDs) {
		return
	}
	l.setTransform(l.staggerIDs[index], p)
}

func (l *builderLab) setTransform(id string, p animations.Props) {
	w, ok := l.app.ui.Lookup(id)
	if !ok {
		return
	}
	r := p.Resolved()
	w.Transform = &fluidui.Transform{X: r.X, Y: r.Y, ScaleX: r.ScaleX, ScaleY: r.ScaleY, Rotation: r.Rotate * math.Pi / 180, OriginX: .5, OriginY: .5}
	if opacity := l.opacity[id]; opacity != nil {
		*opacity = r.Opacity
		w.Opacity = opacity
	}
}

func (l *builderLab) step(now float64) bool {
	if l.lastTime == 0 {
		l.lastTime = now
		return true
	}
	dt := now - l.lastTime
	l.lastTime = now
	if dt < 0 || dt > .1 {
		dt = .016
	}
	return l.timeline.Advance(dt)
}

func (l *builderLab) prime() {
	l.timeline.Seek(0)
	l.scrollTrigger.Seek(l.scrollTimeline, 0)
}

func (l *builderLab) play()  { l.timeline.Play(); l.app.setStatus("Timeline playing.") }
func (l *builderLab) pause() { l.timeline.Pause(); l.app.setStatus("Timeline paused.") }
func (l *builderLab) restart() {
	l.timeline.Restart()
	l.app.setStatus("Timeline restarted.")
}

func (l *builderLab) runPath(now float64) {
	l.pathTimeline = animations.NewTimeline()
	l.pathTimeline.Add(0, func(p animations.Props) { l.pathProps = p }, animations.TweenVars{
		Keyframes: l.path.Keyframes(60), Duration: 1.3, Ease: animations.QuadInOut,
	})
	l.pathTimeline.Seek(0)
	l.pathLast, l.pathActive = now, true
	l.app.setStatus("MotionPath: sampled polyline with auto-rotate.")
}

func (l *builderLab) stepPath(now float64) bool {
	if !l.pathActive || l.pathTimeline == nil {
		return false
	}
	if l.pathLast == 0 {
		l.pathLast = now
		return false
	}
	dt := now - l.pathLast
	l.pathLast = now
	if dt < 0 || dt > .1 {
		dt = .016
	}
	changed := l.pathTimeline.Advance(dt)
	if l.pathTimeline.AtEnd() {
		l.pathActive = false
	}
	return changed || !l.pathActive
}

func (l *builderLab) timelineSection() fluidui.Element {
	bars := make([]fluidui.Element, 0, len(l.barIDs))
	for i, id := range l.barIDs {
		bar := &fluidui.Widget{ID: id, Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Width: fluidui.Px(110), Height: fluidui.Px(14), NoShrink: true}}
		barColor := [4]uint32{0x38bdf8, 0x22c55e, 0xeab308, 0xec4899}[i%4]
		bar.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 7, fluidui.RGB(barColor)) }
		bars = append(bars, fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(32), Padding: fluidui.AllEdges(7), NoShrink: true}, motionViewport("lab-lane-"+fmt.Sprint(i), 18, fluidui.Element{Widget: bar})).ID("lab-track-"+fmt.Sprint(i)))
	}
	stagger := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 6, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignStart}).ID("lab-stagger")
	for i, id := range l.staggerIDs {
		card := &fluidui.Widget{ID: id, Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Width: fluidui.Px(70), Height: fluidui.Px(56), NoShrink: true}}
		cardColor := [6]uint32{0xf97316, 0x38bdf8, 0x22c55e, 0xeab308, 0xec4899, 0x6366f1}[(i+2)%6]
		card.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
			r.Fill(b, 9, fluidui.RGB(cardColor))
			r.Text(fluidui.Rect{X: b.X + 8, Y: b.Y + 6, W: b.W - 16, H: 16}, fmt.Sprintf("%02d", i+1), 10, 700, r.Theme.Background, false)
		}
		stagger = stagger.WithChildren(fluidui.Element{Widget: card})
	}
	status := fluidui.Text("position params · labels · stagger · callbacks").ID("lab-status").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	controls := row("lab-controls",
		fluidui.Button("Play").ID("lab-play").OnClick(l.play),
		fluidui.Button("Pause").ID("lab-pause").OnClick(l.pause),
		fluidui.Button("Restart").ID("lab-restart").OnClick(l.restart),
	)
	e := l.app.sectionElement("lab-timeline-panel", "Timeline and stagger", "Position parameters (<, >-0.1, +=0.1), labels, stagger from center and lifecycle callbacks.", bars[0], bars[1], bars[2], bars[3], stagger, controls, status)
	e.Widget.OnStep = func(u *fluidui.UI, _ *fluidui.Widget) bool { return l.step(u.AnimationTime) }
	return e
}

func (l *builderLab) pathCanvas() fluidui.Element {
	canvas := &fluidui.Widget{ID: "lab-path-canvas", Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Height: fluidui.Px(150), NoShrink: true}}
	canvas.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		points := make([][2]float64, 0, len(l.path.Points))
		for _, point := range l.path.Points {
			points = append(points, [2]float64{b.X + point.X, b.Y + point.Y})
		}
		r.Stroke(points, 1, r.Theme.Border)
		p := l.pathProps.Resolved()
		if len(l.path.Points) > 0 {
			r.Fill(fluidui.Rect{X: b.X + p.X - 6, Y: b.Y + p.Y - 6, W: 12, H: 12}, 6, r.Theme.Primary)
			r.Text(fluidui.Rect{X: b.X + 8, Y: b.Y + b.H - 14, W: 180, H: 12}, "MotionPath · auto-rotate", 9, 500, r.Theme.MutedForeground, false)
		}
	}
	canvas.OnStep = func(u *fluidui.UI, _ *fluidui.Widget) bool { return l.stepPath(u.AnimationTime) }
	return fluidui.Element{Widget: canvas}
}

func (l *builderLab) drawCanvas() fluidui.Element {
	canvas := &fluidui.Widget{ID: "lab-draw-canvas", Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Height: fluidui.Px(140), NoShrink: true}}
	canvas.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		full := make([][2]float64, 0, len(l.draw.Points))
		for _, point := range l.draw.Points {
			full = append(full, [2]float64{b.X + point.X, b.Y + point.Y})
		}
		r.Stroke(full, 1, r.Theme.Border)
		segment := l.draw.Segment(l.drawProgress)
		partial := make([][2]float64, 0, len(segment))
		for _, point := range segment {
			partial = append(partial, [2]float64{b.X + point.X, b.Y + point.Y})
		}
		r.Stroke(partial, 3, r.Theme.Primary)
		r.Text(fluidui.Rect{X: b.X + 8, Y: b.Y + b.H - 14, W: 220, H: 12}, fmt.Sprintf("DrawSVG · %.0f%%", l.drawProgress*100), 9, 500, r.Theme.MutedForeground, false)
	}
	return fluidui.Element{Widget: canvas}
}

func (l *builderLab) setDraw(progress float64) {
	l.drawProgress = progress
	if label, ok := l.app.ui.Lookup("lab-draw-value"); ok {
		label.Text = fmt.Sprintf("%.0f%%", progress*100)
	}
}

func (l *builderLab) setText(progress float64) {
	l.textProgress = progress
	if label, ok := l.app.ui.Lookup("lab-typewriter"); ok {
		label.Text = animations.Typewriter("Native text reveals, one rune at a time.", progress)
	}
}

func (l *builderLab) setScroll(offset float64) {
	l.scrollOffset = offset
	l.scrollTrigger.Seek(l.scrollTimeline, offset)
	if progress, ok := l.app.ui.Lookup("lab-scroll-progress"); ok {
		progress.Value = l.scrollTrigger.Progress(offset)
	}
}

func (l *builderLab) scrollCanvas() fluidui.Element {
	canvas := &fluidui.Widget{ID: "lab-scroll-canvas", Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Height: fluidui.Px(42), NoShrink: true}}
	canvas.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y + 19, W: b.W, H: 2}, 1, r.Theme.Border)
		x := b.X + (b.W-20)*l.scrollTrigger.Progress(l.scrollOffset)
		r.Fill(fluidui.Rect{X: x, Y: b.Y + 12, W: 16, H: 16}, 8, r.Theme.Primary)
	}
	return fluidui.Element{Widget: canvas}
}

func (l *builderLab) pluginsSection() fluidui.Element {
	pathControls := row("lab-path-controls",
		fluidui.Button("Run path").ID("lab-path-run").OnClick(func() { l.runPath(l.app.ui.AnimationTime) }),
		fluidui.Text("MotionPath + auto-rotate").ID("lab-path-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
	)
	drawControls := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 2},
		fluidui.Text("DrawSVG progress").ID("lab-draw-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		fluidui.Slider().ID("lab-draw").Position(0).Step(.01).OnChange(l.setDraw).Range(0, 1),
	).ID("lab-draw-controls")
	textControls := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 2},
		fluidui.Text("TextPlugin (typewriter)").ID("lab-text-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		fluidui.Slider().ID("lab-type-progress").Position(0).Step(.01).OnChange(l.setText).Range(0, 1),
	).ID("lab-text-controls")
	typewriter := fluidui.NewText("", fluidui.TextProps{Truncate: true}).ID("lab-typewriter")
	scrollControls := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 2},
		fluidui.Text("ScrollTrigger scrub (0–400)").ID("lab-scroll-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		fluidui.Slider().ID("lab-scroll").Position(0).Step(1).OnChange(l.setScroll).Range(0, 400),
	).ID("lab-scroll-controls")
	scrollProgress := fluidui.NewProgress(0).ID("lab-scroll-progress")
	return l.app.sectionElement("lab-plugins-panel", "Timeline plugins", "MotionPath, DrawSVG, TextPlugin, SplitText (see text section), ScrollTrigger scrubbing and Flip/Draggable via the native APIs.",
		pathControls, l.pathCanvas(),
		drawControls, l.drawCanvas(),
		textControls, typewriter,
		scrollControls, scrollProgress, l.scrollCanvas(),
	)
}
