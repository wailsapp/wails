# Borealis

Borealis is FluidUI's original professional desktop widget family. Its existing Go package and command remain named `fluidui` for compatibility.

## Application demo

`CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo` opens a compact native application with a sidebar, searchable project rows, a persistent inspector, project creation and archiving, shared task completion, file details and workspace settings. State lasts for the session. The application uses Inter and the shared Borealis theme, so its controls show the library's appearance directly.

Use `--dark` for the dark application theme, `--gallery` for the Borealis component gallery, or `--workspace` for the larger dockable study. All command modes use Inter and the shared Borealis palettes. `--study=controls` opens the reproducible NSGo comparison scene with live controls; `--study=workspace` opens the stock workspace composition. The study uses original implementations and fixed sample data.

## Dynamic controls

Choose **Dynamic controls** in the application sidebar or gallery navigation, or open the dedicated study from `fluidui/`:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo --study=dynamic
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo --study=dynamic --dark
```

Dynamic controls change form to express state and relationships. This is a collection of interaction patterns within Borealis, not another widget family. The examples retain ordinary native controls and their keyboard, editing and focus behavior:

- **Selection ligatures:** adjacent selected rows share a surrounding surface; separate selections stay in place. Their inspector shows common or mixed values. Set all replaces the values, while Adjust together preserves their differences within the allowed range.
- **Linked dimensions:** locking width and height joins their presentation and preserves the captured aspect ratio when either value changes.
- **Inline editing:** a record exposes its editable values and additional details in place. Save commits the draft; Cancel restores the prior record.
- **Action, operation, result:** a local sample job grows from an action into a progress surface and then a retained result. Cancel discards the operation. The sample prepares preview names in memory; it does not write files.

The **Animations** switch controls decorative motion throughout the demo, including checkmarks, switch thumbs, radio dots, action feedback, disabled appearance and the connected surfaces. The Control feedback strip lets you disable and re-enable a complete group while preserving its values. Turning animations off during a transition settles it immediately; operations still report their real progress. The host reads the system reduced-motion preference at startup.

**Relationship light** controls material appearance independently. Theme changes preserve example state. Native `OnStep` hooks advance the existing animation primitives; settled examples do not request animation frames. These examples coordinate their own relationships explicitly; unrelated widgets do not automatically join or exchange light.

Window hosts turn this timing on by default with `UI.UseSkinMotion`, an application can set `app.Motion` to choose its own, and it can use `app.ReducedMotion` as the single motion override. Control feedback uses a 120ms ease-out and selection uses 160ms. This policy leaves ordinary layout and entrance animations instant. See [the motion conventions](widget-quality.md#motion-conventions) for component-specific behavior.


Borealis is an original component library for professional desktop tools. Import `github.com/wailsapp/wails/v3/pkg/fluidui`. Graphite and porcelain surfaces establish a quiet hierarchy, with iris for actions, selection and focus. Compact controls and connected panes leave room for the user's work. The application and catalog use **Inter**; the standalone starter still demonstrates bundled **Manrope**. The host chooses the typeface.

FluidUI shares the retained tree, Go layout, input, menus, text shaping and GPU renderer with the existing Australis library. The root Go package still has the historical name `Australis`; the examples alias it to `ui`. Existing Australis applications keep their appearance. FluidUI is neither a browser UI nor an image of the reference.

## Run the gallery

From the repository root, after the standard native dependency preparation described in the main README:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo --gallery
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo --gallery --dark
```

