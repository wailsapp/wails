# Working on this project

This is a native Wails application written by hand in Go. `main.go` is the whole
interface. There is no web frontend, no `views/` folder and nothing generated. The
toolkit draws every widget on the GPU.

`README.md` says what this project's layout does and what is particular to it, such as a
window that starts hidden or a shortcut the desktop may refuse. Read it before changing
`main.go`.

## Run it and see it

```sh
wails3 dev               # build, open the window, and restart on each save of a .go file
wails3 shot              # draw the first window to shot.png, then stop
wails3 shot --dark --width 800 --height 900 --out tall.png
wails3 build             # a production binary in bin/
wails3 package           # what you hand to someone, in bin/
```

Run `wails3 shot` after each change and read the picture. It builds and runs this
project, with no window on screen and no GPU, so it works in any terminal, and a build
error comes back as text. It shows the first frame: properties hold what `main` gave
them, and no button has been pressed. Set a property before `app.Run` to see a state.

A shot is the window at the size `FluidUIWindowOptions` gives it, and shows only what fits.
When the content grows, raise `Width` and `Height`, or set `SizeToContent`.

With `wails3 mcp` connected, `wails_project_shot` does what `wails3 shot` does and returns
the picture, with a build error as its error.

A restart loses what is only in memory. `wails3 dev` runs one copy per project.
In a virtual machine with no GPU, set `WAILS_FLUIDUI_SOFTWARE=1` for `wails3 dev`.

## Plain go commands and editors

`wails3 build`, `wails3 dev` and `wails3 shot` build this project with cgo on macOS and
Linux, so they need a C compiler. On Linux they set the experimental `fluidui` tag, which has
the application load GTK 4 as it starts, and WebKitGTK only once it shows a web view. Give a
plain go command that tag too:

```sh
go build -tags fluidui .
go vet -tags fluidui ./...
```

Without it the application is linked with both, needs their development packages to build,
and does not start where WebKitGTK is missing. To build without cgo, set `CGO_ENABLED: "0"`
on each macOS and Linux target under `targets:` in `wails.yaml`, since phones build with cgo.

`.vscode/settings.json` and `.zed/settings.json` give gopls the tag. For another editor, set
gopls's `buildFlags` to `-tags=fluidui`, or start it with `GOFLAGS=-tags=fluidui`.

## Use the running application

`wails3 shot` shows the first frame. To press buttons and see what happens, give
`wails3 dev` a loopback address:

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

Once a window has started, the application logs `View automation: http://127.0.0.1:8765/mcp`.
If none does, it logs that it is not serving, and why the window refused.
That is an MCP server, over Streamable HTTP, with no token. The address must be a
loopback IP, and it answers only local clients. It is off unless asked for, and
production builds do not contain it. Each save restarts the application, so connect
again after one; its named properties, what was typed and where it was scrolled come back.

| Tool | Does |
| --- | --- |
| `inspect` | Every widget: `id`, `kind`, `parent`, `text`, `bounds` (`X`, `Y`, `W`, `H`), `focused`, `hidden`, `disabled`, and for a scroll area `scroll_x`, `scroll_y` and `scrolling`. `settled` is false while smooth scrolling is still moving |
| `input` | Ordered mouse and keyboard events, in window coordinates. The reply is small: `ok`, `focused`, `viewport` and `settled`. Set `inspect` to `changed` for the widgets that differ from your last `inspect`, or `full` for all of them |
| `screenshot` | The picture on screen, on the GPU, as `wails3 shot` is not |
| `view_trace` | What happened: see below. Pass the `next` of the last reply as `since` |
| `logs` | What the application logged with Go's `log` package or slog's default logger, as a browser console shows it. Pass the `next` of the last reply as `since` |
| `frame_timing` | How smoothly the window drew: the time to each frame that changed the picture, and its CPU time. Call it with `reset`, do the thing to measure, then call it again |
| `start_video`, `stop_video` | A recording of the window |
| `close_window` | Asks the window to close, as its close button does |
| `list_properties`, `get_property` | The named properties (bound ones are named after their control, such as `name.value`): Go type and value as JSON |
| `set_property` | Changes a named property, as a control would: `{"name": "name.value", "value": "Ada"}` |
| `show_input` | Draws the pointer, each click and the keys typed into the window, so screenshots and recordings show them |
| `windows`, `select_window`, `raise_window` | The open windows, which one the other tools act on, and bringing that one forward |

