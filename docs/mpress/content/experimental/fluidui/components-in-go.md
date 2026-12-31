---
title: "Your own components"
description: "Reuse parts of a FluidUI interface by writing Go functions that return an element."
slug: "experimental/fluidui/components-in-go"
sourcePath: "experimental/fluidui/components-in-go.md"
---

A component of your own is a Go function that returns a `fluidui.Element`. There is nothing
to register and nothing to generate.

## A function that returns an element

```go
// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

The parameters are what differs from one use to the next. `caption` is fixed text. `value`
is a `fluidui.Ref`, which a `fluidui.Property` is, so the number follows it when it changes.
`Grow(1).Basis(fluidui.Px(0))` gives tiles in a row [equal widths](/experimental/fluidui/layout/#growing-and-shrinking).

The function returns an ordinary element, so whoever calls it can carry on chaining, as in
`statTile("Visits", visits).Width(fluidui.Px(200))`. When there are many parameters, take a
struct instead.

Call the function each time you want one. An `Element` can only be in a window once, so do
not keep one in a variable and use it twice.

## State

Where you make a property decides who shares it.

- **Passed in**, like `value` above: the caller owns it, and can read and change it. Use
  this when anything outside the component cares about the value.
- **Made inside** the function: each call gets its own, and nothing else can reach it. Use
  this for state that is the component's own business.

```go
// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}
```

The window's content function runs once, so `tally` is not called again when the count
changes, and the count is not reset.

## The whole program

One tile used three times, and two tallies:

<!-- compile: components -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}

// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}

func main() {
	visits := fluidui.NewProperty("1,204")
	signups := fluidui.NewProperty("87")
	revenue := fluidui.NewProperty("£3,420")

	dashboard := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.FlexRow(
				statTile("Visits", visits),
				statTile("Sign-ups", signups),
				statTile("Revenue", revenue),
			).Gap(12),
			fluidui.FlexRow(tally("Coffee"), tally("Tea")).Gap(8),
			fluidui.Button("Refresh").OnClick(func() {
				visits.Set("1,311")
				signups.Set("92")
				revenue.Set("£3,610")
			}),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "Dashboard",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Dashboard", Width: 600, Height: 280,
		Content: window.Content(dashboard),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## IDs in a component

A component needs no IDs of its own, so you can use it as often as you like. A window names
each widget by its place.

Give a widget an ID only when something must find it: your code, an AI agent or a test, or
another element through `Trigger`, `CloseTarget` or `For`. An ID is unique in a window, so
never write a fixed one inside a function you call twice. Take it as a parameter:

```go
// setting is a switch with a caption. Pressing the caption flips the switch.
func setting(id, label string, on fluidui.Ref[bool]) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Switch().ID(id).BindChecked(on),
		fluidui.NewLabel(label).For(id),
	).Gap(8).Align(fluidui.AlignCenter)
}
```

To name the whole component, call `ID` on what the function returns.

## Controlling a widget later

Some widgets that hold data, such as a table or a toaster, have a controller. `Into` stores
it in a variable, and you can return something that uses it:

```go
// notices returns a place for toasts, and a function that shows one.
func notices() (fluidui.Element, func()) {
	var toasts *fluidui.Toaster
	element := fluidui.NewToaster(fluidui.ToasterOptions{}).Into(&toasts)
	return element, func() { toasts.Add(fluidui.ToastOptions{Title: "Saved"}) }
}
```

Put the element in the tree, and call the function from a handler such as `OnClick`, which
runs on the UI thread. `Into` panics on a widget that has no controller.

## Draw something yourself

Most components are built from other widgets. When you need a shape none of them draws,
`fluidui.NewCustom` takes a function that paints it:

```go
// meter is a bar filled to share, from 0 to 1.
func meter(share float64) fluidui.Element {
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 4, r.Theme.Muted)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
	}).Height(fluidui.Px(8))
}
```

`b` is the space the layout gave the element, so draw from `b.X` and `b.Y`. A custom element
has no size of its own, so give it one. Take colours from `r.Theme` and it follows light and
dark. `Renderer` is public but [not stable yet](/experimental/fluidui/what-to-expect/), so
expect to change painting code.

## Advanced extension points

These three are public, for the cases the above does not cover. Those that paint use
`Renderer`, which may change.

**A custom element.** `fluidui.NewCustomElement` takes a type of yours with `Measure`,
`Layout` and `Paint` methods, so it can ask for its own size. It can also implement optional
interfaces to take pointer and keyboard input, to update over time and to be told when it is
removed. Make one value of the type for each element. One that takes focus should also
describe itself for screen readers, through `CustomElementOptions`. See
`go doc github.com/wailsapp/wails/v3/pkg/fluidui CustomElement`.

**An embedded surface.** `fluidui.NewEmbeddedSurface` hosts another renderer inside a
FluidUI layout. You give it callbacks to paint and to take pointer, wheel, keyboard and text
input, and FluidUI handles its place, clipping and focus. The callbacks run on the UI thread.

**A system web view.** `fluidui.NewSystemWebView` places the operating system's browser in
the layout, showing a `URL` or some `HTML`, not both. JavaScript is off unless you turn it on,
and the page gets none of your services or files. It is drawn apart from the other widgets,
so glass and filter effects do not apply to it, and it is hidden while it is rotated,
translucent or filtered. It does not show on phones yet.

Next: [Windows](/experimental/fluidui/windows/).