For sharper small text on a system with FreeType installed, run:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo --gallery --hinted-text
```

This enables the existing `gpudraw.HintingLight` option for cached glyph masks.
Composition and window presentation remain on the GPU. It requires FreeType
(`libfreetype.so.6` on Linux); the portable default remains unhinted. This is an
improvement to grayscale text, not Chrome's LCD subpixel rendering. See
[the Manrope comparison](manrope-rendering.md) for measured results.

The demo verifies hardware OpenGL on Linux, Metal on macOS or DirectX on Windows. `-frames 30` provides a bounded smoke run. `-test-only-software -frames 30` is an explicit shader test mode, not the normal rendering path. Window presentation keeps the existing opaque, top-left anchored retained GPU target and resize behavior.

The gallery is a wrapping, vertically scrollable board. The left navigation scrolls to sections. Try editing a document and switching tabs, changing the theme, opening File submenus, toggling menu checkboxes, using the RGB/hex editor, expanding the tree, adjusting the dial with arrow keys, and opening the document settings dialog. The tone laboratory evaluates a transfer curve from its live Gamma, Gain and Blend controls; it does not generate audio or process an image. Menu/application actions report their demonstration events in the footer; the gallery does not claim to edit or export real image files.

The wheel browses the gallery until you click or Tab into an embedded component. A focused list or editor scrolls its contents; a focused map, graph or workflow canvas zooms. Ordinary inner scrolling hands back to the page at its boundary. Moving the pointer outside the component scrolls the page again. A continuous wheel burst keeps its target as the page moves beneath the pointer. Open menus retain their own wheel input until dismissed.

Borealis's material treatment distinguishes raised actions from recessed editable fields. Fine borders and restrained highlights establish depth; hover, press, selection, validation and keyboard focus remain distinct. Primary color is reserved for meaningful actions and state. See [Widget quality](widget-quality.md) for the visual conventions and verification requirements.

Install `UI.SetSkin(borealis.Skin())` for the complete family, including generated composite children and popups. A GPU window does this for you.

The full gallery still contains older dashboard compositions and specialized widgets. It exercises the component inventory, while the default application demonstrates the professional desktop direction. Updating the shared palette and standard controls does not mean every gallery section has been redesigned.

The sidebar includes the specialized components as well as the standard controls:

| Sidebar entry | What to try |
| --- | --- |
| Map & city search | Type a city in the Combobox and press Enter; drag to pan or select a marker. Click or Tab into the map before using wheel zoom, or use its zoom buttons. City suggestions are local; OpenStreetMap tiles require a connection. |
| Inspectors | Search and navigate Outline nodes; inspect the PathBar, InspectorList rows and the BoxModel for the selection. |
| Docking | Move tabs, split and resize panes, edit notes, and restore the arrangement without losing edits. |
| Icons & tools | Activate icon buttons and selected/unselected icon toggles. |
| Panel states, Sliders & dials, Menus, Terminal, Progress | These existing sections now have direct navigation entries. |

Open a section directly with `--gallery --section=maps`, `--section=inspectors` or `--section=dock-workspace`. All public Borealis component families are represented in this gallery. The separate root Australis catalog (`cmd/catalog`), animation tour (`examples/fluidui-motion`), full Lucide icon browser (`examples/lucide`) and platform-specific video player (`cmd/video`) remain separate examples; they are not additional Borealis widgets. The larger map explorer (`examples/fluidui-maps`) also remains available with live Photon geocoding.

## Build an app

[Build a FluidUI app from scratch](fluidui-tutorial.md) is a complete, runnable
tutorial for a native desktop app built with only FluidUI: no Wails,
ASMR, HTML/CSS or browser. It covers the `gpudraw`/`stage.Stage` host, embedded
Manrope, a flex root layout, native controls, dialogs, notifications, runtime
theme switching, custom painting, keyboard/focus behavior, bounded and pixel
tests, and GPU startup troubleshooting.

The finished source is [`examples/fluidui-starter`](../examples/fluidui-starter).
Run it from `fluidui/` after the standard native dependency preparation:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-starter
```

## Compose components