A window that is covered or minimised may stop drawing, because a Wayland compositor sends it no
frames, and every tool that needs a frame then fails at once with "the window isn't
drawing". `inspect`, `list_properties`, `get_property` and `frame_timing` still answer from
the last drawn frame, with `stale: true` and `last_frame_age_ms`. `raise_window` only asks.
GNOME on Wayland ignores it, so uncover the window yourself and check with `screenshot`.
A scroll in an `input` batch waits, up to 3 seconds, for smooth scrolling to stop, so the
bounds in the reply are final.

Under `WAILS_FLUIDUI_MCP` the clipboard is private to the session, so that a test touches
nothing. Ctrl+V pastes only what the app copied, not text copied elsewhere. Set
`WAILS_FLUIDUI_MCP_CLIPBOARD=system` to use the system clipboard.

`add_components` and `replace_components` change only what is in memory, so do not build
with them. Their reply lists the widgets that changed; `inspect` takes the same values as
`input`'s. `wails3 mcp` has its own tools named `wails_view_*`. Those work on JSON view
files, and in this project they say so and change nothing.

A widget's ID is the one `ID` gave its `Element`, so `fluidui.Button("Save").ID(saveButton)`
is `save` when `saveButton = "save"`. A widget with no ID is named by its place, such as
`@flex1/button2` for the second button in the first flex. That name changes when the tree
around it does, so give an ID to a control you will come back to.
A part of a widget is `<id>::<part>`, such as the `title::label` of a field. To press
something, read its `bounds` and click the middle. `hidden` means it is not on screen:
pages and forms that are not showing still have widgets and bounds. To type, click the
field, then send text:

```json
{ "events": [
  { "type": "click", "x": 120, "y": 48 },
  { "type": "text", "text": "Buy milk" },
  { "type": "key", "key": "enter" }
] }
```

Each event lands on what the one before it left: properties have reached their controls
and layout has run, as between two presses. An action runs off the UI thread, so one that
an event started may still be running when the next arrives. To wait for it, send the next
`input` after `view_trace` shows it ended.

A widget in a row of a list is `<list>:row:<slot>:<id>`. The slot is a reused place on
screen, not the row's position, so find a row by its `text`. Only rows in view exist, and
`inspect` leaves out slots with no row in them. The rows of an open menu have the kind
`menu-row`, with their `text` and `bounds`.

`view_trace` records control events, actions and every change to a bound property, each
with a `cause` naming the record that led to it. A Go control is recorded by its ID, an
action from `Do` by its control's ID, a form's action by the form's ID, and a bound
property as `<id>.<target>` unless `Property.Named` gave it a name. A save from `fluidui.Keep`
is an action named `keep`, with any error, caused by the change it saves. What a password
field holds is not recorded. Set `WAILS_FLUIDUI_TRACE=trace.jsonl` to have the same records in a file.

## Find a widget

Everything is in `go doc`, and it matches the toolkit this project builds against:

```sh
go doc github.com/wailsapp/wails/v3/pkg/fluidui                # the overview, then every name
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element        # every modifier
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.BindValue   # how a control connects
go doc github.com/wailsapp/wails/v3/pkg/fluidui.Tabs           # one widget
go doc github.com/wailsapp/wails/v3/pkg/fluidui/window         # window.Content and its options
go doc github.com/wailsapp/wails/v3/pkg/application FluidUIWindowOptions # a window's options
```

## Elements

Every widget is an `Element`. `fluidui.Button`, `fluidui.Input` and the other short names
take their content and chain modifiers. `fluidui.NewDataTable` and the other `New` names
take a props struct. Layout is flexbox: `FlexRow`, `FlexColumn`, then `Gap`,
`Padding`, `Grow`, `Fluid`, `Width` and `Height`. A fixed-width sidebar also needs `NoShrink`.
For navigation use `fluidui.NewSidebar`, not a column of buttons: its items start at the left edge, show
which page is active, and collapse.

```go
fluidui.FlexRow(
	fluidui.Input().ID(searchField).Placeholder("Search").Fluid().Grow(1),
	fluidui.Button("Add").Variant(fluidui.Outline),
).Gap(8)
```

Set an ID with `ID` only where something refers to the element:

