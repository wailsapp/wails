---
title: "Transitions and shaders"
description: "Fade, wipe, iris, dissolve, ripple and custom GPU shaders on any FluidUI component"
slug: "experimental/fluidui/motion/transitions"
sourcePath: "experimental/fluidui/motion/transitions.md"
---

A component transition works on the pixels of a whole subtree. Unlike `MotionSpec` it keeps its place in the layout while it is hidden, so nothing around it moves, and the widgets, what is typed in them and their undo history all stay. It goes inert as it hides, so it takes no input and leaves the accessibility tree.

## Add one

Give the element a transition, and bind what shows it:

<!-- compile: transition -->
```go
func transition() fluidui.Element {
	shown := fluidui.NewProperty(true)
	return fluidui.FlexColumn(
		tile("details", "Details").WithComponentTransition(fluidui.ComponentTransitionSpec{
			Effect: fluidui.TransitionIris,
			Timing: fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut},
		}).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/iris.gif" alt="An iris closing on a tile" expand}

## Effects

| Effect | What it does | Amounts |
| --- | --- | --- |
| `TransitionFade` | Fades | |
| `TransitionSlide` | Fades and slides | `Distance` in pixels, `Angle` in degrees |
| `TransitionScale` | Fades and scales | `Scale`, the starting size |
| `TransitionBlur` | Fades and blurs | `Blur`, up to 64 pixels |
| `TransitionWipe` | A straight edge crosses it | `Angle`, `Softness` |
| `TransitionIris` | A circle closes on the centre | `Softness` |
| `TransitionDissolve` | Scatters into pixels | `Distance` (its strength, 20 if zero), `Softness` |
| `TransitionPixelate` | Blocks grow | `Distance` (its strength, 20 if zero), `Softness` |
| `TransitionRipple` | Ripples outward | `Distance` (its strength, 20 if zero), `Softness` |
| `TransitionNone` | Immediate | |
| `TransitionCustom` | Your shader | See below |

@image{src="/assets/guides/motion/effects.gif" alt="Dissolve, pixelate and ripple" expand}

Zero amounts use a sensible default. `Timing` can be a tween or a `Spring`, and an interruption reverses from the current progress.

`UI.ConfigureComponentTransition` changes the effect of a live component. `UI.SetComponentVisible` is what `BindVisible` calls, `UI.ReplayComponentTransition` plays it in again, and `UI.ClearComponentTransition` takes it away.

## Write your own shader

A custom effect is a function in Kage, the shading language of Ebitengine, which compiles to Metal, HLSL or GLSL for the platform. It runs on the GPU for each pixel:

<!-- compile: shader -->
```go
const wave = `func Transition(uv vec2, progress float, params vec4, color vec4) vec4 {
	edge := uv.x + sin(uv.y*12.0)*params.x
	return color * (1.0 - smoothstep(progress-0.08, progress+0.08, edge))
}`

func shader() fluidui.Element {
	shown := fluidui.NewProperty(true)
	return fluidui.FlexColumn(
		tile("waved", "Wave").WithComponentTransition(fluidui.ComponentTransitionSpec{
			Effect: fluidui.TransitionCustom,
			Timing: fluidui.Transition{Duration: .7, Easing: fluidui.EaseInOut},
			Shader: &fluidui.TransitionShader{Name: "Wave", Source: wave, Parameters: [4]float32{.06}},
		}).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/shader.gif" alt="A custom shader wiping a tile" expand}

`uv` runs from 0 to 1 across the component, and `progress` from 0 when hidden to 1 when shown. `color` is the component's premultiplied colour at that point, and what you return must be premultiplied too. `params` holds the four `Parameters`, which can change without compiling anything.

A shader is compiled when it is first used, which can take a moment, so the first play of a long shader can skip a few frames. Once the window is drawing, `ConfigureComponentTransition` compiles it straight away and returns a compile error without changing the live effect, so call it from a button if you would rather find out early. A shader set while the window is still opening is checked at its first frame, and a widget whose shader fails falls back to a fade. Source is limited to 64 KiB, and up to 32 compiled shaders are kept at a time.

A shader moves pixels and nothing else. Clicks land where the layout says. `wails3 shot` draws with reduced motion, so it shows the component at the end of its transition.

Shaders are only available from Go. A view file can name a built-in effect, but it has no form for a shader. See [Motion in views](/experimental/fluidui/motion/views/).

Next: [Morphing between states](/experimental/fluidui/motion/morphing/).
