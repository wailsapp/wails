# FluidUI: Go API, structs and data

The plan for the layer above drawing, agreed in outline on 2026-11-04. Judged by one
question: how quickly can I write a notes app? Listings and times here are designs and
estimates, not measurements.

## Order

The public Go API and a simple template come first, and stand alone for a person or an
agent writing Go. JSON views, data files and Constructor are required too, and are built on
that same API. There is one widget API, with interchangeable skins and no wrappers.

## Plan A: the public Go API

Promote the real toolkit to `v3/pkg/fluidui` as `package ui`. Aliases cannot cover functions, so
they would need 197 wrappers, which is the layer that was removed.

| From | To |
| --- | --- |
| `internal/fluidui` root | `pkg/fluidui` |
| Today's `pkg/fluidui` view files | `pkg/fluidui/view` (`Property` moves to `ui`) |
| `pkg/fluidui/window` | `pkg/fluidui/window`, so the core does not import `pkg/application` |
| `skins`, `lucide`, `flow`, `animations`, `media`, `shared/maps` | `pkg/fluidui/...` |
| `internal/fluidui/internal/{skia,nativelib,paintcolor,syntaxscan,dll}` | `internal/fluidui/...`, because `gpudraw`, `stage` and `syntax` also import them |
| `internal/fluidui/internal/tabshape` | `pkg/fluidui/internal/tabshape` |
| Galleries, catalogue, demos | `internal/fluidui/gallery` |

`constructor`, `automation`, `stage`, `gpudraw`, `nanoui`, `nova` stay internal, and so do
`fluidui` and `borealis`. `native/` stays where it is. The public PR still needs published
forks of ebiten and typesetting, because `replace` is not transitive.

Style: the fluent `Element` API that already exists. Add typed binding, and `Element` forms of
the 22 `Add*` widgets. Tier stability: `Element`, constructors, modifiers, `Theme`, `Skin` and
`Property` are the contract, and `Widget` and `Renderer` are public but unstable.

```go
type Ref[T any] interface { Get() T; Set(T); Watch(func(T)) (cancel func()) }
type Property[T any] struct{ /* constraint removed */ }

func (e Element) BindValue(Ref[string]) Element  // and BindChecked, BindNumber, BindText,
                                                 // BindItems, BindEnabled, BindVisible, BindOpen
func FieldOf[S, F any](s Ref[S], f func(*S) *F) Ref[F]
func Mapped[A, B any](r Ref[A], get func(A) B, set func(B) A) Ref[B]
func Computed2[A, B, R any](a Ref[A], b Ref[B], f func(A, B) R) Ref[R]
func Keep[T any](r Ref[T], f func(T) error)       // off the UI thread, latest wins
func (e Element) Do(func() error) Element         // action queue, errors reported
func (e Element) DoWith(Snapshot) Element          // the same, given the value when used
func With[T any](r Ref[T], f func(T) error) Snapshot // captured on the UI thread, run off it
```

Stateful widgets are `Element`s too: `NewDataTable(id, options)` builds the real widgets
without a `UI`, `Element.Into(&table)` keeps the controller, and `UI.AddDataTable` is that same
constructor followed by `AddTree`. The list of `Add*` methods is 19 widgets plus `AddTree`,
`AddChildTree` and `AddWidgets`, which is where the count of 22 came from. Map, Flow, ForceGraph,
PDFViewer and SourceList keep their older shape, a controller with an `Element` field.

What belongs to the module's own hosts takes a `uihost.Key`, which cannot be named outside the
module: `NewGPURenderer`, `NewSkiaRenderer`, `Renderer.WithGPU`, `RegisterPure*`, `Replay*`,
`ValidateComponentMorph`, `NewHoneycomb` and `View.Host`. It is the pattern `proptrace` began.
`NewNativeSelect` stays public because Native Select is a catalogue component.

