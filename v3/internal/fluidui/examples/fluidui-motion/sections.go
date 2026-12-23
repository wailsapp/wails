package main

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

func (a *app) easingSection() fluidui.Element {
	canvas := &fluidui.Widget{ID: "easing-canvas", Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Height: fluidui.Px(300), NoShrink: true}}
	canvas.Paint = a.paintEasings
	canvas.OnStep = func(u *fluidui.UI, _ *fluidui.Widget) bool { return !u.ReducedMotion }
	return a.sectionElement("easing-panel", "Easing", "CSS cubic-bezier, steps, power, back, elastic and bounce. The loop ping-pongs so the curves are readable.", fluidui.Element{Widget: canvas})
}

func (a *app) keyframesSection() fluidui.Element {
	makeCard := func(index int, title, copy string, frames []animations.Keyframe) fluidui.Element {
		id := fmt.Sprintf("keyframe-%d", index)
		a.keyframes = append(a.keyframes, id)
		return fluidui.NewCard(fluidui.CardProps{Title: title, Description: copy},
			fluidui.Text("multi-stop · repeat ∞").ID(id+"::copy").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		).ID(id).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, Basis: fluidui.Px(150), MinWidth: fluidui.Px(125), Height: fluidui.Px(130)}).
			WithMotion(&fluidui.MotionSpec{
				Keyframes: frames,
				Transition: animations.Transition{
					Type: animations.TweenType, Duration: 1.4, Easing: animations.EaseInOut,
					Repeat: -1,
				},
			})
	}
	cards := row("keyframe-cards",
		makeCard(0, "X", "keyframes", []animations.Keyframe{
			{At: 0, Props: animations.NewProps().WithX(-36)},
			{At: .5, Props: animations.NewProps().WithX(36)},
			{At: 1, Props: animations.NewProps().WithX(-36)},
		}),
		makeCard(1, "Y", "keyframes", []animations.Keyframe{
			{At: 0, Props: animations.NewProps().WithY(0)},
			{At: .5, Props: animations.NewProps().WithY(-22)},
			{At: 1, Props: animations.NewProps().WithY(0)},
		}),
		makeCard(2, "Scale", "keyframes", []animations.Keyframe{
			{At: 0, Props: animations.NewProps().WithScale(1)},
			{At: .5, Props: animations.NewProps().WithScale(1.08).WithRotate(6)},
			{At: 1, Props: animations.NewProps().WithScale(1)},
		}),
	)
	return a.sectionElement("keyframes-panel", "Keyframes and repeat", "Multi-stop values, infinite loops, interrupted gestures and rotated transforms share one runner.", cards)
}

func (a *app) variantsSection() fluidui.Element {
	for i := 1; i <= 6; i++ {
		id := fmt.Sprintf("variant-%d", i)
		a.variants = append(a.variants, id)
	}
	cards := make([]fluidui.Element, 0, len(a.variants))
	for i, id := range a.variants {
		cards = append(cards, fluidui.NewCard(fluidui.CardProps{Title: fmt.Sprintf("%02d", i+1), Description: "variant"}, fluidui.Text("hidden → shown").ID(id+"::copy").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})).ID(id).
			WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, Basis: fluidui.Px(90), MinWidth: fluidui.Px(76), Height: fluidui.Px(100)}).
			WithMotion(&fluidui.MotionSpec{
				Variants: animations.Variants{
					"hidden": animations.NewProps().WithOpacity(.12).WithY(14).WithScale(.94),
					"shown":  animations.NewProps().WithOpacity(1),
				},
				InitialVariant: "shown",
				AnimateVariant: "shown",
				Transition:     animations.TweenTransition(.24, animations.EaseOut),
			}))
	}
	stagger := func(variant string, direction int) func() {
		return func() {
			ids := append([]string{}, a.variants...)
			if err := a.ui.StaggerMotionVariants(ids, variant, animations.Orchestration{DelayChildren: .04, StaggerChildren: .055, StaggerDirection: direction}); err != nil {
				a.setStatus(err.Error())
				return
			}
			a.setStatus("Variant " + variant + " scheduled through animations.Orchestration.")
		}
	}
	controls := row("variant-controls",
		fluidui.Button("Show").ID("variants-show").OnClick(stagger("shown", 1)),
		fluidui.Button("Hide").ID("variants-hide").OnClick(stagger("hidden", 1)),
		fluidui.Button("Reverse show").ID("variants-reverse").OnClick(stagger("shown", -1)),
	)
	layout := fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignStretch}, cards...).ID("variant-cards")
	return a.sectionElement("variants-panel", "Variants and orchestration", "Named states with delayChildren, staggerChildren and reverse direction through one retained widget tree.", controls, layout)
}