```go
import (
    "github.com/wailsapp/wails/v3/pkg/fluidui"
    "github.com/wailsapp/wails/v3/pkg/fluidui"
)

view := fluidui.NewUI()
panel := fluidui.NewCard("settings", fluidui.CardProps{
    Title: "Document",
    Description: "Image output settings",
},
    fluidui.NewInput("name", fluidui.InputProps{Value: "Landscape"}),
    fluidui.NewField("quality-row", fluidui.FieldProps{Label: "Quality", Horizontal: true}, fluidui.NewSlider("quality", fluidui.SliderProps{
            Value: 90,
            OnChange: func(value float64) { /* update application state */ },
        })),
    fluidui.NewButton("apply", "Apply", fluidui.ButtonProps{
        OnClick: func() { /* perform the action */ },
    }),
)
if err := view.AddTree(panel); err != nil { return err }
```

Components return the engine's `fluidui.Element`. IDs are unique within a UI. Register an element once. Use `WithBounds`, `WithFlex`, `WithTooltip` and `WithChildren` as usual; `WithFlex` replaces the entire style, so retain `Direction: fluidui.Column` when replacing a panel's layout. `PanelProps.Layout` configures the content area independently of the header. `NewInspectorRow` assigns the control remaining width and permits it to shrink.

The same typed `fluidui.ButtonProps`, `InputProps`, `SliderProps`, `TabsProps` and other behavioral options work in both libraries. Custom compound components have their own `fluidui.CardProps`, `NumberProps`, `ColorPickerProps` and `NotificationProps`. All mutations and callbacks belong on the UI/update goroutine. In an on-demand application, invalidate the host after changes made outside normal input dispatch.

## Use the palette and Manrope

```go
gpu, err := gpudraw.New(width, height, scale, "assets/Manrope.ttf")
if err != nil { return err }
renderer, err := fluidui.NewGPURenderer(uihost.Key{}, width, height, scale, borealis.Dark(), gpu)
if err != nil { gpu.Close(); return err }
renderer.Font = "Manrope"
view.MeasureWidget = renderer.MeasureWidget
```

The FluidUI module embeds `assets.Manrope` and its license as `assets.ManropeOFL`. Pass the bytes as `gpudraw.Options{FontData: assets.Manrope}` to keep the font in the application binary without depending on the launch directory. `FontFile` remains available for application-provided font files. Selecting the actual TTF determines GPU text; setting `Renderer.Font` alone does not load a font. The variable font supports weights 200–800; FluidUI uses 400, 500, 600 and 700. The shaping/measurement pipeline shares the same font and weight as painting, including editable fields and their carets. Monospace content can still explicitly choose the existing `fluidui.MonospaceFont`.

`borealis.Dark()` and `borealis.Light()` return independent `fluidui.Theme` values. Customize semantic colors by copying one. Switch with `game.SetTheme(theme)` to invalidate the retained frame without losing edits, selection, scroll positions, or font caches. Standard FluidUI controls use 6px corners and 32px heights. Some specialized panels and gallery cards retain their own geometry. `borealis.SelectionGold` supplies the selection accent and `borealis.SelectionRange` the calendar range accent.

## Components

The [starter app tutorial](fluidui-tutorial.md) uses the Actions, Editing, Values,
Containers, Documents, Overlays and Feedback families together in one running
native application; the table below is the complete API map.