- code that finds it: `Focus`, `Lookup`, `ScrollTo` and the other `UI` methods;
- another element: `Trigger`, `CloseTarget` and `For` take the ID of what they open,
  close or label;
- you, through MCP, or a test;
- `wails3 dev`, when its state must come back after a rebuild that moves it.

IDs are unique in a window, and may not be empty or begin with `@`. Declare them in a
`const` block, so that a typo fails to compile rather than finding nothing:

```go
const (
	searchField = "search"
	saveButton  = "save"
)
```

A button with a menu beside it, a split button, is a button group of a button and a
dropdown menu. The menu's half shows only an icon, so name it with `AccessibleName` for
VoiceOver. (`Label` labels a `fluidui.Field`, and nothing else.)

```go
fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
	fluidui.Button("Save").ID(saveButton).OnClick(save),
	fluidui.NewDropdownMenu("", fluidui.DropdownMenuProps{Options: ways, OnAction: saveAs}).
		Icon("chevron-down").AccessibleName("More ways to save"),
)
```

A widget that holds data has a controller. Keep it with `Into`, and call it from a
callback, which runs on the UI thread:

```go
var table *fluidui.DataTable
fluidui.NewDataTable(fluidui.DataTableOptions{Columns: columns}).Into(&table)
```

## Make a component

A component is a function that returns an `Element`. It can be used more than once in a
window without IDs of its own: what it makes is named by its place. Pass what it shows as
a `fluidui.Ref`, so a property can drive it:

```go
// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0)) // shares a row equally with its neighbours
}

visits, signups := fluidui.NewProperty("1,204"), fluidui.NewProperty("87")
fluidui.FlexRow(statTile("Visits", visits), statTile("Sign-ups", signups)).Gap(12)
```

For many options, take a struct. When something must find a tile, call `ID` on what
`statTile` returns, as with any element.
A component in Go is not listed in Constructor's Library. The JSON component files of a
views project are, and `wails3 edit new component` starts one there.

## Backgrounds

Any element takes a colour, a gradient or an image with `Background`, and it composes with
`Radius`, `Border` and `Shadow` in any order. `Fill` is layout, not paint.

```go
fluidui.Card(title).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12)
fluidui.FlexColumn().Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed)))
fluidui.FlexColumn().Background(fluidui.BitmapFill(bitmap)).Radius(16).Shadow(fluidui.Elevation(2)...)
fluidui.FlexColumn().Background(fluidui.TileFill(bitmap).Over(fluidui.Solid(fluidui.ColorCard)))
```

A `fluidui.ColorPrimary` and the other theme colours follow light and dark; `theme.Primary` does
not, because it is a plain value by then. `LinearFill` takes a CSS angle: 90 runs to the
right. `fluidui.Stop(.4, c)` places a colour. `.Fit`, `.Repeat` and `.Position` change an image.
Load a bitmap once with `fluidui.LoadBitmap`, and share it.

In a view, `background` takes `linear-gradient(...)`, `radial-gradient(...)` and `url(file)`
as CSS does, with `var(--w-accent)`-style colours as stops, and `background-size`,
`background-repeat` and `background-position` beside it:

```json
{ "id": "hero", "type": "column", "style": { "background": "url(photo.jpg)", "background-size": "cover" } }
```

Children are clipped to rounded corners only with `ClipContent`, or `"overflow": "hidden"` in
a view. Controls fill themselves, so a gradient goes on a container around one. A `Background`
on a `Card` or `Dialog` replaces its fill. The skin keeps its border, shadow and corners unless
`Border`, `Shadow` or `Radius` set them.

## Lists of records

A list is a `fluidui.Property` of a slice and a function that makes a row:

```go
fluidui.List(notes, func(n Note) fluidui.Element { return fluidui.Text(n.Title) }).
	Key(func(n Note) string { return n.ID }).
	Select(current).
	OnRow(func(n Note) error { return open(n) })
```

Give every list of records a `Key` that is an ID, never a title. Keys must be unique, not
empty, and must not change as a record is edited. It is what follows a row, so it is what
makes it safe to save or delete the chosen one: two notes with one title stay two notes.
`Select` needs it, and keeps a copy of the whole row, which is what a form edits. A value
whose key no row has chooses nothing, which is how to start a new record. `OnRow` runs on the
action queue with the row that was chosen.

