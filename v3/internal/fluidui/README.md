# FluidUI

[Start here](docs/start-here.md): one Wails application template, a searchable two-family catalogue and the integrated live inspector. Run `CGO_ENABLED=0 go run ./cmd/fluidui-demo --component rich-text --inspect` to try it.

[Native grid layout](docs/grid-layout.md) provides shared tracks, spanning cells,
responsive forms and first-text-baseline alignment alongside the flex engine.
[Shared control morphs](docs/shared-morph.md) move live controls between containers
while preserving editing state and matching the displayed geometry for input.
[Structural control morphs](docs/structural-morph.md) combine or split actual controls,
with explicit state transfer and saved A/B endpoints in the same inspector.

Native GPU-rendered Go widgets and the Forma motion playground. The project was extracted from the Wails rendering experiment; it runs independently of the Wails checkout.

New widget work focuses on two existing visual families: **Australis**, preserving the familiar Australis appearance, and **Borealis** (package `fluidui`), an original professional desktop visual system used by the Wails workbench. Both share the native interaction and rendering engine. See [Widget quality](docs/widget-quality.md) for ownership, design conventions and verification; older widget packages remain available to their existing consumers.

All applications, scene previews and PNG/animation exports use `gpudraw` through Ebitengine. Windows requires DirectX (Direct3D 11 by default), macOS requires Metal, and Linux requires OpenGL. Startup verifies the device actually initialized by the graphics driver and fails on an unknown device, conflicting backend request, or implicit software fallback. There is no Skia/Cairo selection or CPU raster fallback in the application commands.

Layout, input and particle simulation run in Go. GPU shaders draw geometry, particles, clipping, shadows and transparency into GPU targets. Text uses Go shaping and cached glyph textures; initial glyph rasterization occurs on the CPU, followed by GPU composition. Normal window presentation has no full-window CPU bitmap, pixel upload or framebuffer readback. Explicit PNG exports read the completed GPU target once per requested frame.

**[Borealis](docs/fluidui.md)** is the original native component library for professional desktop tools, with graphite and porcelain surfaces, a restrained iris accent and compact controls. Run `CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo` for the application demo: a searchable project list, persistent inspector, tasks, files and settings with session-local state. It uses Inter and the shared Borealis light theme; add `--dark` for dark mode. Use `--study=morphs` to combine selected layer editors into a shared control and split them back, `--study=transitions` for coordinated layout, appearance effects, component morphs and a reusable GPU transition editor, `--study=controls` for the matched widget comparison, `--study=workspace` for the stock workspace, `--gallery` for the full interactive component gallery or `--workspace` for the dockable workspace. All command modes use Inter. For a desktop application, use the [supported Wails starter](docs/start-here.md). [Build a FluidUI app from scratch](docs/fluidui-tutorial.md) and [`examples/fluidui-starter`](examples/fluidui-starter) teach the standalone renderer.

[Animations](docs/animations.md) ports the implementation ideas of the JavaScript and CSS motion libraries into the shared renderer: CSS cubic-bezier/steps easing, spring physics, keyframes, timelines, observable motion values, variants and orchestration, drag and pointer gestures, scroll/in-view, layout FLIP, per-glyph text fly-in, animated foreground colors, compositor filters, screen wipes and AnimatePresence-style exits. Native FluidUI widgets and the optional ASMR HTML surface use the same composition and GPU text paths. The package also includes 97 named presets (ported from Animate.css 4.1.1) and a position-aware timeline builder; see the [animations guide](docs/animations.md). Run `CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-motion` for the kitchen-sink tour.

[Spatial controls](docs/transforms.md) adds perspective, tilt, skew and backface handling to live widgets, with matching pointer, caret and accessibility geometry. Run `CGO_ENABLED=0 go run ./cmd/fluidui-demo --component projection` to try the panel.

**[Workflows](docs/flow.md)** ports React Flow's node/edge model and geometry to Go. `fluidui.NewFlow` renders an interactive workflow canvas (pan, zoom, node drag, marquee selection, handles, connections, minimap, controls, culling); `flow.HTML` serializes the same graph for the ASMR HTML renderer and `integrations/asmr/cmd/flow-html` writes a static PNG. Run `CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio` for a full demo with a palette, live inspector, theme switching and versioned JSON save/load.

**[Maps](docs/maps.md)** adds OpenStreetMap-backed geospatial views. `shared/maps` owns Web Mercator projection, camera fitting and fly-to, slippy tiles and caching, Photon/local geocoding, a software renderer and a script-free HTML serializer. `fluidui.NewMap` draws the scene natively. Open it in the Borealis gallery with `--gallery --section=maps`; `examples/fluidui-maps` is the larger city explorer with instant autocomplete and Enter-to-fly. `integrations/asmr/cmd/map-html` renders the same city through the HTML renderer.

**[Nova](docs/nova.md)** is a separate dark-mode component set extracted from a macOS-inspired widget mock. It provides a midnight-blue theme and native wrappers for the mock's buttons, fields, selection controls, menus, tabs, status, and card surfaces.

The [public custom element API](docs/custom-elements.md) lets sibling Go widget packs implement native measurement, layout, painting, input and accessibility. Run `CGO_ENABLED=0 go run ./examples/custom-element` for a standalone example.

The optional [ASMR integration](integrations/asmr/README.md) embeds HTML/CSS documents alongside native FluidUI widgets, using GPU texture composition and retained docking. Its hybrid demo builds against a local ASMR renderer checkout.

Three working desktop utilities are also included: **File Explorer**, **Text Compare**, and **JSON Inspector**. See [the utility guide](docs/utilities.md) for launch commands, reusable tree/document/diff APIs, and the component gaps they reveal.

[Syntax highlighting](docs/syntax.md) covers Go, JSON, JavaScript/TypeScript, Python and shell in editors, document views and diffs, with a dependency-free lexer and amd64/ARM64 Go-assembly scanners.

The [Lucide port](docs/icons.md) provides 1,866 typed icons, GPU path rendering, and a reproducible comparison against `lucide-react`. Run `CGO_ENABLED=0 go run ./examples/lucide` for the [native icon gallery example](examples/lucide).

[MCP app automation](docs/automation.md) lets agents take screenshots and videos, use virtual mouse/keyboard input, and add or replace live components. Start the gallery with `--mcp=127.0.0.1:8765` for a local endpoint, or `--mcp=stdio` for a client-launched app.

Run `CGO_ENABLED=0 go run ./cmd/automation-demo` for a live MCP rehearsal with a gliding cursor, click rings, and translucent keycaps that accumulate and fall away. It records the first pass at native Retina resolution.

Run `CGO_ENABLED=0 go run ./cmd/constructor` for the [native Constructor visual editor](docs/constructor.md): animated tabbed workspaces, nested docking and floating groups, a grouped library, editable property lists, color picking, undo/redo, and native preview. It includes all 57 prototype catalogue entries plus the native color picker and preserves version-1 `constructor.json` projects. The [workspace package](workspaces/README.md) is reusable independently.

Run `CGO_ENABLED=0 go run ./cmd/gallery --view=colorpicker` for inline and popover color pickers. [Video playback](docs/video.md) provides a mockable player, reusable GPU texture, and configurable controls; `CGO_ENABLED=0 go run ./cmd/video --source /path/to/movie.mp4` uses native AVFoundation playback on macOS.

The [Wails native host](wailsui/README.md) runs FluidUI inside Wails-owned windows with services and events. Linux uses a GTK4 `GtkGLArea` and hardware OpenGL/OpenGL ES; macOS uses a CAMetalLayer; Windows uses Direct3D 11 with a DXGI swapchain per window. Native content creates no webview or GLFW window. The Wails `fluidui` template provides the [desktop application starter](docs/start-here.md) for all three platforms. See [host capabilities](docs/host-capabilities.md) for tested behavior and remaining limits.

The optional [reactive state and binding API](docs/reactivity.md) adds scoped signals, derived values and automatic invalidation to retained widgets. The [shared test driver and CLI](docs/testing.md) run the same interaction scenario headlessly or in a live GPU window. [Matched workloads](docs/benchmarks.md) report state-management and rendering costs separately. See the [host capability matrix](docs/host-capabilities.md) for platform boundaries and [native accessibility](docs/accessibility.md) for opt-in adapters.

## Quick start

For the experimental WebAssembly host, run `python3 scripts/browser.py --serve`.
See [browser development and verification](docs/browser.md) for supported entry points and remaining limitations.

Install Go 1.26.5 or newer. On macOS or Linux, run in a logged-in desktop session, from
`v3/internal/fluidui` in a Wails checkout:

```bash
CGO_ENABLED=0 go run ./cmd/motion --shape wails
# Or launch the complete native component catalog:
CGO_ENABLED=0 go run -buildvcs=false ./cmd/catalog --dark
```

To build a standalone FluidUI desktop app with no Wails, ASMR, HTML/CSS or browser, follow [Build a FluidUI app from scratch](docs/fluidui-tutorial.md) or run the complete starter:

```bash
CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-starter
```

`gpu` is the graphics engine, a derivative of Ebitengine kept in the v3 module and edited directly (see `gpu/README.md`). `typesetting` is the text shaper, a derivative of go-text kept the same way (see `typesetting/README.md`), so a checkout builds with Go alone. macOS uses Metal, Windows uses DirectX, and Linux uses OpenGL. All project source, tests, shader code, assets, dependency lockfiles, CPU reference backends and build scripts are included. Generated binaries, downloaded native dependencies, node_modules and local diagnostic artifacts are excluded from Git. GPU builds require no Skia or Rust toolchain.

Local experimental port of the official New York v4 components with neutral light and dark themes. The module is independent of Wails' webview runtime. UI state, layout, interaction handling and callbacks live in Go. The live Forma application and gallery default to GPU rendering through Ebitengine: shaders draw widget geometry, particles, clipping, shadows and transparency into GPU render targets. Text uses Go shaping and cached glyph textures; first-use glyph rasterization happens on the CPU, followed by GPU composition. macOS, Linux and Windows builds use `CGO_ENABLED=0` and purego for native graphics calls. The live GPU path requires neither Skia nor Rust. Skia and Cairo/Pango remain explicit CPU reference backends for offline comparisons.

The port now includes all 64 families in the current shadcn component catalog, including charts, data tables, drawers, sidebars, navigation menus, questionnaires, notifications and conversation components. The searchable `cmd/catalog` application provides a live example for every family in light and dark themes. See [the component API reference](docs/components.md) for the complete mapping, lifecycle requirements and scope.

Use typed `NewButton`, `NewInput`, `NewCard` and other constructors to compose `Element` trees, then register them with `UI.AddTree`. Callbacks receive typed values; nesting supplies parent IDs. Components that manage collections or multiple roots use `UI.AddDataTable`, `UI.AddDrawer`, `UI.AddToaster` and similar methods returning typed controllers. The lower-level Widget API remains available.

Family coverage is separate from pixel fidelity and complete upstream variant coverage. The original 21 browser reference scenes still provide 84 desktop comparisons across neutral light/dark themes at 1×/2× density. The interim target is at most 1% differing pixels per reference scene; it has not been established across the catalog. Exact pixel identity remains a refinement target.

The full test suite also exercises the optional Cairo backend and needs the system Cairo, Pango and fontconfig libraries. Skia-specific tests skip when its optional library has not been built. Browser reference checks use `npm ci` in `reference/` and an installed Chrome executable (`CHROME` overrides `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome` on macOS and `/usr/bin/google-chrome` on Linux).

### Windows

In PowerShell, with Git and Go installed:

```powershell
.\scripts\setup-windows.ps1
.\artifacts\motion.exe --shape wails
.\artifacts\gallery.exe -dark
.\scripts\test-windows.ps1 -Desktop
```

Setup downloads checksum-verified portable Python into `native/python`, prepares Ebitengine and builds the application commands under `artifacts/`. It does not modify the system Python or install CPU raster dependencies. `-BrowserReference` optionally installs browser comparison tooling. Historical CPU libraries require the separate explicit `-ReferenceCPU` option; they are never application dependencies.

