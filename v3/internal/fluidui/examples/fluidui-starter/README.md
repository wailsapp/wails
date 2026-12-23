# Nimbus · FluidUI starter

This is a standalone renderer tutorial. For a new desktop application with Wails windows, docking and lifecycle handling, use the [supported application starter](../../docs/start-here.md).


A complete, runnable desktop app built with only native FluidUI. There is
no Wails host, webview, ASMR, HTML, CSS or JavaScript in this example: `main.go`
opens an Ebitengine window, `gpudraw` renders into a GPU target, and `fluidui`
builds the retained Go widget tree.

Nimbus is a three-pane image-adjustment app: a header with theme toggle, a
sidebar with layers, a custom-painted GPU canvas, and an inspector with sliders
and switches.

The walkthrough is [Build a FluidUI app from scratch](../../docs/fluidui-tutorial.md).
This README is the quick reference for the code in this directory.

## Run it

From `fluidui/`, after the normal native dependency preparation:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-starter
```

On this repository's Linux test host the writable caches are also useful:

```sh
export GOCACHE=/tmp/gocache GOMODCACHE=/tmp/gomodcache
export GOPATH=/tmp/gopath GOSUMDB=off CGO_ENABLED=0
```

A logged-in desktop is required: Linux uses OpenGL, macOS uses Metal and
Windows uses DirectX. `-frames 5` runs a bounded startup smoke test and exits:

```sh
CGO_ENABLED=0 go build -buildvcs=false -o /tmp/fluidui-starter ./examples/fluidui-starter
DISPLAY=:0 /tmp/fluidui-starter -frames 5
```

Write one deterministic PNG through the same GPU renderer:

```sh
DISPLAY=:0 /tmp/fluidui-starter -capture /tmp/nimbus-dark.png
DISPLAY=:0 /tmp/fluidui-starter -dark=false -capture /tmp/nimbus-light.png
# optional 2x target: add -scale 2
```

`-capture` implies a bounded run. The image is read once from the completed
offscreen GPU target; normal presentation never reads the framebuffer back.

## What to try

- Toggle **Dark** in the header. The canvas, panels, native controls and
  retained tab content all switch without losing edits or focus.
- Drag **Exposure**, **Saturation** and **Glow** and watch the custom-painted
  canvas change.
- Toggle **Show grid** in the inspector or with the grid icon in the panel
  header; both stay in sync.
- Switch between **Canvas** and **Notes** tabs. The textarea keeps its content.
- Open **Export** to use a modal dialog; cancel or queue the export and read the footer.
- Tab/Shift+Tab through controls, use arrows on sliders, Enter/Space to
  activate, and Escape to dismiss the dialog.
- Resize the window between 960×700 and 1920×1200.

## Files

| File | Responsibility |
| --- | --- |
| `main.go` | Flags, window, GPU device verification, `gpudraw`/`stage.Stage` host, capture |
| `app.go` | State, widget tree, custom canvas painting, theme switching and callbacks |
| `app_test.go` | State, dialogs, reset, navigation and layout tests without a window |

## Tests

```sh
CGO_ENABLED=0 go test -buildvcs=false ./examples/fluidui-starter
CGO_ENABLED=0 go vet -buildvcs=false ./examples/fluidui-starter
```

The test process never creates an Ebitengine window or GPU device. `newStudio`
builds and lays out the retained tree, and callbacks are exercised directly.
Window/GPU startup is covered by `-frames 5`, and the repository's `gpu_pixels`
tests verify the FluidUI renderer's pixels.

## API notes

- The example imports only public packages: `github.com/wailsapp/wails/v3/pkg/fluidui` (the
  historical package name is `Australis`, aliased to `ui`), `fluidui`, `stage`,
  `gpudraw` and `assets`. It deliberately avoids `internal/` packages, so the
  host pattern is copyable.
- `renderSurface` duplicates the tiny public-API resize helper used by the
  demos. It keeps one backend and renderer across ordinary resizes and replaces
  them together on a display-density change.
- `gpu.DebugInfo`/`gpu.ReadDebugInfo` come from the pinned Ebitengine host
  patch in `gpu`. They are optional diagnostics; widget and
  renderer code do not need them. If you copy the app outside this prepared
  module, remove `verifyGPU` or supply equivalent driver evidence.
- `Renderer.Image()` panics by design. Intentional readback uses
  `Backend.Image()` and `ReadPixels`, as `saveFrame` does for `-capture`.
- Every widget mutation and every callback runs on the UI/update goroutine.
  With `OnDemand: true`, call `game.Invalidate()` for programmatic changes made
  outside normal input dispatch. `setStatus`, `setGrid`, `reset` and
  `selectSection` show the pattern; `Game.SetTheme` invalidates itself.
