# FluidUI project guide

Read the [FluidUI root guide](../AGENTS.md) first. This file scopes work under `fluidui/`.

## Intent

FluidUI is the native GPU-rendered Go UI engine and its widgets, composition/layout code, examples, tooling, and desktop applications. The toolkit itself is `package ui` at `v3/pkg/fluidui`; this folder holds what stays internal: the renderer, the editor, tools, examples and `native/`.

## Project areas

- [`pkg/fluidui`](../../pkg/fluidui) is the public toolkit: `package ui`, with `pkg/fluidui/view` (the view runtime), `pkg/fluidui/window` (the window host), and `skins`, `lucide`, `flow`, `animations`, `media` and `maps` beneath it.
- [`fluidui/`](fluidui/AGENTS.md) holds the Borealis family's remaining widgets, until they join the toolkit.
- `borealis/` is the Borealis skin: themes, metrics, motion and paint, with no widgets.
- `gallery/` holds the galleries, catalogue and demos. It uses only the public API.
- [`constructor/`](constructor/AGENTS.md) is the native app-builder/editor model and UI.
- [`wailsui/`](wailsui/AGENTS.md) is the experimental adapter/host for running native FluidUI from Wails.
- [`integrations/asmr/`](integrations/asmr/AGENTS.md) hosts ASMR documents inside FluidUI as a separate integration.
- `gpudraw/` and `stage/` contain rendering and lower-level UI building blocks.

## How to work here

- Read `README.md` and the closest design/API notes under `docs/` before changing renderer or widget behaviour.
- Respect the separation between GPU drawing, layout/input, components, and application hosts. Keep GPU device and backend initialisation consistent with the existing code.
- `gpu` is FluidUI's graphics engine, a derivative of Ebitengine that is part of the v3 module and is edited by hand like any other package (see `gpu/README.md`). `typesetting` is the text shaper, a derivative of go-text kept and edited the same way (see `typesetting/README.md`). Other ignored local outputs are not source changes.
- Keep FluidUI widget changes in `fluidui/` when they are specific to that library; do not assume every root component belongs to FluidUI.
- Coordinate shared renderer/API changes with ASMR integrations and the Wails FluidUI window where relevant, but do not make FluidUI depend on the Wails module by default.

## Widget families and quality

- Preserve the existing **Australis** appearance and develop **Borealis** (public package `fluidui`) as the original professional desktop visual family. Do not introduce another named widget set unless the user asks for one. Existing NanoUI and Nova consumers remain supported while reusable improvements move into the shared engine.
- Share layout, interaction, text editing, accessibility and icon/content layout. A visual family should supply styling and metrics, not fork those behaviours. Extend the toolkit through existing engine components instead of duplicating them.
- Follow [Widget quality](docs/widget-quality.md) when changing controls. Check light and dark modes, narrow layouts, supplied icons and every affected interaction state in the actual renderer. A screenshot of the resting state does not establish interaction quality.

## CPU performance

- Prefer Go assembly/SIMD for measured CPU-intensive numeric kernels. Keep a portable Go fallback, verify exact results and memory boundaries, and measure the complete calling workload as well as the isolated kernel before retaining an optimisation.
- Keep GPU-suitable rendering on the GPU. Assembly runs on the CPU; it does not remove layout traversal, allocation, or synchronisation costs. Use CPU feature gates for instructions beyond the architecture baseline.

## Drawing under retained frames

On the GPU backend (`gpudraw`), `stage.Stage` records each frame and draws only the regions that changed since the last one; a scroll moves the pixels already drawn (#314). Components need nothing extra to be correct, as long as they:

- Draw only through `Renderer` and backend methods. Never draw on `gpudraw.Backend.Image()` during a frame: that window then stops retaining frames (still correct, but every frame is drawn whole again).
- Use layers (`Renderer.layer`, `DrawLayer`) freely, including drawing into a layer after compositing it in the same frame.
- Composite a texture whose owner knows what changed of it with `DrawTextureChanged`; `DrawTexture` redraws it whole every frame.

When adding a component that draws unusually (its own shaders, textures, layers), run it once with `FLUIDUI_VERIFY_PARTIAL=1`: every frame is checked against a whole drawing, and a difference is logged with the calls drawn at the first differing pixel. `FLUIDUI_RETAINED=0` draws every frame whole. Retained frames are a renderer-layer feature: no component opts in, and none needs to change.

## In scope

- Native rendering engine, widgets, accessibility, animation, examples, tools, and FluidUI applications.

## Out of scope

- ASMR engine internals, except through integration adapters.
- Wails host internals, which belong in `v3/`.
- The web Constructor prototype, which is reference-only under `experiments/constructor-web/`.
