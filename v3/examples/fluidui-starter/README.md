# fluidui-starter

A name box and a button: bound properties and a click action, in one window. The smallest FluidUI application. It is one `main.go` using the public `pkg/fluidui` packages, with no web frontend.

FluidUI is an opt-in experiment. See the [FluidUI documentation](https://v3.wails.io/experimental/fluidui/).
A built application runs with nothing set.

## Running the example

From this directory:

```bash
go run .
```

The window is drawn on the GPU, so it needs a working graphics driver (Metal, Direct3D, or OpenGL).
To start a project of your own from the same code, run `wails3 init -t fluid-starter -n myapp`.
