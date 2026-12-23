package main

import (
	"fmt"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

type timelineLab struct {
	app       *app
	timeline  *animations.Sequence
	barIDs    []string
	opacities []float64
	lastTime  float64
	dirty     bool
}

func newTimelineLab(a *app) *timelineLab {
	l := &timelineLab{
		app:       a,
		timeline:  animations.NewSequence(),
		barIDs:    []string{"timeline-bar-a", "timeline-bar-b", "timeline-bar-c"},
		opacities: []float64{1, 1, 1},
	}
	l.timeline.Label("second", .35)
	l.timeline.Label("third", .7)
	l.timeline.Add(0, animations.Tween(animations.NewProps().WithX(-50), animations.NewProps().WithX(50), animations.TweenTransition(.8, animations.EaseInOut)), func(p animations.Props) {
		l.setBar(0, p)
	})
	l.timeline.AddAt("second", animations.Tween(animations.NewProps().WithX(-70), animations.NewProps().WithX(70), animations.TweenTransition(1, animations.EaseOut)), func(p animations.Props) {
		l.setBar(1, p)
	})
	l.timeline.AddAt("third", animations.Tween(animations.NewProps().WithX(-40).WithOpacity(.25), animations.NewProps().WithX(40).WithOpacity(1), animations.TweenTransition(.9, animations.EaseInOut)), func(p animations.Props) {
		l.setBar(2, p)
	})
	return l
}

func timelineBar(id string) fluidui.Element {
	w := &fluidui.Widget{ID: id, Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Width: fluidui.Px(150), Height: fluidui.Px(16), NoShrink: true}}
	w.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 8, r.Theme.Primary)
	}
	return fluidui.Element{Widget: w}
}

func (l *timelineLab) setBar(index int, p animations.Props) {
	if index < 0 || index >= len(l.barIDs) {
		return
	}
	w, ok := l.app.ui.Lookup(l.barIDs[index])
	if !ok {
		return
	}
	resolved := p.Resolved()
	w.Transform = &fluidui.Transform{X: resolved.X, Y: resolved.Y, ScaleX: resolved.ScaleX, ScaleY: resolved.ScaleY, Rotation: resolved.Rotate * math.Pi / 180, OriginX: .5, OriginY: .5}
	l.opacities[index] = resolved.Opacity
	w.Opacity = &l.opacities[index]
}

func (l *timelineLab) step(now float64) bool {
	if l.lastTime == 0 {
		l.lastTime = now
		return true
	}
	dt := now - l.lastTime
	l.lastTime = now
	if dt < 0 || dt > .1 {
		dt = .016
	}
	if !l.timeline.Playing() {
		if l.dirty {
			l.dirty = false
			l.sync()
			return true
		}
		return false
	}
	changed := l.timeline.Advance(dt)
	l.sync()
	return changed || l.dirty
}

func (l *timelineLab) sync() {
	if progress, ok := l.app.ui.Lookup("timeline-progress"); ok {
		progress.Value = l.timeline.Now()
	}
	if status, ok := l.app.ui.Lookup("timeline-status"); ok {
		status.Text = fmt.Sprintf("playhead %.2f / %.2f s · rate %.1f", l.timeline.Now(), l.timeline.Duration(), l.timeline.Rate())
	}
}

func (l *timelineLab) play() {
	l.timeline.Play()
	l.dirty = true
	l.app.setStatus("Timeline playing.")
}

func (l *timelineLab) pause() {
	l.timeline.Pause()
	l.dirty = false
	l.sync()
	l.app.setStatus("Timeline paused.")
}

func (l *timelineLab) reverse() {
	if l.timeline.Now() <= 0 {
		l.timeline.Seek(l.timeline.Duration())
	}
	l.timeline.SetRate(-1)
	l.timeline.Play()
	l.dirty = true
	l.app.setStatus("Timeline reversed.")
}

func (l *timelineLab) restart() {
	l.timeline.Restart()
	l.dirty = true
	l.app.setStatus("Timeline restarted.")
}

func (l *timelineLab) seek(seconds float64) {
	l.timeline.Seek(seconds)
	l.dirty = true
	l.sync()
}

func (l *timelineLab) section() fluidui.Element {
	bars := []fluidui.Element{
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 2, Padding: fluidui.AllEdges(6), Height: fluidui.Px(50), NoShrink: true}, fluidui.Text("track A · at 0").ID("timeline-caption-a").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), motionViewport("timeline-lane-a", 16, timelineBar(l.barIDs[0]))).ID("timeline-track-a"),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 2, Padding: fluidui.AllEdges(6), Height: fluidui.Px(50), NoShrink: true}, fluidui.Text("track B · at label second").ID("timeline-caption-b").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), motionViewport("timeline-lane-b", 16, timelineBar(l.barIDs[1]))).ID("timeline-track-b"),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 2, Padding: fluidui.AllEdges(6), Height: fluidui.Px(50), NoShrink: true}, fluidui.Text("track C · at label third").ID("timeline-caption-c").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), motionViewport("timeline-lane-c", 16, timelineBar(l.barIDs[2]))).ID("timeline-track-c"),
	}
	controls := row("timeline-controls",
		fluidui.Button("Play").ID("timeline-play").OnClick(l.play),
		fluidui.Button("Pause").ID("timeline-pause").OnClick(l.pause),
		fluidui.Button("Reverse").ID("timeline-reverse").OnClick(l.reverse),
		fluidui.Button("Restart").ID("timeline-restart").OnClick(l.restart),
	)
	progress := fluidui.Slider().ID("timeline-progress").Position(0).Step(.01).OnChange(func(v float64) { l.seek(v) }).Range(0, l.timeline.Duration())
	status := fluidui.NewText("playhead 0.00 / 0.00 s", fluidui.TextProps{Truncate: true}).ID("timeline-status")
	e := l.app.sectionElement("timeline-panel", "Timeline transport", "Tracks, labels, play/pause, reverse, restart and scrubbing with one animations.Sequence playhead.", bars[0], bars[1], bars[2], controls, progress, status)
	e.Widget.OnStep = func(u *fluidui.UI, _ *fluidui.Widget) bool { return l.step(u.AnimationTime) }
	return e
}
