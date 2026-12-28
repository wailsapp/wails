---
title: "Morphing between states"
description: "Change a FluidUI component's size, colour and shape, move controls between parents, and turn controls into other controls"
slug: "experimental/fluidui/motion/morphing"
sourcePath: "experimental/fluidui/motion/morphing.md"
---

A morph changes the component itself. Layout, radius, colours, borders, shadows and opacity all move together, what is around it follows, and it stays a live component the whole way: a field keeps its text and caret, and a button keeps working in mid-flight. An interruption starts from what is on screen.

## Morph states

Name the looks a component has, and bind which one it shows. A state says what differs from the component as you built it, so `nil` is that look:

<!-- compile: states -->
```go
func states() fluidui.Element {
	look := fluidui.NewProperty("small")
	return fluidui.FlexColumn(
		tile("morphing", "Morph me").WithMorphStates(fluidui.MorphStates{
			Initial: "small",
			Timing:  fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut},
			States: map[string]func(*fluidui.ComponentMorph){
				"small": nil,
				"large": func(m *fluidui.ComponentMorph) {
					part := m.Part("morphing")
					part.Flex.Width, part.Flex.Height = fluidui.Px(400), fluidui.Px(150)
					part.Surface.Radius = 48
					part.Surface.Shadows = fluidui.Elevation(3)
				},
			},
		}).BindMorphState(look),
		fluidui.Button("Large").ID("grow").OnClick(func() { look.Set("large") }),
		fluidui.Button("Small").ID("shrink").OnClick(func() { look.Set("small") }),
	).ID("states-page").Gap(12)
}
```

@image{src="/assets/guides/motion/morph.gif" alt="A tile morphing to a larger size, radius and colour" expand}

`Part` returns a widget's entry in the capture, for the root or for anything inside it. `Flex` is nil on a widget with no flex style, and `Surface` on one with no surface, so give a widget `WithSurface` if a state changes its colour. `UI.MorphToState` does the same from code, and `OnChange` hears each change.

## Morph once

For a change you work out at the time, capture the component, edit the copy and morph to it. The capture holds copies, so nothing moves until you ask:

<!-- compile: once -->
```go
func once() fluidui.Element {
	return fluidui.FlexColumn(
		tile("resize", "Wider"),
		fluidui.Button("Widen").ID("wider").OnClick(func() {
			target, err := screen.CaptureComponentMorph("resize")
			if err != nil {
				return
			}
			target.Part("resize").Flex.Width = fluidui.Px(360)
			screen.MorphComponent("resize", target, fluidui.Transition{Duration: .4, Easing: fluidui.EaseInOut})
		}),
	).ID("once-page").Gap(12)
}
```

`UI.ValidateComponentMorph` checks a saved capture without changing anything, for one you loaded from a file.

## Shared elements

Set a part's `Parent` to move a control to another container. It is the same control, with its value, focus, callbacks and history, and it flies above the other panels on its way. Nothing is copied, so you can type into a field as it moves. The root you capture has to contain both containers:

<!-- compile: shared -->
```go
func shared() fluidui.Element {
	panel := func(id string, children ...fluidui.Element) fluidui.Element {
		return fluidui.FlexColumn(children...).ID(id).Width(fluidui.Px(240)).Height(fluidui.Px(120)).Padding(12).Gap(8)
	}
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			panel("left", fluidui.Input().ID("traveller").Placeholder("Type, then move me")),
			panel("right", fluidui.Text("Inspector").ID("right-title").Muted()),
		).ID("shared-root").Gap(12),
		fluidui.Button("Move across").ID("move").OnClick(func() {
			target, err := screen.CaptureComponentMorph("shared-root")
			if err != nil {
				return
			}
			target.Part("traveller").Parent = "right"
			screen.MorphComponent("shared-root", target, fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut})
		}),
	).ID("shared-page").Gap(12)
}
```

@image{src="/assets/guides/motion/shared.gif" alt="A field flying from one panel to another" expand}

## Structural morphs

`MorphStructure` changes which controls exist. Give it the tree to end with, and say which controls become which. `Transfer` says what happens to their values, because only you know whether two sliders should average, or add up:

<!-- compile: structural -->
```go
func structural() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.FlexColumn(
			fluidui.Slider().ID("channel-left").Position(20).Fluid(),
			fluidui.Slider().ID("channel-right").Position(80).Fluid(),
		).ID("channels").Gap(12).Width(fluidui.Px(360)),
		fluidui.Button("Combine").ID("combine").OnClick(func() {
			link := fluidui.MorphLink{
				From: []string{"channel-left", "channel-right"}, To: []string{"master"},
				Transfer: func(from, to []fluidui.MorphValue) error {
					to[0].Value = (from[0].Value + from[1].Value) / 2
					return nil
				},
			}
			screen.MorphStructure("channels", fluidui.StructuralMorph{
				Tree:  fluidui.FlexColumn(fluidui.Slider().ID("master").Fluid()).ID("channels").Width(fluidui.Px(360)),
				Links: []fluidui.MorphLink{link},
			}, fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut})
		}),
	).ID("structural-page").Gap(12)
}
```

@image{src="/assets/guides/motion/structural.gif" alt="Two sliders combining into one" expand}

The whole change is checked before anything moves, and a failure leaves the original. `Retain` keeps a component alive through the change. Put a placeholder with its ID in the new tree. `UI.RegisterStructuralStates` and `UI.MorphStructuralState` name these as well, as `MorphStates` does for looks.

## Which do I want?

| You are changing | Use |
| --- | --- |
| How a component looks, between looks you know | `WithMorphStates` |
| How it looks, worked out at the time | `CaptureComponentMorph` and `MorphComponent` |
| Where a control is | `Part(id).Parent` |
| Which controls there are | `MorphStructure` |

With reduced motion, each of these goes straight to where it ends.

Next: [Moving between screens](/experimental/fluidui/motion/scenes/).
