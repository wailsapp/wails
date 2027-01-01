---
title: "Quick start"
description: "Build the fluid-starter application a piece at a time: a Wails application, a FluidUI window, a layout, state, and an action."
slug: "experimental/fluidui/first-app"
sourcePath: "experimental/fluidui/first-app.md"
---

If you have written a Wails application, you know most of this already. FluidUI changes
what goes in the window, not the application around it. This page builds the
`fluid-starter` application one piece at a time, and says what each line does.

`wails3 init -n hello -t fluid-starter` gives you the finished `main.go`. To follow
along, empty `main` and add each piece as you read.

## The application

```go
app := application.New(application.Options{
	Name: "hello",
	Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
})
if err := app.Run(); err != nil {
	log.Fatal(err)
}
```

- `application.New` and `app.Run` are the same as in any Wails application. Menus,
  dialogs, services and events all work as they always have.
- `Assets` is not set. A FluidUI window draws its widgets itself, so there is no web
  frontend to serve.
- The `Mac` line asks macOS to quit when the last window closes. Windows and Linux do
  that anyway.

## A window

Before `app.Run`, ask for a window:

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "hello", Width: 420, Height: 220,
	Content: window.Content(func() fluidui.Element {
		return fluidui.Text("Who are you?")
	}),
})
```

- `NewFluidUIWindow` takes the place of `NewWithOptions`. Its options are the ones you
  know from `WebviewWindowOptions`, less those that only make sense for a web page.
- `Content` replaces `URL`. It is a function that returns what the window shows.
  `window.Content` runs it once, for each window, before the first frame.
- `fluidui.Text` is an element: one widget, here a line of text.

Run `wails3 dev`, and the window opens with the question in it.

## A layout

Replace the `Text` with a column of three widgets:

```go
return fluidui.FlexColumn(
	fluidui.Text("Who are you?").FontSize(24).Weight(600),
	fluidui.Input().Placeholder("Your name").Fluid(),
	fluidui.Button("Greet"),
).Padding(24).Gap(12)
```

- Each constructor takes what the widget shows, and returns an `Element`.
- Methods on an element set how it looks and behaves, and return it, so they chain.
  `FontSize` and `Weight` style the text, `Placeholder` is the empty field's hint, and
  `Fluid` makes the field as wide as the column.
- Layout is flexbox. `FlexColumn` stacks its children, `Padding` keeps them in from the
  edges and `Gap` spaces them.

Save, and `wails3 dev` rebuilds the application with the field and the button.

## State

The field does not do anything yet. At the top of `main`, make two properties:

```go
name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
```

Then bind the heading and the field to them:

```go
fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
```

- A `fluidui.Property` holds a value, and whatever is bound to it follows it. It is safe
  to use from any goroutine. Your state stays in Go: there are no generated bindings and
  no JavaScript to keep in step.
- `BindText` is one way: when `greeting` changes, the heading does. The heading's own
  text is now empty, because the property gives it one.
- `BindValue` is both ways: typing changes `name`, and setting `name` changes the field.

## An action

Give the button something to do:

```go
fluidui.Button("Greet").Do(func() error {
	greeting.Set("Hello, " + name.Get())
	return nil
}),
```

- `Do` runs its function when the button is pressed. It runs off the UI thread, one
  action at a time in the order they happened, so it can be slow without freezing the
  window.
- Setting a property updates what is bound to it, from an action or from anywhere else.
- An error you return is shown to the user.

Type a name and press **Greet**.

## The whole file

This is `main.go` as `wails3 init` makes it. The function that builds the content has
a name, `hello`, and is passed to `window.Content`:

<!-- compile: hello -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
	hello := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
			fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello, " + name.Get())
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(hello),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/greeted-light.webp" dark="/assets/fluidui/greeted-dark.webp" alt="The starter application after typing Ada Lovelace and pressing Greet: the heading says Hello, Ada Lovelace" expand}

## Change it and rebuild

Type your name, then change `"Greet"` to `"Say hello"` and save. `wails3 dev` rebuilds
and restarts the application, and your name is still in the field: the build that was
running hands its state to the one that replaces it. If it does not compile, the error
appears in the terminal and the application stays open until you fix it.

Your name came back because binding the field gave its property a name, and a property
with a name is kept. Name a property that nothing binds with `Named`, as in
`fluidui.NewProperty(0).Named("count")`, and it comes back too. Change a property's
starting value in the code, such as the `""` in `fluidui.NewProperty("")`, and the new one
shows instead. To start with nothing kept, type `n` and press Enter in the `wails3 dev`
terminal. [Keep state across a rebuild](/experimental/fluidui/rebuild-state/) has the rest.

## Give an element an ID

Nothing in this application has an ID, and it needs none. A window names each widget by
its place, such as `@flex1/input1` for the first field in the first column. Give an
element an ID with `ID` when something has to find it again:

- your code, through `Focus`, `Lookup`, `ScrollTo` and the other `UI` methods;
- another element: `Trigger`, `CloseTarget` and `For` name what they open, close or label;
- an AI agent or a test, which acts on widgets by ID;
- a rebuild, when you move the element around. A field's place changes if you add
  another field above it, and its text only comes back if it has an ID.

Declare IDs as constants, so that a typo fails to compile rather than finding nothing:

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name").BindValue(name).Fluid()
```

An ID is unique in its window, and may not be empty or begin with `@`.

## Find what else there is

Ask Go:

```sh
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.BindValue
go doc github.com/wailsapp/wails/v3/pkg/fluidui/window
```

Next: [Tutorial: a notes app](/tutorials/05-notes-fluidui/), or, to learn the ideas first, [How FluidUI works](/experimental/fluidui/how-it-works/).