| Family | API and behavior |
| --- | --- |
| Actions | `NewButton`, `NewToggle` (with `IconOnly` for an icon button): native click/keyboard, hover, press, focus, disabled and selected states; `NewHoldToConfirm`: sustained pointer or keyboard activation with progress and cancellation |
| Avatars | `NewAvatarGroup`: overlapping stack or spaced row, deterministic overlap and alignment, and a keyboard-focusable `+N` overflow indicator with named members and counts |
| Editing | `NewInput`, `NewTextarea`: engine selection, scrolling, clipboard, composition and undo behavior |
| Selection | `NewCheckbox`, `NewSwitch`, `NewRadioGroup`, `NewSelect`, `NewCombobox` (live suggestions via `UI.SetComboboxOptions`) |
| Values | `NewSlider`, `NewDial`, `NewNumberInput`: bounds, steps and callbacks |
| Images | `NewImageComparison`: aligned before/after bitmaps, a draggable and keyboard-operable split, loading/failure states and accessible range/value labels |
| Maps | `NewMap`: retained OpenStreetMap raster canvas with drag pan, cursor-anchored wheel zoom, double-click and keyboard zoom, animated `FlyToPlace`, markers, tile cache, attribution and accessible camera summary; the same scene serializes as HTML for ASMR. Run `examples/fluidui-maps` |
| Color | `NewColorPicker`: RGB sliders, validated `#RRGGBB`, live swatch; preserves the input alpha |
| Containers | `NewCard` (with a title, or a row layout for a toolbar), `NewField`, `NewAccordion`, `NewScrollArea` |
| Workspaces | `NewWorkspace`, `TabGroup`, `HorizontalSplit`, `VerticalSplit`: retained tabs, nested docking, floating panels, layout persistence and 50% opacity drag previews |
| Documents | `NewTabs`: retained editable contents and native keyboard tab navigation |
| Cards | `NewCardStack`: an ordered stack with visible depth, pointer drag, arrow/Home/End navigation, reduced-motion settling and an accessible active-card position |
| Conversation | `NewConversation` (or `UI.AddConversation`), `NewComposer`: retained turns, activity rows and a multiline composer; replies are plain application-owned values |
| Overlays | `NewDropdownMenu`, `NewContextMenu`, `NewDialog`: existing nested-menu and modal behavior |
| Feedback | `NewNotification`: success/warning/error/info with distinct status symbols, tooltips and dismissal; `NewProgress` accepts 0..1 |
| Typography | `NewText` (13px), `NewHeading` (15px), `NewCaption` (12px with ellipsis) |
| Icons | `NewIcon`: Lucide vector icons (folders, layers, search, inspect, console, eye, refresh, arrows, chevrons, filter, copy, trash, expand, collapse, grid ...); a button or toggle with `IconOnly` shows one as a named action or a pressed mode |
| Terminal | `UI.AddTerminal`: scrollable GPU text, ANSI/256-color/truecolor output and palettes that follow FluidUI light/dark mode |
| Inspection | `NewOutlineView`: a virtualised tree of colored monospace spans with closing rows, collapsed summaries, hover and search highlights (a markup outline), `SetSource`, `Reveal` and `Expanded`; `NewPropertyList`: name/value rows with section headers, disclosure, strike-through, swatches and trailing labels (a style or computed-value pane); rows can carry a checkbox (`Checkable`), a clickable color swatch and a disclosure triangle (`OnToggle`, `OnSwatch`, `OnExpand`), plain text rows and an ink of their own (`Plain`, `Color`, `MutedName`), a small button at the right end of a row (`Action`, `OnAction`), a key hook (`OnKey`), and JavaScript value inking (`Syntax`: strings, numbers, keywords, element tags); a value that does not fit ends in an ellipsis; `AddDataGrid`: a dense table over rows painted on demand, with headers that sort (ascending, descending, as given; numbers as numbers), columns that resize by separator drag or keyboard and reorder by pointer grip or keyboard while sort/filter stay on the column ID, host-persisted `ColumnLayout`/`OnColumnsChange`, a filter, pages (10/25/50/100) and a footer, `SetRows`/`SetFilter`/`SetSort`/`SetPage`/`Select`/`State`; rows can carry `SortKeys` (a byte count shown as "12.3 kB" sorts by 12300); `NewBoxModel`: the nested margin/border/padding/content diagram; `NewSearchField`: query, match status, previous/next; `NewBreadcrumbs`: a trail that keeps its end in view; `Markup`: the palette they share. Icons added for tools: device, rotate, sun, moon, undo, redo, bolt, accessibility, pencil, pointer, flex and alert |
| Trees and advanced controls | Compose the existing `UI.AddTreeView`, `UI.AddVirtualList`, resizable panels and other engine components with a FluidUI palette |
| Workflows | `NewFlow`: the native React Flow port. Nodes, Bézier/stepped/straight edges, labelled marked connections, viewport pan/zoom/fit, node drag, marquee and click selection, handle-to-handle connection drag, snapping, minimap, zoom controls, dots/lines background and a custom node painter. `flow.HTML` serializes the same graph for ASMR or a browser. See [workflows](flow.md) |

