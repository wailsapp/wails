package main

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

type valueLab struct {
	app      *app
	source   *animations.Value
	derived  *animations.Derived
	smooth   *animations.SpringValue
	canvasID string
	statusID string
}

func newValueLab(a *app) *valueLab {
	source := animations.NewValue(25)
	return &valueLab{
		app: a, source: source,
		derived:  source.Derive(func(v float64) float64 { return 100 - v }),
		smooth:   animations.NewSpringValue(25, animations.SpringGentle()),
		canvasID: "value-canvas", statusID: "value-status",
	}
}

func (l *valueLab) step(now float64) bool {
	if !l.smooth.Step(now) {
		return false
	}
	l.sync()
	return true
}

func (l *valueLab) sync() {
	if status, ok := l.app.ui.Lookup(l.statusID); ok {
		status.Text = fmt.Sprintf("source %.1f · derived %.1f · spring %.1f", l.source.Get(), l.derived.Get(), l.smooth.Value().Get())
	}
}

func (l *valueLab) set(v float64) {
	l.source.Set(v)
	l.smooth.Set(v, l.app.ui.AnimationTime)
	l.sync()
}

func (l *valueLab) replay() {
	l.set(80)
	l.app.setStatus("Motion values retargeted: source 80, derived 20, spring follows.")
}

func (l *valueLab) paint(r *fluidui.Renderer, b fluidui.Rect) {
	if b.W < 180 || b.H < 80 {
		return
	}
	values := []struct {
		label string
		value float64
	}{
		{"source", l.source.Get()},
		{"derived", l.derived.Get()},
		{"spring", l.smooth.Value().Get()},
	}
	barWidth := (b.W - 24) / float64(len(values))
	for i, v := range values {
		x := b.X + 12 + float64(i)*barWidth
		track := fluidui.Rect{X: x + barWidth*.18, Y: b.Y + 16, W: barWidth * .64, H: b.H - 44}
		r.Fill(track, 5, r.Theme.Muted)
		fill := v.value / 100
		height := (track.H - 2) * fill
		r.Fill(fluidui.Rect{X: track.X, Y: track.Y + track.H - height, W: track.W, H: height}, 5, r.Theme.Primary)
		r.Text(fluidui.Rect{X: x, Y: b.Y + b.H - 26, W: barWidth, H: 14}, v.label, 10, 500, r.Theme.MutedForeground, true)
		r.Text(fluidui.Rect{X: x, Y: b.Y + b.H - 12, W: barWidth, H: 14}, fmt.Sprintf("%.1f", v.value), 10, 600, r.Theme.Foreground, true)
	}
}

func (l *valueLab) section() fluidui.Element {
	canvas := &fluidui.Widget{ID: l.canvasID, Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Height: fluidui.Px(150), NoShrink: true}}
	canvas.Paint = l.paint
	canvas.OnStep = func(u *fluidui.UI, _ *fluidui.Widget) bool { return l.step(u.AnimationTime) }
	slider := fluidui.Slider().ID("value-source").Position(25).Step(1).OnChange(l.set).Range(0, 100)
	status := fluidui.NewText("source 25.0 · derived 75.0 · spring 25.0", fluidui.TextProps{Truncate: true}).ID(l.statusID)
	controls := row("value-controls", fluidui.Text("source").ID("value-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), slider)
	return l.app.sectionElement("values-panel", "Motion values", "animations.Value, OnChange, Derive and SpringValue keep custom painting live without a per-frame tree mutation.", fluidui.Element{Widget: canvas}, controls, status)
}