The Go template, `wails3 init -t fluid-starter`, is one 36-line `main.go`. Plain `wails3 init`
stays on upstream's web template, so the toolkit is something you ask for. A notes app is one file
of 133 lines, on `fluidui.List`, `fluidui.FormOf` and `fluidui.Keep`, and the README's tutorial is that file.
`views-blank` stays as the JSON starter, and Preferences becomes an example.

### A normal Wails application

An application is `application.New`, windows from `app.Window`, and `app.Run`. A window is
`app.Window.NewFluidWindow(application.FluidWindowOptions{...})`, and a second window is a second
call, named after `NewNotchWindow`. As built:

- `pkg/application` gains `gpu_window.go` and links no toolkit. `Content` is one method, which
  sets the `NativeContent` hook and opens the window with `NewWithOptions`, so the toolkit
  runs what has to follow creation, such as Linux's surface restore and restart placement.
  `window.Content` and `view.Content` fill it in. Skin, Theme and WithView are options of
  `window.Content`, because `pkg/application` cannot name a skin.
- `NewFluidWindow` returns `*WebviewWindow`, because `shouldQuit`, menus and the platform code
  assert that type, and `GetByName` must give back what the caller holds. Web-only calls
  warn and do nothing, and `Print` returns `ErrNoWebContent`.
- `FluidWindowOptions` has every field of `WebviewWindowOptions` that does not need a web page,
  with the same type and default. So `UseApplicationMenu` is off and the default size is 800
  by 600, as for a web window, where `window.Run` had turned on the first and used 1000 by 700.
- A window that cannot open before `Run` comes back from `Run`. Once running it goes to
  `ErrorHandler` and stderr, and to a dialog when nobody reads stderr. A window that fails after it opens is in `wailsui`,
  as it was: before any window has started the process ends, and after that the application
  goes on, or ends with status 1 if it has no window left.
- Saves from `fluidui.Keep` settle as the last toolkit window closes, because `shouldQuit` joins
  every window's `Close` before the first shutdown task runs, on every desktop platform. So
  `Options.OnShutdown`, which runs first, can close a database. A shutdown task catches what
  a worker saves after that.
- macOS does not quit with its last window unless asked, for web and GPU alike. Templates say
  `ApplicationShouldTerminateAfterLastWindowClosed: true`, and `application.New` does not change.
- `view.NewWindow` and `view.WindowOptions` went, so a view takes one path: `view.Content`.
  `window.NewWindow` stays for the module's hosts, which need `FrameLimit`, `OnEvent` and
  `DragDrop`.

`SizeToContent` opens a window at the size of what it shows. It is on `FluidWindowOptions`
only, and reaches the platform through `WebviewWindowOptions.SizesToContent`, an unexported
field that the toolkit passes along without knowing it, and `NativeContentOptions.ContentSize`.
`pkg/application` calls that after `Attach` and before the window is shown, so every frame
is the final size: macOS and Windows have built the session by then, and Linux builds it
early for such a window, as it otherwise does in the first frame. Width comes first and the
height is measured at the width that was settled on, limits included. The measuring is
`UI.NaturalSize`, behind `uihost.Key`, with the real renderer and the system's text size.

`gpuPlatformOptions` in `pkg/application` says what every platform option does on a GPU window,
a test fails on one nobody has decided about, and setting one that does nothing logs a
warning. A see-through window is `Theme.Background` with no alpha plus a non-opaque surface:
`Transparent` on the renderer's host makes the Metal layer non-opaque, composes premultiplied
through DirectComposition on Windows, and gives GTK an alpha framebuffer. `WindowDrag` on a
widget publishes regions after layout for the native thread, which views use for `titlebar`.
Files from the desktop come through `session.DropFiles`, then `UI.FilesDroppedAt` on the UI
thread, then `WebviewWindow.FilesDropped` for the normal event. There is no `safe area` helper:
the height of a title bar is a fixed fact on macOS, and a row of the right height says it.

When software rendering returns, a per-window renderer choice belongs on `FluidWindowOptions`.
The CPU path was left as it is here, on request.

## Docking

