---
title: "Motion"
description: "Animate a native Go interface: presets, enter and exit, transitions and shaders, morphing, text, particles and glass"
slug: "experimental/fluidui/motion"
sourcePath: "experimental/fluidui/motion/index.md"
---

FluidUI draws every widget on the GPU, so anything on screen can move: a card can enter with a named preset, a panel can morph into a larger one with its controls still working, and a component can leave through a ripple or a shader of your own. It is all Go, on the same widgets, in every skin. There is no second animation system to learn for views, and no CSS.

![A frosted glass pane over a wave of particles that turns in 3D and shifts from gold to teal; the pane blurs the wave as it passes behind](/assets/guides/motion/glass.webp)

@note{type="caution" title="Early access"}
FluidUI is a private preview in the `wailsapp/wails-gpu` repository. It is not in a Wails release, so the `wails3` you need comes from that repository.

@end

## See it first

The quickest way to see all of this is the tour, which is one `main.go` you can read and copy from:

```sh
wails3 init -n tour -t fluid-motion
cd tour
wails3 dev
```

![The motion tour](/assets/guides/motion/tour.png)

## Choose what you need

| You want | Use | Layout |
| --- | --- | --- |
| A named animation | [Presets](/experimental/fluidui/motion/enter-and-exit/#presets) | Stays still |
| To enter, leave, or respond to hover and press | [`MotionSpec`](/experimental/fluidui/motion/enter-and-exit/) | Stays still until it ends |
| A wipe, iris, dissolve, ripple or shader of your own | [Component transitions](/experimental/fluidui/motion/transitions/) | Keeps its place |
| To change size, colour and radius together | [Morph states](/experimental/fluidui/motion/morphing/) | Moves with it |
| To move a control to another parent | [Shared elements](/experimental/fluidui/motion/morphing/#shared-elements) | Moves with it |
| To turn two controls into one | [Structural morphs](/experimental/fluidui/motion/morphing/#structural-morphs) | Moves with it |
| To move between screens, with what matches flying across | [Scene transitions](/experimental/fluidui/motion/scenes/) | The new page takes its place |
| To move text a letter at a time | [Text motion](/experimental/fluidui/motion/text-and-effects/#text) | Stays still |
| Particles, glass, wipes and filters | [Effects](/experimental/fluidui/motion/text-and-effects/) | Stays still |
| Any of it without writing Go | [Motion in views](/experimental/fluidui/motion/views/) | |

The difference in the last column matters. Most motion changes what is painted, not where things are: a widget animating in is already at its place in the layout, and it accepts clicks there. A morph changes the layout itself, and the widgets around it follow.

## The window's UI

Declarative motion needs nothing but the element. What acts on a widget by its ID goes through the window's `fluidui.UI`, which `window.WithView` gives you as the window opens:

<!-- compile: setup -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// screen is the window's UI. Use it from OnClick, which runs on the UI thread.
var screen *fluidui.UI

// tile is a coloured box, which the examples in this guide animate.
func tile(id, label string) fluidui.Element {
	return fluidui.NewFlex(id, fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(180), Height: fluidui.Px(96), Padding: fluidui.AllEdges(14), NoShrink: true},
		fluidui.Text(id+"-label", label).Weight(600),
	).WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}})
}

func content() fluidui.Element {
	return fluidui.FlexColumn("root", tile("first", "Hello").WithAnimationPreset("fadeInUp")).Padding(24)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidWindow(application.FluidWindowOptions{
		Title: "Motion", Width: 640, Height: 400,
		Content: window.Content(content, window.WithView(func(v *window.View) { screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

An action from `Do` runs off the UI thread, so it reaches these calls through `screen.Post(func() { ... })`. Setting a `fluidui.Property` is safe from anywhere, which is why `BindVisible` and `BindMorphState` are usually the simpler way to start something from an action.

## Reduced motion

People who turn on **Reduce motion** in their system settings should not have to ask each application. A window reads the setting as it opens, and follows it if it changes, into `UI.ReducedMotion`. Set that field yourself to offer the choice in your own settings. The next change of the system setting replaces what you set.

With reduced motion on, nothing moves, and everything still ends where it would have:

| Feature | With reduced motion |
| --- | --- |
| Presets and `MotionSpec` entrances | The end state, at once. Looping animations hold still |
| `RemoveAnimated` | Removes at once |
| `BindVisible` with an exit | Hides at once |
| Component transitions | Show or hide at once |
| `MorphComponent`, morph states, shared elements, structural morphs | The destination, at once |
| Scene transitions | The new page, at once |
| Text motion | Ordinary text |
| Control transitions, tab indicators, popups | At once |
| `OnFrame` | Stops being called, so a clock stops and the window sleeps |
| Dragging with `MotionSpec.Drag` | Still works: the user is doing the moving |

A paint function that reads a clock must look after itself. `OnFrame` handles this for you. If you use `Widget.OnStep`, check `UI.ReducedMotion`, as a custom element can with `CustomElementContext.ReducedMotion`.

## Check your work

`wails3 shot` draws the first frame with reduced motion on, on the CPU where it can, so it shows where motion ends, not the movement, and it leaves out GPU effects such as glass and transitions. To watch motion, run the application with an address and record it:

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

The `start_video` and `stop_video` tools record frames as they are drawn, and `input` presses buttons. Turn on `show_input` first and the recording shows what was done: a pointer that moves as `move` events say (with `duration_ms`, it glides), the app's own hover and pressed states under it, a ring for each click, and the keys typed. That is how the pictures in this guide were made, on a real GPU, by `v3/internal/fluidui/scripts/motion-gifs.py`.

## Next steps

- [Presets, entrances and exits](/experimental/fluidui/motion/enter-and-exit/)
- [Transitions and shaders](/experimental/fluidui/motion/transitions/)
- [Morphing between states](/experimental/fluidui/motion/morphing/)
- [Moving between screens](/experimental/fluidui/motion/scenes/)
- [Text motion, particles and glass](/experimental/fluidui/motion/text-and-effects/)
- [Motion in views](/experimental/fluidui/motion/views/)
