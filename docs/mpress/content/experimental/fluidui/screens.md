---
title: "Screens and navigation"
description: "Several screens in one FluidUI window, with a sidebar, Back and Forward, and each screen's state kept."
slug: "experimental/fluidui/screens"
sourcePath: "experimental/fluidui/screens.md"
---

A FluidUI application with several screens does not need several windows. `fluidui.Pages`
holds the screens and shows one at a time, and a `fluidui.Nav` says which.

## Pages and Nav

```go
nav := fluidui.NewNav("home")

fluidui.Pages(nav).
	Page("home", fluidui.Text("Welcome back.")).
	Page("settings", fluidui.Input().Placeholder("Your name"))
```

- `NewNav("home")` starts on the page called `"home"`. That name is not an element ID. It
  matches the first argument of a `Page`.
- `Page` adds a screen: its name, then what it shows.
- A name that matches no page is reported as an error, and the screen stays as it was.

## Go to a screen

Call `Set` with a page's name, from a handler or an action:

```go
fluidui.Button("Settings").OnClick(func() { nav.Set("settings") })
```

A `Nav` keeps a history, as a web browser does. `Back` and `Forward` move through it, and
`CanBack` and `CanForward` say whether they would do anything. Setting the page you are
already on adds nothing to it.

`CanBack` is a method that returns a `bool`. To disable a button while there is nowhere to
go, turn it into a value that follows the `Nav`, with `fluidui.Computed`:

```go
canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })

fluidui.Button("Back").OnClick(nav.Back).BindEnabled(canBack)
```

## A sidebar or tabs

A `Nav` holds a string, so a widget that chooses a string can drive it. Bind a sidebar to it
with `BindValue`, and give each item the name of a page:

```go
fluidui.NewSidebar(fluidui.SidebarOptions{
	Items: []fluidui.SidebarItem{
		{Value: "home", Text: "Home"},
		{Value: "settings", Text: "Settings"},
	},
	Active: "home",
}).BindValue(nav)
```

The binding goes both ways: choosing an item changes the page, and `nav.Back` moves the
highlight.

For tabs, `fluidui.Tabs` holds the screens itself, so it needs no `Pages`:

```go
fluidui.Tabs().
	Tab("home", "Home", fluidui.Text("Welcome back.")).
	Tab("settings", "Settings", fluidui.Input().Placeholder("Your name")).
	BindValue(nav)
```

## What a screen keeps

`Pages` builds every screen when the window opens, and hides the ones you are not on. So
what someone typed, chose or scrolled to is still there when they come back, and focus
returns to where it was. There is nothing to save or restore.

## Scroll back to the top

Sometimes you want the opposite, and a screen should start at the top each time. Give each
screen a [scroll area](/experimental/fluidui/layout/#scrolling) with an ID, watch the `Nav`,
and call `ScrollTo` on the window's `*fluidui.UI`.

`window.WithView` gives you the `UI` as the window opens:

```go
var screen *fluidui.UI

window.Content(content, window.WithView(func(v *window.View) { screen = v.UI }))
```

`Watch` runs on whichever goroutine changed the page, and widgets belong to the UI thread.
`Post` runs the call there:

```go
nav.Watch(func(place string) {
	if screen != nil {
		screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
	}
})
```

`screen` is set once the window's widgets are built, and the `Nav` can change before that,
for example when `wails3 dev` puts you back on the page you were on. Hence the check.

`ScrollToSmooth` takes the same arguments and eases there instead.

## The whole program

Three screens, a sidebar, and Back and Forward buttons. Each screen starts at the top:

<!-- compile: screens -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// The names of the pages. A scroll area's ID is its page's name and "-scroll".
const (
	homePage     = "home"
	booksPage    = "books"
	settingsPage = "settings"
)

// screen is the window's UI, which ScrollTo is called on.
var screen *fluidui.UI

// page is one screen: a title over its content, in a scroll area of its own.
func page(name, title string, children ...fluidui.Element) fluidui.Element {
	body := append([]fluidui.Element{fluidui.Text(title).FontSize(24).Weight(600)}, children...)
	return fluidui.ScrollArea(
		fluidui.FlexColumn(body...).Gap(12).Padding(24).Fluid(),
	).ID(name + "-scroll").Fill()
}

func content() fluidui.Element {
	nav := fluidui.NewNav(homePage)
	nav.Watch(func(place string) {
		if screen != nil { // not yet set while the window is being built
			screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
		}
	})
	canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })
	canForward := fluidui.Computed(nav, func(string) bool { return nav.CanForward() })

	var books []fluidui.Element
	for i := range 30 {
		books = append(books, fluidui.Text(fmt.Sprintf("Book %d", i+1)))
	}

	home := page(homePage, "Home",
		fluidui.Text("Welcome back."),
		fluidui.Button("Browse books").OnClick(func() { nav.Set(booksPage) }),
	)
	library := page(booksPage, "Books", books...)
	settings := page(settingsPage, "Settings",
		fluidui.Input().Placeholder("Your name").Fluid(),
	)

	return fluidui.FlexRow(
		fluidui.NewSidebar(fluidui.SidebarOptions{
			Items: []fluidui.SidebarItem{
				{Value: homePage, Text: "Home"},
				{Value: booksPage, Text: "Books"},
				{Value: settingsPage, Text: "Settings"},
			},
			Active: homePage,
		}).BindValue(nav),
		fluidui.FlexColumn(
			fluidui.FlexRow(
				fluidui.Button("Back").Variant(fluidui.Outline).OnClick(nav.Back).BindEnabled(canBack),
				fluidui.Button("Forward").Variant(fluidui.Outline).OnClick(nav.Forward).BindEnabled(canForward),
			).Gap(8).Padding(12),
			fluidui.Pages(nav).
				Page(homePage, home).
				Page(booksPage, library).
				Page(settingsPage, settings),
		).Grow(1),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Screens",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Screens", Width: 800, Height: 500,
		Content: window.Content(content, window.WithView(func(v *window.View) { screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

The `Nav` is made inside `content`, which runs once for each window, so each window has its
own history. `screen` holds one window's `UI`: if you open more than one, keep one for each.

To move between screens with an animation, where a card on one screen grows into a header
on the next, see [Moving between screens](/experimental/fluidui/motion/scenes/). To keep
the current screen while you work on the code, see
[Keep state across a rebuild](/experimental/fluidui/rebuild-state/).

Next: [Your own components](/experimental/fluidui/components-in-go/).