`DockWorkspace` is the contract: the model, its layout, operations and events, and what
`pkg/fluidui/window` binds to. `fluidui.Workspace` and `fluidui.Workspace` are the same object with a
different `Mount`, and they exist only because the chrome is chosen by hand there. They are not
merged yet, because that means moving chrome into `Skin`:

1. Add the dock's chrome to `Skin`, so `DockWorkspace.Mount` takes it from the UI's skin. Tab
   icons move with it, and `DockMountOptions` keeps `OnNewTab`.
2. Move `GroupID` and `TabID` to `DockWorkspace`, and `TabGroup` and the split helpers stay.
3. Add `NewWorkspaceElement`-style construction only if a docked layout needs to sit in a tree;
   today `Mount` is the only way in, so Docking has no `Element` form.
4. Delete `fluidui.Workspace`, `WorkspaceProps` and `fluidui.Workspace`, and port `australis-workspace`
   and `fluiduidemo`.

## One system

JSON views compile to the same constructors. `render.go` becomes a table of catalogue type to
public constructor, and binding code moves from `view.go` into core behind `Bind*`, so Go and
JSON cannot drift. A parity test builds a screen both ways and compares state, what each
control shows and the recording. A view can sit inside Go, Go can sit inside a view, and a
view can be ejected to Go one way. Constructor does not edit Go-built UI. As built, these are
`View.Element`, a `go-element` node with a method `func() fluidui.Element`, and `wails3 edit eject`,
whose file carries no generated header because it belongs to whoever ran it.

As built in phase 5, `viewdoc.compilers` is the table, and a control is the public constructor
a person would call, adopted into the node's widget with the catalogue's sizes on top. Some
components are still parts of their own, and each says why beside its function: painted text,
tabs, collapsibles, scroll areas, overlays, the choice groups, lists and tables. `pkg/fluidui/view`
gives `fluidui.Bind` a `Target` with an `Apply` only for what is in the catalogue's terms: `value` on
tabs, pagination, list, color-picker, resizable, menubar, navigation-menu, chart and breadcrumb,
and `items`, whose lines read `value|Label`. The parity suite lists every component and says
which have a Go form, and an entry that stops being true fails, so these lists can only shrink.

As built in phase 5, the compiler is `internal/fluidui/viewdoc`: the document, the catalogue,
validation, the table of what can bind and the compiler. `pkg/fluidui/view` and Constructor both
import it, which is why it cannot be `pkg/fluidui/internal/viewdoc`: Go would refuse Constructor,
whose canvas compiles views too. What is left in `constructor` is the editor.

Consolidation step 3a (removing the second `australis` package) comes before promotion.
Steps 3b and 3c are rolling. Nothing goes public until it draws in both skins.

## Typed actions, rows, navigation

Plain Go first, then their JSON form.

- **Actions:** one FIFO queue per window. `func() error` is the short form, and reads its
  state when it runs. `Element.DoWith(fluidui.With(title, save))` has its argument captured on the
  UI thread at enqueue: `Snapshot` is a named type, so that is known at compile time. Errors
  show as a toast unless a handler takes them. A stuck action holds the queue and not the UI,
  and later actions wait, because Go cannot stop it and overlapping would break the order.
- **Rows:** `fluidui.List[T](id, Ref[[]T], func(T) Element)` with `.Select`, `.Key` and `.OnRow`, using
  pooled slots rather than `VirtualList`, which is paint-only. In JSON a `list` node's child is the
  row, `rows` and `selected` bind a `Property[[]T]` and a `Property[T]`, `rowKey` names the key,
  and `{row.title}` is a plain string split, with no expression language. It is a real `fluidui.List`.
  An action `func(T) error` is given the row in a row. Anywhere else the node names the property
  with `"with": {"click": "notes.current"}`; a property is never picked by its type.
  As built, Constructor leads there: a list's menu offers rows before any struct exists,
  `wails3 edit add property` writes the struct, and a list of text stays for strings, where
  two rows that say the same thing are one choice and all of them are marked.
- **Navigation:** `fluidui.Pages` and a `fluidui.Nav` property with history. Pages stay mounted.
- **State:** no tiered store. Computed values, and local state as a closure or `Property`.