Call these first, because any `Element` modifier gives a plain `Element`. A list fills its parent
unless given a height. Inside something that scrolls it is as tall as its rows, up to the
window, and scrolls the rest itself. Rows are all one height.

## Views inside Go

This project has no views, and needs none. If it grows one with `wails3 edit new view home`,
`page.Element("home")` puts the loaded view in a tree built here, as in
`fluidui.FlexRow(side, page.Element("home"))`, and a `go-element` node in a view shows
a method `func() fluidui.Element`. `wails3 edit eject` writes a view as Go, one way.

## State and actions

Keep state in `fluidui.Property`, and bind controls to it. A property is safe from any
goroutine, and its zero value is ready to use. An action runs off the UI thread, one at
a time in the order they were pressed, so it can be slow and it can set properties:

```go
title := fluidui.NewProperty("")
fluidui.Input().BindValue(title)                    // both ways
fluidui.Text("").BindText(title)                    // one way
fluidui.Button("Save").Do(func() error { return save(title.Get()) })
fluidui.Button("Send").DoWith(fluidui.With(title, send)) // given the value when pressed
```

`count.Update(func(n int) int { return n + 1 })` changes a property from its current value
in one step, safe from any goroutine, where `Get` then `Set` can lose a change. For long work
a user can stop, a `fluidui.Job` gives the work a context and a progress value:

```go
job := fluidui.NewJob()
fluidui.Button("Import").Do(job.Run(func(ctx context.Context, progress func(float64)) error {
	return importAll(ctx, progress) // return ctx.Err() when cancelled: no error is shown
}))
fluidui.NewProgress(0).BindNumber(job.Progress)
fluidui.Button("Cancel").OnClick(job.Cancel).BindEnabled(job.Running) // OnClick, not Do
```

Also `BindChecked`, `BindNumber`, `BindItems`, `BindEnabled`, `BindVisible` and `BindOpen`.
`BindItems` gives a select or menu plain entries; `BindOptions` gives it `fluidui.SelectOption`s,
which keep their icons and check marks.
`BindImage` shows the picture a path names on an image or avatar, as does
`fluidui.ImageProps{Source: path}`. It loads off the UI thread, once for each path, and the old
picture stays until the new one has loaded. A UI reads files under the working directory
and `data:image` URLs, and nothing over the network, unless `UI.SetImageLoader` says otherwise.
`fluidui.Textarea` is `fluidui.Input` over several lines, and binds the same way. `fluidui.Computed` works
out a read-only `Ref` from another, and `fluidui.Computed2` from two; it runs on whichever
goroutine set the source, so it should only compute:

```go
count := fluidui.Computed(notes, func(all []Note) string {
	if len(all) == 1 {
		return "1 note"
	}
	return fmt.Sprint(len(all), " notes")
})
fluidui.Text("").BindText(count).FontSize(12).Muted()  // the theme's quieter colour
```

`fluidui.Mapped` presents a `Ref` as another type, with a function each way, so a value no
control holds reaches one: a `type Mode string` reaches a `Select` as a `Ref[string]`. A nil
second function makes it read-only. Binding a control that cannot take it is an error, as a
repeated ID is, and stops the window opening.

A focused text field keeps what the user is typing while a bound value changes under it,
and takes the value at blur or at the next edit, which then starts from it.

## Lists and tables

`fluidui.List` shows a slice of your own struct, one `Element` per row. Only the rows in view
exist, so a long slice costs what a screenful does. `Key` says what identifies a row, and
`Select` copies the chosen row into a property. IDs in a row need only be unique within
the row. Rows are all one height, that of the tallest shown so far.

```go
notes := fluidui.NewProperty([]Note{})
current := fluidui.NewProperty(Note{})
fluidui.List(notes, func(n Note) fluidui.Element {
	return fluidui.Text(n.Title)
}).Key(func(n Note) string { return n.ID }).Select(current).Grow(1)
```

Call `Key` and `Select` before any other modifier. Setting `current` chooses the row with
that key, and a key no row has chooses nothing, which is how to start a new record. When
its row is removed, `current` goes back to the zero value.

`fluidui.TableOf` is the same list as a table, with a column for each exported field of a
simple type. Pressing a heading sorts by that column, without changing the slice. A tag
renames a column, and `ui:"-"` leaves a field out. Use `List` for cells of your own.

