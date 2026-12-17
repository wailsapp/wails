# What's new in FluidUI

## A new name

- The toolkit is now FluidUI. Its package is `github.com/wailsapp/wails/v3/pkg/fluidui`, and a window opens with `app.Window.NewFluidWindow`. The templates are `fluid-starter`, `fluid-sidebar` and the rest.
- A project made before the rename moves across with `wails3 migrate fluidui`. To have an AI agent do it and check the result, give it what `wails3 migrate fluidui --prompt` prints.

## Move between screens

- Pages can move from one to the next in one movement. A card on one page grows into the header of the next. Select a pages node and open Motion to tune it, and press Play to see it.

## Build with an AI agent

- A new tutorial shows how to connect a coding agent. It creates an application, adds components and presses what it built, in Go or in views.
- `wails3 mcp` is the one command to connect. Add it to your agent and it can create projects, draw them, edit views and build.
- Agents can read what the app logged with the `logs` tool, and measure how smoothly a window draws with `frame_timing`.
- An agent can work in Constructor while you watch, and a session started with `WAILS_FLUIDUI_MCP` keeps working alongside it. Before, New component's agent step stopped that session answering.

## Faster and lighter

- Constructor now idles at about 2% of a core. It used to idle at about 68%.

## Port an existing Wails app

- A new skill, `wails-fluidui-port`, turns a Wails application's web frontend into a native FluidUI window and leaves your Go services as they are.

## Setup and text

- `wails3 setup` opens its wizard in a native window. `wails3 setup --browser` opens the web wizard instead.
- Text can use macOS font smoothing: `window.FontSmoothing(fluidui.FontSmoothingMacOS)`. The default is unchanged.

You can read this again from Help, What's New.
