---
title: "Backgrounds"
description: "Give any container a colour, gradient or image, from Go and from a JSON view, with theme colours that follow light and dark"
slug: "experimental/fluidui/backgrounds"
sourcePath: "experimental/fluidui/backgrounds.md"
---

Any element can have a colour, a gradient or an image behind it, in one line:

<!-- compile: note -->
```go
func note() fluidui.Element {
	return fluidui.Card("note", fluidui.Text("title", "Notes")).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12)
}
```

![A card with the muted colour behind it](/assets/fluidui/bg-note-dark.webp?theme=dark)
![A card with the muted colour behind it](/assets/fluidui/bg-note-light.webp?theme=light)

@note{type="caution" title="Experimental"}
FluidUI is an opt-in experiment. [Turn it on](/experimental/fluidui/#turn-it-on) before you follow this page.
@end

`Background` is paint, not layout: it does not change an element's size. `Fill` is the layout modifier, and has nothing to do with this.

On a `Card`, `Dialog`, `Sheet`, `Popover` or `HoverCard`, `Background` replaces the fill and nothing else. The skin's border, shadow and corners stay, and follow a change of skin or theme.

## A whole program

This is a whole application with two backgrounds, a theme colour on a card and a gradient on a banner:

<!-- compile: background -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	content := func() fluidui.Element {
		return fluidui.FlexColumn("page",
			fluidui.Card("note", fluidui.Text("title", "A note").Weight(600)).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12),
			fluidui.FlexColumn("banner").Height(fluidui.Px(120)).Fluid().Radius(16).
				Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))).Shadow(fluidui.Elevation(2)...),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "background",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidWindow(application.FluidWindowOptions{
		Title: "background", Width: 420, Height: 320,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

![The whole program running: a card in the muted theme colour, and a banner in a gradient from the primary to violet with a shadow](/assets/fluidui/bg-background-dark.webp?theme=dark)
![The whole program running: a card in the muted theme colour, and a banner in a gradient from the primary to violet with a shadow](/assets/fluidui/bg-background-light.webp?theme=light)

`fluidui.Solid` is one colour, `fluidui.LinearFill` a gradient at a CSS angle, and `fluidui.RadialFill` one
from the centre. `fluidui.BitmapFill` covers the box with an image and `fluidui.TileFill` repeats one,
and either goes over a colour with `Over`. `Background`, `Radius`, `Border` and `Shadow` work
in any order, and none of them changes the layout. `fluidui.ColorPrimary` and the other theme
colours follow light and dark, as stops in a gradient as well. A `Background` on a `Card` or
`Dialog` replaces its fill, and the skin keeps its border, shadow and corners unless you set
those too. Children are not clipped to rounded corners unless you call `ClipContent`.

To see everything on this page in one window, run this from `v3`:

```sh
go run ./internal/fluidui/examples/backgrounds
```

## Colours

`fluidui.Solid` takes any `color.Color`, or a theme colour, which follows the theme:

<!-- compile: solid -->
```go
func solid() fluidui.Element {
	return fluidui.FlexRow("colors",
		fluidui.FlexColumn("fixed").Size(80, 80).Background(fluidui.Solid(fluidui.RGB(0x1e3a8a))),
		fluidui.FlexColumn("themed").Size(80, 80).Background(fluidui.Solid(fluidui.ColorPrimary)),
	).Gap(8)
}
```

![Two boxes, one in a colour of its own and one in the theme's primary](/assets/fluidui/bg-solid-dark.webp?theme=dark)
![Two boxes, one in a colour of its own and one in the theme's primary](/assets/fluidui/bg-solid-light.webp?theme=light)

A theme colour is looked up each time it draws, so light and dark need no code of yours. There is one for each of `ColorBackground`, `ColorForeground`, `ColorCard`, `ColorPopover`, `ColorPrimary`, `ColorSecondary`, `ColorMuted`, `ColorMutedForeground`, `ColorAccent`, `ColorDestructive`, `ColorBorder` and `ColorSidebar`. A value taken from a theme in Go, such as `theme.Primary`, is a plain colour and stays as it is.

## Gradients

`fluidui.LinearFill` takes an angle in CSS degrees: 0 runs up, 90 to the right, 180 down. `fluidui.RadialFill` is CSS's default ellipse from the centre. Both take two to eight colours, spaced evenly, and theme colours work as stops:

<!-- compile: gradients -->
```go
func gradients() fluidui.Element {
	return fluidui.FlexRow("gradients",
		fluidui.FlexColumn("linear").Size(160, 80).Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))),
		fluidui.FlexColumn("radial").Size(160, 80).Background(fluidui.RadialFill(fluidui.RGB(0xfde68a), fluidui.RGB(0xf97316))),
	).Gap(8)
}
```

![A linear gradient from the primary to violet, and a radial one from amber](/assets/fluidui/bg-gradients-dark.webp?theme=dark)
![A linear gradient from the primary to violet, and a radial one from amber](/assets/fluidui/bg-gradients-light.webp?theme=light)

`fluidui.Stop` places a colour, from 0 to 1, and the colours around it are spaced as CSS spaces them. Two stops at one place make a hard edge:

<!-- compile: stops -->
```go
func stops() fluidui.Element {
	return fluidui.FlexColumn("stripe").Size(240, 40).Background(fluidui.LinearFill(90,
		fluidui.RGB(0x0ea5e9), fluidui.Stop(.4, fluidui.RGB(0x0ea5e9)), fluidui.Stop(.4, fluidui.ColorAccent), fluidui.ColorAccent))
}
```

![A progress bar drawn with gradient stops](/assets/fluidui/bg-stops-dark.webp?theme=dark)
![A progress bar drawn with gradient stops](/assets/fluidui/bg-stops-light.webp?theme=light)

For anything else, set `fluidui.Paint{Gradient: &fluidui.Gradient{...}}` yourself. `fluidui.Gradient` can start and end anywhere in the box, and its `CircleGradient` kind is a true circle in a box of any shape.

## Images

`fluidui.BitmapFill` covers the box with an image, cropped to keep its shape and centred, which is what a photo wants. `fluidui.TileFill` repeats one at its natural size, which is what a pattern wants. Load a bitmap once and share it:

<!-- compile: setup -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

var photo, paper *fluidui.Bitmap

func main() {
	var err error
	if photo, err = fluidui.LoadBitmap("photo.jpg"); err != nil {
		log.Fatal(err)
	}
	if paper, err = fluidui.LoadBitmap("paper.png"); err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Backgrounds",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidWindow(application.FluidWindowOptions{
		Title: "Backgrounds", Width: 720, Height: 480,
		Content: window.Content(images),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

<!-- compile: images -->
```go
func images() fluidui.Element {
	return fluidui.FlexRow("images",
		fluidui.FlexColumn("cover").Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
		fluidui.FlexColumn("pattern").Size(240, 160).Background(fluidui.TileFill(paper)),
	).Gap(8)
}
```

![A photo covering a box with rounded corners, and a paper pattern tiled across another](/assets/fluidui/bg-images-dark.webp?theme=dark)
![A photo covering a box with rounded corners, and a paper pattern tiled across another](/assets/fluidui/bg-images-light.webp?theme=light)

`Fit` takes the same `fluidui.ImageFit` as an image, `Repeat` takes `fluidui.Repeat`, `fluidui.RepeatX`, `fluidui.RepeatY` or `fluidui.NoRepeat`, and `Position` places the image like CSS percentages, from 0,0 at the top left to 1,1 at the bottom right. Each returns a new paint, so one bitmap can be used many ways:

<!-- compile: placed -->
```go
func placed() fluidui.Element {
	return fluidui.FlexColumn("banner").Size(320, 80).Background(fluidui.BitmapFill(photo).Position(.5, 0))
}
```

![A banner showing the top of the photo](/assets/fluidui/bg-placed-dark.webp?theme=dark)
![A banner showing the top of the photo](/assets/fluidui/bg-placed-light.webp?theme=light)

<!-- compile: band -->
```go
func band() fluidui.Element {
	return fluidui.FlexColumn("band").Size(320, 80).Background(fluidui.TileFill(paper).Repeat(fluidui.RepeatX))
}
```

![The paper pattern repeated across a band only](/assets/fluidui/bg-band-dark.webp?theme=dark)
![The paper pattern repeated across a band only](/assets/fluidui/bg-band-light.webp?theme=light)

### Images built into the application

`fluidui.LoadBitmap` reads a file when the application runs, so the file has to be shipped beside
it. To build pictures into the application instead, embed them with Go's `embed` package and
decode them with `fluidui.DecodeBitmap`, which takes any reader. The pictures are then in the
binary, wherever it goes:

<!-- compile: embedded -->
```go
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// pictures is the images folder beside this file, built into the application.
//
//go:embed images
var pictures embed.FS

// picture decodes one of them. PNG, JPEG and GIF need nothing more.
func picture(name string) *fluidui.Bitmap {
	file, err := pictures.Open("images/" + name)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	bitmap, err := fluidui.DecodeBitmap(file)
	if err != nil {
		log.Fatalf("%s: %v", name, err)
	}
	return bitmap
}

func main() {
	photo, paper := picture("photo.jpg"), picture("paper.png")
	content := func() fluidui.Element {
		return fluidui.FlexRow("embedded",
			fluidui.FlexColumn("cover").Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
			fluidui.FlexColumn("pattern").Size(240, 160).Background(fluidui.TileFill(paper)),
		).Gap(8).Padding(24)
	}
	app := application.New(application.Options{
		Name: "Embedded",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidWindow(application.FluidWindowOptions{
		Title: "Embedded", Width: 560, Height: 240,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Decode each picture once, as here, and share the bitmap. A `Background` that names it costs
nothing more. A view's pictures are built in for you. See [In a view](#in-a-view).

An image is one logical pixel per image pixel with `fluidui.ImageNone`, which is what `TileFill` uses, and a large image in a small box uploads only the reduction the box needs, once, so it stays still and costs what the box costs. A bitmap is drawn at the size the box shows it. Reductions are made when first needed, and kept.

## Layers

A paint holds a colour, a gradient over it and an image over both, as CSS does. `Over` puts one on another, so a transparent image or stop shows what is under it:

<!-- compile: layers -->
```go
func layers() fluidui.Element {
	scrim := fluidui.LinearFill(180, color.NRGBA{}, color.NRGBA{A: 180})
	return fluidui.FlexColumn("hero", fluidui.Text("hero-title", "Welcome")).Size(320, 120).Padding(16).
		Background(fluidui.BitmapFill(paper).Over(scrim.Over(fluidui.Solid(fluidui.ColorCard)))).Radius(16)
}
```

![An image over a colour, in layers](/assets/fluidui/bg-layers-dark.webp?theme=dark)
![An image over a colour, in layers](/assets/fluidui/bg-layers-light.webp?theme=light)

## Border, shadow and radius

`Border` and `Shadow` go with `Background` and `Radius`, in any order. A border takes a paint, so it can be a gradient, but not an image. An image is an error from `AddTree` that says so. `fluidui.Elevation` makes a shadow from a level. On a widget that paints a panel, each of them replaces that part of the panel and leaves the rest to the skin.

<!-- compile: framed -->
```go
func framed() fluidui.Element {
	return fluidui.FlexColumn("framed").Size(200, 120).
		Radius(14).
		Background(fluidui.Solid(fluidui.ColorCard)).
		Border(1, fluidui.Solid(fluidui.ColorBorder)).
		Shadow(fluidui.Elevation(2)...)
}
```

![A card with a border, a shadow and rounded corners of its own](/assets/fluidui/bg-framed-dark.webp?theme=dark)
![A card with a border, a shadow and rounded corners of its own](/assets/fluidui/bg-framed-light.webp?theme=light)

`WithSurface` sets a whole `fluidui.SurfaceStyle` at once, and replaces what was there, the skin's panel included.

## Clip children to the corners

Nothing is clipped unless you ask. `ClipContent` keeps an element's children inside its rounded box, so that a picture or a full-bleed child stops at the corners:

<!-- compile: clipped -->
```go
func clipped() fluidui.Element {
	return fluidui.Card("photo-card",
		fluidui.Image("photo", photo).Fit(fluidui.ImageCover).Fluid().Height(fluidui.Px(120)),
		fluidui.Text("caption", "A long way down"),
	).Padding(0).ClipContent()
}
```

![A photo clipped to its card's rounded corners, above a caption](/assets/fluidui/bg-clipped-dark.webp?theme=dark)
![A photo clipped to its card's rounded corners, above a caption](/assets/fluidui/bg-clipped-light.webp?theme=light)

The corners are the element's `Radius`, or those of the panel its skin paints. Children stop inside the border, so it stays whole, and the element's own shadow is outside the clip. A click on what is clipped off does not reach the child. Layout does not change, and a child that opens an overlay still opens it over everything.

## In a view

`background` in a JSON view takes what CSS's does, for colours, `linear-gradient(...)`, `radial-gradient(...)` and `url(file)`:

<!-- view: gradient -->
```json
{ "id": "banner", "type": "column", "style": {
  "height": "120px", "border-radius": "12px",
  "background": "linear-gradient(135deg, var(--w-accent), #7c3aed)"
} }
```

`url(file)` names a file from the view's folder. Keep pictures in the project's
`views/assets` folder and name them as `url(assets/photo.jpg)`. That folder is embedded with
the views, so the pictures are in the built application too. A picture anywhere else may show while
you work on the view, but is left out of the binary.

An image sits as it does in CSS, at its natural size from the top left and repeating, so a photo wants `background-size`:

<!-- view: photo -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px",
  "background": "url(assets/photo.jpg)",
  "background-size": "cover",
  "background-repeat": "no-repeat",
  "background-position": "center"
} }
```

| Property | Values |
| --- | --- |
| `background` | A colour, a gradient, `url(file)`, or layers of them |
| `background-color` | A colour, under what `background` holds |
| `background-size` | `auto`, `cover`, `contain` or `100% 100%` |
| `background-repeat` | `repeat`, `no-repeat`, `repeat-x` or `repeat-y` |
| `background-position` | Keywords or percentages, such as `center`, `top left` or `50% 25%` |
| `overflow` | `hidden` or `clip` keeps the children inside the rounded box, as `ClipContent` does. `visible` is the default |

Layers read as they do in CSS, with a colour in the last one. An image goes above a gradient:

<!-- view: layers -->
```json
{ "id": "layered", "type": "column", "style": {
  "height": "120px",
  "background": "url(assets/leaf.png), var(--w-surface) linear-gradient(90deg, #7c3aed88, #7c3aed00)"
} }
```

Gradient angles use `deg`, `grad`, `rad` or `turn`, or `to right`, `to top left` and the like. Stop positions are percentages from 0% to 100%. Radial gradients take `circle` or `ellipse`, and `at` with a position. `conic-gradient`, `repeating-linear-gradient`, stops in pixels and sizes such as `closest-side` are not drawn, and a view that uses one says so.

The theme tokens work anywhere a colour does, and follow a theme change, in gradient stops as well, and from a list's row or a binding as from the file:

| Token | Colours |
| --- | --- |
| `--w-bg` | the page's background |
| `--w-surface` | a card or panel's background |
| `--w-surface-2` | a quieter panel's background, the muted background |
| `--w-text` | text |
| `--w-muted`, `--w-muted-foreground` | quieter text, as a text's `muted` property draws it |
| `--w-accent` | the brand colour |
| `--w-border` | borders and rules |
| `--w-danger` | errors and what cannot be undone |

`--w-muted` is a text colour, so a background of it does not stand apart from the text on it, so use `--w-surface-2`, as `wails3 edit check` suggests.

A view follows the same rule on a `card`, `dialog` or `sheet`: `background` replaces the fill, and the border, shadow and corners are the skin's unless `border`, `box-shadow` or `border-radius` say otherwise. To scroll what overflows, use a `scroll` component: `overflow` only clips.

A `url` finds its file as an image component's `src` does: beside the view or in `assets/`. It is bundled into the application the same way, a running `wails3 dev` shows a save of the file at once, and a file that cannot be found is reported in the same words, on `background`. What is under a missing image still paints.

## What a background does not do

- **Children are not clipped.** A child that reaches a rounded corner paints over it, unless the element has `ClipContent`.
- **Controls take colours.** A button, input and the like fill themselves, so a view reports a gradient or image on one, and asks for a container around it. In Go, a `Background` on one sits under the fill it paints.
- **One image per paint.** A morph between two images fades the first out, shows the colour and gradient under them at the halfway point, and fades the next in. A saved morph snapshot keeps an image's fit and position, not its pixels.
- **FluidUI windows draw all of it.** Without a GPU backend, as in `wails3 shot`, a gradient paints in full but an image is drawn once with no tiling.

Next: [Motion](/experimental/fluidui/motion/).
