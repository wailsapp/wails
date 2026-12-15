# fluidui-list-detail

A list with a detail pane, with Lucide icons. It is one `main.go` using the public `pkg/fluidui` packages, with no web frontend.

FluidUI is an opt-in experiment. See the [FluidUI documentation](https://v3.wails.io/experimental/fluidui/).
A built application runs with nothing set.

## Running the example

From this directory:

```bash
go run .
```

The window is drawn on the GPU, so it needs a working graphics driver (Metal, Direct3D, or OpenGL).
To start a project of your own from the same code, run `wails3 init -t fluid-list-detail -n myapp`.
