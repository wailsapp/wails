---
title: "Your first app"
description: "What the fluid-starter template is, line by line: an application, a window, and an interface that is a Go function."
slug: "experimental/fluidui/first-app"
sourcePath: "experimental/fluidui/first-app.md"
---

This is all of `main.go`:

<!-- compile: hello -->
@explained
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?") // (1)
	hello := func() fluidui.Element { // (2)
		return fluidui.FlexColumn("root", // (3)
			fluidui.Text("greeting", "").BindText(greeting).FontSize(24).Weight(600), // (4)
			fluidui.Input("name").Placeholder("Your name").BindValue(name).Fluid(), // (5)
			fluidui.Button("greet", "Greet").Do(func() error { // (6)
				greeting.Set("Hello, " + name.Get()) // (7)
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{ // (8)
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}, // (9)
	})
	app.Window.NewFluidWindow(application.FluidWindowOptions{ // (10)
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(hello), // (11)
	})
	if err := app.Run(); err != nil { // (12)
		log.Fatal(err)
	}
}
```

(1) A `fluidui.Property` is state. It is safe to use from any goroutine, and whatever is bound to it follows it.

(2) The interface is a Go function that returns an `Element`.

(3) Every widget is an `Element`: a constructor that takes an ID, then chained modifiers. Layout is flexbox.

(4) `BindText` shows `greeting`, one way: when it changes, the heading does.

(5) `BindValue` connects the input to `name` both ways.

(6) `Do` runs its function when the button is pressed, in a queue and off the UI thread, so it can take as long as it likes.

(7) Setting a property, from there or anywhere, updates the window.

(8) `application.New` makes the application, which owns everything that is not a window's content: its name, menus, dialogs, services and events.

(9) On macOS an application stays running when its last window closes, unless it asks not to, and this line asks. Windows and Linux quit by themselves.

(10) `app.Window` is where windows come from, so `NewFluidWindow` asks for one, with its title and size.

(11) `window.Content` is what the window shows: the element your function returns. It runs once, for each window, before the first frame.

(12) `app.Run` starts the application and returns when it quits.
@end

## Read the numbered notes

Point to a numbered line, or focus it, to see its note beside it.

@image{light="/assets/fluidui/greeted-light.webp" dark="/assets/fluidui/greeted-dark.webp" alt="The starter application after typing Ada Lovelace and pressing Greet: the heading says Hello, Ada Lovelace" expand}

## How it fits into Wails

This is a normal Wails application. If you are new to Wails, the last ten lines are all
there is to it. A web Wails application is the same, with `app.Window.NewWithOptions` for
a window that shows a page instead.

## Change it and rebuild

Type your name, then change `"Greet"` to `"Say hello"` and save. `wails3 dev` rebuilds
and restarts the application, and your name is still in the field: the build that was
running hands its state to the one that replaces it. If it does not compile, the error
appears in the terminal and the application stays open until you fix it.

## What a rebuild keeps

Your name came back because binding the field gave its property a name, `name.value`,
and a property with a name is kept. Name a property that nothing binds with `Named`, as in `fluidui.NewProperty(0).Named("count")`, and it
comes back too. Change a property's starting value in the code, such as the `""` in
`fluidui.NewProperty("")`, and the new one shows instead. To start with nothing kept, type `n`
and press Enter in the `wails3 dev` terminal. [Keep state across a rebuild](/experimental/fluidui/rebuild-state/)
has the rest.

## Find what else there is

To find what else there is, ask Go:

```sh
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.BindValue
go doc github.com/wailsapp/wails/v3/pkg/fluidui/window
```

Next: [Write a notes app](/experimental/fluidui/notes-app/).
