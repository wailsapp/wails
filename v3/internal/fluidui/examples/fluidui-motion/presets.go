package main

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func (a *app) presetPreview() *fluidui.Widget {
	w, _ := a.ui.Lookup("css-preview")
	return w
}

func (a *app) playCSS(name string) {
	preview := a.presetPreview()
	if preview == nil {
		return
	}
	spec, ok := fluidui.AnimationPreset(name)
	if !ok {
		return
	}
	preview.Motion = spec
	_ = a.ui.ReplayMotion(preview.ID)
	a.setStatus("Animate.css: " + name)
}

func (a *app) stepAnimationPreset(now float64) bool {
	if !a.cssPlaying {
		return false
	}
	if now < a.cssNext {
		return false
	}
	if len(a.cssQueue) == 0 {
		a.cssPlaying = false
		a.setStatus("Animate.css: all 97 presets played.")
		return true
	}
	name := a.cssQueue[0]
	a.cssQueue = a.cssQueue[1:]
	a.playCSS(name)
	a.cssNext = now + .42
	return true
}

func (a *app) presetSection() fluidui.Element {
	names := fluidui.AnimationPresetNames()
	grid := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Wrap: fluidui.Wrap, Gap: 6, Padding: fluidui.AllEdges(6), AlignItems: fluidui.AlignStart}).ID("css-grid")
	for _, name := range names {
		name := name
		button := fluidui.Button(name).ID("css-" + name).OnClick(func() {
			a.cssPlaying = false
			a.playCSS(name)
		}).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(112), Height: fluidui.Px(28), NoShrink: true})
		button.Widget.Tooltip = name
		grid = grid.WithChildren(button)
	}
	preview := &fluidui.Widget{ID: "css-preview", Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(100), NoShrink: true}}
	preview.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 12, r.Theme.Accent)
		r.Border(b, 12, 1, r.Theme.Border)
		r.Text(fluidui.Rect{X: b.X + 18, Y: b.Y + 18, W: b.W - 36, H: 22}, "Animate.css preview", 15, 700, r.Theme.Foreground, false)
		r.Text(fluidui.Rect{X: b.X + 18, Y: b.Y + 44, W: b.W - 36, H: 16}, "Pick a preset below or play all 97.", 11, 500, r.Theme.MutedForeground, false)
	}
	preview.OnStep = func(u *fluidui.UI, _ *fluidui.Widget) bool { return a.stepAnimationPreset(u.AnimationTime) }
	if spec, ok := fluidui.AnimationPreset("fadeInUp"); ok {
		preview.Motion = spec
	}
	controls := row("css-controls",
		fluidui.Button("Play all 97").ID("css-play-all").OnClick(func() {
			a.cssQueue = append([]string{}, names...)
			a.cssNext = a.ui.AnimationTime
			a.cssPlaying = true
			a.setStatus("Animate.css: playing every preset in order.")
		}),
		fluidui.Button("Reset preview").ID("css-reset").OnClick(func() {
			a.cssPlaying = false
			a.playCSS("fadeIn")
		}),
		fluidui.Text(fmt.Sprintf("%d presets · Animate.css 4.1.1", len(names))).ID("css-count").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
	)
	scroll := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, grid).ID("css-scroll").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(286), NoShrink: true})
	// Let the preset grid wrap at the actual viewport width.
	return a.sectionElement("presets-panel", "Animate.css 4.1.1", "All 97 upstream keyframe presets, including attention seekers, entrances, exits, flips, lightspeed, rotations, specials, zoom and slide.", controls, motionViewport("css-preview-viewport", 100, fluidui.Element{Widget: preview}), scroll)
}
