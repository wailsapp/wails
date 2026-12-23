# Go + GPU Lucide gallery

A runnable example of FluidUI's Lucide API. It shows 24 icons from the 1,866-icon catalogue, theme-inherited and explicit colours, sizes from 12 to 48 logical pixels, and the difference between scaled and absolute stroke widths.

![Native Go Lucide gallery](preview.png)

## Run

Requires Go 1.26.5 or newer, Python 3 for the initial dependency preparation, and a logged-in graphical desktop on macOS or Linux. From the repository root:

```sh
CGO_ENABLED=0 go run ./examples/lucide
```

The renderer uses Go and GPU shaders, with Metal by default on macOS. It requires no C bridge, Cgo, Skia, Rust, browser, or Node runtime. Close the window to exit.

The example loads `assets/Inter.ttf` relative to the repository root. Use `--scale 1` for one physical pixel per logical pixel; the default `--scale 2` renders at Retina density.

To export one actual GPU-rendered frame and exit:

```sh
CGO_ENABLED=0 go run ./examples/lucide --capture /absolute/path/lucide.png
```

The output directory must exist. GPU readback is used only for this explicit capture option; ordinary drawing stays on the GPU.

## API shown by the example

```go
err := renderer.DrawIcon(
    australis.Rect{X: 20, Y: 20, W: 24, H: 24},
    lucide.Search,
    australis.IconOptions{}, // Theme foreground; Lucide's default stroke.
)
```

Set `IconOptions.Color` for an explicit colour, `StrokeWidth` for a custom stroke, or `AbsoluteStrokeWidth: true` to keep the stroke width fixed as the icon grows. `main.go` contains the complete example, including window setup, GPU backend ownership, painting, and optional PNG capture.

See the [Lucide API and validation guide](../../docs/icons.md) for flex-layout icons, dynamic lookup, catalogue generation, browser comparisons, and rasterisation tolerances. Redistribute the [Lucide license](../../../../pkg/fluidui/lucide/LICENSE) and [hairline algorithm notice](../../gpudraw/SKIA-LICENSE) with the library.