The Windows gate separates unit checks from actual rendering. Hardware cases require a verified initialized DirectX device with `software=false` and positive GPU backend draw submissions. PNG cases explicitly use WARP and require completed framebuffer readbacks; those counts are separate from hardware runs. It checks gallery scenes in both themes, GPU PNG exports at 1x/2x, all motion studies, the interaction/resize exercise, and a deterministic GPU export tour. `-Desktop` checks native keyboard/mouse input, resizing and window captures on an unlocked interactive desktop. Reports are written under `artifacts/windows`. CPU reference test counts and browser fidelity comparisons cannot satisfy this gate.

```powershell
.\artifacts\render.exe --software -dark -png artifacts/gallery-gpu.png -diagnostics artifacts/gallery-gpu.json
.\artifacts\gallery.exe --software -dark -png artifacts/gallery-preview.png
.\artifacts\motion-render.exe --software --shape wails --png artifacts/motion-gpu.png
.\artifacts\motion.exe --software --shape wails --frames 30 --capture artifacts/fluidui.png
# Optional separate software shader test; excluded from hardware case totals:
.\scripts\test-windows.ps1 -TestOnlySoftware
```

Windows clipboard operations use native Unicode text. Clipboard tests run on a private window station and preserve the user's clipboard. The visible desktop app requires hardware by default. `--test-only-software` explicitly selects Windows WARP or Linux llvmpipe for bounded tests; it is refused for unbounded interactive runs and unsupported on macOS. An inherited WARP/software environment request without this flag fails clearly. WARP executes GPU shaders in software; it is not a CPU widget raster backend and is never hardware validation.

On the tested Linux/NVIDIA desktop, `python3 scripts/motion-gpu-supervisor.py --shape wails` runs the built `artifacts/motion` binary with a kernel-log monitor. `--exercise` runs the bounded interaction checks and `--smoke` runs the bounded animation check. It stops its child on a detected NVIDIA fault and does not restart it. The historical CPU comparison benchmark source is retained in `scripts/motion-wails-perf_test.go.txt`.

## Themes

