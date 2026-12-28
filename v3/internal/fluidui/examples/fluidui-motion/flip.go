package main

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

type flipLab struct {
	app   *app
	a, b  [4]animations.Rect
	views [4]*animations.FlipView
	right bool
}

func newFlipLab(a *app) *flipLab {
	l := &flipLab{app: a}
	l.a = [4]animations.Rect{
		{X: 12, Y: 12, W: 70, H: 54},
		{X: 92, Y: 12, W: 70, H: 54},
		{X: 12, Y: 76, W: 70, H: 54},
		{X: 92, Y: 76, W: 70, H: 54},
	}
	l.b = [4]animations.Rect{
		{X: 12, Y: 12, W: 150, H: 34},
		{X: 12, Y: 56, W: 150, H: 34},
		{X: 12, Y: 98, W: 150, H: 34},
		{X: 12, Y: 140, W: 150, H: 34},
	}
	return l
}

func (l *flipLab) swap(now float64) {
	first, last := l.a, l.b
	if l.right {
		first, last = l.b, l.a
	}
	l.right = !l.right
	for i := range l.views {
		l.views[i] = animations.NewFlipView(now, first[i], last[i], animations.TweenTransition(.55, animations.EaseInOut))
	}
}

func (l *flipLab) step(now float64) bool {
	active := false
	for _, view := range l.views {
		if view != nil && !view.Done() {
			view.Step(now)
			active = true
		}
	}
	return active
}

func (l *flipLab) paint(r *fluidui.Renderer, b fluidui.Rect) {
	if b.W < 120 || b.H < 120 {
		return
	}
	layout := l.a
	if l.right {
		layout = l.b
	}
	for i, tile := range layout {
		rect := tile
		if view := l.views[i]; view != nil {
			p := view.Step(l.app.ui.AnimationTime).Resolved()
			rect = animations.Rect{
				X: tile.X + p.X, Y: tile.Y + p.Y,
				W: tile.W * p.ScaleX, H: tile.H * p.ScaleY,
			}
		}
		box := fluidui.Rect{X: b.X + rect.X, Y: b.Y + rect.Y, W: rect.W, H: rect.H}
		r.Fill(box, 10, r.Theme.Chart[i%len(r.Theme.Chart)])
		r.Text(fluidui.Rect{X: box.X + 10, Y: box.Y + 8, W: box.W - 20, H: 18}, fmt.Sprintf("%02d", i+1), 11, 700, r.Theme.Background, false)
	}
	r.Text(fluidui.Rect{X: b.X, Y: b.Y + b.H - 11, W: b.W, H: 12}, "FlipView · first → last", 9, 500, r.Theme.MutedForeground, false)
}

func (l *flipLab) section() fluidui.Element {
	canvas := &fluidui.Widget{ID: "flip-canvas", Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Height: fluidui.Px(220), NoShrink: true}}
	canvas.Paint = l.paint
	canvas.OnStep = func(u *fluidui.UI, _ *fluidui.Widget) bool { return l.step(u.AnimationTime) }
	button := fluidui.Button("Swap layout").ID("flip-swap").OnClick(func() {
		l.swap(l.app.ui.AnimationTime)
		l.app.setStatus("FLIP: the same widgets move to their new layout.")
	})
	return l.app.sectionElement("flip-panel", "Layout / FLIP", "animations.Flip and animations.FlipView animate the visual delta between first and last rectangles without animating layout.", fluidui.Element{Widget: canvas}, button)
}