func (a *app) gesturesSection() fluidui.Element {
	press := fluidui.Button("Hover, focus and press").ID("gesture-button").OnClick(func() {
		a.setStatus("The gesture button accepted the click.")
	}).WithMotion(&fluidui.MotionSpec{
		Animate:    animations.NewProps().WithScale(1),
		WhileHover: animations.NewProps().WithScale(1.05),
		WhileTap:   animations.NewProps().WithScale(.94),
		WhileFocus: animations.NewProps().WithY(-1),
		Transition: animations.TweenTransition(.12, animations.EaseOut),
	})
	dragCopy := fluidui.NewText("Drag me. Release springs back to the declarative target.", fluidui.TextProps{Truncate: true}).ID("drag-copy")
	drag := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Height: fluidui.Px(92), Padding: fluidui.AllEdges(14)}).ID("drag-card")
	drag.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 12, r.Theme.Accent)
		r.Border(b, 12, 1, r.Theme.Border)
	}
	drag = drag.WithChildren(dragCopy)
	drag.Widget.Motion = &fluidui.MotionSpec{
		Animate:    animations.NewProps(),
		WhileHover: animations.NewProps().WithScale(1.01),
		WhileDrag:  animations.NewProps().WithScale(1.05).WithOpacity(.9),
		Transition: animations.TweenTransition(.14, animations.EaseOut),
		Drag: &fluidui.DragMotion{
			Elastic: .3, SnapBack: true, Momentum: true,
			Constraints: &fluidui.DragConstraints{Left: -90, Right: 90, Top: -40, Bottom: 40},
			Transition:  animations.SpringTransition(animations.SpringGentle()),
		},
	}
	return a.sectionElement("gestures-panel", "Gestures and drag", "Hover, tap, focus and pointer drag all overlay the same declarative target; release retargets from the displayed value.", row("gesture-row", press), drag)
}

func (a *app) textSection() fluidui.Element {
	makeText := func(id string, split animations.SplitMode, stagger float64, element fluidui.Element) fluidui.Element {
		a.texts = append(a.texts, id)
		return element.WithMotion(&fluidui.MotionSpec{
			Animate: animations.NewProps(),
			Text: &fluidui.TextMotion{
				Split:      split,
				From:       animations.NewProps().WithOpacity(0).WithY(10).WithRotate(-2),
				To:         animations.NewProps(),
				Transition: animations.TweenTransition(.42, animations.EaseOut),
				Stagger:    stagger,
			},
		})
	}
	chars := makeText("text-chars", animations.SplitGraphemes, .02, fluidui.NewText("Everything moves.", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("text-chars"))
	words := makeText("text-words", animations.SplitWords, .09, fluidui.NewText("Words stagger independently.", fluidui.TextProps{Truncate: true}).ID("text-words"))
	lines := makeText("text-lines", animations.SplitLines, .16, fluidui.NewText("Lines\nstack too.", fluidui.TextProps{Truncate: true}).ID("text-lines").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(38), NoShrink: true}))
	replay := func(id string) func() {
		return func() {
			if err := a.ui.ReplayMotion(id); err != nil {
				a.setStatus(err.Error())
			}
		}
	}
	controls := row("text-controls",
		fluidui.Button("Replay chars").ID("text-replay-chars").OnClick(replay("text-chars")),
		fluidui.Button("Replay words").ID("text-replay-words").OnClick(replay("text-words")),
		fluidui.Button("Replay lines").ID("text-replay-lines").OnClick(replay("text-lines")),
	)
	return a.sectionElement("text-panel", "Per-glyph text", "Grapheme, word and line splits with per-unit transform, opacity and stagger.", chars, words, lines, controls)
}