`NewImageComparison` draws two immutable `fluidui.Bitmap` sources with the same destination geometry and `ImageFit`, clipping each to its side of the divider so resizing and letterboxing cannot shift the images out of registration. `Position` is a Before percentage from 0 to 100 (zero shows only the After image; set 50 for an even split) and `Step` defaults to one point. Dragging anywhere in the image captures the pointer, including outside the bounds; Left/Down, Right/Up, Home and End operate the focused divider. The divider is a real slider for accessibility, exposing the 0..100 range and a formatted value such as `40% Original / 60% Graded`.

`ImageComparisonImage.Loading` and `.Error` represent application-owned asynchronous loading. When either side is not ready, the available image is shown whole, the divider is disabled and the accessible group description reports the side that is loading or failed. Call `SetImages` when assets arrive; the component does not perform I/O or own bitmap lifetime. `SetPosition` clamps and snaps programmatic changes and calls `OnChange`. The comparison uses `Renderer.DrawBitmapClipped`, which preserves object-fit sizing while limiting painting to a destination clip.

`NewAvatarGroup` composes the shared `fluidui.NewAvatar` primitive into a horizontal stack or spaced row. `AvatarGroupProps.Size` defaults to 32 logical pixels and is clamped to 16–96; `Align` controls cross-axis alignment. In stack mode `Overlap` is the hidden fraction of each diameter (default 0.25, clamped to 0.9), while `Layout: AvatarGroupRow` uses `Gap` (default 4) and no overlap. `Max` counts every rendered circle, including the overflow indicator: seven members with `Max: 4` produce three avatars and a `+4` indicator.

The overlap calculation now matches that contract: three default 32-pixel circles
occupy 80 pixels, with 24-pixel advances and 8 pixels of overlap. Earlier builds
mistakenly advanced by 8 pixels and occupied only 48 pixels. Allow for the wider
content when placing existing stacks in fixed-width layouts; row spacing is
unchanged. Zero/negative or NaN size and overlap use their defaults, and positive
sizes/overlap retain the documented caps.

Borealis fallback initials and overflow counts use the secondary surface and
foreground with a quiet border. Overflow hover, press and focus use the shared
motion gate. Disabled content fades to the family's 45% opacity; the separator
keeps the supplied `Ring` color/alpha (or the theme background). The default
opaque separator prevents earlier members showing through disabled overlaps.
Images retain their supplied fit mode.


The group exposes a labeled `group` accessible node containing the member count. Each rendered avatar is named from `AvatarMember.Name`, falling back to its initials. The `+N` indicator is a real button and keyboard focus stop; activating it calls `OnOverflow`, and its accessible label and tooltip list every hidden member and the remaining count. Generated child IDs are `<id>::avatar:<index>` and `<id>::overflow`.

The dial uses the slider's horizontal drag range and arrow/Home/End keys, rather than rotary pointer tracking. Numeric editing commits on Enter; malformed text stays marked invalid, and increment/decrement recovers the last valid value. Notifications are retained inline components; dismissal hides them and calls `OnDismiss`. The color picker is an RGB editor, not an HSV square or an OS eyedropper. The component gallery uses flexbox. For rearrangeable application panels, use the [FluidUI workspace](fluidui-workspaces.md).

