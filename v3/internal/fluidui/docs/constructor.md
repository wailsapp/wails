# Native Constructor editor

`cmd/constructor` starts the UI port of [Wails Constructor](https://github.com/leaanthony/constructor), using FluidUI controls and the reusable `workspaces` package. It is a Wails application: `application.New`, a window from `NewFluidWindow` with `window.Retained`, and a native menu from `app.Menu`. On macOS it needs a C compiler to build, as any Wails application does there. On Linux it is built with `-tags purego`, which opens GTK at run time, and on Windows it needs no compiler either.

The application menu is native on all three platforms: the bar at the top of the screen on macOS, and the window's own elsewhere. There is one list of commands, whose state follows the editor. Edit commands reach a focused text field through the menu as they do from the keyboard. A native menu takes its colours from the system, so on Windows and Linux a dark Constructor on a light desktop has a light menu bar.

On macOS the window has no title bar. The navbar is the bar: the traffic lights sit in it, its empty space moves the window, and double-clicking it does what the system setting says. Full screen gives the lights' room back. On Windows and Linux the title and menu bars are above a slightly lower navbar. The logo follows the lights on macOS, and is at the far left elsewhere. It plays once as Constructor opens and then asks for no frames, and with reduced motion it is still from the start. Its shapes are `assets/wails-logo-animated-v5.svg`, and `editor_logo.go` is that file's stylesheet as a timeline.

A line along the foot of the top bar shows what is being made, from any stage: a comet while a build, a package or a Run compiles, then the bar filling once and fading, in the accent colour for success and the destructive one for failure. Stopping a command ends it quietly, and with reduced motion it is a still line while something is being made.

People start it with `wails3 constructor`. To run this checkout's copy directly, from `v3/`:

```sh
CGO_ENABLED=0 go run -tags purego ./internal/fluidui/cmd/constructor   # Linux
CGO_ENABLED=1 go run ./internal/fluidui/cmd/constructor                # macOS
go run ./internal/fluidui/cmd/constructor -project path/to/notes.view.json
```

[`cmd/constructor/README.md`](../cmd/constructor/README.md) has every system's command, the flags you'll use most, and how to run the tests.

A missing project path starts a seeded Preferences window. Save all writes to that path; opening the app does not create or overwrite a project. Use **Project…** in the **More** menu at the end of the navbar to enter a project path, browse valid JSON projects in its folder, choose a recent project, or Save As to a new file. Save As asks before replacing another existing project. Recent paths are stored in Constructor's state folder, `FluidUI/Constructor` under the user's configuration directory (a name from before FluidUI), or the folder `-state` names. When switching from a dirty document, choose Save, Discard, or Cancel; a failed open keeps the current document. Command/Ctrl+O opens the project dialog, and Command/Ctrl+Shift+S opens it for Save As. The window selector switches between windows already present in a project. The launcher resolves local image paths relative to the project directory and supports inline base64 images. Remote images produce a rendering note rather than being downloaded.

## Workspaces

Constructor has four workspaces. The navbar shows which one you are in, and offers only what applies there. Each keeps its own panels, between workspaces and between sessions. Primary+1 to 4 reach them from anywhere, and the View menu has the same commands.

- **Design** has the Library, the canvas and the Inspector, with Layers beside the Library.
- **Code** has the editor, a list of the project's Go files, and Problems. Open file, Edit code and a compile error all arrive here at the right line.
- **Test** has Run, Stop, Show app, the Console and the Timeline.
- **Deploy** has the app's name, company, identifier, version and description, then Build, Package, what they made, and what signing and sharing mean on this computer. These read and write `build/config.yml` when the project has one. iOS and Android are under Other targets: **Add** puts one in `wails.yaml`, which is all a project needs, and it then has a page of settings with its own Package buttons. They come back to the Pipeline. A phone has no Open, because nothing on this computer opens what is made for one, and Run, Test, Show app and the Timeline stay on this computer: its page gives the `wails3 dev` command instead.

What is going on elsewhere stays in sight. A dot on Design means unsaved changes, on Code a compile problem or unsaved text, on Test that the application is running, and on Deploy that a build is. The status bar names the job in progress. A project that is not a view file has no Go to work on, so it stays in Design.

What Deploy writes to `build/config.yml` (or Wake's file) is a step of history too: Undo puts the file back as it was and Redo writes the change again, from any workspace. A file something else has changed since is left alone, and the status says why.

Unsaved work is copied every few seconds into `recovery/` in Constructor's state folder, never the project, and the copy goes once everything is saved or discarded. If Constructor stops with work unsaved, opening the view again offers it back: **Restore** brings it back unsaved, as one step of history, and closing the offer discards it. Each part goes back only over the file it was made from, unchanged; anything else is kept beside the copy, and the status says where.

**Save all** is in the navbar in any workspace while anything is unsaved, and Primary+S, the File menu and the Unsaved changes and Close dialogs do the same. It saves the design and the code together. Each is tried whatever happens to the other, so a failure says which part failed and what was saved, and leaves the failed part's work where it was. A file another program changed asks which version to keep, one file at a time.

The **More** menu has **Project…** and **Reset layout**, which puts the panels of the workspace you are in back.

## Code

The editor highlights Go in both skins. Saving checks the hash of the file against what was read, so a change made outside is not overwritten without asking, and undo works as it does in any text field.

Find is Command+F on macOS and Control+F elsewhere, from anywhere on the Code stage, and is in the Edit menu. It opens a bar above the text, looking for the one line that is selected if there is one. Every match is marked and the editor goes to the nearest. Return or Command+G goes to the next and Shift+Return or Shift+Command+G to the previous, round from the last to the first. Match case is a switch on the bar. Return in Replace changes the match the editor is on and goes to the next; Replace All changes every one, and is one step to undo. What is typed is looked for as it is written, not as a pattern. Escape closes the bar and leaves the match selected in the editor. The bar searches the text the editor shows: one method, or the whole file after Edit file.

As you type, `gopls` checks the text as it stands, saved or not, and its errors and warnings join the compile errors in Problems, once for a line both report. Closing a tab hands its file back, so text that was discarded stops being checked.

Completion comes from `gopls`, which Constructor runs as a process, one for each project. `wails3` does not link it. It reads the text as it stands in the editor, saved or not, so it knows your own types and the toolkit's. The list opens as you type a name or after a dot; Control+Space asks for it. Up, Down, Enter, Tab and Escape work in the list. `gopls` is found on PATH or where `go install` puts it. Without it the editor works the same, the status bar says what is missing, and **Install gopls** runs `go install golang.org/x/tools/gopls@latest`.

Code that imports something `go.mod` does not have yet needs no terminal. When Go says the module files are behind the code, the compile check runs `go mod tidy` and compiles again. A running application then rebuilds, with no second Save. If a module cannot be fetched, the error says so.

## Editing

- Search the grouped component library, then drag a component onto the canvas. Groups can be collapsed; search expands matching groups. The Components and Layers tabs retain their own content. Clicking a library entry inserts it into the selected compatible container. When the project is a `*.view.json` file, the library offers only what a running application can show; `RuntimeSupported` in `runtime.go` is the single list, and `pkg/fluidui` refuses the same components.
- Layers is a tree of the view, with a disclosure arrow on each container, guides from parents to children, an icon for each type, and marks for what is hidden or locked. Arrow keys move, open and close. Selection follows both ways, opening what a selected control is inside and bringing it into view. Drag rows to reorder or reparent them: a line or an outline shows where they will land. What is closed is remembered for each view. A search shows what matches and the way down to it.
- Select a component on the canvas or in Layers. The inspector exposes the original catalogue's properties, plus names, tooltips, visibility, locks, and CSS style fields.
- Properties and Style have separate inspector tabs. List properties use editable rows with add, remove, drag, and keyboard reorder controls; choice lists expose label and value fields. Each completed list operation is undoable. Unknown list entries and extra object fields are preserved.
- Measures have a field with steppers that keep the unit, and Up and Down step them, ten at a time with Shift. Words such as `auto` can still be typed, which turns the steppers off. A number with a short range has a slider. Enumerations are selects, which keep a value the file has that they do not offer. Each step and each slider drag is one undoable edit.
- Drag a handle of the selected component to resize it. This writes what the Inspector edits, as one undoable edit, in the design's pixels at any zoom; Escape drops the drag. Only the sides you pull are written. Where the layout decides a size, such as a `max-width` or a parent that shares out the space, a tag says so during the drag and the status bar gives the size it kept. The value is still written, and applies once the layout lets it. The page has handles too: its size is its window's, so a drag changes the window's width and height, as one edit, the label above it follows, and it stops at the window's `minWidth` and `minHeight` and at 16384. Locked components and several at once have none.
- Color properties and color-related styles use a swatch, a text field, and GPU color picker. The field keeps what is typed, so `var(--w-accent)` or `oklch(0.7 0.1 200)` stays what it is, and refuses what cannot be drawn. Adjust saturation/brightness, hue, and alpha by pointer or keyboard; Shift makes larger steps. Each completed gesture creates one undo step. Reset removes the explicit override.
- Drag components between containers or near a sibling's edge to reorder them. A border indicates an insertion inside a container; a line indicates an insertion between siblings. Escape cancels a drag.
- Dragging a component within its layout moves the others out of the way as it starts to cross them, in a row, a column, a grid or a wrapped row, at any zoom. A neighbour moves when the pointer, heading for it, is a quarter of the way in; one that could hold the component moves only when the pointer is nearly through, so that its middle can still be dropped into. Nothing changes in the document until the drop, which is one undo step, and Escape or leaving the layout puts everything back. Several selected components, a component from the Library, and a move to another layout show the line or border instead. The drag carries a picture of the component, which settles into wherever it lands, or back home if the drag is cancelled.
- The Style tab starts with Fill: Colour, Gradient and Image tabs over the node's background properties. An edit changes one part of the value and leaves the rest as written. A control that paints all of itself takes only a colour. Choose copies an image from outside the project beside the view, and refuses to replace a different file of the same name.
- The Style tab ends with Motion: how a component enters and exits, each offering only the animations that do that, the common ones first, with a duration and delay once one is chosen, and then an effect, scale on hover and press, and timing, from the same list the runtime uses. What it does not show, such as states, stays as written, and a custom shader stays in Go. Play shows the entrance and then the exit on the canvas, in Design and in Preview, and puts the component back: a design does not move otherwise, and neither stage runs a visible binding.
- Right-click a component or layer to edit properties, cut, copy, paste, duplicate, move earlier/later, or delete it. With several selected, the menu is about all of them. Locked containers protect their descendants.
- Cut, Copy and Paste work on the selected components from the menu, the Edit menu and the keyboard. The clipboard belongs to the editor, so a copy can be pasted into another view of the project; it is also put on the system clipboard as its JSON. A paste gets IDs and names of its own and is selected. It goes into a selected layout that can hold it, at the end, and after any other selected component; a layout that was copied, or is one of its pasted copies, gets the next copy beside it, as Duplicate does. With nothing selected it goes at the end of the window. Bindings and events come along as written, in the same view and in another: the editor checks them against the project's `views.manifest.json`, which the views in a folder share, and any that has a problem there is counted in the status bar and marked in Logic and on the wires. Cut and Paste are each one step to undo. A window itself cannot be copied or cut. A locked component can be copied, not cut.
- Preview enables native controls without changing the project's initial values. Return to Edit design to continue authoring.
- Open the **History** inspector tab to browse named past and redo steps. Each keyboard-focusable step restores that saved state directly; making a new edit after traveling clears the abandoned redo future.
- The canvas is an unbounded surface, built on `fluidui.PanZoom`, which shares its viewport, wheel and dotted background with the flow canvas. Two fingers on a trackpad pan, as they scroll anything else, and a pinch zooms about the pointer. A mouse wheel zooms about the pointer, and Control or Command makes two fingers zoom too. Windows and Linux report no difference between a touchpad and a wheel, so there two fingers zoom. Dragging empty space pans, and Space and a drag pan from anywhere, over controls too. A design opens fitted at no more than 100%. **Fit to view** in the zoom control or Primary+0 fits it again, and it stays fitted as the window changes until you move it.
- The design sits in a frame on the canvas: macOS, Windows or Linux window chrome, an iOS or Android device, or none, chosen in the canvas's corner. It starts on the computer Constructor is running on, and is remembered for each project in Constructor's own state, never in the view file, a running application or `wails3 shot`. The frame is drawn outside the page, so the size shown stays the page's and the page keeps its handles, and clicks on it reach nothing. It shows the window's title, whether it is frameless, and which of its controls are turned off, in the design's appearance. A view file has no way to ask for a hidden title bar, so the frame cannot show one. A device lays the page out at the size of its screen, less the status and home areas, and says so beside the design's own size, which does not change, so the page has no handles there. **Design's size** in the second selector puts the design in the device at its own size instead. A phone is an iPhone 14 on iOS and a Pixel 7 on Android, at the safe area a GPU window keeps inside on iOS. A tablet keeps a phone's status and home areas, and Android's are approximate. Preview has no frame.
- The dots belong to the editor, so Preview, `wails3 shot` and a running application do not have them. Preview is flat and fitted, and gives the canvas back as it was. A wheel over a scroll area in the design zooms the canvas: selecting a layer reveals it inside its native scroll containers.
- Drag individual tabs to reorder, join another group, or split at a panel edge. A group's grip or empty tab bar moves the entire group. Floating groups can be moved and resized; hidden panels remain available in the bottom tray. Mounted content keeps its state through these operations.
- Double-click a tab bar to zoom the group; Escape restores one zoom level. Docking and zooming animate while selection outlines and hit targets follow the displayed controls. Pointer resizing, window resizing, and Reset layout are immediate. The native launcher respects the system reduced-motion setting.
- Native cursor feedback distinguishes text entry, actionable controls, dragging, and resize directions. The GPU adapter uses the portable move cursor for grab/grabbing.
- In a `constructor.json` project, open the Database inspector tab to add, rename, and remove tables and typed columns. Columns support text, integer, real, boolean, blob, date, datetime, and JSON design types plus required and unique constraints. Every operation is undoable. Table and List "Rows from" properties list the declared tables.
- Constructor follows the desktop's light or dark appearance, and the navbar's Dark or Light button overrides it until it is pressed back. The canvas shows what the view will draw: a view with `"mode": "light"` or `"dark"` stays that way, and any other view goes with Constructor.

Keyboard shortcuts use Command on macOS and Control elsewhere: 1 to 4 go to a workspace, S is Save all, 0 fits the canvas, Shift+0 is actual size, = and - zoom, O opens project management, Shift+S opens Save As, Z undoes, Shift+Z or Y redoes, F finds in the code editor and G finds the next match, C, X and V copy, cut and paste the selected components, and D duplicates a selected canvas/layer component. Delete/Backspace removes it; Alt+Up/Down reorders it. With the canvas focused, the arrow keys alone move the selected component among its siblings, along the way its layout runs: Left and Right in a Row, a toolbar, a title bar, a status bar or a grid, Up and Down in anything else, following a `flex-direction` style and its `-reverse` forms. The arrows across the layout do nothing. In Layers the arrows walk the tree as before, and Alt+Up/Down reorders there. Text fields retain their own editing/undo behavior, copy and paste included: the Edit menu's Cut, Copy and Paste are about the field's text while one has focus, and about components otherwise. Native menus, drags, and resize gestures take precedence over application shortcuts.

## Go API

Document operations are independent of the renderer and are atomic and undoable. Invalid nesting, duplicate IDs, containment cycles, singleton violations, and locked edits are rejected. History is bounded to 200 edits. Saving uses a temporary file and atomic replacement; a failed save retains the previous file and dirty checkpoint.

`Document.History()` returns named past and redo steps in chronological order with the current retained position. `TravelHistory(position)` jumps through the existing undo/redo snapshots and preserves normal redo-branch behavior; it returns false for the current or an unavailable position.

```go
doc, err := constructor.NewDocument(constructor.NewProject())
if err != nil { return err }

id, err := doc.Add("preferences", -1, "button") // -1 appends
if err != nil { return err }
err = doc.Update(id, "Rename action", func(n *constructor.Node) {
    n.Props["label"] = "Create project"
})
if err != nil { return err }

editor, err := constructor.NewEditor(doc, fluidui.NeutralLight())
if err != nil { return err }
editor.SetPath("constructor.json")
editor.SetImageResolver(constructor.NewAssetResolver("."))
editor.OnBuild = func() { /* run wails3 build */ }
```

Attach `editor.UI`, `editor.Paint`, and `editor.Tick` to the native adapter; call `editor.Layout(viewport)` on resize. `cmd/constructor/main.go` is the complete host example. All editor/UI methods run on the UI update goroutine.

What a host gives the editor is the `Host` type, which `Editor` embeds: building, running and packaging, showing files, the window's controls, reaching the running app, and the rest. Every field is optional, each says what leaving it nil turns off, and `Host.Missing()` lists the ones a host has not set. A host can set them one at a time, as above, or assign a whole `Host`. The editor's code is `GoCode`, given with `SetCode`; a `GoCode` that is also a `CodeCompleter` gives completion, and one that is a `CodeDiagnoser` checks code as it is typed.

`BuildWidgetsWithOptions` compiles a document window into an ordinary `[]*fluidui.Widget`, with stable `design:<nodeID>` IDs and separate implementation children. Hosts can supply a theme, asset resolver, and UI for composed preview callbacks. It returns rendering notes without modifying the source document. In design mode, controls use `Widget.Inert` while native scroll containers remain active. The editor adds clipped selection/drop regions above the real controls.

`workspaces.New`, `ContentID`, `Layout`, `HandleEvent`, and `HandleKey` provide docking independently of Constructor. `Snapshot`/`Restore` and `OnChange` let hosts persist nested splits, tab groups, floating panels, and visibility as JSON; old side-column snapshots migrate automatically. The current launcher starts with a fresh workspace layout. See the [workspace API](../workspaces/README.md) for programmatic docking, motion, and target versus displayed bounds.

`fluidui.ListEditorWidgets` and `fluidui.NewColorPicker` are reusable components outside Constructor. The color picker separates live `OnChange` from completed `OnCommit` gestures, so hosts can preview without committing every pointer move. Its `Widgets` method composes ordinary widgets with custom GPU paint and input hooks. Run `CGO_ENABLED=0 go run ./cmd/gallery --view=colorpicker` for the standalone example.

## Compatibility and scope

The imported version-1 catalogue contains all 57 component types and their defaults/containment rules, from Constructor commit `f8b9f80491858ea3c444c320d7454f1e5fd83a5c`. Its MIT attribution is in `viewdoc/CATALOG_LICENSE`. Components compile to native controls or native compositions; this is not a browser CSS engine or a claim of pixel-identical web rendering.

The native color-picker component is an additional catalogue entry; the imported catalogue data remains unchanged. [Video playback](video.md) is available as a separate reusable component and native example, with a mockable player and configurable controls. Constructor does not implicitly open media sources while compiling a design. The [Wails renderer review](wails-renderers.md) describes the application integration boundary separately from this standalone launcher.

Unknown JSON fields are preserved at project, window, node, database schema, table, and column level through editing, undo/redo, and saving. Existing services, events, rules, database settings, menus, theme data, and platform window settings remain in the file. Project settings can declare file extensions and URL schemes, and rules can name them in `file` and `url` triggers. The genuine Settings project fixture exercises three windows and ten rules. Unknown component types remain editable in Layers and appear as labelled placeholders.

The visual editor also keeps the database design, and reports invalid schemas in the Database tab without rejecting a save. Imported windows can be designed; creating/configuring windows remains a later application-level feature.

## Building applications

Constructor does not generate a project from `constructor.json`. It drives `wails3` instead: New Project runs `wails3 init`, Run and Stop in Test start and stop `wails3 dev`, and Deploy's Build and Package run `wails3 build` and `wails3 package`, as [Constructor onboarding](constructor-onboarding.md) describes. These are the host's `OnBuild`, `OnRun`, `OnStop` and `OnPackage`, and their buttons stay disabled in a host that leaves them nil.

`constructor.json` files still open, edit and save. Their services, events, rules, menus, database definitions and settings round-trip unchanged, but nothing generates from them any more. The Logic and Database inspector tabs remain for these files so the data stays editable, and are hidden for `*.view.json` files.

The native style adapter supports pixel/rem/percentage lengths, common flex layouts, padding/margins, colors and theme tokens, borders, shadows, opacity, and text styling. Advanced CSS (including calc, viewport/em units, gradients, and HSL), responsive grid auto-fit, automatic wrapped-text height, and some per-control font/radius overrides remain incomplete. Form validation semantics still need native control support. Unsupported content is retained; rendering notes identify known limitations.

## The Timeline

The Timeline panel shares a tab group with the Console and shows what a project recorded while Run had it going. `cmd/constructor` sets `WAILS_FLUIDUI_TRACE` to a private temporary file, as well as `WAILS_FLUIDUI_MCP`, and hands the path to `Editor.FollowTrace`. A `viewtrace.Tail` reads it on its own goroutine, and `viewtrace.Log` holds the latest 10,000 records, so the same reader serves a live run and a saved trace. `wails3 dev` appends to the same file across rebuilds, so a Log numbers runs, and a `cause` only reaches within its run. The file is tailed rather than `view_trace` polled because a saved trace needs that reader anyway, and it leaves Constructor with no MCP client. The live test checks that the two return the same records.

The lanes are a `fluidui.NewCustomElement`, the public API, drawn from theme colours. Their cost follows the panel and not the recording: everything in one pixel column is one mark, and marks that touch are one fill. The cause graph is the `flow` widget. Constructor's chrome always wears Borealis, whatever the project's look, so the panel has light and dark rather than a second family.

`pkg/fluidui/view` links this package in production builds, where the recorder must not exist, so `editor_timeline*.go` are `!production` and `editor_timeline_production.go` stands in for them. `TestProductionLinksNoRecorder` holds that in place.

Real replay is not built, and the panel never re-runs anything. It would need each action to be a pure function of recorded inputs, or everything it reaches outside the process to be recorded as well, along with complete values where the recorder keeps 1 KiB, every record where it keeps a ring, and a way to restore the widget tree at a record. What it has instead is the State tab, which rebuilds property values from the recording.

## Testing through MCP

[`cmd/constructor/README.md`](../cmd/constructor/README.md) lists every test level, its task, and the variables the live tests read. In short, from `v3/`: `task test:constructor` while you work, `task test:constructor:all` before a change lands, and `task test:constructor:live` with a display.

To drive Constructor yourself, build it and start it with `-mcp` (on Linux add `-tags purego`):

```sh
go build -o bin/constructor ./internal/fluidui/cmd/constructor
bin/constructor -project path/to/example.view.json \
  -mcp=127.0.0.1:8765 -capture-dir=captures
```

The optional server provides the same inspect, screenshot, video, and virtual input tools as the component gallery. MCP mode suspends physical input; omit `--mcp` for normal interactive development.

The live integration test launches the real native app and drives it through MCP:

```sh
FLUIDUI_CONSTRUCTOR_LIVE=$PWD/bin/constructor \
FLUIDUI_CONSTRUCTOR_ARTIFACTS=$PWD/constructor-proof \
go test ./internal/fluidui/cmd/constructor -run TestLiveConstructor -count=1 -v
```

It verifies palette drag/drop, reparenting, right-click properties, text editing, preview input isolation, save/reload, dark mode, PNG capture, and video recording. Additional live tests exercise list edit/add/reorder/undo, retained values after tab merging, edge docking, zoom restoration, and color-picker pointer/keyboard/hex input with atomic undo. Unit tests cover all catalogue defaults in both modes, the prototype fixture, document history/persistence, style conversion, assets, scroll clipping, native controls, docking, and keyboard interaction. Motion regressions assert that selection painting and input use the current animated geometry.

For one actual GPU frame without a running automation client:

```sh
go run -tags purego ./internal/fluidui/cmd/constructor -output=constructor.png
```

## Components

New component is a wizard in `editor_component_wizard.go`. It holds its answers in memory, so Cancel at any step leaves nothing behind, including the agent port. Its steps depend on the first answer: Blank asks for details, Clone for a source and details, and Ask an agent for details and how to connect. Every step has a default.

The Component Editor is a fifth stage, `stageComponent`, whose tab is in the navbar only while a component is open. It is not a second editor. A component is held in a `Document` of its own, on a window with a `page` at its root, because that is what the canvas, Inspector, Layers and history work on. That page is the neutral stage: it is never saved, and `Document.accepts` keeps it to one child, because a component has one root. `Project.Extra["component"]` holds everything of the file but its tree, so history covers that as well.

`e.Document` is the component's exactly while `e.stage` is `stageComponent`, and the view's waits in `componentSession.parked` with its history intact. Anything about the view, such as saving or following its files, goes through `e.onDesign` or `e.design()`. Nothing is on disk until Save, which refuses a file `ParseProjectComponent` would, and a component that contains itself, because either stops views loading.

The canvas draws `ProjectComponent.DesignRoot`, which fills each `{name}` with its default under the same IDs, because the hits find nodes by ID. The preview tiles draw `ProjectComponent.Expanded`, the path a view takes, with `fluidui.Widget.ShowAs` for hover, pressed and focus. Each tile's page is laid out where the first row is and moved to its tile by its transform, because a control is cut to where it is laid out, before that transform: laid out lower, a control loses part of itself, and laid out far above the panel it disappears. A component taller than the room below the first row still loses its foot in the tiles, though not on the canvas.

An agent connects to the same automation server as `-mcp`, through `agents.go` in `cmd/constructor`, which adds the tools of `ComponentTools` as `cmd/terminal` adds its own. A person asking for an agent opens that server with the window already up, which is why `viewGame.tick` reads `host.Automation` each frame. It differs from `-mcp` in three ways: it serves only the component tools, so an agent gets no mouse, keyboard or close button; it leaves the system clipboard in place, so that Copy works; and it closes again when the component does. A window with automation attached draws continuously, so that is the cost for as long as it is open. The port is 8766 so that a configuration keeps working, or any free one if that is taken.

`component_preview` asks the editor for the part of the window to show, and the host takes the frame, because only it has one.

Deleting a component is one step of the view's history, tagged with what it changed on disk. A view naming a missing type does not load, so each use is first replaced by `ProjectComponents.Inline`, in every view and component, and the component's file goes last so that a running application never reads a view naming something gone. A view that cannot be read stops the delete, because it might use the component. So does unsaved work in a view that uses it.