```go
type Order struct {
	ID    string `ui:"-"`
	Name  string
	Total float64 `ui:"Total (GBP)"`
}
fluidui.TableOf(orders).Key(orderID).Select(current).Height(fluidui.Px(300))
```

## Forms

`fluidui.FormOf` is a form on a struct. `fluidui.FieldOf` gives a control one field of it, and a
valid submit passes the whole struct to your function, off the UI thread:

```go
title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
fluidui.FormOf(current, save,
	fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
	fluidui.Button("Save"),
)
```

`fluidui.Field` adds a label, which focuses the control when pressed, and room for a message.
A `Required` field cannot be empty. The form says why and moves focus there. The last
`Button` of the default variant submits, as Enter does in a single-line field, and is held
until `save` returns. To put a message on one field, return a `*fluidui.FieldError`. Any
other error is a toast.

`fluidui.Keep` writes a value somewhere lasting after each change, off the UI thread. Load
first, because nothing is saved until the value changes:

```go
fluidui.Keep(notes, func(all []Note) error { return store(file, all) })
```

## Store data

`pkg/data` keeps structs in SQLite, in pure Go, with no SQL. Run `go mod tidy` after
the first import. A store's `Rows` is a `Ref` that follows every write, and `Put` and
`Delete` are the functions a form and an action take:

```go
db, err := data.OpenApp("my-app")         // data.db in the user's config folder
notes, err := data.Open[Note](db)         // a struct with an ID field; makes or updates the table
all, err := notes.Rows(data.OrderBy("-Made")) // call before the window opens, or in an action

fluidui.List(all, row).Key(noteID).Select(current)
fluidui.FormOf(current, notes.Put, fields...)
fluidui.Button("Delete").DoWith(fluidui.With(current, notes.Delete))
```

Call a store's methods in actions, never in `OnClick`: they wait for the database. `Put`
needs an ID, so make a draft with `Note{ID: data.NewID()}`, or use `Add` for records made in
code. To rename a field, tag it with the old name, as in ``Heading string `data:"Title"` ``, or
it starts empty beside the old column. `Open` fails with a clear message rather than change
a type it cannot, and no column is ever dropped. See `go doc github.com/wailsapp/wails/v3/pkg/data`.

## Errors

An action that returns an error shows the user a toast, and later actions still run.
To handle failures yourself, return true from `OnActionError`:

```go
window.Content(notes, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		return true
	}
}))
```

An error from work that is not an action, such as your own goroutine, reaches the same toast
with `ui.ReportError("sync", err)`, from any goroutine, where `ui` is `v.UI` from
`window.WithView`.

What stops the first window opening ends the process with status 1, and the reason goes to
stderr at once, wherever stderr goes, including a log file. Someone who started the
application from a desktop, with stderr going to `/dev/null` or the journal, also gets a
dialog, which SIGTERM and SIGINT end. There is no dialog on a terminal, a pipe or a file, or
with `CI` or `SSH_CONNECTION` set, or with no display. `wails3 shot` prints the reason too.

## Beyond the window

This is a normal Wails application, so `application.New`, `app.Window`, `app.Run` and the
Wails documentation are how everything around a window works. `app` has the menu, the tray,
dialogs, key bindings, events and services. Set a menu with `app.Menu.Set`, and give a
window `UseApplicationMenu: true` to show it on Windows and Linux. A file picker or a message
dialog waits for an answer, so open one in an action. Attach it to the window, or it floats
free on Linux.

```go
const (
	confirmDelete = "confirm-delete" // CloseTarget and CancelID name these
	keepButton    = "keep"
)

fluidui.AlertDialog(// a sole row is the footer
	fluidui.FlexRow(
		fluidui.Button("Keep").ID(keepButton).Variant(fluidui.Outline).CloseTarget(confirmDelete),
		fluidui.Button("Delete").Variant(fluidui.Destructive).CloseTarget(confirmDelete).Do(remove),
	),
).ID(confirmDelete).Title("Delete this note?").Description("This cannot be undone.").CancelID(keepButton).BindOpen(asking)

app := application.New(application.Options{
	Name:       "Notes",
	Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	OnShutdown: func() { db.Close() },
})
app.KeyBinding.Add("CmdOrCtrl+K", func(application.Window) { asking.Set(true) }) // anywhere in the window
menu := app.Menu.New()
menu.AddSubmenu("Note").Add("Delete").SetAccelerator("CmdOrCtrl+D").OnClick(func(*application.Context) { asking.Set(true) })
app.Menu.Set(menu)
tray := app.SystemTray.New()
tray.SetLabel("Notes")
tray.SetMenu(menu)
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 900, Height: 600, UseApplicationMenu: true,
	Content: window.Content(notes),
})

path, err := app.Dialog.OpenFile().SetTitle("Open").AttachToWindow(app.Window.Current()).PromptForSingleSelection()
```