func (a *app) wipesSection() fluidui.Element {
	makeWipe := func(index int, title string, shape animations.WipeShape, angle float64) fluidui.Element {
		id := fmt.Sprintf("wipe-%d", index)
		a.wipes = append(a.wipes, id)
		return fluidui.NewCard(fluidui.CardProps{Title: title, Description: "shared mask"}, fluidui.NewText("A composition mask, not a second render target.", fluidui.TextProps{Truncate: true}).ID(id+"::copy")).ID(id).
			WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, Basis: fluidui.Px(160), MinWidth: fluidui.Px(130), Height: fluidui.Px(150)}).
			WithMotion(&fluidui.MotionSpec{
				Initial:    animations.NewProps().WithWipe(animations.Wipe{Shape: shape, Angle: angle, Progress: 0, Softness: .03}),
				Animate:    animations.NewProps().WithWipe(animations.Wipe{Shape: shape, Angle: angle, Progress: 1, Softness: .03}),
				Transition: animations.TweenTransition(.5, animations.EaseInOut),
			})
	}
	cards := row("wipe-cards",
		makeWipe(0, "Rect", animations.WipeRect, 0),
		makeWipe(1, "Circle", animations.WipeCircle, 0),
		makeWipe(2, "Clock", animations.WipeClock, -90),
	)
	replay := row("wipe-replay",
		fluidui.Button("Replay rect").ID("wipe-replay-0").OnClick(func() { _ = a.ui.ReplayMotion("wipe-0") }),
		fluidui.Button("Replay circle").ID("wipe-replay-1").OnClick(func() { _ = a.ui.ReplayMotion("wipe-1") }),
		fluidui.Button("Replay clock").ID("wipe-replay-2").OnClick(func() { _ = a.ui.ReplayMotion("wipe-2") }),
	)
	return a.sectionElement("wipes-panel", "Wipes", "Rectangular, circular and clock reveals use the shared GPU composition shader.", cards, replay)
}

func (a *app) filtersSection() fluidui.Element {
	makeFilter := func(index int, title, description string, from, to animations.Props) fluidui.Element {
		swatch := &fluidui.Widget{ID: fmt.Sprintf("filter-swatch-%d", index), Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Height: fluidui.Px(56)}}
		swatch.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { paintFilterSwatch(r, b) }
		return fluidui.NewCard(fluidui.CardProps{Title: title, Description: description}, fluidui.Element{Widget: swatch}).ID(fmt.Sprintf("filter-%d", index)).
			WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, Basis: fluidui.Px(160), MinWidth: fluidui.Px(130), Height: fluidui.Px(150)}).
			WithMotion(&fluidui.MotionSpec{
				Initial: from,
				Animate: to,
				Transition: animations.Transition{
					Type: animations.TweenType, Duration: 1.7, Easing: animations.EaseInOut,
					Repeat: -1, RepeatType: animations.RepeatReverse,
				},
			})
	}
	colorText := fluidui.NewText("Foreground colour animates through Renderer.WithTextTint.", fluidui.TextProps{Truncate: true}).ID("filter-color-text")
	colorText.Widget.Motion = &fluidui.MotionSpec{
		Initial: animations.NewProps().WithColor(animations.RGB(56, 189, 248)),
		Animate: animations.NewProps().WithColor(animations.RGB(236, 72, 153)),
		Transition: animations.Transition{
			Type: animations.TweenType, Duration: 1.5, Easing: animations.EaseInOut,
			Repeat: -1, RepeatType: animations.RepeatReverse,
		},
	}
	cards := row("filter-cards",
		makeFilter(0, "Blur", "composition blur", animations.NewProps().WithBlur(3), animations.NewProps().WithBlur(10)),
		makeFilter(1, "Saturation", "greyscale mix", animations.NewProps().WithSaturation(.85), animations.NewProps().WithSaturation(0)),
		makeFilter(2, "Sepia + contrast", "colour matrix", animations.NewProps().WithSepia(.15).WithContrast(1.05), animations.NewProps().WithSepia(1).WithContrast(1.4)),
	)
	return a.sectionElement("filters-panel", "Compositor filters and colour", "Blur, brightness, saturation, contrast, grayscale and sepia animate on the group; foreground color animates per text draw.", colorText, cards)
}

