# gpu

FluidUI's graphics engine: the GPU backends (Metal, DirectX 11/12, OpenGL and
OpenGL ES, WebGL), the Kage shader compiler, the texture atlas and command queue,
text shaping, and IME text input.

## A derivative work of Ebitengine

This package is a modified copy of [Ebitengine](https://github.com/hajimehoshi/ebiten)
v2.10.4, Copyright the Ebitengine Authors, used under the Apache License, Version
2.0. The license is in [LICENSE](LICENSE), and the third-party code Ebitengine
bundles keeps its own licenses, listed in [NOTICE.md](NOTICE.md). Files that came
from Ebitengine keep their copyright headers, and many of them have been changed
for FluidUI; the repository's history records each change. FluidUI's additions
include the `fluid_*.go` files and the `hostinput`, `hostscroll` and `hosttouch`
packages.

What changed from Ebitengine:

- It lives in the Wails v3 module as `internal/fluidui/gpu` (package `gpu`), not
  as `github.com/hajimehoshi/ebiten/v2`, so an application needs no `replace`
  line. `text/v2` is `text`, and `exp/textinput` is `textinput`.
- A Wails window can host it: the window and its event loop belong to Wails, and
  the engine draws each frame it is asked for (the hosted Metal, DirectX, OpenGL
  and mobile backends). Presentation, resizing, text input, touch, scrolling and
  the browser backend have changes that support that.
- What FluidUI does not use is gone: audio, gamepads and vibration, the VM guest,
  the console ports (Nintendo, PlayStation, Xbox GDK), `ebitenutil`, `colorm`,
  text v1, the mobile build tool, the examples and upstream's repository files.

It is maintained here, by hand. Fixes from upstream Ebitengine are taken one at a
time, not by rebasing.

## Testing

The engine's test packages open a window, so they need a display. Where there is
none, such as a Linux CI runner or an SSH session, they skip; set
`FLUIDUI_NATIVE_TESTS=1` to run them anyway.

A Linux machine runs the OpenGL driver's tests and the hosted-window tests in
`internal/ui` (`fluid_host_*_test.go`). Those build for Windows and macOS too, and
cover the shared input handling, window activation, frame start and capture
sizing; closing a window and submitting a frame need a real driver. Nothing on
Linux runs the DirectX or Metal drivers, or the hosted Windows and macOS entry
points. Before a release, on a machine with a display:

- **Windows:** `go test ./internal/fluidui/gpu/...` with DirectX 11, the version
  hosted windows require and the driver's default, then again with
  `EBITENGINE_DIRECTX=version=12`, the other version the driver keeps. Run one
  FluidUI application in a Wails window and type into a text field, including with
  an IME.
- **macOS:** `go test ./internal/fluidui/gpu/...`, and the same application check
  with Metal.
- **Cross-compiling** is the least to do on every change to `internal/ui` or the
  drivers: `GOOS=windows go vet` and `GOOS=darwin CGO_ENABLED=0 go vet -tags purego`
  on the changed packages.
