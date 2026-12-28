# Wails UI toolkit guide

Read the [FluidUI project guide](../../internal/fluidui/AGENTS.md) first. It covers widgets, skins and drawing, and applies to this folder.

## Intent

`package ui` is the public Go API to every component. One widget set, one API, interchangeable skins. There are no thin wrappers, no skin-only widgets and no platform-specific code in the toolkit.

## How to work here

- `testdata/api.txt` records the public API, and `TestPublicAPI` compares it with the source. After a deliberate change, run `go test ./pkg/fluidui -run TestPublicAPI -update-api` and review the difference.
- The core must not import `pkg/application`: Constructor builds with `CGO_ENABLED=0`. Windows are in `window`, views are in `view`.
- `pkg/application` must not import the toolkit, on any platform, and may only grow: `TestApplicationDoesNotImportTheToolkit` and `TestApplicationAPIOnlyGrows` guard that. It knows a GPU window through `application.Content` and the `NativeContent` hook. A window comes from `app.Window.NewFluidUIWindow`, and `window.NewWindow` is for this module's hosts.
- Nothing another goroutine reads may live in the `UI` struct, not even a pointer, because validating a tree edit swaps the whole struct out and back (`stageTreeEditRetained`). Use `sharedState`, and capture what a worker needs on the UI thread. `go vet` catches a mutex; it does not catch a plain field.
- The toolkit must not import `pkg/data`, so that an application that does not use it does not contain SQLite. `pkg/data` must not import the toolkit either: its `Rows` is a `Ref` by shape. Tests on both sides guard this.
- `native/`, the renderer and the tools stay in `internal/fluidui`.
- A stateful widget is an `Element` with a controller: build the real widgets without a `UI` in `NewX(id, options)`, put what needs the live `UI` in `mounted`'s `ready`, and make `UI.AddX` that constructor followed by `AddTree`. `internal/fluidui/gallery/element_forms_test.go` fails on a catalogue entry with no constructor.
- What only this module's hosts may call goes in `host_gates.go`, behind a `uihost.Key`.
- A panel (a Card, a Dialog, anything that paints a skin surface) paints its box through `Renderer` at exactly its bounds, and `panel_paint.go` puts an application's `Background`, `Border`, `Shadow` and `Radius` there, and reads the corners `ClipContent` needs. So no skin or widget has code for them. A widget of a `Flex` kind whose `Paint` is its panel sets `PaintsPanel`, and joins the table in `panel_paint_test.go`.