Themes are complete Go values, based on [shadcn's semantic tokens](https://ui.shadcn.com/docs/theming). `NeutralLight()` and `NeutralDark()` remain the defaults. `ThemePresets()` lists 66 built-in palettes: 24 from shadcn and 42 from [tweakcn](https://tweakcn.com/), including Catppuccin, Cyberpunk, Claude, Neo Brutalism, Violet Bloom and Sage Garden. Every preset has light and dark modes; `preset.Label()` returns its display name.

```go
theme, err := australis.NewTheme(australis.ThemeBlue, australis.DarkMode)
if err != nil {
    return err
}
theme.Radius = 12 // logical pixels; zero gives square token-based corners
theme.Secondary = australis.RGB(0x243047)
theme.SecondaryForeground = australis.RGB(0xf8fafc)
theme.Chart[0] = australis.RGB(0x38bdf8)

// From a UI event callback; game is your *stage.Stage.
if err := game.SetTheme(theme); err != nil {
    return err
}
```

`Theme` includes background/foreground pairs for the page, cards, popovers, primary, secondary, muted and accent surfaces; destructive colors; border/input/focus colors; five chart colors; and independent sidebar tokens. `RGB(0xrrggbb)` constructs an opaque `image/color.NRGBA`. Use `color.NRGBA` directly for alpha; fully transparent black is a valid token. Copy a theme before editing it. Presets and chart arrays do not share mutable caller-visible storage.

Paint methods such as `Renderer.Fill`, `Border`, `Text` and `Polygon` accept standard `color.Color` values, including `color.NRGBA64`. `color.RGBA` and `color.RGBA64` use Go's premultiplied channel semantics. Component paint opacity remains fractional through GPU vertex submission. `Renderer.WithOpacity` composites overlapping children as one group; the final group texture tint uses Chromium's normalized-byte modulation, applied once per group. Theme fields remain value-based `color.NRGBA` tokens.

Custom `GPUBackend` implementations must update their paint arguments from `color.NRGBA` to `color.Color` and consume or copy color components before returning. Existing callers passing `color.NRGBA` continue to compile. For high-volume custom particle loops, reuse color pointers or prebuilt `color.Color` values outside the loop: converting a changing color value to an interface can allocate. The built-in particle painters reuse color storage.

GPU/browser blend rounding still differs in some low-alpha and overlapping paint cases; [issue #30](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/30) tracks the remaining pixel discrepancies. Regenerate CSS samples with `node reference/paint-opacity-check.mjs --update` and review the fixture diff. The `gpu_pixels` test tag verifies a software device before executing the corresponding shader tests; its browser-opacity comparison currently reports these discrepancies.

`Theme.Radius` is 10 logical pixels for shadcn presets; tweakcn presets retain their upstream radius, converting `rem` at 16 logical pixels per rem. `theme.Corner(RadiusSM)` through `Radius4XL` derive the 0.6×, 0.8×, 1×, 1.4×, 1.8×, 2.2× and 2.6× radius scale. Token-based component corners, clipping, shadows and focus outlines follow the theme. Circles, pills and explicitly supplied image/shape radii retain their own geometry. Secondary actions and hover accents use separate tokens; card and popover children inherit the matching surface foreground. Sidebar tokens apply in both desktop and mobile sheet layouts. Explicit chart-series colors override the theme palette.

`game.SetTheme` validates the theme and invalidates its retained frame without replacing the renderer, font/shader caches or GPU textures, or resetting input, selection, focus and scroll state. Call it on the UI goroutine, just like widget mutations. Drawing directly through `Renderer` uses `renderer.SetTheme(theme)` followed by a repaint. Existing `renderer.Theme` assignments remain available but do not invalidate an on-demand host. Applications own their light/dark preference and persistence; automatic OS-theme observation and CSS-file import are not implemented.

The native catalog has palette, radius and light/dark controls. Choosing a different palette applies its radius; mode changes preserve manual radius adjustments. Changing themes retains the current example and its input. For a custom catalog host, set `catalog.OnThemeChange = game.SetTheme`. The mode button uses the selected built-in palette; for a custom palette value it starts from Neutral.

```bash
CGO_ENABLED=0 go run -buildvcs=false ./cmd/catalog --component card --theme blue --dark --radius 12
CGO_ENABLED=0 go run -buildvcs=false ./cmd/catalog --component card --theme catppuccin --dark
CGO_ENABLED=0 go run -buildvcs=false ./cmd/catalog --list-themes
```

Use `australis.NewTheme(australis.ThemeCatppuccin, australis.DarkMode)` for the same preset in an application. The tweakcn import includes all semantic colors, destructive foregrounds, chart/sidebar tokens and radius. Its font families, custom shadows, spacing, tracking and CSS rules are retained in the source snapshot but are not applied by the native renderer. The application keeps its configured font and New York shadow/spacing rules; this is not full visual parity with tweakcn's browser preview.

Preset data is saved in `reference/upstream/theme-presets.json` and `reference/upstream/tweakcn-presets.json`, with licenses in `assets/shadcn-LICENSE.txt` and `assets/tweakcn-LICENSE.txt`. The tweakcn snapshot records the pinned catalog commit and registry fetch time; registry endpoints themselves are mutable. Regenerate `theme_presets.go` offline with `python3 scripts/generate-themes.py`. To refresh tweakcn from its public registry, run `python3 scripts/import-tweakcn.py` first, inspect the snapshot changes, then regenerate and run the tests. Pass `--commit <full-upstream-sha>` to import a newer preset catalog. The refresh does not install JavaScript packages, fonts or CSS.

OKLCH inputs are converted into the renderer's 8-bit sRGB colors with channel clipping; wide-gamut browser perceptual mapping is not reproduced. The application uses the generated Go data and performs no CSS parsing or network access for themes.

## macOS checks and reference backends

The GPU applications run without Homebrew libraries. To run the full Go test suite and use the optional Cairo reference backend, install `brew install cairo pango fontconfig`. To build the Skia/Fontations reference backend as well, install Xcode Command Line Tools and `brew install harfbuzz libpng pkgconf rust`, then run `python3 scripts/build-fontations.py`. Its Darwin library keeps the `native/skia/chromium/libskia.so` compatibility filename but contains a native Mach-O dynamic library.

Run `python3 scripts/check-macos.py` to prepare Ebitengine, build the application commands, run GPU-related unit tests and vet, then launch bounded Metal checks. It includes native Retina pixel and glass/motion shader regressions, all four motion studies in both themes, the interaction and logical-resize exercise, all 22 gallery views in both themes at 1× and 2×, and the three glass studies at both scales plus reduced transparency. Windows close automatically. Logs, motion submission diagnostics, and the final case list are written to `artifacts/macos/`. The check requires a logged-in desktop session. It does not run the optional CPU reference tests or full-frame exports. These checks exercise shader execution and Go interaction logic; physical keyboard/mouse input, window dragging, and full-scene pixel fidelity need their corresponding interactive or reference checks.

`--software` and GPU PNG capture use Linux Mesa or Windows WARP and are unavailable on macOS. Use `reference/cpu/render` or `reference/cpu/motion-render` with the optional Skia backend for offline PNG export. The NVIDIA journal supervisor and X11 resize-capture script are Linux-specific; invoke the native applications directly on macOS.

The live applications follow the current display density (up to 2×), rebuilding GPU targets when the window moves between densities, even if its logical size stays unchanged. Window sizes and pointer coordinates stay in logical points; themes, focus, selection and scrolling survive the move. Ordinary resizes retain font/shader caches. Where available, an explicit `--scale 1` or `--scale 2` fixes the density; bounded captures also keep their startup density. Linux uses the density reported by the graphics host, which can be a shared desktop scale under X11/Xwayland.

Custom hosts opt in with `Game.ResizeRendererWithScale(width, height, scale)`, which takes precedence over the original `ResizeRenderer` callback. `Game.RenderScale == 0` follows the monitor; a positive value fixes the density, bounded to 0.5–2. The callback must update its `GPUFrame` source only after successfully creating the replacement; `Game` then retires the previous renderer. Invalid or temporarily missing monitor density retains the last valid scale, falling back to 1× at startup. Dimensions and density use the same immediate resize path, without a debounce.

Historical macOS evidence from before the GPU-only export/device-policy correction (not a revalidation of this revision):

Validated on macOS 26.4.1 / Apple M4 Max with Go 1.26.5: all 104 native Metal cases, the Retina pixel regression, full Go tests and vet passed. Glass and motion shader regressions also passed with OpenGL selected. macOS amd64 and Linux amd64 cross-builds passed; focused amd64 motion-ordering tests ran under Rosetta, but full native amd64 and Linux runtime validation was not performed. The earlier macOS port additionally passed all 84 CPU/browser comparisons (worst 0.91% differing pixels) and all 385 browser layout cases, and built and exercised both optional reference libraries.

## Liquid Glass surfaces

The independent Liquid Glass material uses GPU shaders for backdrop capture, reduced-resolution separable blur, convex magnification, edge refraction, saturation, tint, directional highlights and a soft shadow. It uses no Apple material APIs. Children paint after the material and stay sharp.

```go
saturation := 1.5 // 150%; 0 is grayscale, 1 preserves backdrop saturation.
err := fluidui.Add(&australis.Widget{
    ID: "toolbar", Kind: australis.FlexKind,
    Flex: &australis.FlexStyle{
        Width: australis.Px(360), Height: australis.Px(64),
        Padding: australis.AllEdges(12), Gap: 8,
    },
    Glass: &australis.GlassOptions{
        Variant: australis.GlassRegular, Radius: 32,
        Thickness: 18, BevelRadius: 14,
        Saturation: &saturation,
    },
})
// Add ordinary children with Parent: "toolbar".
```

`Glass` can be applied to any widget as its surface effect. It preserves rounded clipping for drawing and hit testing, derives lighting from pointer/press state, and resolves backdrops inside opacity groups. Built-in controls keep their text and indicators sharp while the glass replaces their ordinary surface fill. `GlassClear` reduces tint and scattering while retaining refraction. A nil `Saturation` selects the preset (1.5 regular, 1.3 clear); explicit values are clamped to 0–3. `ReducedTransparency` and backends without the optional glass capability use an opaque themed surface. Accessibility preferences are explicit application settings, not automatically read from the OS. The existing GPU clip nesting limit is 16.

`Radius` rounds the container's outline. `Thickness` controls perceived optical depth through refraction, magnification and shadow. `BevelRadius` controls the width of the curved edge and its highlights. Thickness and bevel use logical pixels, default to 11 and 9 when zero, and clamp positive values to 0.5–64. These are independently adjustable shader approximations, not physical ray tracing or measured Apple parameters. The demo exposes both controls alongside saturation.

Custom painters can use `Renderer.LiquidGlass(bounds, options)` or `Renderer.LiquidGlassGroup(regions, options)`. A group accepts up to eight `GlassRegion{Bounds, Radius}` surfaces; `MergeDistance` controls their smooth joining in logical pixels. They share one captured backdrop and optical surface. The group painter does not create widget/input regions or clip later content. Larger groups use the documented opaque fallback.

```bash
CGO_ENABLED=0 go run ./cmd/liquid-glass
CGO_ENABLED=0 go run ./cmd/liquid-glass --scene music
CGO_ENABLED=0 go run ./cmd/liquid-glass --scene optics --scale 2
CGO_ENABLED=0 go run ./cmd/liquid-glass --animate --thickness 24 --bevel-radius 18
CGO_ENABLED=0 go run ./cmd/liquid-glass --software --scene optics --frames 8 \
  --capture artifacts/glass-optics.png
```

The live shader path has no CPU pixel readback. The explicit, bounded `--software --capture` diagnostic exports shader output on verified Mesa or WARP, using the same capture policy as the other applications. Hardware framebuffer readback is disabled. `--diagnostics` records CPU submission timings and backend counters, not GPU execution time.

The three studies follow [official Apple examples](docs/liquid-glass-references.md): joined drawing tools, Music navigation, and a clear lens over bricks. The Music screen uses eight bundled Unsplash photos ([photographer credits and sources](cmd/liquid-glass/photos/credits.json)); the other backgrounds are procedural. Photographs decode once and use cached GPU textures, with no runtime network requests. The layouts and material behavior are reference-guided recreations; they do not establish pixel-exact parity with Apple's private renderer.

The implementation lives in Go: [container API](../../pkg/fluidui/liquid_glass.go), [GPU passes](gpudraw/glass.go), [shader source](gpudraw/glass_shader.go), and [demo](cmd/liquid-glass/). A small [Swift + Metal example](examples/swift-liquid-glass/README.md) demonstrates the same material concepts independently; it is not a dependency of the Go renderer.

## Forma: a native motion playground

`cmd/motion` is an interactive application built with this renderer. Its four studies—Double helix, Orbital bloom, Tidal surface, and Wails in motion—use projected, depth-sorted particles and ribbons. Go drives interaction and animation state; the Wails study computes its particle positions, projection, trail history and radii in a GPU vertex shader. Their motion repeats every 20 seconds. Every control affects the actual scene: playback, exact timeline scrubbing, speed, spread, twist, particle count, orbit, tilt, grid, trails, reset, and light/dark theme. Drag cards within the study library to reorder them; neighbouring cards make room as the dragged preview crosses their centres. The translucent ghost retains its preview and stays inside the sidebar, sharing the same scene surface as the original card and canvas. Release within the sidebar to place it; Escape, focus loss, or releasing outside restores the original order. Click or Enter selects a study; Space starts a keyboard drag, arrows choose a position, and Enter places it. The study library scrolls in short windows, and narrow windows offer a compact selector with the inspector below the canvas in a scrollable workspace.

Wails in motion samples the original `v3/internal/setupwizard/frontend/src/assets/wails-logo-white-text.svg`, preserving its red gradient and white path lettering. Its 12,000 particles move together as a smooth flag with a pinned left edge and traveling waves, keeping the logo filled and readable. The particle control supports 3,000–16,000 points for this study; the other studies retain their original density range. No logo bitmap is drawn at runtime. The copied SVG and embedded point data live in `assets/`. Regenerate the points with `python3 scripts/generate-motion-logo.py`, which uses ImageMagick's CPU librsvg delegate at build time. The native application has no dependency on those generation tools.

The selected card, main canvas and dragged ghost share a GPU scene texture. Playback, scrubbing, and parameter edits redraw that target once; all views sample it with their original aspect ratio. Paused scenes and inactive thumbnails reuse their GPU targets. Resizing retains those resources and repaints targets whose dimensions change; closing the owning renderer releases them. The live frame loop has no CPU frame bitmap, full-window pixel upload, or framebuffer readback.

The Wails GPU path retains immutable particle seeds and computes the final geometry in a vertex shader. Go retains exact transparent depth ordering; backends without the optional capability use the original CPU geometry path. The other studies still generate geometry in Go. `gpudraw` batches ordered vertices into GPU shader submissions; a batch of 12,000 circles uses 48,000 vertices. Rounded shapes use analytic distance fields, and scene previews use GPU texture sampling. This changes rasterization and composition; layout, input and depth sorting still run on the CPU. The motion and glass demos reuse their rendered frame for extra presentation draws between Update ticks; the adapter exposes this as opt-in `PaintOnUpdate` for other applications.

Measured CPU improvements, reproduction commands, and GPU profiling limitations are recorded in [performance measurements](docs/performance.md).

Use `--diagnostics artifacts/gpu.json --frames 180` to record the actual device, backend submissions, bitmap/glyph uploads and bounded CPU submission timings. These timings exclude asynchronous GPU execution, presentation and input-to-display latency. `--cpu-profile artifacts/motion.pprof --frames 180` records a Go CPU profile. `--exercise` sends events through the UI state machine to check dragging, playback, theme changes and logical resizing, then exits after 120 updates; it does not simulate OS input.

Explicit captures and deterministic exports use the same GPU renderer as the window:

```bash
./artifacts/motion --software --shape wails --exercise --capture-update 15 \
  --capture artifacts/gpu-drag.png --diagnostics artifacts/gpu-exercise.json
CGO_ENABLED=0 go run ./cmd/motion-render --software --shape wails --time 2 --png artifacts/motion-wails.png
CGO_ENABLED=0 go run ./cmd/motion-render --software --light --width 420 --height 800 --png artifacts/motion-narrow.png
CGO_ENABLED=0 go run ./cmd/motion-render --software --frames 432 --fps 24 --tour --output artifacts/motion-tour
CGO_ENABLED=0 go run ./cmd/render --software -view controls -dark -scale 2 -png artifacts/controls-gpu.png
```

The optional tour dispatches actual widget input to change studies and parameters, toggle the theme and scrub the timeline. Animation output directories include `capture.json`; use `--diagnostics` for single-frame device/rendering evidence. A graphics device and desktop connection are required for every export. The GPU renderer's CPU `Renderer.Image()` API still panics; intentional export readback goes through `internal/gpuexport` after device verification.

On Linux/NVIDIA, `python3 scripts/motion-gpu-supervisor.py --shape wails` runs the built `artifacts/motion` with a kernel-log monitor. `--exercise` runs bounded interaction checks and `--smoke` runs a bounded animation check. It stops its own child on a detected NVIDIA fault without restarting it. X11 resize capture is Linux-specific; use the native Windows desktop check on Windows.

Frame-limited runs continue while unfocused, so captures and scripted exercises can finish while another desktop window is active.

```bash
./artifacts/motion --software --shape wails --exercise \
  --capture-update 15 --capture artifacts/gpu-drag.png \
  --diagnostics artifacts/gpu-exercise.json
```

The gallery supports mouse input, focus navigation, Unicode editing, slider dragging, menus, dialogs, resizable layouts and 47 component families across 22 scenes. For example, `go run ./cmd/gallery -view command -dark` launches a GPU view; `go run ./cmd/gallery --software -view controls -png artifacts/controls.png` exports through the same GPU renderer. `-scale 2` doubles the target density. No `-backend` or `-skia-library` option exists in application commands.

Hardware framebuffer capture is rejected by the launcher. The GPU renderer's CPU `Renderer.Image()` API also panics rather than silently reading the target back.

For a deterministic pixel comparison against the optional CPU Skia renderer, use the same paused scene, viewport, theme, scale and font:

```bash
CGO_ENABLED=0 go run -buildvcs=false ./reference/cpu/motion-render \
  --paused --shape wails --time 2 --png artifacts/cpu-dark.png
./artifacts/motion --software --comparison-capture --paused \
  --shape wails --time 2 --frames 30 --capture artifacts/gpu-dark.png
python3 scripts/compare-native-frames.py --cpu artifacts/cpu-dark.png \
  --gpu artifacts/gpu-dark.png --output artifacts/comparison-dark
```

The comparison script needs Pillow and writes a standalone HTML report, enlarged text crops, exact RGBA pixel metrics and an amplified difference image. Add `--light` to both render commands for the light theme. `--comparison-capture` freezes UI clocks, input and logical dimensions; it requires a paused software-driver capture. These captures execute the GPU shaders through llvmpipe and do not establish hardware pixel identity or performance.

The font comparison found and corrected a fractional-baseline offset and a go-text coverage-digest bug that skipped kerning pairs. The correction is in `typesetting`. With bundled Inter, the title measures 204.109375px through Go shaping versus 204.111557px through the CPU reference. Final horizontal glyph coverage now includes centering, RTL alignment and letter spacing before rounding to the nearest quarter physical pixel, matching the reference's position quantization. Integer texture copies use nearest sampling, including opacity layers; scaled previews and fractional image translations retain bilinear sampling. These changes keep cached text sharp without discarding its fractional layout position.

Rendering is still not byte-identical: the CPU reference uses LCD antialiasing with slight hinting, while the default GPU text atlas uses unhinted grayscale coverage. Optional `gpudraw.HintingLight` supplies cached FreeType glyph masks without changing GPU composition; the catalog exposes it as `--hinted-text`. See [font configuration](docs/components.md#rendering-and-lifecycle) for dependencies and validation limits. The following paused Wails comparisons use the default rasterizer at a 1360×880 logical viewport, including non-text edges:

| Scale | Theme | Exact differing pixels | Mean absolute RGB error (0–255) |
|---|---|---|---|
| 1× | Dark | 7.267% | 0.8513 |
| 1× | Light | 7.264% | 0.8356 |
| 2× | Dark | 3.860% | 0.2900 |
| 2× | Light | 3.784% | 0.2854 |

This does not meet the 1% differing-pixel target. The final-position correction reduced weighted mean RGB error across the ten fixed text crops by 26.3% in dark mode and 29.2% in light mode at 2×. It does not replace LCD coverage or font hinting. Add `--scale 2` to both exporters for the 2× comparison; `cmd/motion-render --software` exports the GPU frame and `reference/cpu/motion-render` exports the CPU reference.

The optional pixel tests verify quarter-pixel cache phases, unchanged shaping, warm-cache reuse, 384 exact glyph-copy comparisons across light/dark, 1×/1.25×/1.5×/2×, RTL, centering, tracking and translucent groups, plus preserved preview filtering. They explicitly configure and verify a software graphics device before reading pixels; ordinary Go tests never start this graphics loop:

```bash
CGO_ENABLED=0 timeout 30s go test -buildvcs=false -tags gpu_pixels ./gpudraw \
  -run 'Test(GlyphFinalPosition|PositionedText|ScaledTextures)' -count=1
```

Paint-opacity comparisons retain separate browser references for CPU rasterization and GPU rasterization through [SwiftShader](https://chromium.googlesource.com/chromium/src/+/main/docs/gpu/swiftshader.md). The latter explicitly selects the software GLES driver and verifies the reported device, GPU rasterization and compositing before capturing pixels; it does not use the desktop GPU. Install the `reference/` dependencies, then run these commands from the repository root:

```bash
node --test reference/swiftshader-browser.test.mjs
node reference/paint-opacity-check.mjs
node reference/paint-opacity-check.mjs --renderer=swiftshader
node reference/group-opacity-check.mjs
node reference/group-opacity-check.mjs --renderer=swiftshader
CGO_ENABLED=0 timeout 45s go test -buildvcs=false -tags gpu_pixels ./gpudraw \
  -run 'Test(Paint|Group)OpacityMatchesBrowserSamples' -count=1
```

The capture commands check their respective recorded samples; `--update` explicitly replaces only the selected reference. Chromium 151's two paths produce different blend rounding. The 24-case comparison passes 19 CPU cases and all 24 SwiftShader cases within the unchanged one-byte channel bound. The larger 384-case group matrix includes translucent children, low/deep opacity and siblings before/after each nested group: 308 CPU cases and 379 SwiftShader cases pass. Five GPU cases still differ by two channel values; CPU differences reach three. Both references and all failing cases remain in the tests, tracked in [issue #30](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/30). These results do not establish full-widget fidelity.

Group compositing now matches the normalized-byte vertex modulation used by Chromium's pinned [Skia textured-quad path](https://skia.googlesource.com/skia/+/14c2431eaed7c0a097d197caa3669cda996c63b7/src/gpu/ganesh/ops/QuadPerEdgeAA.cpp). Applying fractional paint precision to that group tint had introduced different nested rounding. The correction retains target reuse and batching. A separate destination-copy shader experiment reproduced CPU blend rounding exactly, but its per-paint copies broke batching and worsened agreement with the GPU browser reference, so it is not part of the renderer.

For deterministic frame exports, `motion-render` uses the same `MotionDemo`, widget tree, event handling, and GPU shaders through the explicit software graphics driver. A display connection is required:

```bash
CGO_ENABLED=0 go run -buildvcs=false ./cmd/motion-render --software --png artifacts/motion-dark.png
CGO_ENABLED=0 go run -buildvcs=false ./cmd/motion-render --software --shape wails --time 2 --png artifacts/motion-wails.png
CGO_ENABLED=0 go run -buildvcs=false ./cmd/motion-render --software --light --width 420 --height 800 --png artifacts/motion-narrow-light.png
CGO_ENABLED=0 go run -buildvcs=false ./cmd/motion-render --software --frames 432 --fps 24 --tour --output artifacts/motion-tour
```

The optional tour dispatches actual widget input to change studies and parameters, toggle the theme, and scrub the timeline. Captures are native rendered frames, with no browser, prerecorded artwork, or image-generation assets. Geometry and UI integration tests cover loop continuity, parameter effects, playback, pause/resume, keyboard control, drag/drop cancellation, themes, and responsive scrolling. These checks do not establish physical window responsiveness or GPU-driver stability.

For the optional CPU reference tools and Skia fidelity tests on Linux amd64, build the local Skia/Fontations shared library first. The GPU applications do not need this library. This needs Python 3, Git, GCC/G++, Rust/Cargo, and libpng/zlib development libraries. The build fetches pinned upstream source and tools into the ignored `native/skia/` directory. Runtime dependencies include HarfBuzz and those reported by `ldd native/skia/chromium/libskia.so`:

```bash
python3 scripts/build-fontations.py
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go run ./cmd/gallery
CGO_ENABLED=0 go run ./cmd/gallery -dark
CGO_ENABLED=0 go run ./cmd/gallery -view command -dark
CGO_ENABLED=0 go run ./cmd/gallery -view combobox -dark
CGO_ENABLED=0 go run ./cmd/gallery -view contextmenu
CGO_ENABLED=0 go run ./cmd/gallery -view structure
CGO_ENABLED=0 go run ./cmd/gallery -view sheet -dark
CGO_ENABLED=0 go run ./cmd/gallery -view alertdialog
CGO_ENABLED=0 go run ./cmd/gallery -view buttongroup -dark
CGO_ENABLED=0 go run ./cmd/gallery -view inputgroup
CGO_ENABLED=0 go run ./cmd/gallery -view otp -dark
CGO_ENABLED=0 go run ./cmd/gallery -view hovercard
CGO_ENABLED=0 go run ./cmd/gallery -view calendar -dark
CGO_ENABLED=0 go run ./cmd/gallery -view groups
CGO_ENABLED=0 go run ./cmd/gallery -view selection
CGO_ENABLED=0 go run ./cmd/gallery -view scroll -dark
CGO_ENABLED=0 go run ./cmd/gallery -view variety -dark
CGO_ENABLED=0 go run ./cmd/gallery -view dialog
CGO_ENABLED=0 go run ./cmd/gallery -view overlays
CGO_ENABLED=0 go run ./cmd/gallery -view menus
CGO_ENABLED=0 go run ./cmd/gallery -view content
CGO_ENABLED=0 go run ./cmd/gallery -view media
```

The gallery demonstrates mouse interaction, Tab/Shift+Tab focus, Enter/Space activation, Unicode input editing, and slider dragging or arrow-key changes. A double-click in a single-line input (two presses within 0.5 s and 4 px, timed by `UI.Update`'s clock) selects all of its text; Shift-click extends a selection. The groups scene adds radio/tab arrow navigation, single or multiple accordion expansion, multiline editing and vertical textarea resizing. The selection scene adds select menus with disabled options, arrow/Home/End navigation and Unicode typeahead. Enter or Space commits a choice; Escape or an outside pointer press dismisses the menu. Tab stays within an open menu. `-frames 5` exits after five updates for a window smoke check. Export deterministic shader output with the explicit software graphics driver (a display connection is required):

```bash
CGO_ENABLED=0 go run ./cmd/render --software -png artifacts/go-light.png
CGO_ENABLED=0 go run ./cmd/render --software -dark -png artifacts/go-dark.png
CGO_ENABLED=0 go run ./cmd/render --software -view groups -png artifacts/go-groups-light.png
CGO_ENABLED=0 go run ./cmd/render --software -view groups -dark -png artifacts/go-groups-dark.png
CGO_ENABLED=0 go run ./cmd/render --software -view selection -png artifacts/go-selection-light.png
CGO_ENABLED=0 go run ./cmd/render --software -view selection -dark -png artifacts/go-selection-dark.png
```

The gallery and native demos use GPU rendering. The adapter requires a GPU frame provider and has no CPU snapshot/upload fallback. Gallery startup verifies the initialized graphics device; unknown or software devices are rejected unless explicitly selected for testing. PNG exporters execute the same shaders and require `--software`; hardware framebuffer readback remains disabled. Historical Cairo and Skia comparisons are isolated under `reference/cpu/` and never selected by the application commands.

`-scale 2` renders at twice the pixel density. The browser theme also assigns Inter to Tailwind’s `font-sans`, including keyboard hints. The bundled Inter font has an OFL license in `assets/OFL.txt`; both native and browser renderers use the same file. Pass `-font /absolute/path/Inter.ttf` when running outside this directory.

## Flexbox and resizing

The default native gallery uses Go flexbox layout and allows window resizing. Its controls now accept typed `Icons: IconSlots{Leading: lucide.Download, Trailing: lucide.ArrowRight}`; an empty label creates an icon-only action. The gallery includes buttons, badges, toggles, input addons and menu entries using these slots. See [component icon API](docs/icons.md#icons-inside-components). This responsive scene requires the GPU backend; fixed CPU reference scenes remain available. It demonstrates wrapping cards, nested scroll areas, horizontal table scrolling, editable fields and a light/dark toggle. Its Search and context menus card adds an editable framework picker and nested right-click actions. Its Composed controls card combines a workspace input group, a six-slot verification code, joined action buttons and a help hover card; Reset clears the code. Layout preserves the current scroll offsets during resizing and clamps them when the available scroll range shrinks. Keyboard focus navigation reveals controls; reflow does not scroll to the focused field. Vsync stays enabled. On Linux/X11, the adapter sets `NorthWestGravity` through the existing system `libxcb.so.1`. Checked XCB requests handle windows disappearing during discovery without replacing GLFW's Xlib error handler.

Window size changes take effect on the next frame without a debounce timer. Layout and pointer geometry use the latest dimensions before input. GPU renderers resize in place, retaining font faces, shaping results, glyph textures, shaders, images, and geometry buffers. Backing targets grow in 128-pixel capacity steps, while a cropped view keeps the exact requested dimensions. Substantial shrinkage releases excess capacity. Scroll offsets, selection, focus, and the top-left origin are preserved.

The catalog enables `stage.Stage.OnDemand`: unchanged frames reuse the completed GPU texture without layout or widget drawing. Input, component timers, and resizing invalidate it automatically. Call `game.Invalidate()` on the update goroutine after programmatic widget changes in this mode. The default remains continuous drawing for animated applications such as Forma. Window movement has no timer or position-polling throttle. Native adapters use `UI.DrawPrepared` to draw the layout already calculated for input, avoiding a second full flex pass. `Game.PaintPrepared` draws application surfaces after that layout; the original `Paint` callback still runs before a reflow so existing callbacks may change widget content. Text wrapping reuses measurement storage and results, and scroll areas skip fully clipped leaf controls.

`stage.Stage.PartialSurface` names an embedded surface (a page that scrolls and animates while the interface around it does not). With `OnDemand`, a frame that only `InvalidatePaint` asked for (or a wheel the surface took, or a change of the surface's own content) clears the surface's rectangle and draws the widgets that reach it, in the same order and within a clip of it, on the picture of the last full frame, instead of drawing all of the interface: `UI.DrawSurface`. A full draw with `UI.TrackInk` on measures the ink of every widget (`gpudraw.Backend.InkBegin`/`InkEnd`), which is how the repaint knows which widgets reach the rectangle. It stands aside, and the frame is drawn in full, when anything else changed (`Invalidate`, input on the interface, a layout), when overlays, menus, a tooltip or a drag are over the tree, or when a draw read the target (glass); `Game.PartialStats` says how many frames were of which kind and why not. `FLUIDUI_VERIFY_PARTIAL=1` (or `Game.VerifyPartial`) draws each partial frame in full as well and logs a difference inside the rectangle.

Call `stage.SyncToDisplay()` before `gpu.RunGameWithOptions` to enable vsync and one input/UI update per rendered frame. The native demos use this for high-refresh displays, including 120/144/240 Hz, instead of the default 60-update cap. Keyboard repeat keeps its 400 ms initial delay and approximately 30 Hz cadence; selection scrolling and component timers use elapsed time. On-demand painting still reuses unchanged GPU frames. This is a process-wide scheduling setting; applications needing a fixed simulation may keep `gpu.SetTPS`. Bounded Forma and Liquid Glass exercises retain their fixed update rate. Display synchronization does not guarantee the rendering workload meets a monitor's frame budget: 120 Hz allows approximately 8.3 ms per frame.

Mixed-refresh setups follow the window's active display and the OS/compositor's presentation cadence, rather than imposing the slowest connected display's rate. The native host refreshes monitor selection once per update tick and resets vsync detection on a monitor transition. Windows and macOS retain their native monitor selection; the Linux fallback uses the largest window/display overlap and keeps the previous display at an exact tie. A spanning window remains one presentation surface, so its visible cadence ultimately depends on the compositor. Physical mixed-refresh and mixed-density moves still need platform validation; automated tests exercise selection, density transitions and time-based input.

GPU games implement the local `gpu.DirectScreenDrawer` extension. The adapter retains a GPU-only copy after each completed repaint and draws it to the final screen; skipped repaints reuse that copy. The renderer can clear or resize its target without erasing the retained frame. Its original logical dimensions stay fixed until a replacement is submitted. Storage is reused across small resizes and released by `Game.Close()`. This adds one GPU-to-GPU copy per repaint; there is no CPU readback or window-image upload, and Ebitengine's unused logical-screen intermediate stays disabled. Layout still supplies the logical size for input and DPI transforms. Direct UI presentation, pointer input and IME coordinates stay anchored at the top-left; aspect-ratio padding stays at the right and bottom instead of centering the UI. On Linux, layout and presentation share one native size snapshot, so a resize between two window queries cannot introduce a scale/offset mismatch. The application adapter never falls back to CPU rendering. Built-in screenshot hotkeys are unsupported in direct mode. The demos' explicit software capture commands still read their own target when requested.

The graphics engine in `gpu` changes Ebitengine's presentation. On Linux, it binds and clears the native backbuffer before reading its EGL/GLX drawable height, since that first graphics operation can apply a pending resize. It retains that height for all screen draws until presentation, offsetting the viewport and scissor rectangle to preserve the top-left without shifting background and content independently. It submits drawing before the vsync-controlled swap and publishes only when the frame viewport covers the current drawable. A size mismatch or undrawn backbuffer skips the swap and resize acknowledgement, leaving the last front buffer in place until a fresh frame can be presented. Resizes occurring inside the driver swap remain outside this check. The EGL/GLX swap preserves command order and acknowledges a successful presentation; Linux no longer waits for full GPU idle before every swap. While an X11 window manager resizes the window interactively (a `_NET_WM_SYNC_REQUEST` is pending, and for a few swaps after each acknowledgement), swaps use swap interval 0 and the game loop paces them at the refresh rate: under Xwayland a vsync-paced present executes only at the next frame callback, after the compositor has already reallocated the window pixmap, and the acknowledgement would release that stale pixmap, with its newly exposed strip black, before the frame drawn at the new size arrives. Other platforms retain upstream presentation.

Run the native demo and resize it manually to assess presentation. For bounded split timings on Linux, set `FLUIDUI_PRESENT_PROFILE=/absolute/path/presentation.json` and `FLUIDUI_PRESENT_SECONDS=60` before launching it. The report separates swap-interval configuration, explicit native frame synchronization when enabled, buffer swap, and resize-counter acknowledgement; tracing stops automatically. It also records ConfigureNotify sizes, the drawable dimensions used for each screen frame, skipped presentations, and EGL surface dimensions before and after swapping. These diagnostic EGL size queries run outside the timed swap. Send `SIGUSR1` once to a process with an active capture to save and finish the trace while keeping its window open; ordinary process termination may lose an unfinished capture. It records CPU wait time without framebuffer readback. Automated visual captures use the demos' explicit Mesa software mode.

For an explicit Linux presentation comparison, `FLUIDUI_OPENGL_CONTEXT=egl` selects desktop OpenGL through EGL on X11; `glx` selects GLX, and leaving the variable unset preserves the upstream default. The EGL path requires explicit X11 display and surface extensions and reports initialization failures without switching platforms. Both paths retain vsync, top-left anchoring, extent validation, and resize acknowledgement ordering. This diagnostic does not change the rendering API or select a software device.

The bounded trace retains the most recent 64,000 samples, replacing older samples when full so an idle period does not discard a later resize. The report's `dropped` count records replaced old samples. Logical and physical layout dimensions are included alongside drawable sizes.

Opaque Linux windows request no destination alpha channel, preventing an accidental ARGB native visual from exposing the desktop through undefined resize pixels. EGL configuration selection checks the actual visual's transparency for opaque candidates as well as transparent ones. Explicitly transparent windows retain their alpha request; GPU textures and widget opacity keep their alpha support in both modes.

```go
ui := australis.NewUI()
if err := fluidui.Add(&australis.Widget{
    ID: "row", Kind: australis.FlexKind,
    Flex: &australis.FlexStyle{
        Wrap: australis.Wrap, Gap: 16, Padding: australis.AllEdges(24),
        AlignItems: australis.AlignStart,
    },
}); err != nil {
    return err
}
if err := fluidui.Add(&australis.Widget{
    ID: "save", Parent: "row", Kind: australis.ButtonKind, Text: "Save",
    Flex: &australis.FlexStyle{
        Basis: australis.Px(160), Grow: 1, MinWidth: australis.Px(100),
        Height: australis.Px(36),
    },
}); err != nil {
    return err
}
fluidui.MeasureWidget = renderer.MeasureWidget
if err := fluidui.Layout(australis.Rect{W: 800, H: 600}); err != nil {
    return err
}
```

`FlexKind` arranges direct children. Styles support rows/columns and reverse directions, wrapping, grow/shrink, basis, pixel/percentage dimensions, minimum/maximum dimensions, gaps, padding, margins, auto margins, alignment, visual order and explicit absolute insets. `Percent(50)` means 50%. Sizes use border boxes; outlined flex containers reserve their 1px border. The zero shrink factor defaults to 1; set `NoShrink` to disable shrinking. Auto minimum dimensions are zero. Initial `Bounds` supply preferred leaf sizes; the renderer measures leaves without a preferred size. Visual order affects drawing and hit testing while Tab retains insertion order.

Call `Layout` before input after changing viewport size or layout properties. `UI.Draw` recalculates flex layout using the renderer's logical dimensions. Flex roots fill the viewport; button-group roots retain their natural content size, and a flex root inside a scroll area measures its content height. The Ebitengine adapter uses `ResizeRenderer` to resize the target while preserving Go widget state; the callback can return the same retained renderer. The 21 reference scenes provide repeatable fidelity comparisons; modal panels also follow the viewport.

This implements a defined flexbox subset, including nested wrapping at the final allocated width. It does not yet implement CSS baseline alignment, intrinsic size keywords, writing modes or general text flow. Check geometry against Chromium with `cd reference && node flex-check.mjs`; reports are written to the ignored artifacts directory. Export responsive scenes through the software graphics driver using `go run ./cmd/render --software -view flex -width 420 -height 636 -dark -png artifacts/flex-narrow.png`.

## Images, aspect ratios and carousels

`NewBitmap(image.Image)` copies pixels into an immutable asset. `DecodeBitmap(io.Reader)` and `LoadBitmap(path)` support PNG, JPEG and the first frame of GIF; applications can register other Go image decoders. Assets can be shared by widgets and renderers without a native-resource lifetime or a `Close` call. Image loading is explicit and application-owned.

Use `ImageKind` with `Widget.Image`, `ImageFit` and `ImageRadius`. Avatars accept the same image and fitting options, retain their circular clipping, and show initials while `Image` is nil. `Renderer.DrawBitmap(bounds, bitmap, fit, radius)` offers direct drawing; `DrawBitmapClipped(bounds, clip, bitmap, fit, radius)` keeps the same object-fit geometry while restricting painting to a destination rectangle. The five centered fitting modes are fill (default), contain, cover, none and scale-down. Alpha pixels, group opacity, nested clips and high-density rendering are supported by the GPU and CPU reference backends.

`FlexStyle.AspectRatio` sets a preferred width/height ratio; zero means auto. A definite width derives an automatic height and vice versa, including after flex allocation. Explicit width and height take precedence. Image widgets also use their bitmap's natural ratio when no explicit ratio is supplied. For example:

```go
imageWidget := &australis.Widget{
    ID: "photo", Kind: australis.ImageKind, Image: bitmap,
    ImageFit: australis.ImageCover, ImageRadius: 6,
    Flex: &australis.FlexStyle{Width: australis.Percent(100), NoShrink: true},
}
```

`CarouselKind` treats each direct child as a retained slide. Set the child's `FlexStyle.Basis` to `Percent(50)` for two slides, `Percent(100.0/3)` for three, or `Px(n)` for a fixed slot. Auto basis fills the viewport. As in Australis, a slot includes its leading gutter: percentages resolve against the viewport extent plus `Gap` (default 16), and the painted slide is one gap smaller. Main-axis minimum/maximum sizes constrain the slot. Cross-axis content fills the viewport. Changing slides or resizing preserves child state; update the basis and call `Layout` to implement application breakpoints.

`CarouselOptions.Align` accepts `CarouselCenter` (default), `CarouselStart` and `CarouselEnd`. Non-looping end positions keep the content against the viewport edges. `Loop` wraps physical slides and falls back to contained scrolling if the content cannot fill a loop. Other options are `Vertical`, `HideControls`, `Gap` and `Index`. Bounds describe the clipped viewport; reserve 48px outside either end for navigation buttons. `CarouselNext`, `CarouselPrevious` and `ScrollCarouselTo` animate between snap positions; `SetCarouselIndex` jumps immediately. `CarouselState.Count` counts snap positions, which may be fewer than slides; `Change` events report index changes. `CarouselSlidesInView` returns visible slide IDs in child order, including partially visible neighbors. All visible slides accept input, with pointer hits clipped to the viewport. Navigation dismisses popups whose owning slide leaves view. Offscreen slides remain in keyboard order but are excluded from pointer hit testing. Tab, Shift+Tab and `fluidui.Focus(id)` reveal the containing snap before focusing a slide control, including nested carousels and scroll areas. Navigation buttons follow slide contents in keyboard order. Hidden, disabled and modal-excluded content remains unavailable.

Buttons, arrow keys and pointer swipes work in either orientation. Horizontal carousels inherit `NewDirection`: RTL reverses the track, controls, arrows and swipe direction while preserving logical slide indices. Vertical carousels keep their top-to-bottom order. A nested direction provider overrides its ancestor. Long drags can cross several small slides. The native adapter advances the spring through `UI.Update(elapsed)`. Navigation retains velocity when retargeted; mouse dragging uses recent pointer velocity, contained-edge resistance and animated settling. `ReducedMotion` makes navigation immediate and drag tracking direct. Focus reveal stays immediate. Resize or slide reflow discards the old trajectory and lays out the selected snap, preserving scroll offsets. Plugins, autoplay, touch gestures and custom spring settings remain unfinished. Image orientation metadata, arbitrary object-position and animated image playback are also unfinished. The embedded media fixtures are original deterministic images generated by `scripts/generate-media.go`, shared unchanged with the browser reference.

## Rendering diagnostics

Use `--cpu-profile artifacts/motion.pprof --frames 600` with the Motion demo to capture a bounded Go CPU profile, then inspect it with `go tool pprof`. These samples measure CPU preparation and native waits, not asynchronous GPU execution or input-to-display latency.

The Direction catalog's prepared layout and drawing measured 0.748 ms median CPU time, down from 2.519 ms with repeated layout; the alternating-size workload measured 0.760 ms, down from 3.574 ms. These local measurements exclude GPU execution. Their fixtures and raw results are in `artifacts/resize-fixes/cpu/`.

Manual NVIDIA resizing confirmed that full-backbuffer clearing and the corrected viewport cache removed stale fragments. Presentation remains under investigation: the GLX capture recorded buffer-swap waits up to 98 ms while resize requests were acknowledged within 10.22 ms of receipt. A blocking swap prevents the next event poll. Follow [issue #4](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/4) for presentation findings; the local capture is `artifacts/resize-fixes/hardware-resize-cleared.json`.

Earlier CPU-renderer and debounce measurements are historical and do not describe the current GPU path. A previous readback investigation coincided with NVIDIA kernel faults and compositor resets; its logs remain in `artifacts/move-initial-fault-timeline.log` and `artifacts/move-heading-probe.log`. Hardware framebuffer readbacks remain disabled. Current visual captures use explicit Mesa software rendering or a user-selected compositor recording.

## Go events

```go
ui := australis.NewUI()
err := fluidui.Add(&australis.Widget{
    ID: "notifications",
    Kind: australis.SwitchKind,
    Bounds: australis.Rect{X: 32, Y: 32, W: 32, H: 18.4},
    OnEvent: func(event australis.Event) {
        if event.Type == australis.Change {
            enabled := event.Value.(bool)
            fmt.Println("Notifications:", enabled)
        }
    },
})
if err != nil {
    return err
}
```

Each widget's callback and the optional `fluidui.OnEvent` callback receive its ID, group ID, event type and value. `Change` carries `bool` for checkable controls and accordions, `string` for text fields and selected radio/tab choices, and `float64` for sliders. `Resize` carries a textarea's updated `Rect`. Slider release and keyboard changes emit `Commit`; Enter commits an input. Controls emit `Focus`, `Blur` and `Click` as applicable. State updates before callbacks execute. Radio and tab widgets require a `Group` and an optional `Choice` (defaults to ID); `fluidui.GroupValue` reads the selection; `fluidui.AccordionValues` reads expanded accordion choices. They use one Tab stop per group and arrow keys skip disabled/hidden choices. Accordion members share `Multiple` and `Collapsible` settings. Set `Hidden` to hide widgets in an inactive panel. Content layout is supplied by the Go application; the groups gallery demonstrates updating accordion positions.

UI and renderer methods belong on one application goroutine. Close the renderer when the application exits.

For a select, use `SelectKind`, `Options: []SelectOption{{Value: "go", Label: "Go"}, ...}`, an optional initial `Choice`, and `Placeholder`. `Change` carries the selected option's value string; `OpenChange` carries menu visibility as a `bool`. `fluidui.SelectValue(id)` reads the committed value. `fluidui.OpenSelect(id)` and `fluidui.CloseSelect()` control visibility from Go. Selection callbacks observe the updated choice and the dismissed menu. The menu uses the upstream `position="popper"` placement below its trigger, with 32px option rows; `PopupBounds` overrides its rectangle. Menus clamp to `fluidui.Viewport`, can flip above their trigger, and scroll with wheel/Page Up/Page Down. Keyboard navigation reveals the active item. The upstream default `item-aligned` position remains unfinished.

Typing while a closed select has focus commits the matching enabled option without opening it; in an open menu, typing highlights a tentative choice until activation. Prefixes expire after one second, and repeated letters cycle matches. Space extends an active multiword search; otherwise it opens the select or activates the highlighted option. Opening resets the trigger's search. Closed dropdown action menus do not activate from typing. The browser reference records a Radix exception: before any pointer use, Space during closed typeahead can synthesize a button click and open the menu. The native control consistently keeps a multiword search closed.


## Scroll areas and overlays

Scroll areas now use shared Go easing, elastic overscroll and optional pull-to-refresh on every platform. The main gallery's **Smooth scrolling and refresh** card demonstrates the lifecycle. See [the scrolling API](docs/scrolling.md) for options, events, touch input and platform normalization. Custom hosts must advance `StepScroll(seconds)` after input; `stage.Stage` does this automatically.

Use `ScrollAreaKind` with `ContentWidth` and/or `ContentHeight` and add children with `Parent: areaID`. Child bounds are relative to the content origin, inside the optional outline border. Establish parent relationships through `Add` and keep `Parent` unchanged afterwards. Drawing, clipping and hit testing share the same scroll offsets. `fluidui.ScrollTo(id, x, y)` clamps offsets and emits `Scroll` with a `ScrollOffset`; `fluidui.Wheel(x, y, dx, dy)` takes logical pixel deltas, positive right/down. Nested areas consume the wheel first and allow it to bubble at an edge. Scrollbars drag outside the viewport, and focused areas support arrows, Page Up/Page Down, Home/End and Space. Tab scrolls focused children into view. Table rendering can be attached through a `CustomKind` widget's `Paint` callback inside a scroll area.

`DialogKind` and `PopoverKind` own children through `Parent`. Set a button's `Trigger` to an overlay ID to open it, or its `CloseTarget` to dismiss it. `fluidui.OpenOverlay` and `fluidui.CloseOverlay` expose the same behavior to Go. `OpenChange` carries visibility; Escape and outside clicks dismiss the top overlay, and dismissal consumes the pointer press. Dialogs block controls underneath, trap focus and include a close button unless `HideClose` is set. Popovers cycle Tab and Shift+Tab within their content; moving focus elsewhere dismisses them while preserving the new focus. Nested popovers retain their owning popup, including root-level portals opened from a control inside it. Explicit closing restores prior focus. Set `fluidui.Viewport` before programmatically opening menus; the Ebitengine adapter supplies it each frame. Attach a `Tooltip` string to a widget for hover and keyboard-focus help. Escape dismisses the tooltip until a new hover/focus transition.

Attached tooltips default to top/centre placement, flip and shift at viewport edges, and keep their rounded arrow aimed at the trigger. Their geometry follows layout and resize; scrolling the trigger's ancestor dismisses an already visible tooltip, as does pointer press or keyboard activation. Unrelated scrolling leaves it open. The Australis arrow adds 10px to `SideOffset`. Options can choose a side, logical alignment, offsets and collision padding:

```go
help := NewButton("help", "Help", ButtonProps{Variant: Outline}).
    WithTooltip("Open the project guide").
    WithTooltipOptions(TooltipOptions{
        Side: TooltipRight, Align: TooltipStart,
        SideOffset: 4, CollisionPadding: 8,
    })
```

Low-level widgets use `TooltipOptions: &TooltipOptions{...}`. Start/end honour inherited text direction; `DisableCollisions` retains the requested side and alignment. A positive width and height in `Widget.TooltipBounds` retain the existing manual rectangle and painter. Set `MaxWidth` to wrap plain text and constrain it to the available viewport. Short multiline tooltips balance their line lengths; nonbreaking spaces stay intact. Zero preserves the natural plain-text width. Tooltip content stays open while the pointer crosses the gap or rests over it. Set `DisableHoverableContent` to close on trigger exit. `fluidui.TooltipTiming` configures `OpenDelay` and `SkipDelay` with `time.Duration` values; the defaults are immediate opening and a 300ms shared skip interval. `TooltipOptions.OpenDelay` optionally overrides the opening delay for one trigger. Keyboard focus opens immediately. Enter/exit animations remain unfinished.

`WithTooltipContent` accepts retained descriptive widgets, including text, typography, images, badges and keyboard hints. They use the same flex layout, fonts and GPU painter as the page. Content defaults to a column with 4px gaps and 12px horizontal/6px vertical padding; nest `NewFlex` for other arrangements. It takes precedence over `WithTooltip` and is removed with its trigger. Content inherits the trigger's font/direction, stays outside ordinary layout and focus order, and uses the existing tooltip hover/dismissal behavior. Use a popover for interactive controls.

```go
save := NewButton("save", "Save", ButtonProps{}).
    WithTooltipOptions(TooltipOptions{MaxWidth: 240, CollisionPadding: 8}).
    WithTooltipContent(
        NewText("save-hint", "Save your changes", TextProps{Size: 12}),
        NewKbd("save-key", "Ctrl+S"),
    )
```


`NewDialog` centres in the viewport, independently of ancestor scrolling. At widths below 640px it leaves 16px side margins; at and above that breakpoint its default maximum width is 512px. Height fits the header, body and footer. Titles/descriptions wrap and centre on narrow screens. Ordinary children are stacked with 16px gaps in a generated `ID+"::content"` flex container; a named footer stays outside that stack and switches from a reversed column on narrow screens to a right-aligned row on wide screens.

```go
dialog := NewDialog("profile", DialogProps{
    Title: "Edit profile", Description: "Update your details.",
    Options: DialogOptions{FooterID: "profile-actions"},
},
    NewInput("profile-name", InputProps{Placeholder: "Name"}),
    NewInput("profile-email", InputProps{Placeholder: "Email"}),
    NewFlex("profile-actions", FlexStyle{},
        NewButton("profile-cancel", "Cancel", ButtonProps{Variant: Outline, CloseTarget: "profile"}),
        NewButton("profile-save", "Save", ButtonProps{CloseTarget: "profile"}),
    ),
)
```

Set `DialogOptions.ContentID` to use a direct flex or scroll-area child as the body instead of generating the stack. It fills the space between the header and footer. For long content, use a scroll-area body and constrain the dialog with, for example, `WithFlex(FlexStyle{Height: Percent(80)})`; resize preserves its scroll offset. The default, like upstream DialogContent, centres oversized content without imposing a height limit. `WithBounds` supplies preferred width/height; flex dimensions and limits can override them. `DialogOptions{ManualPosition: true}` preserves custom coordinates and children. Low-level `Widget{Kind: DialogKind}` with a nil `Dialog` retains its existing manual layout; `Dialog: &DialogOptions{}` enables viewport layout. Automatic dialogs keep focus and form state through resize.

Anchored popovers follow their trigger during scrolling, layout and resizing. Configure `PopoverProps.Options` (or `Widget.Popover`) with an existing `AnchorID`:

```go
fluidui.AddTree(
    australis.NewButton("settings", "Settings", australis.ButtonProps{Trigger: "settings-popup"}),
    australis.NewPopover("settings-popup", australis.PopoverProps{
        Options: australis.PopoverOptions{
            AnchorID: "settings",
            Side: australis.PopoverBottom,
            Align: australis.PopoverStart,
            CollisionPadding: 8,
        },
    }, australis.NewInput("name", australis.InputProps{}).
        WithBounds(australis.Rect{X: 17, Y: 17, W: 240, H: 36})),
)
```

The default is bottom/center with a 4px gap and a 288px width. Height encloses the children; `WithBounds` or flex dimensions set an explicit size. `SideOffset` accepts a pointer so zero can remove the gap; `AlignOffset` adjusts start/end alignment. Start/end respect the anchor's direction context. Placement flips to the opposite side when it offers more space and shifts parallel to the anchor at viewport edges. `DisableCollisions` retains the requested position. Oversized content stays attached rather than being scaled; use a sized `ScrollArea` child for scrollable content. Layout dismisses the popup when its anchor is removed, hidden, disabled or unavailable. Zero options preserve manual parent-relative positioning.

For `DropdownKind`, `SelectOption.Kind` adds checkbox, radio, label and separator rows. Actions emit `Click` with the option value; checkable items emit `Change` with `MenuChange{Value, Group, Checked}`. Checkbox items stay open after a mouse, Enter or Space toggle, including in menubars and nested context menus; call `fluidui.CloseSelect()` in a callback to dismiss explicitly. Actions and radio selections dismiss the menu. Radio options are exclusive within their option group. `fluidui.OpenMenu` opens the dropdown. `ToggleGroupKind` emits a choice string for single selection or a `[]string` snapshot with `Multiple`; `fluidui.ToggleValues` reads pressed choices. Pagination links emit the selected choice and can be read through `fluidui.GroupValue`.

`ContextMenuKind` provides a right-click target that can also contain ordinary widgets. Give it `Options` as for a dropdown; `SecondaryPointerDown(x, y)` opens the nearest target under the pointer. The desktop adapter maps the right mouse button, the context-menu key and Shift+F10. `SelectOption.Children` supplies nested submenus for both context menus and dropdowns; `Shortcut` is a visual hint, and `Inset` aligns ordinary rows with checkable rows. Arrow keys navigate, Right opens a submenu, Left returns to its parent, and Escape dismisses the menu. Popup placement clamps to the viewport, and each menu level scrolls independently. `StepMenus()` advances delayed submenus using `UI.AnimationTime` and reports whether an adapter must repaint its cached frame. Opening a menu cancels existing pointer gestures, and active menu navigation takes precedence over the invoking control.

`ComboboxKind` composes an editable input group and anchored results. Set `Combobox: &ComboboxOptions{Options: []ComboboxOption{{Value: "go", Text: "Go"}}, ShowClear: true}`. The committed `Selected` value is separate from the draft `Query`. `Change` and `Commit` carry `ComboboxSelection`; `ComboboxQueryChange` carries the draft string. `OpenCombobox`, `CloseCombobox`, `SetComboboxSelection`, `SetComboboxQuery`, `ClearCombobox` and `ComboboxState` expose programmatic control. The generated `id+"::input"` uses the existing selection, editing-history and clipboard APIs. Filtering, arrow navigation, disabled choices, clearing, wheel scrolling and viewport collision placement are supported. Escape and focus departure restore the committed label; Tab moves to the next control. The current combobox supports one selected value; multiple chips and full locale-aware matching remain unfinished.

Keyboard hints use `KbdKind`; a row flex container with a 4px gap provides key groups. `SpinnerKind` draws the upstream loader arc at `UI.AnimationTime + Widget.Value` turns. The native adapter advances this clock in seconds; headless captures leave it at zero. `EmptyKind` and `ItemKind` currently provide text/description/icon recipes; media images, action slots and the full subcomponent composition API remain unfinished.

## Drag and drop

Set `Draggable`, `DragType` and `DragData` on a widget. Drop targets declare `DropTypes` (or `"*"`) and an optional `CanDrop` predicate. Callbacks receive `DragStart`, `DragEnter`, `DragOver`, `DragLeave`, `Drop` and `DragEnd`, carrying a `DragEvent` with source/target IDs, payload, logical pointer coordinates and the final result. Movement below four logical pixels remains a click. Active drags suppress click activation, show a translucent preview and target highlight, and scroll nested areas near their visible edges. Ancestor clips and the current window viewport determine those edges; an exhausted inner area lets its ancestor scroll. Pointer and desktop-file drops outside a known `UI.Viewport` are rejected. `DragPaint` supplies a custom preview within the provided bounds, with an 8px margin for effects. `DragBounds` can supply a full-card size and position in logical screen coordinates. `DragWithin` names a container that confines preview painting, drop targets, and edge scrolling; pointer coordinates remain unchanged so releases outside are rejected. `DragOpacity` optionally sets preview opacity; the default is 0.65 and applies to custom previews too. Preview layers are clipped to that small region. `fluidui.DragState()` exposes current state; `fluidui.CancelDrag()` cancels it.

Draggable widgets are keyboard reachable. Space picks up; arrows or Tab/Shift+Tab cycle accepted targets; Enter or Space drops; Escape cancels. `DragNextTarget` can choose the next target relative to the current source position, as Forma does when reordering its studies; returning an empty ID keeps the current target. Focus loss or an unavailable source cancels pointer capture. The responsive gallery fades the whole source card to 35% while dragging its title, then restores its previous opacity on drop or cancellation. Dropping onto another card reorders it. Original widget objects and field edits survive reordering.

## Transparency

`Widget.Opacity` is an optional `*float64`: nil means fully opaque, 0 means invisible and 1 means fully opaque. It composites the widget and its descendants together, so overlapping children do not get faded twice. Nested groups multiply their opacity. Layout and input remain active at zero opacity; use `Hidden` when those should be removed. Opacity does not clip overflowing children. Separate popup portals retain their own opacity.

```go
opacity := .5
widget.Opacity = &opacity
// Changing opacity updates subsequent frames without replacing the widget.
opacity = .8

renderer.WithOpacity(.65, func() {
    renderer.Card(bounds)
    renderer.Label(labelBounds, "Translucent group")
})
```

`WithOpacity` keeps the current clip and supports GPU, Skia and Cairo backends. The GPU backend composites through reusable GPU targets. Values clamp to [0, 1], and NaN uses 1. At 0 the drawing callback is skipped; at 1 no extra layer is allocated. Transparent groups use grayscale text antialiasing to avoid colored fringes when blended. This adds transparency within the UI; the native window background remains opaque.

Native file drops use `DropTypes: []string{australis.FilesDropType}`. The Ebitengine adapter forwards dropped files even if the window lacks keyboard focus. A `Drop` event supplies `DragEvent.Files` as an `fs.FS`; the application chooses what to read or save. No files are moved automatically. Other adapters can call `fluidui.DropFiles(x, y, files)` directly. Native drag-hover feedback and dragging data out to another desktop application are not implemented yet.

## Historical CPU/browser fidelity

The reference build compiles the actual downloaded upstream React components, rather than reimplementing their CSS. `reference/upstream/sources.json` records source URLs and SHA-256 hashes. Browser capture uses the same Inter font and pinned package lock. Chromium runs with GPU compositing and GL disabled; its controls captures are pixel-identical to the earlier browser baselines in both themes at 1×/2×. The combobox, context-menu and popover interaction probe runs with the same software settings (`cd reference && node interaction-check.mjs`). Capture metadata records the executable, launch flags, font hash and rendering mode. JavaScript is used only for verification.

Button widgets with an omitted `Variant` use `Default`, including animated hover feedback and disabled behavior. After building the reference below, run `node reference/button-hover-check.mjs` from the repository root to compare actual Australis buttons with omitted and explicit defaults at 1×/2× in both themes. Native pixels are checked with `FLUIDUI_NATIVE_TESTS=1 CGO_ENABLED=0 go test ./stage -run '^TestButtonHoverNativeZeroVariantMatchesDefault$'`. Omitted/explicit variants match exactly within each renderer; native hover fills still differ from Chromium by one RGB level, tracked separately from this behavior check.

The CPU Skia reference backend passes all 84 current desktop comparisons at the interim 1% gate. This result does not certify the new GPU backend; its antialiasing, shadows and text rasterization still need a separate fidelity comparison. The largest difference is 0.9628% for the light Sheet scene at 2×. These are static reference captures; they do not establish complete interaction-state or viewport coverage.

```bash
cd reference
npm ci
node build.mjs
node capture.mjs
cd ..
CGO_ENABLED=0 go run ./cmd/compare
CGO_ENABLED=0 go run ./cmd/compare \
  -actual artifacts/go-dark.png -expected artifacts/browser-dark.png \
  -report artifacts/fidelity-dark.json
CGO_ENABLED=0 go run ./cmd/compare -view groups \
  -actual artifacts/go-groups-light.png -expected artifacts/browser-groups-light.png \
  -report artifacts/fidelity-groups-light.json
CGO_ENABLED=0 go run ./cmd/compare -view selection \
  -actual artifacts/go-selection-light.png -expected artifacts/browser-selection-light.png \
  -report artifacts/fidelity-selection-light.json
```

The comparison writes exact per-region pixel counts and mean channel error. It exits with status 1 when more than **1% of pixels differ across the full scene**; pass `-tolerance 0` to require exact pixel identity. Region measurements prevent small component discrepancies from disappearing in the overall score. Generated screenshots and browser build output stay local and are ignored by Git. `CHROME` overrides the capture script's browser executable. The reference uses the platform's Chrome executable at 772×636 logical pixels. `DPR=2 node capture.mjs` records separate `@2x.png` images for comparison with `reference/cpu/render -scale 2`; comparison regions scale with the image dimensions. The interim gate covers both themes at 1× and 2×; additional densities and interaction states remain unverified. Run `python3 scripts/check-fidelity.py --capture` to rebuild all 84 comparisons, or omit `--capture` to use existing browser captures. `--view combobox` and `--view contextmenu` select the newest scenes. `--exact` retains the stricter zero-difference check. Add `--width 420 --view sheet --capture` (or `--view alertdialog`) to verify a narrow viewport; dimension-specific captures and reports are separate from the standard matrix. Reports and the aggregate `artifacts/fidelity-summary.json` stay local.

## Text editing

Input and textarea text uses the upstream responsive sizes: 16px below a 768px viewport and 14px from 768px. Input and textarea widgets support pointer and Shift-click selection, selection replacement, horizontal/vertical scrolling, wrapped-line navigation, and undo/redo. `fluidui.Selection(id)` and `fluidui.SetSelection(id, anchor, caret)` use directional rune offsets. `fluidui.SelectedText(id)` returns the selected text. Shift extends a selection; Ctrl/Meta+A selects all, C/X/V use the clipboard, Z undoes and Shift+Z/Y redoes. Control+arrow and Control+Backspace/Delete navigate or delete words. Home/End operate on the visible row; Control+Home/End use document boundaries. Held navigation and deletion keys repeat in the native adapter.

The host supplies `fluidui.Clipboard` with `ReadText() (string, error)` and `WriteText(string) error`. Ebitengine binds a native adapter unless the application supplies one: the Unicode Win32 clipboard on Windows, `wl-copy`/`wl-paste` under Wayland, `xclip`/`xsel` under X11, and `pbcopy`/`pbpaste` on macOS. The macOS adapter supplies a UTF-8 locale even when launched outside Terminal. Unsupported/unavailable desktop clipboard operations return an error. `Copy`, `Cut` and `Paste` return errors; a failed Cut preserves the selection. Shortcut failures also emit `ClipboardError`. Tests use fake clipboard adapters and an isolated Windows window station; they do not modify the user's desktop clipboard. Undo history keeps up to 256 operations per field; assigning `Widget.Text` externally resets stale history.

Adapters call `KeyDownWithModifiers`, `TextInputWithModifiers`, `PointerDownWithModifiers` and `StepTextSelection(seconds)` for modifier-aware input, Shift-click and held-pointer selection scrolling. `KeyDown`, `TextInput` and `PointerDown` remain available for existing hosts. Select typeahead ignores Control, Alt and Meta combinations; text editors retain AltGr/Option composed characters. Measured text geometry is cached without retaining native renderer handles, including across resize/replacement.

## Button and input groups

`ButtonGroupKind` is a flex container whose direct children share joined corners and a single border at each boundary. `Widget.ButtonGroup = &ButtonGroupOptions{Vertical: true}` changes the default horizontal arrangement. Nested button groups keep their own joined edges and receive an 8px gap. `ButtonGroupTextKind` provides a bordered, muted text part. `ButtonGroupSeparatorKind` defaults to a vertical separator; `Widget.ButtonGroupSeparator = &ButtonGroupSeparatorOptions{Horizontal: true}` supplies the separator for a vertical group.

Standard buttons, dropdown triggers, inputs, selects and input groups retain their own state, focus, hover and invalid appearance. Each interactive child remains a Tab stop with its ordinary events; this is not a toggle-selection group. Focus rings paint above adjacent controls. Joined selects measure their current label, inputs can grow into available space, and hidden children release their space. Custom `Paint` callbacks remain responsible for their own shapes.

`InputGroupKind` composes a shared frame around normal `InputKind` or `TextareaKind` editors. Addons use `InputGroupAddonKind` and `Widget.InputGroupAddon = &InputGroupAddonOptions{Align: ...}`. The alignments are `InputGroupInlineStart` (default), `InputGroupInlineEnd`, `InputGroupBlockStart` and `InputGroupBlockEnd`; block addons arrange the group vertically. `InputGroupTextKind` provides muted text and optional `Widget.Icon` content. `InputGroupButtonKind` defaults to a ghost button; `Widget.InputGroupButton = &InputGroupButtonOptions{Size: ...}` accepts `InputGroupButtonXS` (default, 24px high), `InputGroupButtonSM` (32px), and square `InputGroupButtonIconXS`/`InputGroupButtonIconSM` variants.

The group frame reflects editor focus and descendant invalid state. Editors keep selection, clipboard, undo/redo and responsive typography through their own IDs. Clicking a decorative addon focuses the group's input; embedded buttons retain their own activation. Hiding or adding addons recalculates layout without changing editor state or caller-owned flex styles.

## Verification codes

`InputOTPKind` uses `Widget.InputOTP = &InputOTPOptions{...}` and stores its value in `Widget.Text`. `MaxLength` defaults to six rune slots. `Groups: []int{3, 3}` partitions them into two groups; group lengths must sum to `MaxLength`. Groups normally have a minus separator; `HideSeparators` leaves an 8px gap. `Pattern` uses Go regexp syntax: `OTPDigits`, `OTPLetters` and `OTPAlphanumeric` supply anchored patterns. An empty pattern accepts any single-line text; anchor custom expressions for whole-value validation. Empty values remain valid.

The control is one Tab stop. Pointer and Shift selection, arrows/Home/End, replacement, deletion, clipboard and undo/redo operate on the same value. Input respects the maximum length and rejects edits that fail the pattern. `PasteTransformer` can remove formatting before paste validation. `Change` carries the new string; transition from incomplete to full also emits `Complete` and invokes optional `OnComplete`. `SetInputOTPValue(id, value)` validates a controlled update and resets edit history. `Selection`, `SetSelection`, `SelectedText`, `Copy`, `Cut` and `Paste` use the OTP widget ID. Slots currently have fixed 36px geometry; custom slot renderers and OS verification-code autofill are not implemented.

## Hover cards

`HoverCardKind` uses `Widget.HoverCard = &HoverCardOptions{AnchorID: existingWidgetID}`. Pointer hover or keyboard focus on the anchor opens a nonmodal preview after 700ms; leaving schedules closure after 300ms. `OpenDelay` and `CloseDelay` are optional `*time.Duration` values, with a pointer to zero selecting immediate behaviour. `Side` accepts `HoverBottom` (default), `HoverTop`, `HoverLeft` or `HoverRight`; `Align` accepts `HoverCenter` (default), `HoverStart` or `HoverEnd`. `SideOffset` defaults to 4px and `CollisionPadding` reserves viewport space. Width defaults to 256px; height follows content unless supplied in `Bounds`.

The preview follows layout and scrolling, flips or clamps at viewport edges, and escapes ancestor clipping while preserving modal ownership. Entering the preview cancels pending closure. Opening preserves the existing keyboard focus, and preview descendants are excluded from sequential Tab navigation. Escape closes it; an outside press closes it and still reaches the underlying control. Selected title/body text keeps the preview open and supports Ctrl/Meta+C through `HoverCardSelectedText`, `SetHoverCardSelection` and `CopyHoverCardSelection`. Arbitrary child widgets are supported; the built-in text-selection API covers `Text`/`Content` only.

`OpenHoverCard` and `CloseHoverCard` act immediately and emit `OpenChange`. The native adapter advances delayed transitions; other hosts set `UI.AnimationTime` in seconds and call `StepHoverCards()`. Hover cards currently omit entrance/exit animations and touch-specific hover behaviour.

## Calendars and date pickers

`CalendarKind` uses `Widget.Calendar = &CalendarOptions{...}`. Single, multiple and range modes emit a copied `CalendarSelection` on Change. Dates are normalized to civil year/month/day at UTC midnight. Options include month, today, selected dates, min/max, a disabled-date predicate, week start, outside-day visibility and fixed six-week grids. Arrow keys move days/weeks, Home/End move within a week, Page Up/Down change months, Shift+Page Up/Down change years, and Enter/Space selects. Shift+Left/Right moves by month and Shift+Up/Down by year. Calendars inherit `NewDirection`: RTL reverses weekday/day positions, navigation buttons and icons, and horizontal keys. Date-picker scrolling reveals the corresponding visual column. Range corners retain the pinned Australis component's physical left/right styling. `SetCalendarMonth` and `SetCalendarSelection` update values programmatically. Give manually positioned calendars enough height for six rows (331.1875px at the default 248px width), or use natural flex measurement.

`CalendarOptions.Formatters` accepts a `CalendarFormatters` value with `Caption func(time.Time) string`, `Weekday func(time.Weekday) string` and `Day func(time.Time) string`. Nil callbacks keep the English month/year caption, two-letter English weekdays and decimal day numbers; returning an empty string intentionally hides that label. Caption receives the first day of the displayed month at UTC midnight, and Day receives each visible cell's civil date at UTC midnight, including outside-month days. Weekday receives the actual weekday, independently of column order. Keep these paint callbacks fast and free of UI mutations. See the runnable [French labels example](../../pkg/fluidui/calendar_formatting_example_test.go), which shares formatters between a calendar and date picker while keeping trigger formatting separate.

`CalendarOptions.Formatters` accepts a `CalendarFormatters` value with `Caption func(time.Time) string`, `Weekday func(time.Weekday) string` and `Day func(time.Time) string`. Set only the labels you need: nil callbacks retain English captions/two-letter weekdays and decimal day numbers; returning an empty string hides that label. Callbacks receive civil UTC dates, with the caption receiving the first day of the month. Set `WeekStartsOn` and `NewDirection` separately; formatting does not change navigation or selection. A date picker's `Calendar.Formatters` controls its popup while `DatePickerOptions.Format` controls its trigger. See the [compiled French example](../../pkg/fluidui/calendar_format_example_test.go) and [API guide](docs/components.md#calendar-labels).

The popup follows the trigger after layout and scrolling, flips/clamps inside the viewport, and scrolls internally when space is limited. Escape or an outside click closes it and restores trigger focus. Opening it does not move the trigger's outer scroll area to reveal the popup. Generated IDs use `::popover`, `::viewport` and `::calendar` suffixes; the calendar owns `::previous` and `::next` month buttons. Tab cycles through available arrows and the active day within the popup; Shift+Tab reverses the order. `UI.Focus(calendarID)` still targets the date grid. Focus navigation reveals the actual arrow/day in constrained viewports, while ordinary reflow preserves scroll offsets.

## Command search

`CommandKind` uses `Widget.Command = &CommandOptions{Items: ..., Groups: ...}`. Items have stable IDs, text/value, keywords, a group ID, disabled state, optional icon/custom icon painter and shortcut text. Groups provide headings and optional separators. The default fuzzy filter follows pinned cmdk 1.1.1, including score ordering; `Filter` supplies a custom ranking function and `DisableFiltering` preserves declaration order. Disabled results remain visible but cannot run.

Command inputs retain their explicit 14px typography at narrow widths. The generated `ID+"::input"` is an ordinary text editor for selection, clipboard and undo. Arrow keys move results, Home/End or Meta+Up/Down jump to either end, Alt+Up/Down move between groups, and Enter runs the selected command. Optional looping and Ctrl+J/N/K/P bindings are supported. `Change` carries `CommandState`; `Commit` carries `CommandSelection`, so query edits and hover do not run actions. `CommandState`, `SetCommandQuery` and `SetCommandSelected` expose state to Go. Lists scroll and show empty results. Command can be parented to a dialog; the separate enlarged CommandDialog recipe styling is not yet implemented.

## Collapsible content and resizable panels

`CollapsibleKind` and its direct `CollapsibleContentKind` children are flex containers. Put a normal button outside the content with `Trigger` set to the collapsible's ID. `Widget.Open` sets the initial state; `SetCollapsibleOpen` updates it, emits `OpenChange` and reflows the layout. Closed content takes no space and cannot receive input, while text, selection and nested state remain intact. Closing releases its captures and portals and restores focus to an available trigger. `ToggleCollapsible` respects inherited disabled/hidden state; controlled setters can still change disabled content.

`ResizableKind` lays out arbitrary direct child widgets as panels. `ResizableOptions.Panels` maps child IDs to percentage `Size`, `MinSize`, `MaxSize`, `Collapsible`, `Collapsed` and `CollapsedSize` settings. Size zero allocates automatically; maximum zero means 100%. `Vertical` changes the axis and `WithHandle` draws a grip. Panel proportions survive window resizing. Use `ScrollAreaKind` children for scrolling; panel contents are clipped to their allocated rectangles.

Drag a separator, or focus it with Tab and use arrows, Home/End, or Enter to collapse/restore its preceding panel. Escape cancels an active drag and restores the starting proportions. `ResizableLayout`, `SetResizableLayout`, `CollapsePanel` and `ExpandPanel` provide programmatic control. `Change` and `Commit` contain copied `[]ResizablePanelSize` values. The current constraints use percentages; upstream pixel/string units and layout persistence helpers remain unimplemented.

## Sheets and alert dialogs

`SheetKind` uses `SheetOptions{Side, Extent, FooterID}`. Right/left sheets default to 75% of the viewport, capped at 384px at the 640px breakpoint. Top/bottom sheets size to their content unless Extent is provided. They follow viewport changes, retain modal focus, and dismiss on Escape, outside press or a child's `CloseTarget`. `HideClose` omits the generated close button. Text/Content supply the title/description; arbitrary children support forms or custom headers. A named footer flex container stays at the bottom.

`AlertDialogKind` uses `AlertDialogOptions{Small, CancelID, FooterID}`. Outside presses are consumed without dismissal. `CancelID` selects the initial focused control; without one, the modal receives focus. Explicit action/cancel buttons use `CloseTarget`. Default and small layouts support responsive footers and centered narrow-screen text. Both kinds use `OpenOverlay`/`CloseOverlay`, including nested modal focus and callback-safe reopening. Enter/exit animations and the automatic alert-media header arrangement remain unfinished.

The fidelity harness accepts `--width` and `--height`, with separate artifacts for each viewport. At 420×636, all four Sheet comparisons and both dark AlertDialog comparisons pass the 1% gate. The light AlertDialog retains a shadow mismatch: 2.57% at 1× and 2.28% at 2×. This is outside the desktop reference guarantee and remains a refinement target. Input and Textarea follow the upstream breakpoint: 16px text below 768 logical pixels, 14px from 768; Command inputs stay at 14px. Caret, selection, wrapping and scrolling use those same metrics.

## Historical CPU native rendering

`skia` uses Skia revision `14c2431eaed7c0a097d197caa3669cda996c63b7`, matching Chromium 151.0.7922.71. Windows text uses Skia's DirectWrite backend and Chromium's Windows contrast/sRGB gamma defaults. Linux text uses Fontations (`skrifa` 0.43.2) and the Linux browser settings. `scripts/build-fontations.py` builds both configurations as a CPU raster library; its Cargo lock pins the Rust dependencies. No Cgo is used by the Go program. Skia's upstream BSD license is retained in the downloaded source checkout.

The bridge binds the variable Inter font directly, applies weight and optical-size axes, and draws HarfBuzz-shaped glyphs into a pinned sRGB surface. Disabled-control layers preserve LCD text; transparent composited groups use grayscale edges. Unlayered translucent control backgrounds use bounded F16 layers, retaining fractional alpha until compositing; rounded translucent borders keep the browser's separate border/background layer. Linux text contrast and gamma match the [Chromium 151 build configuration](https://chromium.googlesource.com/chromium/src/+/151.0.7922.71/skia/BUILD.gn). CSS colour conversion follows Chromium's float path through XYZ D50. The unmixed dark input border alpha has an interim CPU rounding calibration, and the dialog shadow is a measured approximation. The exact comparison still exposes differences; these changes do not establish pixel-perfect fidelity.

An existing local Skia library must be rebuilt with `python3 scripts/build-fontations.py` to provide the new `float_layer` bridge export. The build links a `.next` library and replaces the active library atomically after success. The legacy bridge source has the same export. The existing Fontations/Rust dependency setup is unchanged.

An older FreeType backend remains available for comparison:

```bash
bash scripts/build-skia.sh
CGO_ENABLED=0 go run ./reference/cpu/render -skia-library native/skia/libskia.so
CGO_ENABLED=0 go run ./reference/cpu/skia-probe -library native/skia/libskia.so
```

That script downloads [cskia v0.142.0](https://github.com/richardwilkes/cskia) (MPL-2.0), fetches matching headers, and links the archive with the local export bridge. It additionally requires curl and fontconfig, FreeType and GL link libraries. The separate probe examines button geometry; it does not establish component or font fidelity.

Current limitations include incomplete upstream variant/state coverage, popup animations and COLRv1 color-font paint graphs. Composition support depends on the host; see the [host capability matrix](docs/host-capabilities.md) for standalone composer plumbing and the Wails host limitations. GPU text now supports explicit and installed fallback fonts while preserving grapheme clusters and the primary baseline; see [font configuration](docs/components.md#rendering-and-lifecycle). Dialogs follow the viewport; popovers, tooltips, date pickers, hover cards and navigation menus are anchored. Direction contexts now provide inherited RTL layout and paragraph shaping; code typography uses bundled Ioskeley Mono Term faces on the GPU and Skia paths. Input and Textarea use grapheme boundaries for arrow navigation, pointer placement, wrapping and forward Delete. Their public selection APIs retain rune offsets, including explicit selections within a grapheme; OTP retains rune slots. Backspace follows Chromium's separate rules for accents, joined emoji, flags, variation selectors and tag sequences, using pinned Unicode 17.0.0 data. Shared browser fixtures pass on Linux; macOS/Windows browser runtime verification remains tracked in [issue #20](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/20). Visual caret order in bidirectional text also remains unfinished. Calendars support custom localized captions, weekdays and day labels; built-in locale tables, alternate calendars, multiple months, week numbers and month/year dropdowns remain unfinished. The Skia font uses the supplied font file; changing `Renderer.Font` does not select another font file. Skia reference tests skip if that library has not been built. GPU routing, batching, shader compilation and text shaping tests do not require Skia; visual shader execution uses the explicitly selected software driver.