`UI.OnKey` hears a key before `KeyBinding`, and what a focused field types goes to the field.
On macOS a menu is global, and `app.Run` does not return when the application quits, so
close what `main` opened in `OnShutdown`, not with `defer`. Saves from `fluidui.Keep` and queued
actions have finished by then, or had a few seconds to. The `Mac` option makes the application
quit with its last window, which is not the default on macOS. A failure to open a window
comes back from `app.Run`, or ends the process with the reason on stderr once it is running.
Web-only calls such as `ExecJS` do nothing on a GPU window and log a warning. A web window
can sit beside a GPU one, with `app.Window.NewWithOptions`, and `app.Event` reaches both.

## Motion

Animation is on every element, in every skin, and it is all in `go doc`. A window turns on
the skin's control transitions for you. `wails3 init -n tour -t fluid-motion` makes a working
example of everything here, in one `main.go`.

```go
fluidui.Card(title).WithAnimationPreset("fadeInUp")                 // one of 97: fluidui.AnimationPresetNames()

tile.WithMotion(&fluidui.MotionSpec{                              // import pkg/fluidui/animations
	Initial:    animations.NewProps().WithOpacity(0).WithY(24), // what it enters from
	Animate:    animations.NewProps().WithOpacity(1),           // what it rests at
	Exit:       animations.NewProps().WithOpacity(0),           // what it leaves by
	WhileHover: animations.NewProps().WithScale(1.04),          // also WhileTap, WhileFocus, WhileDrag
	Transition: animations.TweenTransition(.3, animations.EaseOut),
}).BindVisible(shown)                                        // hiding plays Exit, showing plays Initial
```

`animations.SpringTransition(animations.SpringGentle())` is a spring. `(&spec).ExitPreset("fadeOutDown",
fluidui.AnimationPresetOptions{})` leaves by a preset. Motion changes what is painted: layout, hit
testing and accessibility stay put until an exit ends.

A component transition works on the pixels of a subtree, which keeps its place in the layout:

```go
tile.WithComponentTransition(fluidui.ComponentTransitionSpec{
	Effect: fluidui.TransitionIris,       // Fade Slide Scale Blur Wipe Iris Dissolve Pixelate Ripple Custom
	Timing: fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut},
}).BindVisible(shown)
```

`TransitionCustom` needs `Shader: &fluidui.TransitionShader{Source: kage, Parameters: [4]float32{}}`,
where `kage` defines `func Transition(uv vec2, progress float, params vec4, color vec4) vec4`.

A morph changes the component and what is around it, and its controls keep working:

```go
tile.WithMorphStates(fluidui.MorphStates{
	Initial: "small",
	States: map[string]func(*fluidui.ComponentMorph){
		"small": nil,                // as built
		"large": func(m *fluidui.ComponentMorph) {
			part := m.Part("tile")
			part.Flex.Width = fluidui.Px(400)
			part.Surface.Radius = 48 // needs WithSurface on the element
		},
	},
}).BindMorphState(look)              // look is a fluidui.Property[string]
```

To act by ID, keep the window's UI, and use it on the UI thread, in `OnClick` or `v.UI.Post`:

```go
window.Content(content, window.WithView(func(v *window.View) { screen = v.UI }))

screen.Animate("tile", spec)            // play a spec or preset on a widget on screen
screen.ReplayMotion("tile")             // play the entrance again
screen.RemoveAnimated("tile")           // play Exit, then remove
target, _ := screen.CaptureComponentMorph("root")
target.Part("field").Parent = "right"   // move a control, which keeps its state
screen.MorphComponent("root", target, fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut})
screen.MorphStructure("root", fluidui.StructuralMorph{Tree: next, Links: links}, timing) // change which controls exist
```

