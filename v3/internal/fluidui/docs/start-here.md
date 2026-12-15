# Start a FluidUI application

Use the **Wails `fluidui` template** for a desktop application. It supplies the native window lifecycle, multiple windows, shared document state, docking, asynchronous work and shutdown. Borealis and Australis, the two skins in `pkg/fluidui/skins`, share the same interaction and rendering engine.

The other programs under `cmd/` and `examples/` are component studies, tools or renderer tutorials. They remain runnable, but they are not separate application starters.

## Generate the application

From the FluidUI checkout, prepare dependencies and build its private Wails CLI:

```sh
cd v3
go build -o /tmp/fluidui-bin/wails3 ./cmd/wails3
```

From the directory where you want the new project:

```sh
/tmp/fluidui-bin/wails3 init -n workbench -t fluidui
cd workbench
/tmp/fluidui-bin/wails3 build
/tmp/fluidui-bin/wails3 task run
```

The commands above use a Unix path; on Windows build `wails3.exe` into a directory on your `PATH`. Use this checkout's CLI, because public Wails releases do not contain this private native host. The generated module points back to the prepared checkout. Keep it available or update the relative replacements after moving either directory.

Windows uses a Wails HWND and Direct3D, macOS uses an NSWindow and Metal, and Linux uses GTK4 and OpenGL. All require an active desktop and a working graphics device. Linux also needs the snapshot's GTK4/WebKitGTK 6.0 development dependencies; macOS needs Xcode command-line tools. GTK3 is not a GPU host. The [template README](../../v3/internal/templates/fluidui/README.md) describes its commands and application structure. Renderer software tests are explicit bounded verification modes, not production fallback paths.

## Find and try components

From `fluidui/`, the same launcher lists and opens both visual families:

```sh
CGO_ENABLED=0 go run ./cmd/fluidui-demo --list
CGO_ENABLED=0 go run ./cmd/fluidui-demo --list --family australis --search tabs
CGO_ENABLED=0 go run ./cmd/fluidui-demo --component checkbox --inspect
CGO_ENABLED=0 go run ./cmd/fluidui-demo --family australis --component tabs --inspect
CGO_ENABLED=0 go run ./cmd/fluidui-demo --component rich-text --inspect
CGO_ENABLED=0 go run ./cmd/fluidui-demo --gallery --search map
```

On Windows set `CGO_ENABLED=0` through your shell's environment syntax instead. `--dark` selects dark appearance. Interactive windows follow desktop preferences until the user overrides them; bounded captures keep their explicit theme.

`Catalogue()` is the authoritative union of core component previews and the full Borealis gallery. `CatalogueGroups()` supplies gallery navigation; `SearchCatalogue()` filters by name, ID, category and family. Core controls and the map, PDF viewer and time picker have previews in both families. Composed gallery specimens such as the rich document editor and workflow builder currently have Borealis examples; the catalogue reports that availability explicitly. A family entry describes an example, not a claim that every advanced specimen exists in both visual styles.

Search hides navigation entries without destroying component state. Clearing a hierarchy search restores the branches you had expanded.

## Inspect and edit a live element

`--inspect` opens the existing element editor beside the catalogue or workspace. Select an element in **Hierarchy**, use the component picker, or enable **Pick element** and click the application. The inspector excludes its own controls.

- **Computed layout** shows layout, screen and clipped bounds; enabled/focus/visibility state; resolved text metrics; scroll; requested flex values and grid track counts. It reads the last layout and does not force a layout pass.
- **Source** shows explicit author metadata. `element.AtSource()` records its caller; `WithSource(SourceLocation{...})` accepts generator metadata. Generated child controls fall back to their nearest authored ancestor, identified as a container. The catalogue records example registration sites. These are code locations, not compiler source maps.
- **Issues** checks missing accessible names, empty interactive bounds and invalid surface declarations. It is a focused diagnostic list, not a complete accessibility audit.
- **Performance** reports counters supplied by the host: full/partial/retained draws, repainted pixels, backend submissions and texture uploads. CPU submission percentiles do not measure GPU completion or display FPS. Press **Refresh snapshot** to resample; the inspector does not keep an idle application animating.
- **Properties** edits sizes, padding, margins, colours and radius. Lengths support `px`, `%`, `auto` and `textpx` (scaled with desktop text size).
- **Transitions** and **A/B states** use the existing live editing and morph APIs. Save A, edit the element, save B, and preview. Exported morph state includes shared control identities and parent structure.

For an application-specific inspector, mount `transitioneditor.New(...).Element()` under a scroll area and call `Attach(app, rootID)`. Call `Refresh()` after replacing the inspected subtree. Supply `Options.Performance` with actual host counters and optionally `OnOpenSource` with your editor integration. Without a supplied callback, source locations can be copied but the toolkit does not launch arbitrary external commands.

`UI.InspectElement` and `UI.InspectTree` return detached snapshots. Password values are omitted from names and target labels; editable document contents and callback closures are not included. Inspection must run on the UI goroutine like other widget operations.
