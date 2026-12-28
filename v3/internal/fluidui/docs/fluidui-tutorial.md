# Build a FluidUI app from scratch

This tutorial builds **Nimbus**, a small image-adjustment desktop app, using
only FluidUI. The finished app has a header, a sidebar with layers, a
custom-painted canvas, an inspector with real native controls, a modal export
dialog, notifications, and a dark/light theme switch.

There is no Wails host, webview, ASMR, HTML, CSS or JavaScript. The window is an
Ebitengine window, painting goes to a GPU target through `gpudraw`, and the
widget tree is ordinary Go values from the FluidUI package.

This is a host, so it lives inside the Wails module: `fluidui.NewGPURenderer` takes a
`uihost.Key`, which only this module can name. An application uses `app.Window.NewFluidUIWindow` and `window.Content`.

The complete, compilable source is in
[`examples/fluidui-starter`](../examples/fluidui-starter):

| File | Responsibility |
| --- | --- |
| [`main.go`](../examples/fluidui-starter/main.go) | Flags, window, device verification, GPU surface, capture |
| [`app.go`](../examples/fluidui-starter/app.go) | State, widgets, custom painting, theme switching |
| [`app_test.go`](../examples/fluidui-starter/app_test.go) | State and layout tests with no window |

The listings in this document are the exact files. If you change the example,
change the tutorial at the same time; the compiled example is the source of
truth.

## Contents