func (a *app) inViewSection() fluidui.Element {
	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(8)}).ID("inview-content")
	for i := 0; i < 8; i++ {
		id := fmt.Sprintf("inview-card-%d", i)
		a.inview = append(a.inview, id)
		content = content.WithChildren(fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(64), Padding: fluidui.AllEdges(10), NoShrink: true},
			fluidui.NewText(fmt.Sprintf("Card %02d — scrolling into view animates this card.", i+1), fluidui.TextProps{Truncate: true}).ID(id+"::copy"),
		).ID(id).WithMotion(&fluidui.MotionSpec{
			Initial:         animations.NewProps().WithOpacity(.22).WithY(16),
			Animate:         animations.NewProps().WithOpacity(.22).WithY(16),
			WhileInView:     animations.NewProps().WithOpacity(1),
			InViewThreshold: .2,
			Transition:      animations.TweenTransition(.28, animations.EaseOut),
		}))
	}
	progress := fluidui.NewProgress(0).ID("inview-progress")
	status := fluidui.Text("Scroll the list. In view: 0 / 8").ID("inview-status").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	scroll := fluidui.NewScrollArea(fluidui.ScrollAreaProps{OnScroll: func(offset fluidui.ScrollOffset) {
		a.inviewScrolled(offset)
	}}, content).ID("inview-scroll").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(236), NoShrink: true})
	scroll.Widget.OnStep = func(_ *fluidui.UI, w *fluidui.Widget) bool {
		return a.inviewScrolled(fluidui.ScrollOffset{Y: w.ScrollY})
	}
	return a.sectionElement("inview-panel", "Scroll and in-view", "WhileInView retargets from scroll visibility; animations.ScrollProgress maps the offset without a browser observer.", scroll, progress, status)
}

func (a *app) inviewScrolled(offset fluidui.ScrollOffset) bool {
	max := 8*64 + 7*8 + 16 - 236
	p := animations.ScrollLink{Start: 0, End: float64(max), From: 0, To: 1, Clamp: true}.Value(offset.Y)
	count := 0
	for _, id := range a.inview {
		if a.ui.InView(id) {
			count++
		}
	}
	if p == a.inviewPct && count == a.inviewN {
		return false
	}
	a.inviewPct, a.inviewN = p, count
	if progress, ok := a.ui.Lookup("inview-progress"); ok {
		progress.Value = p
	}
	v := a.scrollV.Sample(offset.Y, a.ui.AnimationTime, .25)
	if status, ok := a.ui.Lookup("inview-status"); ok {
		status.Text = fmt.Sprintf("Scroll %.0f%% · in view %d / %d · %.0f px/s", p*100, count, len(a.inview), v)
	}
	return true
}

func (a *app) apiSection() fluidui.Element {
	lines := []string{
		"Timing: CubicBezier, Steps, Power, Back, Elastic, Bounce, Spring presets",
		"Values: Props, WithTranslate/Scale/Rotate/Skew/Origin/Opacity, filters, Color, Wipe",
		"Motion: Tween, From, To, KeyframeAnimation, Runner retarget/velocity",
		"Observable: Value, OnChange, Derive, SpringValue",
		"Animate.css: fluidui.AnimationPreset, AnimationPresetWith, 97 presets, categories",
		"Timeline builder: Timeline positions/callbacks, Stagger, ScrollTrigger, MotionPath, DrawPath, Text",
		"Choreography: Timeline labels/seek/rate, Stagger, Variants, Orchestration",
		"Native: MotionSpec, TextMotion, DragMotion, WhileHover/Tap/Focus/InView/Drag",
		"Presence: RemoveAnimated, ReplayMotion, SetMotionVariant, StaggerMotionVariants",
		"Renderer: Composition Wipe/Filter, TextEffect, AddChildTree, InView",
		"Utility: Split, ScrollLink/Progress/Velocity, Flip/FlipView",
	}
	children := make([]fluidui.Element, 0, len(lines))
	for i, line := range lines {
		children = append(children, fluidui.Text("· "+line).ID(fmt.Sprintf("api-line-%d", i)).FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
	}
	return a.sectionElement("api-panel", "API map", "The package-level surface used by this demo.", fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5}, children...).ID("api-list"))
}
