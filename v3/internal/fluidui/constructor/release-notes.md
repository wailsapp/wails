# What's new in FluidUI

## FluidUI

- FluidUI draws a window's whole interface on the GPU, from Go. Its package is `github.com/wailsapp/wails/v3/pkg/fluidui`, and a window opens with `app.Window.NewFluidUIWindow`. New projects start from `fluid-starter`, `fluid-sidebar` and the other `fluid-` templates.
- It is an experiment: turn it on with `WAILS_EXP_FLUIDUI=1`, or with `native: true` in a project's `wails.yaml`.

## Constructor

- Lay out your app's screens, connect them to Go, test them and package the app. The Start screen has six short tutorials.

## Move between screens

- Pages can move from one to the next in one movement. A card on one page grows into the header of the next. Select a pages node and open Motion to tune it, and press Play to see it.

## Build with an AI agent

- A tutorial shows how to connect a coding agent. It creates an application, adds components and presses what it built, in Go or in views.
- `wails3 mcp` is the one command to connect. Add it to your agent and it can create projects, draw them, edit views and build.
- Agents can read what the app logged with the `logs` tool, and measure how smoothly a window draws with `frame_timing`.
- An agent can work in Constructor while you watch, alongside a session started with `WAILS_FLUIDUI_MCP`.

## Setup and text

- With FluidUI on, `wails3 setup` opens its wizard in a native window. `wails3 setup --browser` opens the web wizard instead.
- Text can use macOS font smoothing: `window.FontSmoothing(fluidui.FontSmoothingMacOS)`.

You can read this again from Help, What's New.