`NewHoldToConfirm` is for destructive or high-consequence actions. `HoldToConfirmProps.Duration` defaults to 1.5 seconds. Pointer presses complete only after the pointer stays inside the control for that duration; pointer leave, pointer release, focus loss, disabling or loading cancels. Holding Enter or Space while focused uses the same `UI.AnimationTime` clock and is cancelled by releasing the matching key. `OnConfirm` runs at most once per hold, and `OnCancel` runs for each cancelled hold. The button paints a left-to-right fill, an elapsed percentage, a short `Cancelled` state and `Confirmed` after completion. `UI.ReducedMotion` snaps the fill to eighths while keeping the same duration and threshold. Assistive activation starts the same timer rather than bypassing the hold. The button exposes a named `button` role, an instruction description and a `Busy` state while held.

`NewFlow` is the native React Flow port. The dependency-free `flow` package owns the node/edge model, handle and viewport geometry, path algorithms, change helpers and connection validation; the FluidUI canvas paints it with GPU primitives. A zero-viewport `FitView` centers the graph in its panel. The canvas is one widget with viewport culling and a resolved-edge cache, so large graphs do not allocate a widget per node. Use `FlowProps.NodePainter` for custom node cards and `FlowProps.NodeStyle` to restyle the default card. `ControlsPosition`/`MiniMapPosition` place overlays on any corner. The same graph can be rendered by ASMR through the optional integration's `asmrui.RenderFlow`; [workflows](flow.md) covers both paths, interactions and current limits. For a complete standalone example with a palette, live inspector, theme switching, JSON save/load and HTML export, run `CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio` and read [its README](../cmd/flow-studio/README.md).

`UI.AddTerminal` uses the active renderer theme for its background and foreground, so `game.SetTheme(borealis.Light())` or `game.SetTheme(borealis.Dark())` updates it with the rest of the interface. Supply `TerminalOptions.Theme` to override its ANSI palette, or start from `fluidui.TerminalLightTheme()` / `fluidui.TerminalDarkTheme()` and edit a copy. The retained terminal accepts streamed byte chunks through `Write`; it handles SGR attributes and colors, cursor movement, line/screen erase and common editing sequences on the GPU-rendered screen. Set `TerminalOptions.OnInput` to forward key input to an application-owned process or PTY, then call `Resize` when that session's cell dimensions change. The component does not manage process or PTY lifecycle.

## Alternative appearance seam

`Widget.PaintControl` receives a display copy, world bounds and `fluidui.ControlState`, including inherited disabled state and pointer press state. Return `true` when the callback painted the control, or `false` to fall back to the standard renderer. The callback must only paint: do not mutate the UI or retain the display copy. It runs inside the normal font, surface, clipping and opacity context. FluidUI uses this seam for actions, tabs, thin sliders and dials; editing and overlay behavior stay in the engine.

## Verification

```sh
CGO_ENABLED=0 go test -buildvcs=false ./...
CGO_ENABLED=0 go vet -buildvcs=false ./...
FLUIDUI_CAPTURE_DIR="$PWD/artifacts/fluidui" \
  CGO_ENABLED=0 go test -buildvcs=false -tags gpu_pixels ./gpudraw \
  -run '^TestFluidUIGalleryGPU$' -count=1 -timeout=45s
```

Pixel tests first verify a software device, then capture both themes at 1536×1024, 900×680 and 680×420, including scrolling and a modal. They also check repeated-frame stability and reuse of glyph textures. Ordinary tests cover editor synchronization, numeric validation, callbacks, disabled controls, disclosure/modal/tree behavior, retained tabs, layout bounds and the painter fallback. Pixel captures do not prove pixel identity with the supplied artwork or native platform accessibility support.

## Skin

`borealis.Skin()` applies this look to plain `ui.*` controls (including tab triggers) and to docking workspaces via `UI.SetSkin`, with the same sizes as package `ui`'s constructors. Popups keep the built-in look, tinted by the FluidUI theme. See [skins](skins.md).
