---
title: "Text motion, particles and glass"
description: "Per-letter text motion, wipes, filters, GPU particle fields and liquid glass in FluidUI"
slug: "experimental/fluidui/motion/text-and-effects"
sourcePath: "experimental/fluidui/motion/text-and-effects.md"
---

These run on the GPU. `wails3 shot` draws with reduced motion, so animated text shows as ordinary text, and glass is still drawn. Glass is an opaque surface when `GlassOptions.ReducedTransparency` is set, or where the renderer cannot draw a backdrop.

## Text

`TextMotion` moves the letters of a widget's own text one at a time, or its words or lines. The GPU moves the cached glyphs, so it stays sharp, joined emoji and combining marks stay together, and it costs no more than ordinary text:

<!-- compile: text -->
```go
func text() fluidui.Element {
	return fluidui.Text("Motion, natively.").FontSize(40).Weight(700).WithMotion(&fluidui.MotionSpec{
		Animate: animations.NewProps(),
		Text: &fluidui.TextMotion{
			Split:      animations.SplitGraphemes,
			From:       animations.NewProps().WithOpacity(0).WithY(30).WithRotate(-8),
			To:         animations.NewProps(),
			Transition: animations.TweenTransition(.5, animations.EaseOut),
			Stagger:    .04,
		},
	})
}
```

@image{src="/assets/guides/motion/text.gif" alt="Text entering a letter at a time" expand}

`animations.SplitWords` and `animations.SplitLines` move larger pieces, `Reverse` starts from the end, and `UI.ReplayMotion` plays it again.

## Wipes and filters

A `MotionSpec` can reveal an element through a wipe, and animate blur, brightness, saturation, contrast, greyscale and sepia. These apply to the widget and all its children:

<!-- compile: wipe -->
```go
func wipe() fluidui.Element {
	reveal := func(progress float64) animations.Props {
		return animations.NewProps().WithWipe(animations.Wipe{Shape: animations.WipeCircle, OriginX: .5, OriginY: .5, Progress: progress})
	}
	return fluidui.FlexRow(
		tile("wiped", "Wipe").WithMotion(&fluidui.MotionSpec{
			Initial: reveal(0), Animate: reveal(1),
			Transition: animations.TweenTransition(.7, animations.EaseInOut),
		}),
		tile("filtered", "Filter").WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithBlur(10).WithSaturation(0),
			Animate:    animations.NewProps().WithBlur(0).WithSaturation(1),
			Transition: animations.TweenTransition(.9, animations.EaseOut),
		}),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/wipe.gif" alt="A circular wipe and a filter animating" expand}

`WipeRect` moves a straight edge along `Angle`, `WipeCircle` grows from an origin, and `WipeClock` sweeps round.

## Particles

`Renderer.MotionField` draws a field of particles: `helix`, `orbit`, `wave`, or `wails`, the logo as a flag in the wind. Paint it in a custom element, and use `OnFrame` to keep the clock, which stops with reduced motion and while the element is hidden:

<!-- compile: particles -->
```go
func particles() fluidui.Element {
	var now float64
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.MotionField(b, fluidui.MotionField{Shape: "helix", Count: 1800, Time: now, Trails: true, Grid: true})
	}).WithHeight(fluidui.Px(320)).OnFrame(func(seconds float64) bool {
		now = seconds
		return true
	})
}
```

@image{src="/assets/guides/motion/particles.gif" alt="A helix of particles turning, with trails" expand}

`Time` loops every 20 seconds. `Spread` and `Twist` shape the field, `Rotation` and `Tilt` move the camera, and `Count` is up to 4,096, or 16,384 for `wails`.

## Liquid glass

`WithGlass` turns any container into a pane that refracts what is painted behind it. Children stay crisp on top:

<!-- compile: glass -->
```go
func glass() fluidui.Element {
	var now float64
	return fluidui.FlexRow(
		fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.MotionField(b, fluidui.MotionField{Shape: "wave", Count: 1200, Time: now, Grid: true})
		}).WithFlex(fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Top: fluidui.Px(0), Right: fluidui.Px(0), Bottom: fluidui.Px(0)}).
			OnFrame(func(seconds float64) bool {
				now = seconds
				return true
			}),
		fluidui.FlexColumn(fluidui.Text("Liquid glass").FontSize(20).Weight(700)).
			Width(fluidui.Px(260)).Height(fluidui.Px(120)).Padding(18).WithGlass(fluidui.GlassOptions{Radius: 22}),
	).Height(fluidui.Px(320)).Padding(32)
}
```

@image{src="/assets/guides/motion/glass.webp" alt="A pane of glass over a moving field" expand}

`fluidui.GlassClear` is the clearer variant, and `Thickness`, `BevelRadius`, `Saturation` and `Tint` change the material. `ReducedTransparency` paints an opaque surface, and so does a renderer with no backdrop support.

Next: [Motion in views](/experimental/fluidui/motion/views/).
