---
title: "FluidUI"
description: "A Go toolkit for native user interfaces, drawn on the GPU, with no HTML or JavaScript, on desktops and phones."
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="A sales dashboard drawn by FluidUI: stat tiles, a line chart, a donut chart, a bar chart and a table of recent orders, in the dark theme" expand}

*The `demo-dashboard` example, drawn on the GPU.*

@note{type="caution" title="Experimental"}
FluidUI is an opt-in experiment. It is off until you [turn it on](#turn-it-on), and its
APIs and file formats may change between releases.

@end

FluidUI is a toolkit for building user interfaces in Go. You describe the window with Go
functions, and FluidUI draws it on the GPU. There is no HTML, no JavaScript and no web view.

It is part of Wails v3. A FluidUI window is a Wails window, so menus, dialogs, the system
tray, events and services work as they do in any Wails application. Use it when you want to
write the whole application in Go.

## A small program

This is a complete application: a window with a line of text and a button.

```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	greeting := fluidui.NewProperty("Hello")
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello from Go")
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
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`greeting` is a `Property`: a value the window follows. Press the button, the property
changes, and the text changes with it.

## What you get

- **Components:** buttons, fields, tables, lists, charts, dialogs and many more. See the
  [component gallery](/experimental/fluidui/components/).
- **Themes:** two looks, each light and dark, and your own colours.
- **Motion:** entrances, exits, transitions and morphs on any element.
- **Constructor:** an optional [visual editor](/experimental/constructor/) for screens
  written as view files.
- **Agents:** an AI agent can take a picture of your application and, while you develop it,
  use it.

FluidUI runs on macOS, Windows and Linux, and on iOS and Android, which are
[newer than the desktop](/experimental/fluidui/mobile/).

## Turn it on

[Install](/experimental/fluidui/install/) Go and `wails3`. Making a project from a FluidUI
template turns FluidUI on for it, so there is nothing else to set. See
[Turn FluidUI on](/experimental/fluidui/install/#turn-fluidui-on) for the environment
variable.

## Create an application

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

The first time, this resolves the Go modules and compiles the toolkit, so it takes a minute
or two. Then a window opens and asks who you are. Type a name and press **Greet**.

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="The starter application: a heading that asks who you are, a name field and a Greet button" expand}

The project has these files:

| File | What it is |
| --- | --- |
| `main.go` | The whole application |
| `AGENTS.md` | Instructions for AI agents working on the project |
| `wails.yaml`, `build/` | How it builds and packages, and the pictures it uses |

It also has a Git repository and a first commit. Add `--no-git` to leave that out, or
`--look australis` to start from the other look.

### Start from a layout

There are also templates with a sidebar, a tray panel, a wizard and other common shapes.
See [Start from a layout](/experimental/fluidui/reference/#start-from-a-layout).

## Where to start

Read these in order.

**Get started**

1. [Install](/experimental/fluidui/install/)
2. [Quick start](/experimental/fluidui/first-app/)
3. [Tutorial: a notes app](/tutorials/05-notes-fluidui/)
4. [How FluidUI works](/experimental/fluidui/how-it-works/)

**Build the interface**

- [Layout](/experimental/fluidui/layout/)
- [State and binding](/experimental/fluidui/state/)
- [Events and actions](/experimental/fluidui/events/)
- [Lists, forms and data](/experimental/fluidui/notes-app/)
- [Screens and navigation](/experimental/fluidui/screens/)
- [Your own components](/experimental/fluidui/components-in-go/)
- [Windows](/experimental/fluidui/windows/)

**Look and feel**

- [Themes and skins](/experimental/fluidui/themes/)
- [Backgrounds](/experimental/fluidui/backgrounds/)
- [Motion](/experimental/fluidui/motion/)

**Test and ship**

- [Screenshots and AI agents](/experimental/fluidui/agents/)
- [Tutorial: build with an AI agent](/experimental/fluidui/agent-tutorial/)
- [Build and package](/experimental/fluidui/build/)
- [Phones and tablets](/experimental/fluidui/mobile/)

**Reference**

- [Component gallery](/experimental/fluidui/components/)
- [Components](/experimental/fluidui/reference/components/)
- [Commands](/experimental/fluidui/reference/)
- [State across a rebuild](/experimental/fluidui/rebuild-state/)
- [Known limits](/experimental/fluidui/what-to-expect/)

## Tell us what you find

FluidUI is an experiment, so we want to hear how it goes. Post in the
[Experiments category on GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments).
Say what you tried, what happened and your platform. Screenshots help.
We especially want to hear where these pages stopped working, and what you tried to build
that you could not.

Next: [Install](/experimental/fluidui/install/).