## Structs and one source of truth

The struct is the unit: form, row, action argument and result, and stored record. An object
has one owner, never two editable copies.

| Thing | Truth |
| --- | --- |
| Shape of a hand-coded object | The handwritten Go struct, read one way with `go/ast` |
| Shape of a no-code object | `views/data/note.data.json`, generating plain Go in `*_gen.go` |
| UI | Go `Element` code, or `*.view.json` |
| Logic | Handwritten Go, including hooks such as `BeforeSave` |
| Applied schema | `_wails_fields` inside the database |

Both give the library a `reflect.Type`, so there is no second path: from your struct, the
generated struct, or `reflect.StructOf` in dev for no-rebuild fields (spike first). Fields have
stable IDs in the data file and generated tags, so renames work, and a production build fails
loudly when hand-written Go uses an old name. Data files are plain JSON, one object per file,
in stable key order. Additive splices into handwritten Go stay for new fields and stubs only.

`pkg/data` gives `data.Open[Note](db)` for any struct, on SQLite. A `data-source` node in a
view, like Delphi's `TDataSource`, connects an object with no code and registers the same
names a hand-written model would use, which is the path from no-code to code. Migrations
compare fields by ID at startup, in a transaction.

As built in phase 7: a field's column is named after its ID when it is made and never
changes, so a rename touches only `_wails_fields`, which keeps every name a field has had.
For phase 8 an old name already fails loudly in every build, in two places, each with a
`*data.SchemaError` that says what the field is called now: `data.Open` on a struct with an
untagged field that has an old name, and any `data.Query` naming one. Migrations run in
production, since that is how an installed application upgrades, so what remains for phase 8
is the build step: finding the names in `data.Where` and `data.OrderBy` calls with `go/ast`.

### Spike: `reflect.StructOf`

The question was whether a no-code object can get its fields in a running development build,
without a rebuild, through the same `pkg/data` path as a real struct. Yes, with `T = any`,
so the typed field map is not needed and there is no second path.

What was measured, on Go 1.26 against `pkg/data` and `pkg/fluidui`:

| Check | Result |
| --- | --- |
| Tags on a `StructOf` type | Kept, and `describe` reads them as any struct's |
| Identity | Equal fields and tags give the identical type, so `==` on `reflect.Type` works |
| Cost | 838ns for a new type, 283ns for one seen before. Types are never freed, which a development run does not notice |
| Name | None, so it needs `OpenTable`'s name, and its `String()` is every field: `data` messages say "a struct made at run time" |
| Conversion to the compiled struct | Works for equal fields, and is false as soon as the file has a field the build lacks |
| Methods | None, on the value or the pointer. **Hooks cannot run on a dev-time type** |
| `==` on two boxed rows with a slice field | Panics. `ui`'s `same` already checks `Comparable`, so nothing there changed |
| `data.OpenTable[any]` | Refused: `T` is the interface, and `reflect` cannot instantiate a generic. No generic can be reached with a type made at run time |
| Second shape on an open table | Refused ("already open as") |
| `fluidui.List[any]`, `.Key`, `.Select`, `FormOf[any]` | Worked unchanged, with a boxed struct in each row |
| `fluidui.TableOf[any]` | Refused: the columns come from `T` |
| `fluidui.FieldOf[any, F]` | Cannot be written: what an `any` holds is not addressable |

So the real problem was the one expected, and it has one small answer: `Store[T]` keeps its
row type in `table`, which was already free of generics, and `T` becomes how a record is
carried. `data.OpenType(db, name, row)` returns a `*data.Store[any]` whose records are values
of `row`, and it is the same `Store`, `table`, `migrate` and `Rows`. The four things that
broke are fixed where they are, and each works as plain Go: `OpenType`, which also takes over
a table open with another shape; `Rows.RowType`, which `TableOf` reads by shape as it reads a
`Ref`; `fluidui.Lens`, which is `FieldOf` by copying; and `view.BindSource`, which carries the
`reflect.Type` that `T` cannot.

