---
title: "Presets, entrances and exits"
description: "Named animations, entrances, exits, hover and press in FluidUI"
slug: "experimental/fluidui/motion/enter-and-exit"
sourcePath: "experimental/fluidui/motion/enter-and-exit.md"
---

These all use `MotionSpec`, which says how one element moves. It changes what is painted: layout, hit testing and accessibility stay where the layout put the widget. Each example here is a function that returns an element, which you can put in the `content` from [the setup](/experimental/fluidui/motion/#the-windows-ui).

## Presets

There are 97 named animations, the full Animate.css 4.1.1 set. Give one to an element to play as it enters:

<!-- compile: preset -->
```go
func preset() fluidui.Element {
	return tile("welcome", "Welcome").WithAnimationPreset("fadeInUp")
}
```

To change the timing, pass options:

<!-- compile: presettiming -->
```go
func presettiming() fluidui.Element {
	return tile("slow", "Slow").WithAnimationPreset("bounceIn", fluidui.AnimationPresetOptions{Duration: 1.5, Delay: .2})
}
```

To play one on something already on screen, use `UI.Animate`:

<!-- compile: animate -->
```go
func animate() fluidui.Element {
	return fluidui.FlexColumn("animate",
		tile("target", "Press the button"),
		fluidui.Button("shake", "Shake").OnClick(func() {
			if spec, ok := fluidui.AnimationPreset("rubberBand"); ok {
				screen.Animate("target", spec)
			}
		}),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/preset.gif" alt="A preset playing on a widget on screen" expand}

`fluidui.AnimationPresetNames()` lists them all, for a picker, and a name that is not a preset is an error from `AddTree`. A preset that fades something out leaves it faded out, as you would expect.

## Enter

For an entrance of your own, say what the element starts from. It animates to where the layout put it, and properties you leave out stay at rest:

<!-- compile: enter -->
```go
func enter() fluidui.Element {
	return tile("card", "Hello").WithMotion(&fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.TweenTransition(.35, animations.EaseOut),
	})
}
```

`animations.SpringTransition(animations.SpringGentle())` gives a spring in place of a tween. `UI.ReplayMotion` plays an entrance again.

A list enters one row at a time by giving each row a little more delay:

<!-- compile: stagger -->
```go
func stagger() fluidui.Element {
	rows := fluidui.FlexColumn("rows").Gap(8)
	for i, name := range []string{"One", "Two", "Three"} {
		rows = rows.WithChildren(fluidui.Text("row-"+name, name).WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithOpacity(0).WithX(-16),
			Animate:    animations.NewProps().WithOpacity(1),
			Transition: animations.TweenTransition(.3, animations.EaseOut),
			Delay:      float64(i) * .06,
		}))
	}
	return rows
}
```

## Exit

An element can only leave by its exit if something waits for it. There are two ways to do that.

`UI.RemoveAnimated` plays the exit and then removes the element. It stops accepting input at once. With `WithLayoutGroup` on the parent, what is left slides into the gap:

<!-- compile: remove -->
```go
func remove() fluidui.Element {
	chip := func(id string) fluidui.Element {
		return tile(id, id).WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithOpacity(0).WithY(24),
			Animate:    animations.NewProps().WithOpacity(1),
			Exit:       animations.NewProps().WithOpacity(0).WithScale(.6),
			Transition: animations.TweenTransition(.35, animations.EaseOut),
		})
	}
	return fluidui.FlexColumn("chips-page",
		fluidui.FlexRow("chips", chip("a"), chip("b")).Gap(8).
			WithLayoutGroup(fluidui.Transition{Duration: .25, Easing: fluidui.EaseInOut}),
		fluidui.Button("drop", "Remove").OnClick(func() { screen.RemoveAnimated("b") }),
		fluidui.Button("add", "Add").OnClick(func() { screen.AddChildTree("chips", chip("c")) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/exit.gif" alt="A chip leaving, and the others closing up" expand}

`BindVisible` does the same from a property, and keeps the element so it can come back by its entrance. Changing your mind halfway turns it round from where it is. This is usually what you want, because an action can set a property from anywhere:

<!-- compile: visible -->
```go
func visible() fluidui.Element {
	shown := fluidui.NewProperty(true)
	spec := (&fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithX(-60),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.SpringTransition(animations.SpringGentle()),
	}).ExitPreset("fadeOutDown", fluidui.AnimationPresetOptions{Duration: .4})
	return fluidui.FlexColumn("visible-page",
		tile("panel", "Now you see me").WithMotion(spec).BindVisible(shown),
		fluidui.Button("toggle", "Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/visible.gif" alt="A tile leaving by a preset and returning by a spring" expand}

`Exit` is a set of properties to animate to, and `ExitPreset` names a preset to leave by. The exit uses `Transition`, without its delay or repeat, unless you set `ExitTransition`. An element with no motion hides at once.

The element takes up no space once it has gone, so the layout changes as the exit ends. If that jump would show, put `WithLayoutGroup` on the parent, or use a [component transition](/experimental/fluidui/motion/transitions/), which keeps its place.

## Hover and press

`WhileHover`, `WhileTap`, `WhileFocus` and `WhileDrag` are laid over `Animate` while they apply, and an interruption starts from what is on screen. They work on anything, including a plain container, and hovering a control inside a card counts as hovering the card:

<!-- compile: hover -->
```go
func hover() fluidui.Element {
	return tile("press", "Hover or press").WithMotion(&fluidui.MotionSpec{
		Animate:    animations.NewProps().WithScale(1),
		WhileHover: animations.NewProps().WithScale(1.08),
		WhileTap:   animations.NewProps().WithScale(.94),
		Transition: animations.TweenTransition(.14, animations.EaseOut),
	})
}
```

`WhileInView` applies while the widget is scrolled into view, and `InViewThreshold` says how much of it counts.

## Named variants

Variants are named sets of properties. Bind one to a property, and the element animates to it from wherever it is:

<!-- compile: variants -->
```go
func variants() fluidui.Element {
	mood := fluidui.NewProperty("")
	return fluidui.FlexColumn("variants-page",
		tile("mood", "Mood").WithMotion(&fluidui.MotionSpec{
			Animate: animations.NewProps(),
			Variants: animations.Variants{
				"lifted": animations.NewProps().WithY(-8).WithScale(1.04),
				"faded":  animations.NewProps().WithOpacity(.4),
			},
			Transition: animations.TweenTransition(.25, animations.EaseOut),
		}).BindMotionVariant(mood),
		fluidui.Button("lift", "Lift").OnClick(func() { mood.Set("lifted") }),
		fluidui.Button("fade", "Fade").OnClick(func() { mood.Set("faded") }),
		fluidui.Button("reset", "Reset").OnClick(func() { mood.Set("") }),
	).Gap(8)
}
```

`UI.StaggerMotionVariants` changes several at once, one after another.

## Dragging

`Drag` follows the pointer, and `SnapBack` returns on release. The offset stays within `Constraints`, and `Elastic` lets it stretch past them:

<!-- compile: drag -->
```go
func drag() fluidui.Element {
	return tile("handle", "Drag me").WithMotion(&fluidui.MotionSpec{
		Animate:   animations.NewProps(),
		WhileDrag: animations.NewProps().WithScale(1.04),
		Drag: &fluidui.DragMotion{
			SnapBack: true, Elastic: .3,
			Constraints: &fluidui.DragConstraints{Left: -80, Right: 80, Top: -30, Bottom: 30},
			Transition:  animations.SpringTransition(animations.SpringGentle()),
		},
	})
}
```

## Timelines

To choreograph several things yourself, `animations.Timeline` places tweens at times and labels, with play, pause, seek and reverse. It works on values and calls you back, so it can drive anything. Advance it from `OnFrame`:

<!-- compile: timeline -->
```go
func timeline() fluidui.Element {
	var x float64
	line := animations.NewTimeline()
	line.FromTo(0, func(p animations.Props) { x = p.Resolved().X },
		animations.NewProps().WithX(0), animations.NewProps().WithX(200),
		animations.TweenVars{Duration: 1.5, Ease: animations.CubicOut})
	line.Play()
	last := 0.0
	return fluidui.NewCustom("runner", func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X + x, Y: b.Y, W: 40, H: 40}, 8, r.Theme.Primary)
	}).WithHeight(fluidui.Px(40)).OnFrame(func(seconds float64) bool {
		step := min(seconds-last, .05) // (it does not run while hidden, so this can be a long time)
		last = seconds
		return line.Advance(step)
	})
}
```

## Controls and layout

Controls already move. The skin's `MotionTheme`, which a window turns on, covers hover and press, the selection in tabs and switches, popups, and layout. `UI.Motion` replaces it, and `fluidui.DefaultMotion()` is a starting point. `WithLayoutGroup` animates layout changes across a subtree, and `WithPresence` times how one overlay opens and closes.

The skin changes how these look and how fast they run, not how you use them.

Next: [Transitions and shaders](/experimental/fluidui/motion/transitions/).
