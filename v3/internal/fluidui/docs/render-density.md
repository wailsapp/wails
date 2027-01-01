# Render density

`stage.Stage` can replace its render target when the platform reports a new display density, even if the window's logical dimensions do not change. Widget state, focus, selection and scroll offsets stay in the existing Go UI tree. The final presentation keeps physical pixels sharp; rendering and texture composition remain on the GPU.

## Go API

The original `ResizeRenderer func(int, int) (*Renderer, error)` remains available and keeps its fixed-density behaviour. Opt into density changes with the additive callback:

```go
game.ResizeRendererWithScale = createRenderer // func(w, h int, scale float64) (*australis.Renderer, error)
game.RenderScale = 0                         // follow the platform; positive values fix the density

// Optional for another host or deterministic tests; nil uses Ebitengine's monitor.
game.DeviceScaleFactor = func() float64 { return hostScale }
```

The scale-aware callback takes precedence when both callbacks are set. It receives logical width/height and pixels per logical point. Allocate `ceil(width*scale)` by `ceil(height*scale)` physical pixels and create the renderer using that same scale. `Renderer.Scale()` reports a surface's immutable density. Construct the initial target with `stage.DefaultRenderScale()` for automatic standalone windows, or the chosen fixed value.

The factory must return a new surface and only publish its new `GPUFrame` source after construction succeeds. Return an error without changing that source when allocation fails. `Game` retains the previous surface on an allocation error or nil result, and reports the error from `Update`. After successful replacement it updates measurement/layout, invalidates the retained frame and closes the previous renderer. Application cleanup must close `game.Renderer`, which may differ from the initial renderer.

A factory returning the existing renderer or a different scale is rejected, preventing a closed active surface or repeated rebuilds. A distinct rejected surface is closed. Rounded-up physical pixels are allocation padding. Density-aware drawing uses `UI.DrawViewport(renderer, logicalBounds)` and presentation crops to the logical extent at `Renderer.Scale()`. Custom hosts can use the same method to preserve layout at fractional scales; ordinary `UI.Draw` keeps deriving its layout area from physical dimensions divided by scale. `DrawViewport` does not add a clip or alter the renderer's scale.

Custom painters must also base responsive decisions on logical bounds, not rounded target dimensions. Forma uses `MotionDemo.PaintViewport` with the committed game dimensions before `UI.DrawViewport`; its original `Paint` method remains available for renderer-derived layouts. Editor typography uses that same explicit viewport, so a 767-point window stays below its 768-point breakpoint even when its half-scale target rounds up to 384 physical pixels.

Automatic density is bounded to 0.5 to 2. Invalid monitor samples retain the most recent valid observation, falling back to the initial renderer's density or 1 when no renderer is available. Fixed overrides must be finite and positive; the backend still enforces target dimensions and pixel-allocation limits. Legacy `ResizeRenderer` ignores both new scale configuration fields.

## Scheduling and examples

Size and density share one request, checked by both `Layout` and `Update`. A replacement waits for 40 ms of unchanged observations, with a 100 ms maximum after the first observed change. Repeated unchanged samples do not restart the timer. Returning to the committed size/density cancels the request. This runs on the owning game loop, with no resize goroutine or framebuffer readback.

The gallery, Constructor, Forma motion, Liquid Glass, video and automation demos follow reported density when `--scale` is omitted. Supplying the flag fixes its value, even when it equals the default. For example:

```sh
CGO_ENABLED=0 go run ./cmd/gallery -view controls
CGO_ENABLED=0 go run ./cmd/gallery -view controls -scale 1.25
```

The automation demo retains its fixed 960×680 logical canvas while allowing target-density replacement. The experimental Wails Constructor retains its separate host-driven density path; it does not acquire a dependency on the standalone monitor policy.

## Platform limits and verification

The adapter follows what Ebitengine reports. Its pinned GLFW backend caches monitor identity for roughly one second at 60 TPS, so the resize deadline starts after observation, not after a physical monitor crossing. macOS reports backing pixels per point; Windows reports effective DPI, including fractional values. The current X11 backend supplies a global content scale rather than independent per-monitor densities. In-place OS scale-setting changes and the browser's cached device-pixel ratio may require upstream reporting improvements.

Deterministic tests cover density transitions, fixed overrides, invalid samples, combined resize deadlines, failed allocation and retained interaction state. The opt-in native Metal test replaces real GPU targets using simulated density changes from 1× to 2× and back to 1× and checks physical pixel presentation:

```sh
CGO_ENABLED=0 go test ./stage -run 'Test.*Scale'
FLUIDUI_NATIVE_TESTS=1 EBITENGINE_GRAPHICS_LIBRARY=metal CGO_ENABLED=0 go test ./stage -run TestScaleResizeNative
```

Simulated density tests do not establish physical mixed-monitor behaviour. Actual monitor moves on macOS, Windows and Linux remain manual platform acceptance checks. No performance improvement is claimed without measurements.