1. [What "only FluidUI" means](#1-what-only-fluidui-means)
2. [Prerequisites](#2-prerequisites)
3. [Project layout](#3-project-layout)
4. [The host: one window, one GPU target](#4-the-host-one-window-one-gpu-target)
5. [State, layout and callbacks](#5-state-layout-and-callbacks)
6. [Components in the app](#6-components-in-the-app)
7. [A custom-painted surface](#7-a-custom-painted-surface)
8. [Themes at runtime](#8-themes-at-runtime)
9. [Keyboard, focus and accessibility](#9-keyboard-focus-and-accessibility)
10. [Testing without a window](#10-testing-without-a-window)
11. [Troubleshooting](#11-troubleshooting)
12. [Where to go next](#12-where-to-go-next)
13. [Complete source listings](#appendix-a-complete-maingo)

## 1. What "only FluidUI" means

A FluidUI application is four cooperating layers:

| Layer | Package | What it does |
| --- | --- | --- |
| Widgets and composition | `github.com/wailsapp/wails/v3/pkg/fluidui` | Panels, actions, inputs, sliders, tabs, dialogs, notifications, FluidUI palettes |
| Retained UI engine | `github.com/wailsapp/wails/v3/pkg/fluidui` | Widget tree, Go flexbox, input, focus, editing, accessibility snapshots, text shaping |
| GPU drawing | `github.com/wailsapp/wails/v3/internal/fluidui/gpudraw` | Batches geometry into Ebitengine shaders and owns the offscreen GPU target |
| Desktop host | `github.com/wailsapp/wails/v3/internal/fluidui/stage` | Window input, layout/paint loop, on-demand frame reuse, clipboard, text input |

The root package has the historical package name `Australis`; the repository's
examples alias it to `ui`:

```go
import "github.com/wailsapp/wails/v3/pkg/fluidui"
import "github.com/wailsapp/wails/v3/pkg/fluidui"
```

FluidUI is a native component library, not a browser shim. Layout, state,
callbacks and accessibility metadata are Go. Only the geometry and glyph
composition are GPU work.

## 2. Prerequisites

Install:

- Go 1.26.5 or newer.
- Python 3 (the dependency preparation script uses it).
- A logged-in desktop session. Linux uses OpenGL, macOS uses Metal, and Windows
  uses DirectX. A remote shell without a display is not enough.

From the repository's `fluidui` directory, prepare the pinned rendering and text
dependencies once:

```sh
cd fluidui
```

The script downloads the pinned Ebitengine and go-text/typesetting sources into
the ignored `native/` directory and applies the included presentation and
text-shaping patches. It leaves the shared Go module cache unchanged. The
application needs no Skia, Rust, Cgo or browser toolchain.

The examples in this repository are designed to run with `CGO_ENABLED=0`. On a
machine with restricted home-directory permissions, point Go at writable caches:

```sh
export GOCACHE=/tmp/gocache
export GOMODCACHE=/tmp/gomodcache
export GOPATH=/tmp/gopath
export GOSUMDB=off
export CGO_ENABLED=0
```

Run the FluidUI gallery once to verify the prepared dependencies and the GPU
backend:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo -frames 30
```

A working run logs the actual device before it exits, for example:

```text
FluidUI renderer: hardware: OpenGL; device="AMD Radeon Graphics (radeonsi, gfx1151, ...)" verified=true
```

The shipped commands reject an unknown device or an implicit software fallback.
`-test-only-software` exists for explicit shader tests and bounded software
captures; it is not the normal application path.

## 3. Project layout

Nimbus lives inside the `fluidui` module, next to the other examples:

```text
fluidui/
  examples/fluidui-starter/
    main.go       host and GPU lifecycle
    app.go        model, widgets and custom paint
    app_test.go   state and layout tests
    README.md
  docs/
    fluidui-tutorial.md
```

Keeping the example in the module is intentional: it uses the prepared
Ebitengine/typesetting forks through the module's `replace` directives and
`native/` directory. A separate module would need the same prepared dependencies.

Run it from `fluidui/`:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-starter
```

A bounded smoke run exits after five updates:

```sh
CGO_ENABLED=0 go build -buildvcs=false -o /tmp/fluidui-starter ./examples/fluidui-starter
DISPLAY=:0 /tmp/fluidui-starter -frames 5
```

## 4. The host: one window, one GPU target

`main.go` owns everything outside the widget tree. The important pieces are:

1. Create a `gpudraw` backend and a `fluidui.Renderer` over it.
2. Load the embedded Manrope face into the backend, then select it on the
   renderer.
3. Build the `stage.Stage` with the retained `UI`, the renderer, a GPU frame
   provider, and resize/theme callbacks.
4. Run Ebitengine with an explicit graphics library.

### The GPU surface

The backend owns the offscreen target. Its size is the logical window size
multiplied by the display scale; a fractional density is rounded **up** so the
last physical pixel is never clipped:

```go
w, h := int(math.Ceil(float64(width)*scale)), int(math.Ceil(float64(height)*scale))
backend, err := gpudraw.NewWithOptions(w, h, scale, s.options)
if err != nil {
    return nil, err
}
renderer, err := fluidui.NewGPURenderer(uihost.Key{}, w, h, scale, theme, backend)
if err != nil {
    backend.Close()
    return nil, err
}
```

The options carry the embedded font:

```go
surface := &renderSurface{
    theme:   theme,
    options: gpudraw.Options{FontData: assets.Manrope, SystemFonts: true},
}
```

`assets.Manrope` is embedded in the `assets` package with its SIL Open Font
License. Supplying `FontData` means the binary never resolves a font path at
runtime. `FontFile` remains available for application-provided fonts, and
`SystemFonts` is optional fallback discovery; it is not needed for a bundled
Latin face, but it helps with mixed-script content.

Selecting the face takes one more step:

```go
renderer.Font = "Manrope"
app.ui.MeasureWidget = renderer.MeasureWidget
```

Setting `Renderer.Font` alone does not load anything. The backend must have
received the TTF bytes (or a file path), and the renderer's `Font` must name it.
The measurement callback and painting then share the same shaping results, so
editable text, carets and labels line up.

### The Ebitengine game

```go
game := &stage.Stage{
    UI:         app.ui,
    Renderer:   renderer,
    Width:      windowWidth,
    Height:     windowHeight,
    OnDemand:   true,
    FrameLimit: *frames,
    GPUFrame:   func() *gpu.Image { return surface.backend.Image() },
    ResizeRendererWithScale: func(width, height int, scale float64) (*fluidui.Renderer, error) {
        r, err := surface.resize(width, height, scale)
        if err != nil {
            return nil, err
        }
        r.Font = "Manrope"
        app.ui.MeasureWidget = r.MeasureWidget
        return r, nil
    },
}
defer game.Close()
```

`GPUFrame` is required. The host never snapshots a CPU-rendered window or
uploads a bitmap; it copies the completed GPU target on the GPU. `Game.Close`
releases the retained frame and the current renderer.

`OnDemand: true` means an unchanged frame reuses the last completed GPU texture
instead of laying out and drawing every tick. Input, component timers, resizing
and explicit invalidation all request a new frame. The trade-off is described in
section 6.

`ResizeRendererWithScale` is the density-aware hook. An ordinary resize calls
`Renderer.Resize` and retains glyph, shader and image caches. A monitor density
change replaces both backend and renderer; the game retires the old renderer.
The callback must update `UI.MeasureWidget` as shown, because the old renderer
is going away.

### Theme switching

The app exposes one callback and `main.go` connects it to the game:

```go
app.onTheme = func(dark bool) {
    next := borealis.Light()
    if dark {
        next = borealis.Dark()
    }
    if err := game.SetTheme(next); err != nil {
        log.Print(err)
    }
}
app.invalidate = game.Invalidate
```

`Game.SetTheme` validates the theme, applies it to the renderer, and invalidates
the retained frame. It does not rebuild the widget tree and does not lose edits,
selection, focus or scroll offsets. It runs on the UI goroutine, exactly like a
widget callback.

### Running the window

```go
gpu.SetWindowSize(windowWidth, windowHeight)
gpu.SetWindowSizeLimits(960, 700, 1920, 1200)
gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
stage.SyncToDisplay()
gpu.SetWindowTitle("Nimbus · FluidUI starter")
if *frames > 0 {
    gpu.SetRunnableOnUnfocused(true)
}
runErr := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{
    GraphicsLibrary: graphicsLibrary(),
    InitUnfocused:   *capture != "",
})
```

`SyncToDisplay` enables vsync and one UI update per presented frame, so a
120 Hz or 144 Hz display is handled without a fixed 60-update cap. Bounded runs
set `SetRunnableOnUnfocused(true)` so captures and smoke tests still complete
when another window has focus.

`graphicsLibrary()` asks for the platform backend explicitly:

```go
switch runtime.GOOS {
case "darwin":
    return gpu.GraphicsLibraryMetal
case "windows":
    return gpu.GraphicsLibraryDirectX
default:
    return gpu.GraphicsLibraryOpenGL
}
```

An explicit backend makes startup failures clear instead of letting a driver
silently choose another API.

### Device verification and capture

This repository's pinned Ebitengine exposes `gpu.ReadDebugInfo`. The starter
wraps the game and checks the device after Ebitengine has initialised it:

```go
func (g *appGame) Update() error {
    if !g.verified {
        info, err := verifyGPU()
        if err != nil {
            return err
        }
        log.Printf("Nimbus renderer: %s; device=%q", info.GraphicsLibrary, info.GraphicsDevice.Description)
        g.verified = true
    }
    return g.Game.Update()
}
```

`verifyGPU` rejects an unknown device, a mismatched graphics backend or a software device. That check is a
diagnostic; the widget and renderer code does not require `ReadDebugInfo`. If you
copy the app outside this prepared module, remove `verifyGPU` or supply your own
driver evidence.

The optional `-capture` flag reads the completed offscreen GPU target once and
writes a PNG:

```go
pixels := image.NewRGBA(source.Bounds())
source.ReadPixels(pixels.Pix)
```

`Renderer.Image()` deliberately panics on the GPU path. Intentional exports use
`Backend.Image()` as shown; ordinary presentation never reads pixels back.

## 5. State, layout and callbacks

`app.go` keeps the model and the widget tree together in one `studio` value:

```go
type studio struct {
    ui *fluidui.UI

    dark                  bool
    active                string
    exposure, saturation  float64
    glow                  float64
    showGrid, highQuality bool
    preset, profile       string
    exportName            string
    status                *fluidui.Widget
    themeLabel            *fluidui.Widget
    onTheme               func(bool)
    invalidate            func()
}
```

`newStudio` builds the tree **without a renderer**, which is why the test
process can exercise it with no window:

```go
func newStudio(dark bool) (*studio, error) {
    s := &studio{ui: fluidui.NewUI(), dark: dark, ...}
    // ... build header, body, footer ...
    if err := s.ui.AddTree(root, s.exportDialog()); err != nil {
        return nil, err
    }
    return s, nil
}
```

`AddTree` registers the whole hierarchy, assigns parents, and rejects duplicate
or missing IDs before anything is rendered. IDs are unique within one `fluidui.UI`.
The export dialog is a second root; it is hidden until a button with
`Trigger: "export-dialog"` opens it.

### The root flex layout

The root is a column filling the viewport, with a fixed header, a growing body
and a fixed footer:

```go
root := fluidui.NewFlex(fluidui.FlexStyle{
    Direction: fluidui.Column,
    Width:     fluidui.Percent(100),
    Height:    fluidui.Percent(100),
}, s.header(), s.body(), s.footer()).ID("app")
```

The body is a row with three regions:

```go
fluidui.NewFlex(fluidui.FlexStyle{
    Direction: fluidui.Row, Gap: 12, Padding: fluidui.AllEdges(12),
    Grow: 1, MinHeight: fluidui.Px(0),
}, s.sidebar(), s.center(), s.inspector()).ID("body")
```

The sidebar and inspector have fixed widths and `NoShrink: true`; the centre
grows and may shrink to zero:

```go
// sidebar
Width: fluidui.Px(212), NoShrink: true

// inspector
Width: fluidui.Px(300), NoShrink: true

// center
Grow: 1, MinWidth: fluidui.Px(0)
```

The minimum window size is 960×700, so the centre always has usable room. The
inspector panel fills the body height by growing its root, and a paint-only
spacer pushes the action row to the bottom:

```go
WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(300), NoShrink: true, MinHeight: fluidui.Px(0)})
```

There is no CSS. A few rules matter:

- `WithFlex` **replaces** the whole style. If you add `Grow` to a panel, keep
  `Direction: fluidui.Column`, because `NewPanel` normally supplies it.
- `MinWidth: fluidui.Px(0)` on a flexible text or control lets it shrink and ellipsize
  instead of forcing the row wider.
- `NoShrink: true` protects fixed navigation rails and small controls.
- `Grow: 1` fills remaining main-axis space; `fluidui.Percent(100)` fills the
  available cross-axis size.
- `Gap` is in logical pixels. Padding is an `Edges` value; `fluidui.AllEdges(12)` is
  the common case.

### Callbacks run on the UI goroutine

Every widget callback in this app exposes a plain Go value and runs on the
goroutine that calls `Game.Update` and `Game.Draw`:

```go
fluidui.NewSlider(fluidui.SliderProps{
    Value: s.exposure, Min: -100, Max: 100,
    OnChange: func(value float64) {
        s.exposure = value
        s.setStatus(fmt.Sprintf("Exposure: %+.0f", value))
    },
}).ID("exposure")
```

That is why the callback can write `s.exposure` and read `s.ui` directly. There
are no locks around the model, and there should not be: concurrent mutation from
another goroutine would race with layout, paint and `Lookup`.

If work arrives from a network call, file watcher or worker goroutine, send a
message to the UI goroutine (a channel consumed from `Game.Tick`, or a
`sync/atomic` state read by the next update) and perform the widget mutation
there. Never call `Game.SetTheme`, `UI.AddTree`, `Widget.Text = ...` or
`UI.OpenOverlay` from a background goroutine.

### Invalidation and on-demand frames

`OnDemand: true` makes the app repaint only when something changes. The game
invalidates automatically for input, component timers, resize and theme changes.
Programmatic mutations outside normal input dispatch need an explicit request.

The starter centralises that in one method and wires it to the game:

```go
func (s *studio) setStatus(message string) {
    s.status.Text = message
    s.invalidateFrame()
}

func (s *studio) invalidateFrame() {
    if s.invalidate != nil {
        s.invalidate()
    }
}
```

`main.go` supplies `app.invalidate = game.Invalidate`. Use `game.Invalidate()`
when layout, content or visibility may have changed; use
`game.InvalidatePaint()` when only the pixels of an application surface changed.
Call both on the UI goroutine.

The theme path is already covered by `Game.SetTheme`, but calling `SetStatus`
after it is harmless: invalidation is idempotent for a pending frame.

## 6. Components in the app

All FluidUI constructors return the engine's `fluidui.Element`. IDs are unique within
the UI. Nesting supplies parent IDs, so there is no manual parent bookkeeping.

### Panels and actions

The composition and inspector panels use `fluidui.NewCard`:

```go
panel := fluidui.NewCard(fluidui.CardProps{
    Title:       "Composition",
    Description: "Nocturne · native GPU preview",
    Actions: []fluidui.Element{
        fluidui.NewToggle("Show grid", fluidui.ToggleProps{Pressed:  s.showGrid,
            OnChange: s.setGrid, Icons: fluidui.IconSlots{Leading: lucide.LayoutGrid}, IconOnly: true}).ID("grid-toggle"),
        fluidui.NewButton("Fit to view", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() {
            s.setStatus("Canvas fitted to the window")
        }, Icons: fluidui.IconSlots{Leading: lucide.Expand}, IconOnly: true}).ID("fit"),
    },
}, tabs, spacer("composition-spacer", 8), cacheRow, notice).ID("composition")
```

`PanelProps.Actions` accepts ordinary controls. An icon-only button keeps a textual
label for accessibility and a tooltip, while painting only the icon.

### Inputs, selects and inspector rows

`fluidui.NewField` fixes the label width and gives the control the
remaining space:

```go
preset := fluidui.NewField(fluidui.FieldProps{Label: "Preset", Horizontal: true}, fluidui.NewInput(fluidui.InputProps{
        Value: s.preset,
        OnChange: func(value string) {
            s.preset = value
            s.setStatus("Preset: " + value)
        },
    }).ID("preset-name")).ID("preset-row")
```

`fluidui.NewSelect` uses the engine's native select menu:

```go
profile := fluidui.NewField(fluidui.FieldProps{Label: "Profile", Horizontal: true}, fluidui.NewSelect(fluidui.SelectProps{
        Value: s.profile,
        Options: []fluidui.SelectOption{
            {Value: "Display P3", Label: "Display P3"},
            {Value: "sRGB", Label: "sRGB"},
        },
        OnChange: func(value string) {
            s.profile = value
            s.setStatus("Profile: " + value)
        },
    }).ID("profile")).ID("profile-row")
```

### Sliders

`NewSlider` provides pointer dragging, arrow/Home/End keys and a `Step`:

```go
exposure := fluidui.NewField(fluidui.FieldProps{Label: "Exposure", Horizontal: true}, fluidui.NewSlider(fluidui.SliderProps{
        Value: s.exposure, Min: -100, Max: 100,
        OnChange: func(value float64) {
            s.exposure = value
            s.setStatus(fmt.Sprintf("Exposure: %+.0f", value))
        },
    }).ID("exposure")).ID("exposure-row")
```

The canvas reads `s.exposure`, `s.saturation` and `s.glow` in its paint
callback, so the sliders visibly change the custom surface as they move.

### Switches and programmatic state writes

A switch is a checkbox with switch painting:

```go
quality := inspectorSwitchRow("quality-row", "High quality", fluidui.NewSwitch(fluidui.SwitchProps{
    Checked: s.highQuality,
    OnChange: func(on bool) {
        s.highQuality = on
        s.setStatus(fmt.Sprintf("High quality: %t", on))
    },
}).ID("quality"))
```

When two controls represent the same state, keep them in sync in one place:

```go
func (s *studio) setGrid(on bool) {
    s.showGrid = on
    for _, id := range []string{"grid-toggle", "show-grid"} {
        if w, ok := s.ui.Lookup(id); ok {
            w.Checked = on
        }
    }
    s.setStatus(fmt.Sprintf("Grid: %t", on))
}
```

`Lookup` returns the live retained widget. Writing `Checked` is allowed on the
UI goroutine, followed by invalidation. It is not a new widget tree and does not
re-run `AddTree`.

### Tabs

`fluidui.NewTabs` retains every panel, so switching tabs keeps edits:

```go
tabs := fluidui.NewTabs(fluidui.TabsProps{
    Items: []fluidui.TabItem{
        {Value: "canvas", Text: "Canvas", Children: []fluidui.Element{
            fluidui.NewCustom(s.paintCanvas).ID("canvas").WithFlex(fluidui.FlexStyle{
                Width: fluidui.Percent(100), Height: fluidui.Px(280), NoShrink: true,
            }),
            fluidui.Text("Grid, glow and palette follow the live FluidUI theme").ID("canvas-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
        }},
        {Value: "notes", Text: "Notes", Children: []fluidui.Element{
            fluidui.NewTextarea(fluidui.TextareaProps{
                Value: "Lighting pass 04\n...",
            }).ID("notes"),
            fluidui.Text("Retained document state survives tab and theme switches").ID("notes-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
        }},
    },
    OnChange: func(value string) { s.setStatus("Tab: " + value) },
}).ID("center-tabs")
```

An empty `Value` selects the first enabled tab. Hidden panels leave layout and
hit testing but keep their widget state. Tab triggers support Tab/Shift+Tab,
Enter/Space and arrow keys.

### Dialogs

The export dialog is declarative. The header button opens it with `Trigger`; the
cancel button closes it with `CloseTarget`:

```go
fluidui.NewButton("Export", fluidui.ButtonProps{Trigger: "export-dialog"}).ID("export")
```

```go
func (s *studio) exportDialog() fluidui.Element {
    return fluidui.NewDialog(fluidui.DialogProps{
        Title:       "Export composition",
        Description: "Queue a PNG preview of the current native composition.",
    },
        // content...
        fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Justify: fluidui.JustifyEnd},
            fluidui.NewButton("Cancel", fluidui.ButtonProps{Variant: fluidui.Ghost, CloseTarget: "export-dialog"}).ID("export-cancel"),
            fluidui.NewButton("Queue export", fluidui.ButtonProps{OnClick: func() {
                s.setStatus("Queued export: " + s.exportName)
                _ = s.ui.CloseOverlay("export-dialog")
            }}).ID("export-run"),
        ).ID("export-actions"),
    ).ID("export-dialog")
}
```

The engine handles focus trapping, Escape dismissal and click-outside behaviour.
`UI.OpenOverlay`/`UI.CloseOverlay` are available when an application action
needs to control visibility directly. Dialog content is ordinary widgets, so
inputs and sliders inside it work exactly as they do in the inspector.

### Notifications

`fluidui.NewNotification` is a retained inline notice, not a fire-and-forget
toast. Dismissing it hides the widget and calls `OnDismiss`:

```go
notice := fluidui.NewNotification(fluidui.NotificationProps{
    Title:       "Preview is live",
    Description: "Shaders rendered on the GPU · no browser involved",
    Severity:    fluidui.ToneInfo,
    OnDismiss:   func() { s.setStatus("Preview notice dismissed") },
}).ID("render-notice")
```

Severity is carried by both colour and a status symbol, so it does not rely on
colour alone. The success badge in the sidebar uses the same component.

### Progress and disclosure

`fluidui.NewProgress(fraction).ID(id)` accepts a 0..1 value. The starter uses a
completed cache bar; a real task would write the retained progress widget's
`Value` (0..1) and invalidate the on-demand frame, or replace the widget when
its geometry changes.

`fluidui.NewCollapsible` with a `fluidui.NewCollapsibleContent` keeps its children alive
while collapsed and uses the engine's collapsible trigger. The layer list in the
sidebar is a disclosure with checkbox rows and eye actions.

## 7. A custom-painted surface

The canvas is the app's one hand-painted region:

```go
fluidui.NewCustom(s.paintCanvas).ID("canvas").WithFlex(fluidui.FlexStyle{
    Width: fluidui.Percent(100), Height: fluidui.Px(280), NoShrink: true,
})
```

`fluidui.NewCustom` takes a paint callback:

```go
func (s *studio) paintCanvas(r *fluidui.Renderer, b fluidui.Rect) {
    t := r.Theme
    exposure := s.exposure / 100 * .06
    base := blend(t.Background, t.Primary, .10+exposure)
    if !t.Dark {
        base = blend(t.Background, t.Primary, .05+exposure)
    }
    r.FillVerticalGradient(b, 12, base, t.Background)
    r.Border(b, 12, 1, t.Border)
    // grid, glow bands, orb, labels...
}
```

The callback receives the live renderer and the widget's world bounds. It can
use `Fill`, `Border`, `FillVerticalGradient`, `Shadow`, `Polygon`, `Text` and the
other public paint methods. The renderer applies the current font, clipping,
opacity and theme context.

Rules for a paint callback:

- **Paint only.** Do not mutate widgets, state or model fields from inside the
  callback; it runs during painting, not during the update phase.
- Do not retain the `*Renderer` or the bounds after returning.
- Do not read the framebuffer. `Renderer.Image()` panics on the GPU path.
- Read model fields through the `studio` pointer; the values are stable on the
  UI goroutine.
- Use `r.Theme` instead of hard-coded colours so light/dark switching is
  automatic. The starter's `blend` and `alpha` helpers preserve alpha.
- If the paint depends on state changed outside input dispatch, invalidate the
  host. A slider callback already does that.

The canvas is deliberately state-driven. Exposure changes the base tint,
saturation changes band opacity, glow changes halo intensity, the grid toggle
adds the graph paper, high quality adds stars and an outer ring, and the preset
name appears in the header label. That is a useful test of the retained model:
the same widget tree repaints with different pixels.

`NewCustom` is not focusable and has no built-in accessible role. If a custom
surface must be interactive or announced, wrap the interaction in real controls
or give the surrounding panel an accessible name; do not rely on a paint
callback to provide semantics. For custom *appearance* of a real control, the
engine's `Widget.PaintControl` hook is the right tool; it receives control state
and paint context and is used by FluidUI itself.

## 8. Themes at runtime

`borealis.Dark()` and `borealis.Light()` return complete `fluidui.Theme` values. They are
copies: customise fields before applying them.

```go
theme := borealis.Dark()
theme.Primary = fluidui.RGB(0x3a7bff)
if err := game.SetTheme(theme); err != nil {
    return err
}
```

The starter switches the complete theme from the header switch:

```go
fluidui.NewSwitch(fluidui.SwitchProps{Checked: s.dark, OnChange: s.setDark}).ID("theme")
```

```go
func (s *studio) setDark(dark bool) {
    s.dark = dark
    if s.themeLabel != nil {
        s.themeLabel.Text = themeName(dark)
    }
    if w, ok := s.ui.Lookup("theme"); ok {
        w.Checked = dark
    }
    if s.onTheme != nil {
        s.onTheme(dark)
    }
    s.setStatus("Theme: " + themeName(dark))
}
```

`Game.SetTheme` preserves widget values, focus, selection, scroll and the GPU
caches. The custom canvas needs no special code: it reads `r.Theme` on every
paint, so it follows the same switch.

Application-owned preference is the current model. Automatic OS theme
observation and CSS theme import are not implemented; read the OS preference
yourself and call `SetTheme` on the UI goroutine.

To capture both modes through the same renderer:

```sh
DISPLAY=:0 /tmp/fluidui-starter -capture /tmp/nimbus-dark.png
DISPLAY=:0 /tmp/fluidui-starter -dark=false -capture /tmp/nimbus-light.png
```

## 9. Keyboard, focus and accessibility

The engine supplies the keyboard behaviour; FluidUI supplies visible focus rings
and compact hit targets.

- **Tab / Shift+Tab** move focus through buttons, inputs, sliders, switches,
  tabs, menu triggers and dialog controls.
- **Enter / Space** activate actions and toggles.
- **Arrow keys** adjust sliders and navigate tabs, selects and menus.
- **Home / End** jump to slider or list boundaries where supported.
- **Escape** dismisses a dialog, menu or popover.
- Text fields support selection, clipboard, undo, IME composition and Unicode
  editing through the engine.

Focus is retained across layout changes and theme switches. The native
`stage.Stage` reports window focus changes to the UI and cancels pointer
capture when the window loses focus, so a held drag cannot continue invisibly.

Icon-only controls still need names. With `ButtonProps.IconOnly` (or `ToggleProps.IconOnly`), a button shows only its icon and uses `label` for its accessible name and tooltip; do not pass an empty
label for a control a user must understand. `WithTooltip` adds a hover tooltip,
but tooltip text is not the accessible name.

For explicit semantics, set `Widget.Accessibility`:

```go
label := "Play track"
button := &fluidui.Widget{
    ID: "play", Kind: fluidui.ButtonKind,
    Accessibility: &fluidui.AccessibilityOptions{Label: &label},
}
```

The implementation provides a typed, platform-neutral accessibility snapshot and
action interface. Built-in defaults cover buttons, checkboxes, switches,
toggles, labels, sliders and basic containers. Automatic host integration and
end-to-end VoiceOver, NVDA, Narrator and Orca support are **not** complete in
this snapshot; the native host does not publish the tree to an OS screen reader
by itself. There is an opt-in macOS adapter. Treat accessibility as an
application-level API you can query and drive, not as a finished platform
bridge.

Reduced motion is also an explicit application setting (`UI.ReducedMotion`), not
an automatic OS preference in this snapshot.

## 10. Testing without a window

`app_test.go` never creates an Ebitengine window. It builds the real widget tree,
lays it out, and calls callbacks:

```sh
CGO_ENABLED=0 go test -buildvcs=false ./examples/fluidui-starter
CGO_ENABLED=0 go vet -buildvcs=false ./examples/fluidui-starter
```

The tests cover:

- initial theme and the `onTheme` callback;
- layout at 1280×840 and at the 960×700 minimum;
- the custom canvas receiving a non-zero in-viewport size;
- opening and closing the export dialog;
- reset synchronising model and widget values;
- navigation variant changes through `Lookup`.

This is the main reason `newStudio` takes no renderer. Keep host concerns in
`main.go` and model/UI concerns in `app.go`, and most of the app stays testable
in a plain Go process.

For a bounded GPU smoke test:

```sh
CGO_ENABLED=0 go build -buildvcs=false -o /tmp/fluidui-starter ./examples/fluidui-starter
DISPLAY=:0 /tmp/fluidui-starter -frames 5
```

The app returns a non-zero status if the device is not verified or if no draw
was submitted.

For pixel work, the repository's `gpu_pixels` capture test renders the FluidUI
gallery into both themes at three sizes, including scrolling and a modal:

```sh
mkdir -p /tmp/fluidui-captures
FLUIDUI_CAPTURE_DIR=/tmp/fluidui-captures \
  CGO_ENABLED=0 go test -buildvcs=false -tags gpu_pixels ./gpudraw \
  -run '^TestFluidUIGalleryGPU$' -count=1 -timeout=180s
```

Those captures prove shader execution and frame stability. They do not prove OS
accessibility integration, physical input behaviour or pixel identity with an
external design.

## 11. Troubleshooting

| Symptom | Cause and fix |
| --- | --- |
| `failed to initialize GLFW` / no display | Run inside a logged-in desktop session. On Linux check `DISPLAY` (or the Wayland/Xwayland session) and that the user can open a window. |
| GPU device not verified | The driver did not report a known device. Check the vendor driver and the session's GPU access. Do not "fix" it by forcing software. |
| Software fallback rejected | Unset `LIBGL_ALWAYS_SOFTWARE`, `GALLIUM_DRIVER` and `MESA_LOADER_DRIVER_OVERRIDE`. The normal app requires hardware. Use `-test-only-software` only for explicit bounded shader tests. |
| Build fails in `gpu` or `typesetting` | Both are committed: run `git status` in them, and `git checkout -- .` there to undo local changes. |
| Blank or black window | Check that `GPUFrame` returns the live backend target, that the backend dimensions are positive, and that the renderer's `Font` was set after the backend loaded Manrope. `Renderer.Image()` cannot be used for presentation. |
| Theme switch changes nothing | Confirm `onTheme` calls `game.SetTheme`. Call it on the UI goroutine. If you bypass `SetTheme`, invalidate the on-demand frame yourself. |
| Custom canvas is stale | Its paint callback reads model state, but the host did not know the state changed. Call `game.Invalidate()` (layout) or `InvalidatePaint()` (paint only) from the update goroutine. |
| Text is invisible or falls back to boxes | `Renderer.Font` alone does not load a font. Pass `gpudraw.Options{FontData: assets.Manrope}` or a valid `FontFile`, then set `renderer.Font = "Manrope"`. Check `FontFallbackError` if using system fallbacks. |
| Capture is missing | `-capture` waits for the third completed frame. Keep `-frames` positive, use `SetRunnableOnUnfocused(true)` for bounded runs, and make sure the target has a valid size. |
| Resize leaves blurry or misaligned UI | The density callback must recreate the backend/renderer at `ceil(logical*scale)` and update `UI.MeasureWidget` before returning the replacement. |
| `amdgpu: os_same_file_description...` on stderr | A benign Mesa/amdgpu log on this host's setup; it appeared while the app still reported a verified hardware OpenGL device and rendered correctly. Treat it as a warning unless device verification or drawing fails. |

## 12. Where to go next

- **Fonts and fallback:** [font fallback](font-fallback.md) and the Manrope
  rendering notes in [FluidUI](fluidui.md).
- **Dockable workspaces:** [FluidUI workspaces](fluidui-workspaces.md) for nested
  splits, floating groups, tabs and layout persistence.
- **Terminal:** `UI.AddTerminal` provides a GPU-rendered terminal with ANSI
  colours and a theme that follows FluidUI light/dark.
- **Data grid:** `UI.AddDataGrid` provides a dense sortable/filterable table
  with column resizing, reordering and paging.
- **Icons:** the [Lucide port](icons.md) (1,866 typed icons) and FluidUI's built-in
  GPU vector set.
- **Skins:** [skins](skins.md) apply FluidUI's look to plain `ui.*` controls and
  docking workspaces.
- **Accessibility:** [the accessibility foundation](accessibility.md) and the
  opt-in [macOS adapter](accessibility-macos.md).
- **Automation and captures:** [MCP app automation](automation.md) for
  screenshots, video and virtual input.

## Appendix A: complete `main.go`

```go
// Command fluidui-starter runs Nimbus, the complete app built by the FluidUI
// tutorial. It uses only public FluidUI packages: gpudraw, stage and fluidui.
//
// From fluidui/:
//
//	CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-starter
//
// The host is tutorial section 4; bounded tests are section 10. See
// ../../docs/fluidui-tutorial.md and README.md.
package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
)

const (
	windowWidth  = 1280
	windowHeight = 840
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dark := flag.Bool("dark", true, "start with the FluidUI dark theme")
	frames := flag.Int("frames", 0, "exit after a bounded number of updates; zero stays open")
	capture := flag.String("capture", "", "write one GPU-rendered PNG and exit")
	scaleFlag := flag.Float64("scale", 0, "physical pixels per logical pixel; zero follows the monitor")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flag.Args())
	}
	if *frames < 0 {
		return fmt.Errorf("frames must not be negative")
	}
	if *capture != "" && *frames == 0 {
		*frames = 8 // an explicit capture is always bounded
	}

	app, err := newStudio(*dark)
	if err != nil {
		return err
	}

	scale := *scaleFlag
	if scale <= 0 {
		scale = stage.DefaultRenderScale()
	}
	theme := borealis.Light()
	if *dark {
		theme = borealis.Dark()
	}
	// The surface owns the GPU target and retains font/shader caches across
	// ordinary resizes. This is the public-API version of the demos' internal
	// helper, and it is all a FluidUI host needs.
	surface := &renderSurface{
		theme:   theme,
		options: gpudraw.Options{FontData: assets.Manrope, SystemFonts: true},
	}
	renderer, err := surface.resize(windowWidth, windowHeight, scale)
	if err != nil {
		return err
	}
	renderer.Font = "Manrope"
	app.ui.MeasureWidget = renderer.MeasureWidget

	game := &appGame{Game: &stage.Stage{
		UI:         app.ui,
		Renderer:   renderer,
		Width:      windowWidth,
		Height:     windowHeight,
		OnDemand:   true,
		FrameLimit: *frames,
		GPUFrame:   func() *gpu.Image { return surface.backend.Image() },
		ResizeRendererWithScale: func(width, height int, scale float64) (*fluidui.Renderer, error) {
			r, err := surface.resize(width, height, scale)
			if err != nil {
				return nil, err
			}
			r.Font = "Manrope"
			app.ui.MeasureWidget = r.MeasureWidget
			return r, nil
		},
	}}
	defer game.Close()

	// Runtime theme switching is an ordinary Game.SetTheme call on the UI
	// goroutine. It invalidates the retained frame and keeps widget state.
	app.onTheme = func(dark bool) {
		next := borealis.Light()
		if dark {
			next = borealis.Dark()
		}
		if err := game.SetTheme(next); err != nil {
			log.Print(err)
		}
	}
	app.invalidate = game.Invalidate

	// An explicit capture fixes the startup density and exits after FrameLimit
	// updates, exactly like cmd/fluidui-demo's bounded test mode.
	if *frames > 0 {
		game.RenderScale = scale
	}
	var captureErr error
	captured := false
	if *capture != "" {
		game.FrameObserver = func(metrics stage.FrameMetrics) {
			if captured || metrics.Draw < 3 {
				return
			}
			captured = true
			captureErr = saveFrame(surface.backend.Image(), *capture)
		}
	}

	if err := app.ui.Layout(fluidui.Rect{W: windowWidth, H: windowHeight}); err != nil {
		return err
	}
	gpu.SetWindowSize(windowWidth, windowHeight)
	gpu.SetWindowSizeLimits(960, 700, 1920, 1200)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	stage.SyncToDisplay()
	gpu.SetWindowTitle("Nimbus · FluidUI starter")
	if *frames > 0 {
		gpu.SetRunnableOnUnfocused(true)
	}

	runErr := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{
		GraphicsLibrary: graphicsLibrary(),
		InitUnfocused:   *capture != "",
	})
	if *capture != "" && !captured {
		captureErr = fmt.Errorf("no GPU frame was available for capture")
	}
	if runErr == nil && (!game.verified || game.DrawCount == 0 || surface.backend.Stats().DrawCalls == 0) {
		runErr = fmt.Errorf("the app ended without a verified GPU draw")
	}
	if runErr == nil {
		log.Printf("Nimbus rendered %d frames with %d draw submissions", game.DrawCount, surface.backend.Stats().DrawCalls)
	}
	return errors.Join(runErr, captureErr)
}

// appGame verifies the actual graphics device after Ebitengine has created it.
// Device evidence replaces the requested backend name: a missing display, an
// unknown driver or an implicit software fallback fails instead of silently
// presenting a CPU image.
type appGame struct {
	*stage.Stage
	verified bool
}

func (g *appGame) Update() error {
	if !g.verified {
		info, err := verifyGPU()
		if err != nil {
			return err
		}
		log.Printf("Nimbus renderer: %s; device=%q", info.GraphicsLibrary, info.GraphicsDevice.Description)
		g.verified = true
	}
	return g.Game.Update()
}

func verifyGPU() (gpu.DebugInfo, error) {
	var info gpu.DebugInfo
	gpu.ReadDebugInfo(&info)
	if !info.GraphicsDevice.Known || strings.TrimSpace(info.GraphicsDevice.Description) == "" {
		return info, fmt.Errorf("GPU device was not verified for %s; check the display and graphics driver", info.GraphicsLibrary)
	}
	if info.GraphicsLibrary != graphicsLibrary() {
		return info, fmt.Errorf("requested %s but initialized %s", graphicsLibrary(), info.GraphicsLibrary)
	}
	if info.GraphicsDevice.Software {
		return info, fmt.Errorf("hardware GPU required, but %s initialized software device %q",
			info.GraphicsLibrary, info.GraphicsDevice.Description)
	}
	return info, nil
}

// graphicsLibrary asks for the platform's native backend explicitly. Without
// this, a failed Metal/DirectX/OpenGL request can fall back to another library
// on some drivers, which makes startup failures much harder to diagnose.
func graphicsLibrary() gpu.GraphicsLibrary {
	switch runtime.GOOS {
	case "darwin":
		return gpu.GraphicsLibraryMetal
	case "windows":
		return gpu.GraphicsLibraryDirectX
	default:
		return gpu.GraphicsLibraryOpenGL
	}
}

// renderSurface owns the GPU backend and renderer (tutorial section 4). An ordinary resize calls
// Renderer.Resize in place so glyph, shader and image caches survive. A density
// change replaces both; Game then retires the previous renderer.
type renderSurface struct {
	options  gpudraw.Options
	theme    fluidui.Theme
	backend  *gpudraw.Backend
	renderer *fluidui.Renderer
	scale    float64
}

func (s *renderSurface) resize(width, height int, scale float64) (*fluidui.Renderer, error) {
	w, h := int(math.Ceil(float64(width)*scale)), int(math.Ceil(float64(height)*scale))
	if s.renderer != nil && scale == s.scale {
		if err := s.renderer.Resize(w, h); err != nil {
			return nil, err
		}
		return s.renderer, nil
	}
	theme := s.theme
	if s.renderer != nil {
		theme = s.renderer.Theme
	}
	backend, err := gpudraw.NewWithOptions(w, h, scale, s.options)
	if err != nil {
		return nil, err
	}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, w, h, scale, theme, backend)
	if err != nil {
		backend.Close()
		return nil, err
	}
	if s.renderer != nil {
		renderer.Font = s.renderer.Font
	}
	s.backend, s.renderer, s.scale = backend, renderer, scale
	return renderer, nil
}

func saveFrame(source *gpu.Image, path string) error {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	pixels := image.NewRGBA(source.Bounds())
	source.ReadPixels(pixels.Pix)
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(file, pixels); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
```

## Appendix B: complete `app.go`

```go
// Nimbus is a compact image-adjustment app built only from native FluidUI GPU
// UI. There is no Wails host, webview, HTML/CSS or browser anywhere in it.
//
// app.go owns the widget tree and the application state. main.go owns the
// Ebitengine window and the GPU renderer. The tutorial that walks through this
// file lives in ../../docs/fluidui-tutorial.md.
package main

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	defaultExposure   = 18.0
	defaultSaturation = 36.0
	defaultGlow       = 59.0
)

// studio is the complete application model. Every field is written on the UI
// goroutine: constructors run before the window starts, and all later writes
// happen inside widget callbacks or the host's Update function.
type studio struct {
	ui *fluidui.UI

	dark                  bool
	active                string
	exposure, saturation  float64
	glow                  float64
	showGrid, highQuality bool
	preset, profile       string
	exportName            string
	status                *fluidui.Widget
	themeLabel            *fluidui.Widget
	onTheme               func(bool)
	invalidate            func()
}

// newStudio builds the retained widget tree without touching a GPU (tutorial
// section 5). That keeps
// the model testable in a plain `go test` process; main.go attaches the
// renderer afterwards.
func newStudio(dark bool) (*studio, error) {
	s := &studio{
		ui:          fluidui.NewUI(),
		dark:        dark,
		active:      "canvas",
		exposure:    defaultExposure,
		saturation:  defaultSaturation,
		glow:        defaultGlow,
		showGrid:    true,
		highQuality: true,
		preset:      "Nocturne",
		profile:     "Display P3",
		exportName:  "nocturne-01.png",
	}
	status := fluidui.NewText("Ready · native FluidUI", fluidui.TextProps{Truncate: true}).ID("status").
		WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)})
	s.status = status.Widget

	root := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column,
		Width:     fluidui.Percent(100),
		Height:    fluidui.Percent(100),
	}, s.header(), s.body(), s.footer()).ID("app")
	root.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.FillVerticalGradient(b, 0, r.Theme.Background, blend(r.Theme.Background, r.Theme.Card, .35))
	}

	// AddTree validates every ID and parent in one pass. The export dialog is a
	// second root; it stays hidden until a button with Trigger: "export-dialog"
	// opens it.
	if err := s.ui.AddTree(root, s.exportDialog()); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *studio) header() fluidui.Element {
	brand := fluidui.NewCustom(paintBrand).ID("brand").
		WithFlex(fluidui.FlexStyle{Width: fluidui.Px(34), Height: fluidui.Px(34), NoShrink: true})
	brandCopy := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 1, Grow: 1, MinWidth: fluidui.Px(0)},
		fluidui.NewText("Nimbus", fluidui.TextProps{Size: 22, Weight: 700}).ID("title"),
		fluidui.Text("FluidUI starter · pure Go FluidUI").ID("tagline").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
	).ID("brand-copy")
	themeLabel := fluidui.NewText(themeName(s.dark), fluidui.TextProps{Truncate: true}).ID("theme-label")
	s.themeLabel = themeLabel.Widget
	divider := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y + (b.H-22)/2, W: 1, H: 22}, 0, r.Theme.Border)
	}).ID("header-divider").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(1), Height: fluidui.Px(24), NoShrink: true})

	header := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 12, AlignItems: fluidui.AlignCenter, NoShrink: true,
		Height: fluidui.Px(68), Padding: fluidui.Edges{Top: 14, Right: 20, Bottom: 14, Left: 20},
	},
		brand,
		brandCopy,
		fluidui.Text("Saved just now").ID("saved").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		fluidui.NewButton("Undo", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() {
			s.setStatus("Nothing to undo")
		}, Icons: fluidui.IconSlots{Leading: lucide.Undo2}, IconOnly: true}).ID("undo"),
		fluidui.NewButton("Redo", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() {
			s.setStatus("Nothing to redo")
		}, Icons: fluidui.IconSlots{Leading: lucide.Redo2}, IconOnly: true}).ID("redo"),
		divider,
		themeLabel,
		fluidui.NewSwitch(fluidui.SwitchProps{Checked: s.dark, OnChange: s.setDark}).ID("theme"),
		fluidui.NewButton("Export", fluidui.ButtonProps{Trigger: "export-dialog"}).ID("export"),
	).ID("header")
	header.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.FillVerticalGradient(b, 0, r.Theme.Card, blend(r.Theme.Card, r.Theme.Background, .55))
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, r.Theme.Border)
	}
	return header
}

// body is the root flex row described in tutorial section 5.
func (s *studio) body() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 12, Padding: fluidui.AllEdges(12),
		Grow: 1, MinHeight: fluidui.Px(0),
	}, s.sidebar(), s.center(), s.inspector()).ID("body")
}

func (s *studio) sidebar() fluidui.Element {
	projectTile := fluidui.NewFlex(fluidui.FlexStyle{
		Width: fluidui.Px(34), Height: fluidui.Px(34), NoShrink: true,
		Justify: fluidui.JustifyCenter, AlignItems: fluidui.AlignCenter,
	}, fluidui.NewIcon(lucide.Folder, fluidui.IconOptions{}).ID("project-icon")).ID("project-tile")
	projectTile.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 9, alpha(r.Theme.Primary, 36))
		r.Border(b, 9, 1, alpha(r.Theme.Primary, 72))
	}
	project := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 10, AlignItems: fluidui.AlignCenter, Padding: fluidui.AllEdges(9),
	}, projectTile, fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 1, Grow: 1, MinWidth: fluidui.Px(0)},
		fluidui.NewText("Nocturne", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("project-name"),
		fluidui.Text("12 layers · 4096 × 2560").ID("project-meta").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
	).ID("project-copy")).ID("project")
	project.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 9, alpha(r.Theme.Primary, 14))
		r.Border(b, 9, 1, alpha(r.Theme.Primary, 54))
	}

	nav := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 2}).ID("nav")
	for _, item := range []struct{ id, label string }{
		{"canvas", "Canvas"}, {"layers", "Layers"}, {"assets", "Assets"}, {"history", "History"},
	} {
		item := item
		variant := fluidui.Ghost
		if item.id == s.active {
			variant = fluidui.Secondary
		}
		nav = nav.WithChildren(fluidui.NewButton(item.label, fluidui.ButtonProps{
			Variant: variant,
			OnClick: func() { s.selectSection(item.id, item.label) },
		}).ID("nav-"+item.id))
	}

	layers := fluidui.NewCollapsible(fluidui.CollapsibleProps{Open: true},
		fluidui.Button("Layers").ID("layers::trigger").Variant(fluidui.Ghost).Trigger("layers"),
		fluidui.NewCollapsibleContent(
			s.layerRow("layer-backdrop", "Backdrop", true),
			s.layerRow("layer-fluidui", "FluidUI glow", true),
			s.layerRow("layer-type", "Type", false),
		).ID("layers::content"),
	).ID("layers")

	notice := fluidui.NewNotification(fluidui.NotificationProps{
		Title:       "Draft saved",
		Description: "Local GPU preview",
		Severity:    fluidui.ToneSuccess,
		OnDismiss:   func() { s.setStatus("Draft notice dismissed") },
	}).ID("draft-notice")

	sidebar := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 10, Width: fluidui.Px(212), NoShrink: true,
		Padding: fluidui.AllEdges(12),
	},
		fluidui.Text("WORKSPACE").ID("workspace-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		project,
		fluidui.Text("NAVIGATE").ID("navigate-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		nav,
		fluidui.Text("LAYERS").ID("layers-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		layers,
		spacer("sidebar-spacer", 8),
		notice,
	).ID("sidebar")
	sidebar.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.FillVerticalGradient(b, 12, r.Theme.Card, blend(r.Theme.Card, r.Theme.Background, .45))
		r.Border(b, 12, 1, r.Theme.Border)
	}
	return sidebar
}

func (s *studio) layerRow(id, name string, checked bool) fluidui.Element {
	row := fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(30), NoShrink: true},
		fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: checked, OnChange: func(on bool) {
			s.setStatus(fmt.Sprintf("%s visible: %t", name, on))
		}}).ID(id+"::visible"),
		fluidui.NewText(name, fluidui.TextProps{Truncate: true}).ID(id+"::name").WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)}),
		fluidui.NewButton("Focus "+name, fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() {
			s.setStatus("Focused layer: " + name)
		}, Icons: fluidui.IconSlots{Leading: lucide.Eye}, IconOnly: true}).ID(id+"::eye"),
	).ID(id)
	return row
}

// center composes the panel, tabs, progress and notification from tutorial
// section 6.
func (s *studio) center() fluidui.Element {
	tabs := fluidui.NewTabs(fluidui.TabsProps{
		Items: []fluidui.TabItem{
			{Value: "canvas", Text: "Canvas", Children: []fluidui.Element{
				fluidui.NewCustom(s.paintCanvas).ID("canvas").WithFlex(fluidui.FlexStyle{
					Width: fluidui.Percent(100), Height: fluidui.Px(280), NoShrink: true,
				}),
				fluidui.Text("Grid, glow and palette follow the live FluidUI theme").ID("canvas-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
			}},
			{Value: "notes", Text: "Notes", Children: []fluidui.Element{
				fluidui.NewTextarea(fluidui.TextareaProps{
					Value: "Lighting pass 04\nFluidUI gradient banked behind the subject.\nNext: reduce the halo at the lower edge.",
				}).ID("notes"),
				fluidui.Text("Retained document state survives tab and theme switches").ID("notes-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
			}},
		},
		OnChange: func(value string) { s.setStatus("Tab: " + value) },
	}).ID("center-tabs").WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8})

	progress := fluidui.NewProgress(1).ID("cache-progress").WithFlex(fluidui.FlexStyle{
		Height: fluidui.Px(6), Grow: 1, MinWidth: fluidui.Px(80),
	})
	cacheRow := fluidui.NewFlex(fluidui.FlexStyle{Gap: 10, AlignItems: fluidui.AlignCenter, NoShrink: true},
		progress,
		fluidui.Text("GPU frame cached").ID("cache-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
	).ID("cache-row")

	notice := fluidui.NewNotification(fluidui.NotificationProps{
		Title:       "Preview is live",
		Description: "Shaders rendered on the GPU · no browser involved",
		Severity:    fluidui.ToneInfo,
		OnDismiss:   func() { s.setStatus("Preview notice dismissed") },
	}).ID("render-notice")

	panel := fluidui.NewCard(fluidui.CardProps{
		Title:       "Composition",
		Description: "Nocturne · native GPU preview",
		Actions: []fluidui.Element{
			fluidui.NewToggle("Show grid", fluidui.ToggleProps{Pressed:  s.showGrid,
				OnChange: s.setGrid, Icons: fluidui.IconSlots{Leading: lucide.LayoutGrid}, IconOnly: true}).ID("grid-toggle"),
			fluidui.NewButton("Fit to view", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() {
				s.setStatus("Canvas fitted to the window")
			}, Icons: fluidui.IconSlots{Leading: lucide.Expand}, IconOnly: true}).ID("fit"),
		},
	}, tabs, spacer("composition-spacer", 8), cacheRow, notice).ID("composition").
		WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, MinHeight: fluidui.Px(0)})

	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, MinWidth: fluidui.Px(0)}, panel).ID("center")
}

func (s *studio) inspector() fluidui.Element {
	preset := fluidui.NewField(fluidui.FieldProps{Label: "Preset", Horizontal: true}, fluidui.NewInput(fluidui.InputProps{
			Value: s.preset,
			OnChange: func(value string) {
				s.preset = value
				s.setStatus("Preset: " + value)
			},
		}).ID("preset-name")).ID("preset-row")
	profile := fluidui.NewField(fluidui.FieldProps{Label: "Profile", Horizontal: true}, fluidui.NewSelect(fluidui.SelectProps{
			Value: s.profile,
			Options: []fluidui.SelectOption{
				{Value: "Display P3", Label: "Display P3"},
				{Value: "sRGB", Label: "sRGB"},
			},
			OnChange: func(value string) {
				s.profile = value
				s.setStatus("Profile: " + value)
			},
		}).ID("profile")).ID("profile-row")
	exposure := fluidui.NewField(fluidui.FieldProps{Label: "Exposure", Horizontal: true}, fluidui.NewSlider(fluidui.SliderProps{
			Value: s.exposure, Min: -100, Max: 100,
			OnChange: func(value float64) {
				s.exposure = value
				s.setStatus(fmt.Sprintf("Exposure: %+.0f", value))
			},
		}).ID("exposure")).ID("exposure-row")
	saturation := fluidui.NewField(fluidui.FieldProps{Label: "Saturation", Horizontal: true}, fluidui.NewSlider(fluidui.SliderProps{
			Value: s.saturation, Min: 0, Max: 100,
			OnChange: func(value float64) {
				s.saturation = value
				s.setStatus(fmt.Sprintf("Saturation: %.0f", value))
			},
		}).ID("saturation")).ID("saturation-row")
	glow := fluidui.NewField(fluidui.FieldProps{Label: "Glow", Horizontal: true}, fluidui.NewSlider(fluidui.SliderProps{
			Value: s.glow, Min: 0, Max: 100,
			OnChange: func(value float64) {
				s.glow = value
				s.setStatus(fmt.Sprintf("Glow: %.0f", value))
			},
		}).ID("glow")).ID("glow-row")

	grid := inspectorSwitchRow("grid-row", "Show grid", fluidui.NewSwitch(fluidui.SwitchProps{
		Checked:  s.showGrid,
		OnChange: s.setGrid,
	}).ID("show-grid"))
	quality := inspectorSwitchRow("quality-row", "High quality", fluidui.NewSwitch(fluidui.SwitchProps{
		Checked: s.highQuality,
		OnChange: func(on bool) {
			s.highQuality = on
			s.setStatus(fmt.Sprintf("High quality: %t", on))
		},
	}).ID("quality"))

	actions := fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, NoShrink: true},
		fluidui.NewButton("Apply", fluidui.ButtonProps{Variant: fluidui.Default, OnClick: func() {
			s.setStatus(fmt.Sprintf("Applied %s · exposure %+.0f", s.preset, s.exposure))
		}}).ID("apply").WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(32), NoShrink: true}),
		fluidui.NewButton("Reset", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: s.reset}).ID("reset"),
	).ID("inspector-actions")

	panel := fluidui.NewCard(fluidui.CardProps{
		Title:       "Inspector",
		Description: "Non-destructive adjustments",
	},
		fluidui.Text("ADJUSTMENTS").ID("adjust-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		preset,
		exposure,
		saturation,
		glow,
		divider("inspector-divider-a"),
		fluidui.Text("OUTPUT").ID("output-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		profile,
		grid,
		quality,
		divider("inspector-divider-b"),
		spacer("inspector-spacer", 8),
		actions,
		fluidui.Text("All callbacks run on the UI goroutine").ID("inspector-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
	).ID("inspector").WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(300), NoShrink: true, MinHeight: fluidui.Px(0)})
	return panel
}

func (s *studio) footer() fluidui.Element {
	dot := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, b.W/2, r.Theme.Primary)
	}).ID("status-dot").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(7), Height: fluidui.Px(7), NoShrink: true})
	footer := fluidui.NewFlex(fluidui.FlexStyle{
		Height: fluidui.Px(32), NoShrink: true, Padding: fluidui.Edges{Left: 16, Right: 16},
		Gap: 10, AlignItems: fluidui.AlignCenter,
	}, dot, fluidui.Element{Widget: s.status}, spacer("footer-spacer", 0), fluidui.Text("Tab to focus · Enter to activate").ID("hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})).ID("footer")
	footer.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 0, r.Theme.Card)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: 1}, 0, r.Theme.Border)
	}
	return footer
}

// exportDialog is a real modal overlay. Trigger/CloseTarget are declarative:
// the engine opens and closes it without application-side visibility flags. The
// action queues a demonstration message; -capture in main.go writes the real
// GPU-rendered PNG.
func (s *studio) exportDialog() fluidui.Element {
	return fluidui.NewDialog(fluidui.DialogProps{
		Title:       "Export composition",
		Description: "Queue a PNG preview of the current native composition.",
	},
		fluidui.NewField(fluidui.FieldProps{Label: "File name", Horizontal: true}, fluidui.NewInput(fluidui.InputProps{
				Value:    s.exportName,
				OnChange: func(value string) { s.exportName = value },
			}).ID("export-name")).ID("export-name-row"),
		fluidui.NewField(fluidui.FieldProps{Label: "Quality", Horizontal: true}, fluidui.NewSlider(fluidui.SliderProps{
				Value:    92,
				Min:      10,
				Max:      100,
				OnChange: func(value float64) { s.setStatus(fmt.Sprintf("Export quality: %.0f", value)) },
			}).ID("export-quality")).ID("export-quality-row"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Justify: fluidui.JustifyEnd},
			fluidui.NewButton("Cancel", fluidui.ButtonProps{Variant: fluidui.Ghost, CloseTarget: "export-dialog"}).ID("export-cancel"),
			fluidui.NewButton("Queue export", fluidui.ButtonProps{OnClick: func() {
				s.setStatus("Queued export: " + s.exportName)
				_ = s.ui.CloseOverlay("export-dialog")
			}}).ID("export-run"),
		).ID("export-actions"),
	).ID("export-dialog")
}

func (s *studio) selectSection(id, label string) {
	s.active = id
	for _, section := range []string{"canvas", "layers", "assets", "history"} {
		if w, ok := s.ui.Lookup("nav-" + section); ok {
			w.Variant = fluidui.Ghost
			if section == id {
				w.Variant = fluidui.Secondary
			}
		}
	}
	s.setStatus(label + " workspace")
	s.invalidateFrame()
}

// setGrid keeps the inspector switch and the panel's icon toggle in sync. Both
// callbacks run on the UI goroutine, so the retained widgets can be written
// directly and the on-demand host is invalidated once.
func (s *studio) setGrid(on bool) {
	s.showGrid = on
	for _, id := range []string{"grid-toggle", "show-grid"} {
		if w, ok := s.ui.Lookup(id); ok {
			w.Checked = on
		}
	}
	s.setStatus(fmt.Sprintf("Grid: %t", on))
}

// setDark is the runtime theme switch from tutorial section 8.
func (s *studio) setDark(dark bool) {
	s.dark = dark
	if s.themeLabel != nil {
		s.themeLabel.Text = themeName(dark)
	}
	if w, ok := s.ui.Lookup("theme"); ok {
		w.Checked = dark
	}
	if s.onTheme != nil {
		s.onTheme(dark)
	}
	s.setStatus("Theme: " + themeName(dark))
}

// reset is a programmatic widget mutation: it writes model fields and the
// retained widgets, then asks the on-demand host for a full frame. It runs from
// an input callback here, but the explicit invalidation makes the requirement
// obvious and keeps the method safe if a future caller runs it from Tick.
func (s *studio) reset() {
	s.exposure, s.saturation, s.glow = defaultExposure, defaultSaturation, defaultGlow
	s.showGrid, s.highQuality = true, true
	setValue(s.ui, "exposure", s.exposure)
	setValue(s.ui, "saturation", s.saturation)
	setValue(s.ui, "glow", s.glow)
	if w, ok := s.ui.Lookup("show-grid"); ok {
		w.Checked = true
	}
	if w, ok := s.ui.Lookup("grid-toggle"); ok {
		w.Checked = true
	}
	if w, ok := s.ui.Lookup("quality"); ok {
		w.Checked = true
	}
	s.setStatus("Adjustments reset")
	s.invalidateFrame()
}

func (s *studio) setStatus(message string) {
	s.status.Text = message
	s.invalidateFrame()
}

func (s *studio) invalidateFrame() {
	if s.invalidate != nil {
		s.invalidate()
	}
}

func setValue(ui *fluidui.UI, id string, value float64) {
	if w, ok := fluidui.Lookup(id); ok {
		w.Value = value
	}
}

func themeName(dark bool) string {
	if dark {
		return "Dark"
	}
	return "Light"
}

func inspectorSwitchRow(id, label string, control fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(28), NoShrink: true},
		fluidui.NewText(label, fluidui.TextProps{Truncate: true}).ID(id+"::label").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(84), NoShrink: true}),
		spacer(id+"::gap", 0),
		control,
	).ID(id)
}

func divider(id string) fluidui.Element {
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 0, r.Theme.Border)
	}).ID(id).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(1), NoShrink: true})
}

func spacer(id string, minimum float64) fluidui.Element {
	return fluidui.NewCustom(func(*fluidui.Renderer, fluidui.Rect) {}).ID(id).
		WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(minimum)})
}

// paintBrand is a paint-only custom surface: it reads the live theme and never
// mutates the UI or retains the renderer.
func paintBrand(r *fluidui.Renderer, b fluidui.Rect) {
	r.Fill(b, 9, r.Theme.Primary)
	r.Fill(fluidui.Rect{X: b.X + 1, Y: b.Y + 1, W: b.W - 2, H: b.H / 2}, 8, color.NRGBA{R: 255, G: 255, B: 255, A: 26})
	ink := r.Theme.PrimaryForeground
	w, h := b.W, b.H
	r.Fill(fluidui.Rect{X: b.X + w*.23, Y: b.Y + h*.26, W: w * .13, H: h * .48}, 2, ink)
	r.Fill(fluidui.Rect{X: b.X + w*.64, Y: b.Y + h*.26, W: w * .13, H: h * .48}, 2, ink)
	r.Polygon([][2]float64{
		{b.X + w*.34, b.Y + h*.26},
		{b.X + w*.45, b.Y + h*.26},
		{b.X + w*.68, b.Y + h*.74},
		{b.X + w*.57, b.Y + h*.74},
	}, ink)
}

// paintCanvas is the custom-painted surface from tutorial section 7. It reads model state
// and renderer theme every frame, so a slider, grid toggle or theme switch is
// visible without rebuilding the widget tree.
func (s *studio) paintCanvas(r *fluidui.Renderer, b fluidui.Rect) {
	t := r.Theme
	exposure := s.exposure / 100 * .06
	base := blend(t.Background, t.Primary, .10+exposure)
	if !t.Dark {
		base = blend(t.Background, t.Primary, .05+exposure)
	}
	r.FillVerticalGradient(b, 12, base, t.Background)
	r.Border(b, 12, 1, t.Border)

	inner := b.Inset(1)
	if s.showGrid {
		const step = 32
		for x := inner.X + step; x < inner.X+inner.W-8; x += step {
			r.Fill(fluidui.Rect{X: x, Y: inner.Y + 12, W: 1, H: inner.H - 24}, 0, alpha(t.Border, 70))
		}
		for y := inner.Y + step; y < inner.Y+inner.H-8; y += step {
			r.Fill(fluidui.Rect{X: inner.X + 12, Y: y, W: inner.W - 24, H: 1}, 0, alpha(t.Border, 70))
		}
	}

	cx, cy := b.X+b.W*.52, b.Y+b.H*.54
	halo := min(b.W, b.H) * .40
	glow := .30 + s.glow/100*.70
	saturation := .45 + s.saturation/100*.55
	for _, band := range []struct {
		dx, dy, scale float64
		ink           color.NRGBA
	}{
		{-.18, -.10, 1.00, t.Chart[0]},
		{.15, .02, .82, t.Chart[4]},
		{-.02, .19, .64, t.Chart[2]},
	} {
		x, y := cx+halo*band.dx, cy+halo*band.dy
		radius := halo * band.scale
		r.Fill(fluidui.Rect{X: x - radius, Y: y - radius, W: radius * 2, H: radius * 2}, radius, alpha(band.ink, uint8(26*glow*saturation)))
	}

	core := halo * .46
	r.Fill(fluidui.Rect{X: cx - core, Y: cy - core, W: core * 2, H: core * 2}, core, alpha(t.Primary, uint8(46*glow)))
	r.FillVerticalGradient(fluidui.Rect{X: cx - core*.62, Y: cy - core*.62, W: core * 1.24, H: core * 1.24}, core*.62,
		alpha(blend(t.Primary, t.PrimaryForeground, .30), 240), alpha(blend(t.Chart[4], t.Background, .18), 240))
	r.Border(fluidui.Rect{X: cx - core*.78, Y: cy - core*.78, W: core * 1.56, H: core * 1.56}, core*.78, 1, alpha(t.Ring, 150))

	ribbon := fluidui.Rect{X: inner.X + inner.W*.06, Y: cy - inner.H*.18, W: inner.W * .88, H: inner.H * .075}
	r.Fill(ribbon, ribbon.H/2, alpha(t.Chart[0], uint8(58*glow)))
	ribbon2 := fluidui.Rect{X: inner.X + inner.W*.16, Y: cy + inner.H*.20, W: inner.W * .70, H: inner.H * .045}
	r.Fill(ribbon2, ribbon2.H/2, alpha(t.Chart[4], uint8(46*glow)))

	if s.highQuality {
		for _, p := range [][2]float64{{.12, .18}, {.24, .33}, {.81, .22}, {.72, .70}, {.89, .55}, {.17, .76}} {
			r.Fill(fluidui.Rect{X: b.X + b.W*p[0], Y: b.Y + b.H*p[1], W: 2, H: 2}, 1, alpha(t.Foreground, 110))
		}
		r.Border(fluidui.Rect{X: cx - halo*.98, Y: cy - halo*.98, W: halo * 1.96, H: halo * 1.96}, halo*.98, 1, alpha(t.Border, 120))
	}

	for _, corner := range [][2]float64{{.04, .05}, {.96, .05}, {.04, .95}, {.96, .95}} {
		x, y := b.X+b.W*corner[0], b.Y+b.H*corner[1]
		r.Fill(fluidui.Rect{X: x - 7, Y: y, W: 14, H: 1}, 0, alpha(t.MutedForeground, 130))
		r.Fill(fluidui.Rect{X: x, Y: y - 7, W: 1, H: 14}, 0, alpha(t.MutedForeground, 130))
	}

	r.Text(fluidui.Rect{X: inner.X + 20, Y: inner.Y + 16, W: inner.W - 40, H: 18}, "FLUIDUI STUDY 01 / "+strings.ToUpper(s.preset), 10, 700, t.MutedForeground, false)
	r.Text(fluidui.Rect{X: inner.X + 20, Y: inner.Y + 34, W: inner.W - 40, H: 30}, "Nocturne", 20, 700, t.Foreground, false)
	r.Text(fluidui.Rect{X: inner.X + 20, Y: inner.Y + inner.H - 40, W: inner.W - 40, H: 20}, "4096 × 2560 · "+s.profile, 11, 500, t.MutedForeground, false)
	r.Text(fluidui.Rect{X: inner.X + inner.W - 132, Y: inner.Y + inner.H - 40, W: 112, H: 20}, "GPU · Manrope", 11, 500, alpha(t.MutedForeground, 180), true)
}

// blend mixes two opaque theme colors. Alpha is mixed too so translucent paint
// stays intentional.
func blend(a, b color.NRGBA, t float64) color.NRGBA {
	t = max(0, min(1, t))
	mix := func(x, y uint8) uint8 {
		return uint8(float64(x)*(1-t) + float64(y)*t + .5)
	}
	return color.NRGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: mix(a.A, b.A)}
}

// alpha replaces a color's alpha channel.
func alpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}
```

## Appendix C: complete `app_test.go`

```go
// These tests are tutorial section 10. They never create a window or a GPU
// device. They exercise the retained
// widget tree, callbacks and layout directly, which is why app.go keeps the
// model independent of Ebitengine.
package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestStudioStateThemeAndLayout(t *testing.T) {
	s, err := newStudio(true)
	if err != nil {
		t.Fatalf("newStudio: %v", err)
	}
	if !s.dark || s.themeLabel.Text != "Dark" {
		t.Fatalf("initial theme: dark=%t label=%q", s.dark, s.themeLabel.Text)
	}

	var themes []bool
	s.onTheme = func(dark bool) { themes = append(themes, dark) }
	s.setDark(false)
	if s.dark || s.themeLabel.Text != "Light" {
		t.Fatalf("light theme not applied: dark=%t label=%q", s.dark, s.themeLabel.Text)
	}
	if len(themes) != 1 || themes[0] {
		t.Fatalf("onTheme calls=%v, want [false]", themes)
	}
	if s.status.Text != "Theme: Light" {
		t.Fatalf("status=%q", s.status.Text)
	}
	if w, _ := s.ui.Lookup("theme"); w == nil || w.Checked {
		t.Fatal("theme switch did not follow setDark(false)")
	}

	if err := s.ui.Layout(fluidui.Rect{W: 1280, H: 840}); err != nil {
		t.Fatalf("layout: %v", err)
	}
	app, ok := s.ui.Lookup("app")
	if !ok {
		t.Fatal("app root was not registered")
	}
	if app.Bounds.W != 1280 || app.Bounds.H != 840 {
		t.Fatalf("root bounds = %+v", app.Bounds)
	}
	canvas, ok := s.ui.Lookup("canvas")
	if !ok {
		t.Fatal("custom canvas was not registered")
	}
	if canvas.Bounds.W <= 0 || canvas.Bounds.H <= 0 {
		t.Fatalf("custom canvas bounds = %+v", canvas.Bounds)
	}
	if canvas.Bounds.W > 1280 || canvas.Bounds.H > 840 {
		t.Fatalf("canvas escaped the viewport: %+v", canvas.Bounds)
	}

	// The model must also lay out at the minimum window size.
	if err := s.ui.Layout(fluidui.Rect{W: 960, H: 700}); err != nil {
		t.Fatalf("narrow layout: %v", err)
	}
	canvas, _ = s.ui.Lookup("canvas")
	if canvas.Bounds.W <= 0 || canvas.Bounds.H <= 0 {
		t.Fatalf("narrow canvas bounds = %+v", canvas.Bounds)
	}
}

func TestStudioDialogsResetAndNavigation(t *testing.T) {
	s, err := newStudio(false)
	if err != nil {
		t.Fatalf("newStudio: %v", err)
	}

	if err := s.ui.OpenOverlay("export-dialog"); err != nil {
		t.Fatalf("open dialog: %v", err)
	}
	if dialog, ok := s.ui.Lookup("export-dialog"); !ok || !dialog.Open {
		t.Fatalf("export dialog did not open: %+v", dialog)
	}
	if err := s.ui.CloseOverlay("export-dialog"); err != nil {
		t.Fatalf("close dialog: %v", err)
	}
	if dialog, _ := s.ui.Lookup("export-dialog"); dialog.Open {
		t.Fatal("export dialog did not close")
	}

	s.exposure, s.showGrid, s.highQuality = 92, false, false
	setValue(s.ui, "exposure", 92)
	if w, _ := s.ui.Lookup("show-grid"); w != nil {
		w.Checked = false
	}
	if w, _ := s.ui.Lookup("quality"); w != nil {
		w.Checked = false
	}
	s.reset()
	if s.exposure != defaultExposure || s.saturation != defaultSaturation || s.glow != defaultGlow || !s.showGrid || !s.highQuality {
		t.Fatalf("reset state = exposure %.0f saturation %.0f glow %.0f grid %t quality %t",
			s.exposure, s.saturation, s.glow, s.showGrid, s.highQuality)
	}
	if w, _ := s.ui.Lookup("exposure"); w == nil || w.Value != defaultExposure {
		t.Fatalf("exposure widget was not reset: %+v", w)
	}
	if s.status.Text != "Adjustments reset" {
		t.Fatalf("reset status=%q", s.status.Text)
	}

	s.setGrid(false)
	if w, _ := s.ui.Lookup("grid-toggle"); w == nil || w.Checked {
		t.Fatal("panel grid toggle did not follow setGrid(false)")
	}
	if w, _ := s.ui.Lookup("show-grid"); w == nil || w.Checked {
		t.Fatal("inspector grid switch did not follow setGrid(false)")
	}
	s.setGrid(true)
	if w, _ := s.ui.Lookup("grid-toggle"); w == nil || !w.Checked {
		t.Fatal("panel grid toggle did not follow setGrid(true)")
	}
	if w, _ := s.ui.Lookup("show-grid"); w == nil || !w.Checked {
		t.Fatal("inspector grid switch did not follow setGrid(true)")
	}

	s.selectSection("layers", "Layers")
	if s.active != "layers" {
		t.Fatalf("active section=%q", s.active)
	}
	if w, _ := s.ui.Lookup("nav-canvas"); w == nil {
		t.Fatal("canvas nav was not registered")
	} else if w.Variant != fluidui.Ghost {
		t.Fatalf("canvas nav variant=%v", w.Variant)
	}
	if w, _ := s.ui.Lookup("nav-layers"); w == nil {
		t.Fatal("layers nav was not registered")
	} else if w.Variant != fluidui.Secondary {
		t.Fatalf("layers nav variant=%v", w.Variant)
	}
	if s.status.Text != "Layers workspace" {
		t.Fatalf("nav status=%q", s.status.Text)
	}
}
```