`WithLayoutGroup(timing)` animates layout changes in a subtree, `WithGlass(fluidui.GlassOptions{Radius:
22})` is liquid glass, `WithSurface` is fill, border, radius and shadows, and `MotionSpec.Text`
moves text a letter at a time. For anything drawn from a clock, use `OnFrame`:

```go
var now float64
fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
	r.MotionField(b, fluidui.MotionField{Shape: "helix", Time: now}) // helix orbit wave wails
}).OnFrame(func(seconds float64) bool { now = seconds; return true })
```

A window follows the system's reduced motion setting in `UI.ReducedMotion`. With it on,
everything goes straight to where it ends, and `OnFrame` stops, so nothing here needs a check.
If you use `Widget.OnStep`, check it yourself.

`wails3 shot` draws where motion ends, on the CPU, with no glass or transitions. To see motion,
use `start_video`, `input` and `stop_video` from the running application's tools, and read
the frames. `Do` runs off the UI thread, so a property is the easy way to start motion from
an action.

## Skins and themes

There is one set of widgets. A skin changes how they look and move, never what they do,
and each has a light and a dark theme, which the window follows from the system.

```go
window.Content(notes, window.Skin(skins.Australis)) // skins.Borealis is the default
```

For your own colours, sizes and timing, use `skins.ParseTheme` and `window.Theme`. See
Themes and skins in the FluidUI guide: `wails3 docs --page experimental/fluidui/themes`, or
`docs/mpress/content/experimental/fluidui/themes.md` in the toolkit's checkout. Do not paint
controls of your own for this.

## Add a screen

A screen is a function that returns an `Element`. `fluidui.Pages` shows one at a time and
keeps the others mounted, so what the user typed is there when they come back. `fluidui.Nav`
says which, with history:

```go
nav := fluidui.NewNav("home")
fluidui.FlexColumn(
	fluidui.Button("Back").OnClick(nav.Back),
	fluidui.Button("Settings").OnClick(func() { nav.Set("settings") }),
	fluidui.Pages(nav).Page("home", home()).Page("settings", settings()),
)
```

`Pages` follows any `Ref[string]`, and `Nav` is one with `Back`, `Forward`, `CanBack` and
`CanForward`. For tabs on screen, use `fluidui.Tabs`, which also keeps its panels mounted.

To move between screens in one movement, give `Pages` a scene. A component on the page
being left flies to its counterpart on the page shown, and the rest crosses:

```go
fluidui.Pages(nav).Scene(fluidui.SceneTransition{Effect: fluidui.TransitionSlide, Angle: 90}).
	Page("home", home()).Page("projects", projects())
```

Components pair when they share a `.SceneKey("project")`, or are the same kind with IDs
that match once each page's name is taken out (`home-title` and `projects-title`), never by
their text. `Links` switches a pair off or adds one, with a `Fit`, `Fade`, `Delay` or
`Timing` of its own, and `Parts` gives a component its own entrance and delay. With reduced
motion the page changes at once. Record it with `start_video` to see it.

For a second window, call `app.Window.NewFluidUIWindow` again, at any time, and give it a `Name`
to find it with `app.Window.GetByName`. `FluidUIWindowOptions` has the fields of
`WebviewWindowOptions` that do not need a web page, and `SizeToContent: true` opens a window
at the size of what it shows. A `Width` stays fixed and the height follows, so give one when
text from `fluidui.Text` or `fluidui.NewTypography` should wrap; `.Truncate()` keeps a `fluidui.Text` to one line. It sizes the content area, once, as the window opens, and `MinWidth` and
the like limit it. A list asks for its rows, up to 400 pixels high. `content` runs once for
each window, and a property bound in two windows is one value. When `main.go` grows, split it into more files
in `package main`. Nothing here depends on there being one.

## Move to JSON views

Views are the other way to describe an interface: JSON files you can edit while the
application runs, and with Constructor. They use the same widgets, and a project can
change over at any time:

```sh
wails3 edit new view home     # adds views/ and the Go type behind it
```

Then copy `main` from the `views-blank` template, which is `views.Register`,
`view.LoadView` and `Content: view.Content(page)`, and run `go mod tidy`. Constructor opens a project
once it has a view. A view cannot yet hold Go-built widgets, or the other way round, so
move a screen at a time by rewriting it.
