---
title: "Themes and skins"
description: "Change how an application looks with a skin, a theme of your own, light and dark, and motion."
slug: "experimental/fluidui/themes"
sourcePath: "experimental/fluidui/themes.md"
---

There is one set of widgets. A skin changes how they look and move, never what they do,
and each skin has a light and a dark theme. A window follows your system's appearance,
including when that changes while it is open, and on macOS its title bar matches. On Linux
that takes a desktop portal that reports the appearance, which desktops have. A view
can fix one with `"mode": "light"` or `"dark"` in its `theme`; new views say `"system"`.
There are two built-in looks, `borealis`, the default, and `australis`. Try the other one
by adding an option to `window.Content` and importing
`github.com/wailsapp/wails/v3/pkg/fluidui/skins`:

```go
Content: window.Content(notes, window.Skin(skins.Australis)),
```

To make your own, describe what changes and use `window.Theme`. Replace `main` in the
notes app with this:

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" },
		"metrics": { "buttonHeight": 40 }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidWindow(application.FluidWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

![The notes app in a theme of its own: violet buttons, rounder corners and taller controls](/assets/fluidui/themed-dark.webp?theme=dark)
![The notes app in a theme of its own: violet buttons, rounder corners and taller controls](/assets/fluidui/themed-light.webp?theme=light)

The look belongs to the content and not to the window, so it is an option of
`window.Content`, and two windows can have two looks. Every control follows, because a
theme changes the same widgets rather than replacing them. A misspelt token is reported with the names you can use. This is the same format as
the theme files in [JSON views](/experimental/constructor/components-themes/#make-your-own-theme), so it can also live in a file you
embed.

## Text weight

Text is drawn the same on every platform, as browsers draw it on macOS with
`-webkit-font-smoothing: antialiased`, the setting VS Code and many web apps use. For the
heavier strokes of macOS's own font smoothing, the default for native Mac apps, Safari and
Chrome, add `window.FontSmoothing`:

```go
Content: window.Content(notes, window.FontSmoothing(fluidui.FontSmoothingMacOS)),
```

It thickens light text on a dark background the most, and larger text a little more than
small, as macOS does. It changes only stroke weight: the font, its size and where each
glyph goes stay the same, so layout does not move. It is fitted to what macOS draws with
the bundled Inter font. A window reads it once, as it opens.

## Make it move

Animation is part of every element, in every skin, and needs no setup. The fastest way to
see all of it is a tour you can read and copy from, which is one `main.go`:

```sh
wails3 init -n tour -t fluid-motion
```

It covers the 97 presets, enter and exit, component transitions and shaders, morphing, text,
particles and glass. This is a whole program. The tile enters with a preset, hovering lifts
it, and the buttons hide it by its exit and morph it to another size:

<!-- compile: motion -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func content() fluidui.Element {
	shown, look := fluidui.NewProperty(true), fluidui.NewProperty("small")
	spec := &fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Exit:       animations.NewProps().WithOpacity(0).WithScale(.8),
		WhileHover: animations.NewProps().WithScale(1.04),
		Transition: animations.TweenTransition(.3, animations.EaseOut),
	}
	fill := fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}
	return fluidui.FlexColumn("root",
		fluidui.Card("tile", fluidui.Text("label", "Hello").Weight(600)).
			WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fill}).Width(fluidui.Px(200)).
			WithMotion(spec).BindVisible(shown).
			WithMorphStates(fluidui.MorphStates{
				Initial: "small",
				States: map[string]func(*fluidui.ComponentMorph){
					"small": nil,
					"large": func(m *fluidui.ComponentMorph) {
						m.Part("tile").Flex.Width = fluidui.Px(360)
						m.Part("tile").Surface.Radius = 40
					},
				},
			}).BindMorphState(look),
		fluidui.Button("toggle", "Show or hide").OnClick(func() { shown.Set(!shown.Get()) }),
		fluidui.Button("morph", "Morph").Variant(fluidui.Outline).OnClick(func() {
			look.Set(map[string]string{"small": "large", "large": "small"}[look.Get()])
		}),
	).Padding(24).Gap(12)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidWindow(application.FluidWindowOptions{
		Title: "Motion", Width: 480, Height: 340,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

![The motion example: a tile, with Show or hide and Morph](/assets/fluidui/motion-dark.webp?theme=dark)
![The motion example: a tile, with Show or hide and Morph](/assets/fluidui/motion-light.webp?theme=light)

Motion changes what is painted, so layout and clicks stay put until an exit ends. A morph
changes the component itself, and its controls keep working as it moves. A window follows the
system's **reduce motion** setting, and with it on, everything goes straight to where it ends.

`wails3 shot` shows where motion ends. JSON views have the same motion in a
[`motion` key](/experimental/constructor/more/#make-it-move-in-a-view). The whole of it is in the
[Motion guide](/experimental/fluidui/motion/), and each project's `AGENTS.md` tells an agent how
to use it.

Next: [Screenshots and AI agents](/experimental/fluidui/agents/).
