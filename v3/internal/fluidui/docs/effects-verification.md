# Effects verification

Measured on Apple M4 Max, macOS arm64, Go 1.26.5, with `CGO_ENABLED=0`.
The machine-readable [report](effects-verification.json) records source hashes,
browser version, every CSS comparison, instrumented binary hash and GPU probe
source hashes. These are measurements on this machine, not performance guarantees
for every platform.

## Requirement coverage

| Requirement | Implementation and evidence |
| --- | --- |
| Interruptible hover/focus/checked/pressed transitions | `transitions.go`; `TestTransitionRetargetAndSettle`, `TestTransitionFrameRateIndependence`, `TestPressedFeedbackReversesWhenPointerLeaves`; GPU gallery |
| Popup/menu/dialog/sheet presence, reversal and inert exit | `presence.go`, `menu_effects.go`; presence lifecycle tests; four-side anchor-origin tests; transformed modal GPU clipping checks |
| Layered outer/inset elevation shadows | `surface.go`, `gpudraw/surface_shadow_shader.go`; CSS outer/inset/spread/zero-blur/layered/small-shadow/inset-border/empty-inset cases |
| Gradient fills and borders | `gpudraw/surface_shader.go`; CSS linear/radial/hard-stop/translucent/gradient-border cases |
| Tab/segmented indicators and disclosure chevrons | `selection_effects.go`, `group_controls.go`; `TestSelectionIndicatorMovesAndSnapsWithReducedMotion`; gallery tabs and accordion |
| Scroll-edge fades | `drawScrollContent`, overflow-derived FadeEdges; main gallery list has 16px fades; CSS fade and GPU mask/clipping tests |
| Loading shimmer/reveal | `effects_content.go`; loading visibility/idle/input tests; main gallery Toggle loading example |
| Accordion/layout transitions | `layout_effects.go`; target/display bounds, moving hit tests and clipped collapsed input; gallery card-resize and sibling-motion tests |
| Shared widget transforms | `widget_transform.go`; nested input/slider/scroll/calendar/textarea/splitter tests; native transformed clipping/opacity; gallery Tilt the panel button and slider |
| Reduced motion and idle work | reduced-motion and clock tests; native frozen spinner and 120-update zero-submission checks; one-shot OS preference reader; measured settled gallery below |
| Bounded reusable GPU targets; no production frame readback | `TestCompositionTargetsAreBoundedAndReused`; surface/composition paths submit shaders without pixel reads or CPU bitmap creation; native CSS cases assert zero texture uploads |
| Shared platforms and compatibility | optional backend interfaces preserve `uihost.Backend`; ordinary tests/vet and no-cgo Windows, Linux, WebAssembly builds; native Metal and OpenGL checks on macOS |

The gallery PNG was inspected with the tilted controls, surface samples, tabs,
loading strip, reduced-motion toggle and accordion visible together. The root
interaction test clicks the tilted button and sets its slider to 75.

## CSS comparison

`reference/capture-effects.mjs` renders independent CSS in Chromium, using the
repository's software browser configuration. It captures 18 cases, two themes
and 1×, 1.25×, 2× densities. `TestEffectsMatchCSS` paints the corresponding Go API
calls and compares every pixel, including shadow support and rounded edges.
All 108 comparisons pass on Metal and on OpenGL.

Each case must stay below 1.5 mean absolute RGB channel codes (of 255), and below
6% normalized error after allowing one code value per channel for browser/GPU
blend quantization. The report also retains the raw mean and raw normalized
error, so this allowance cannot hide the unadjusted result. The largest raw mean
was 0.682 codes; the largest normalized error above one code was 4.392%. Dark,
low-contrast shadows have a larger raw relative error despite small absolute
error; these are reported, not omitted. This establishes a bounded visual match,
not bit-identical browser rasterization.

The original distance-only blur overpainted small shadows (64.3% raw relative
error on the small light-theme case). The replacement integrates a Gaussian over
the complete rounded rectangle. Its middle is analytic; rounded caps use
8-point Gaussian quadrature. Inset shadows use the padding edge, and spread
corrects small corner radii, following [CSS Backgrounds §6.1](https://www.w3.org/TR/css-backgrounds-3/#box-shadow).

```sh
node reference/capture-effects.mjs /tmp/fluidui-effects-reference
CGO_ENABLED=0 FLUIDUI_NATIVE_TESTS=1 \
  FLUIDUI_EFFECTS_REFERENCE=/tmp/fluidui-effects-reference \
  EBITENGINE_GRAPHICS_LIBRARY=metal go test ./stage -run TestEffectsMatchCSS -count=1 -v
# Repeat with EBITENGINE_GRAPHICS_LIBRARY=opengl for the OpenGL path.
```

## GPU and CPU measurements

The diagnostic harness runs the actual flex gallery at 772×900 logical pixels,
2× density, for 1,080 updates. Animated mode keeps shimmer active and changes the
tilted panel and selected tab every 90 updates. Idle mode enables reduced motion
and leaves state unchanged. CPU samples begin after 120 updates. GPU analysis
uses a separate 10-second window after two seconds of warmup, with 1,199 complete
engine frames in each run.

| Workload | New scene paints after CPU warmup | CPU repaint median | GPU engine-frame median | GPU engine-frame p95 |
| --- | ---: | ---: | ---: | ---: |
| Animated | 961 | 1.759 ms | 1.212 ms | 3.247 ms |
| Settled / reduced motion | 0 | No repaint | 0.340 ms | 0.351 ms |

Idle mode submitted zero scene draw calls, primitives or texture uploads after
warmup. Displaying the retained target still consumes GPU time. Animated mode
recorded five small texture uploads (1,116 pixels total) while its event text
changed; the standalone surface/transform reference cases upload zero textures.
No per-frame CPU raster or GPU readback is used by these effects.

CPU values measure the renderer's submission callback, not Update time, GPU
execution or input latency. GPU values merge completed command-buffer execution
intervals within each engine frame, including cached presentations. They are not
GPU occupancy or input-to-display latency. No timestamps were invalid or dropped.
These are one capture per mode; they do not establish a before/after speedup.

The diagnostic overlay reads Metal GPUStartTime/GPUEndTime only after the engine
has already observed completion. It adds no waits, status polling, callbacks,
pixel reads, rendering commands or C bridge, and is absent from production builds.
The generator validates source anchors and records original/overlay hashes.

```sh
# Run from the repository root; use a new directory outside the repository.
python3 scripts/metal-timing/prepare_overlay.py --repo . --out /tmp/fluidui-effects-probe
cp scripts/effects-perf.go.txt /tmp/fluidui-effects-perf.go
CGO_ENABLED=0 go build -overlay /tmp/fluidui-effects-probe/overlay.json \
  -o /tmp/fluidui-effects-perf /tmp/fluidui-effects-perf.go
FLUIDUI_METAL_TIMING_OUTPUT=/tmp/effects-animated-gpu.json \
  EBITENGINE_GRAPHICS_LIBRARY=metal /tmp/fluidui-effects-perf \
  -mode animated -output /tmp/effects-animated-cpu.json
python3 scripts/metal-timing/analyze.py /tmp/effects-animated-gpu.json
# Run idle separately with -mode idle and distinct output paths.
```

## Limits

OS motion preferences are read once at startup, not subscribed to continuously.
Applications can update UI.ReducedMotion later. CPU/reference renderers preserve
legacy fallbacks; full gradients, inset shadows, transforms and masks use the
shared GPU backend. Windows/Linux/WebAssembly were compile-checked here; native
pixel/runtime measurements were made on macOS only.