What follows from it:

- The generated struct is what ships. A dev-time type exists only while a data file is ahead
  of the build, and only in a build without the `production` tag.
- **A dev-time type has no hooks.** A file ahead of the build means `BeforeSave` does not run
  until the rebuild, and the running application says so. Hooks are methods on the generated
  struct, written beside it, so no other design could keep them.
- A field that a dev-time type adds is a real column at once, and stays. The generated struct
  finds it there.
- `pkg/fluidui/view` still cannot import `pkg/data`, so that an application with no data has no
  SQLite. The bridge is `pkg/fluidui/view/datasource`, which `views_gen.go` imports only when a
  project has a data file.

Fixed in the design, against what the plan or a first reading suggested: a field's ID is its
name when it is made, not a random string, because a column and a tag should read as a person
would write them. It is never derived again, so a rename leaves it, and retired IDs stay in
the file so that none is used twice.

As built in phase 8: `internal/dataobject` is the data file, with no toolkit and no SQLite,
because the CLI and an application both use it. `internal/viewgen` writes `note_gen.go`, and
`data.go`, `data_edit.go` and `queries.go` there are the generator, the edits and the build
step. A `data-source` node is a model made of data: `sourceModel` gives `manifestFor` what a
hand-written model would, so the names cannot drift, and a test diffs the two manifests.
`views_gen.go` calls `datasource.Open`, `Define[Note]` and `Connect`. Nothing is opened
there, because `Register` has no error to return: `view.DataProvider.Prepare` runs first in
`parseView`, for each load and reload, and is where a file is compared with the build. Go
comes first: a model with `rows` or `current` takes a source over, and the node stays in the
view doing nothing. The parity suite is `pkg/fluidui/view/datasource/parity_test.go`, and it
compiles structs that a test holds to what the generator writes today.

What phase 9 needs is already there, and Constructor can call it, as it links `viewgen`:
`viewgen.Objects`, `NewObject`, `AddField`, `RenameField` and `RemoveField` for the Data
panel, `Scaffold` for a whole view, `scaffoldTree`, to export, for a drop of an object on the
canvas, and `Manifest.Objects` and
`Manifest.Sources`, with each source's names in `Properties` and `Actions` as any model's
are, so quick-bind and the Inspector need no change. The catalogue entry is in the `wails`
category until the Library has a Data one. A canvas shows stand-in rows from the manifest.

Not built: filters on a `data-source` beyond `order` and `limit`, a search box, timestamps
set with no Go (a hook does it), a relation between objects, and removing an object, which
is deleting its file and running `wails3 edit sync`.

## Phases

Each ships alone.

| # | Phase | Size |
| --- | --- | --- |
| 0 | Clean up: move galleries, step 3a, relocate `internal/*` (done) | S |
| 1 | Promote to `pkg/fluidui`, `view`, `window`, with an API golden file (done) | M |
| 2 | Core binding, action queue, `Element` forms, `app.Window.NewFluidWindow`, `fluid-starter` template, `wails3 shot` (done) | M |
| 3 | `fluidui.List`, `TableOf`, selection, `Computed2`, `Keep`, `FieldOf`, form in core (done) | L |
| 4 | `fluidui.Pages`, `fluidui.Nav` (done) | S |
| 5 | JSON on the API: split the compiler, table-driven render, `{row.x}`, typed `viewgen`, mixing (done) | L |
| 6 | Steps 3b and 3c | M |
| 7 | `pkg/data` (done) | L |
| 8 | Data files, generated structs, `data-source`, parity suite (done) | L |
| 9 | Constructor Data panel, drops, master-detail, Notes starter | L |
| 10 | Live Preview, design-time live data, data flow view, agent proposals | M each |

Targets for a notes app: under 10 minutes by hand, under 2 for an agent, and 9 clicks in
Constructor, plus the first build, which needs measuring.

## Open decisions

- View JSON stays embedded in the exe and compiled at startup. No JSON in the exe at all is a
  different and larger project. Go-built UI already has none.
