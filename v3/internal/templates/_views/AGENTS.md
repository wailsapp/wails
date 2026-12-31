# Working on this project

This is a native Wails application. Its interface is data in `views/`, and its
logic is Go. The running application redraws itself when a file in `views/`
changes, so most interface work needs no compile.

## The loop

1. Keep `wails3 dev` running. It reloads `views/` on save and keeps Go state. A bad
   save leaves the last good view on screen with the problem shown over it.
2. Change a file in `views/`.
3. Run `wails3 edit check --json`. It lists every mistake with the node and property
   at fault, and suggests the name you may have meant. Entries have a `severity`:
   `error` stops the view loading and fails the command, and `warning` does not.
   The first run on a computer can take a minute or more, because it downloads what the
   checker needs and compiles it. After that it takes a second or two.
4. Run `wails3 edit shot --out shot.png` and look at the result. It draws the light
   theme whatever this computer is set to, unless the view sets `"mode": "dark"`. Add
   `--dark` to see the dark theme, and `--height 900` for anything below the fold. Bound text shows
   its property name, because the application's values are not there. Constructor's
   canvas shows a bound node's own `props` instead, so give it realistic sample text.
   The application shows the property's value as soon as it has one.

In a Linux or Windows virtual machine with no GPU, set `WAILS_FLUIDUI_SOFTWARE=1` for `wails3 dev` and
`wails3 edit shot`. A built application with no GPU exits with status 1, with the reason on
stderr, wherever that goes. Started from a desktop, where nothing can read that, it also
offers a person the same choice in a dialog, and remembers it in
`Wails/software-rendering` in the user config folder. That only lets it accept a software
device, so a machine with a GPU still uses the GPU.

`wails3 build` makes the application, and `wails3 package` adds what you hand to someone:
a `.dmg` on macOS, an installer on Windows (made in Go; NSIS only for what only NSIS does), and `.deb`, `.rpm`, Arch and
AppImage packages on Linux, all in `bin/`. A package that this computer cannot make is
skipped with the reason, and the rest are still made. `formats` in the `darwin`, `windows` and
`linux` blocks of `wails.yaml` lists which, and `build/appicon.png` is the icon on every
platform. Both regenerate the views first, so a build always matches `views/`.

iOS and Android are experimental targets, and a project asks for them in `wails.yaml`, with an
`ios` or `android` block. Constructor's Deploy page writes it with one click. This needs no files
in the project, as Wake generates the Xcode and Gradle projects under `.wails/`. `wails3 build
--targets ios/arm64` makes a `.app` for the Simulator, `wails3 build ios-device` makes an `.ipa`
from the profile of that name, and `wails3 package --targets android/arm64 --formats aab` makes
an unsigned `.aab`. A device or a store needs signing, under `signing` in the same block, and an
`.ipa` or a signed `.aab` needs an account of the person's own. Stop and ask for it, because no
tool can make one. Production builds cannot make an `.apk`, only `wails3 dev` and `wails3 run` do.

The project builds with Wake, from `wails.yaml`. `project.native: true` is what says so, and
no environment variable is needed. `wails3 build --plan` prints what a build would do, without
doing it. Change names and versions in `wails.yaml`, or in Constructor's Deploy workspace,
which edits that file a line at a time and keeps its comments. What a build generates is in
`.wails/`. It is disposable, and is not where to make a change.

## What goes where

| You want | Change | Needs a compile? |
| --- | --- | --- |
| Layout, text, a control | `views/<name>.view.json` | No |
| A reusable piece of interface | `views/components/<name>.component.json` | No |
| Colours, sizes, timing | `views/themes/<name>.theme.json` | No |
| A picture | `views/assets/`, referred to as `assets/<file>`. One that changes binds `src`. See Pictures | No |
| New state or an action | `wails3 edit add property <model>.<Name> <type>` or `wails3 edit add action <model>.<Name>`. A `<type>` of `[]Note` is rows of a struct, written with an `ID` and a `Title` if there is none, and `Note` is one. `add action --takes Note` makes an action given a row | Yes |
| Go inside a view | A method `func() fluidui.Element` on the view's type, and a `go-element` node naming it | Yes |
| The view as Go, for good | `wails3 edit eject --view <name.view.json>` | Yes |
| The body of an action | `views/<name>.go`, or `wails3 edit code get` and `set` | Yes |
| A whole Go file, even one that does not parse | `wails3 edit code get-file` and `set-file` | Yes |
| State or an action nothing uses | `wails3 edit remove property <model>.<Name>` or `wails3 edit remove action <model>.<Name>`. `wails3 edit code uses <name.view.json>` says what would be refused and why | Yes |

With MCP, use `wails3 mcp`: `wails_view_catalog`, `wails_view_files`, `wails_view_read`,
`wails_view_write`, `wails_view_check`, `wails_view_apply_fix`, `wails_view_shot`, `wails_view_add_property`,
`wails_view_add_action`, `wails_view_method_read`, `wails_view_method_write`,
`wails_view_file_read`, `wails_view_file_write`, `wails_view_remove_property` and
`wails_view_remove_action` do the same work, and each write lands in `views/`.
`wails_view_write` writes a file that does not validate, so that you can work through one,
and returns `ok` and `problems`, the same as `wails_view_check`: read them. Twelve more
tools run the project: `wails_project_templates`, `wails_project_init`,
`wails_project_inspect`, `wails_project_shot`, `wails_project_doctor`,
`wails_project_task_list`, `wails_project_task_run`, `wails_project_build`,
`wails_project_dev_start`, `wails_project_generate_bindings`, `wails_job_status` and
`wails_job_stop`. `wails_project_shot` draws the whole application with its real values,
where `wails_view_shot` shows a bound property's name. If `WAILS_FLUIDUI_MCP=127.0.0.1:8765` was set when `wails3 dev`
started, `http://127.0.0.1:8765/mcp` adds `inspect`, `screenshot` and `input` for the
running application, and `view_trace`, which reads the recording described below. With
more than one window, `windows` lists them and `select_window` chooses which the other
tools act on, and `raise_window` asks for that one to come forward, though a compositor may ignore it. A covered window may stop drawing, and `input` then fails at once while `inspect` answers from the last frame with `stale: true`. `input` replies with `ok`, `focused`, `viewport` and `settled`; pass `inspect: "changed"` or `"full"` for widgets. `WAILS_FLUIDUI_MCP_CLIPBOARD=system` shares the system clipboard, which is private to the session otherwise. Its `add_components` and `replace_components` tools only change memory, so
do not build with them.

Run `wails3 edit list --json` for every component, the properties each accepts,
what can be bound, every theme token, every icon name and every style property. Treat that output as the reference. It
comes from the toolkit you are running. `wails3 edit new view|component|theme <name>`
creates a working starting file.

An object with no Go is a data file. `wails_data_new` or `wails3 edit data new note
--fields 'title!,body:text'` makes `views/data/note.data.json` and the plain struct generated
from it in `views/note_gen.go`, and `wails_data_scaffold` or `wails3 edit data scaffold note`
writes a view with a list, a form, New, Save and Delete. The form edits each field with the
control for its type: a select for choices or a reference, a text area for `text`, a slider
for a number between two bounds, and a date picker for a `time`. A `data-source` node in a view
connects an object with no code, and registers the names a hand-written model would have:
`notes.rows`, `notes.current` and each of its fields, `notes.new`, `notes.save`,
`notes.delete` and `notes.remove`; `notes.new` also clears what the forms that save notes said
of the last one. Change an object with the `wails_data_*` tools or
`wails3 edit data`, not by hand: they keep field IDs and record old names. Every result says
in `rebuild` and `why` whether a running application can show the change. Only `BeforeSave`
and `BeforeDelete` need Go: they are methods on the generated struct, in a file beside it.

A data file can also hold computed values, samples and rules, and none of them needs Go or
a build. A computed value, such as `round(qty * price, 2)`, is worked out from a record's
fields by ID. Samples are records that Constructor's canvas shows; with `seed` set, the
application fills its table with them when it makes the table. A rule acts when a record is
created, updated or deleted: it can send a notification, log, set a field, create a record
or refuse the write. Write them with `wails_data_set_computed` (or `wails3 edit data
computed`), `wails_data_set_samples` and `wails_data_set_rule`, and take them out with
`wails_data_remove_computed` and `wails_data_remove_rule`. A computed value or rule is
checked by the code the application runs, and nothing is written if the check fails. A
field or computed value that a computed value reads or a rule uses cannot be removed, and
neither can a reference that a rule reads through. A rule reads through a
reference as a computed value does, `${event.customer.tier}`, and reads the records as the
write leaves them, so a check over a total is a computed value such as `booked > places` and
a rule that refuses when `${event.class.over}` is true. `wails_data_suggest_samples` (or `wails3
edit data samples --suggest 5 <object>`) adds sample records made to fit the object, none of
which the application would refuse. A schedule acts at a time each day, week or month while
the application is open, such as a reminder of tomorrow's appointments: write it with
`wails_data_set_schedule` (or `wails3 edit data schedule`) and take it out with
`wails_data_remove_schedule`. A schedule takes `at` (`"08:00"`, or a list), `every` (`day`,
`week` or `month`), `on` (a weekday such as `monday`, or a day of the month, 1 to 31 or
`"last"`), `catchUp: "week"`, and a `where` with `order` and `show`; its actions are
`notification.send`, `log` and `record.create`, and read `${event.date}`, `${event.at}`,
`${event.count}`, `${event.counted}` ("2 appointments"), `${event.list}` and `${event.ids}`,
or with `each: true` each record's fields. It runs in Preview, `wails3 dev` and the built
application alike, and a run lands whole or not at all. `wails_data_set_object` (or `wails3 edit data set-object
--locale de-DE <object>`) writes an object's numbers and money in a locale.
`wails_data_export_csv` and `wails_data_import_csv` (or `wails3 edit data export-csv` and
`import-csv`) export an object's records as CSV and import a file's rows, each saved as a new
record through the defaults, rules and checks, on the development database or else the
samples; the answer gives each skipped row and why.

A field's `type` may also be `money`, a `float64` with a `currency` (an ISO code, GBP when
none is given) that is kept to the currency's smallest unit and shown with its symbol, or
`timeOfDay`, a `string` written `HH:MM`. An object's `locale`, such as `de-DE`, writes its
numbers and money with that locale's separators.
A rule's text, values and conditions read `${event.<field id>}`, `${event.before.<field
id>}`, and `${now}`, `${now.date}`, `${now.time}`, `${now.monthStart}`, `${now.quarterStart}`,
`${now.yearStart}` and `${now.year}`, one moment for the whole write. A reference that reads nothing is refused
with what it most likely meant, and numbers in a notification or refusal are shown as a
view shows them. A write and the records its rules create land together or not at all:
when a created record is refused, nothing is saved. The rules before a write run inside its
transaction, so two writes at the same moment take turns, and the second reads the first. `wails3 edit check` warns
(`data.rule-create-leaves-out`) of a `record.create` that leaves out a field its object
requires. Each data-source also has `<source>.exportCSV`, which writes what its table shows
to a CSV file, and `<source>.importCSV`, which adds rows from one through the defaults,
rules and checks a form's save runs; a unique clash refuses the whole file.

A field can hold another object's record: `"references": "customer"` names the object by its
file, the field's type is that object's key type, and `"display": "name"` names the field
that shows for it: `wails_data_set_field` (`set-field --references customer --display
name`) sets both. A computed value reads through a reference, `customer.tier`, and totals
the records that refer to its object, named by their file or table: `count(lines)`,
`sum(lines.amount)`, `avg`, `min`, `max`, `sum(lines.qty * lines.price where qty > 1)`, and
`count(tasks via owner)` when two fields refer. A table shows a reference's `display`, and a
form's select binds `items` to `<source>.options.<field>` and `value` to
`<source>.current.<field>`. A field another object reads through a reference cannot be
removed, and a reference cannot be taken away while a computed value or a rule reads through
it. A required reference must name a record: a save that leaves it empty is refused, "Customer
is required". A rule that reads through a field that is not a reference is a problem the check
reports.
Deleting a record others refer to is not refused: to refuse it, give its object a computed
value such as `has_tasks`, `count(tasks) > 0`, and a rule on `delete` whose condition is
`truthy` `${event.has_tasks}` and whose action is `record.refuse`. `wails_data_simulate` (or `simulate --now 2027-01-15`) tries a write at another
time, and in Constructor `editor_preview_clock` stands Preview at one.

A record that picks many of another object's records, such as a student taking many
courses, does it through a link object: a data file with a reference to each, such as an
enrolment with a student and a course. Make one with `wails_data_add_link` (or `wails3 edit
data link --name enrolment student course`), and add what the link says of itself, such as
a grade, as a field. A data-source of students then registers `students.picks.enrolment`,
the courses the record being edited picks as keys joined by commas, and
`students.picks.enrolment.options`, the courses there are. Bind a `toggle-group` with
`"multiple": true` to them, `value` two-way and `items` one-way, inside the form that saves
the student. `wails_data_scaffold` writes one for each link, and a select of the records a
reference can point at. Saving the student keeps one enrolment for each course picked, in the same
transaction: an enrolment its rules refuse keeps the student out too.

`wails_data_rename_field` and `wails_data_rename_computed` keep the ID and change every
place that names the old name: bindings, `{row.…}` text, a table's columns, sorting,
filters, formats, highlights and row buttons, stats, charts, a data-source's `order` and
`where`, and the rules. A removal that anything still names is refused, and the refusal
lists every place, so take those out first.

`wails_data_set_field` changes a field's label, type, key or required, and what its values
may be: `choices`, a `default`, `unique`, and bounds such as `min` and `maxLength`. The
application checks every save against them. Its `references` makes the field point at a
record of another object, such as `customer`, and `display` names the field that shows for
that record. `wails_data_preview` (or `wails3 edit data
preview`) returns each sample with its computed values worked out, so you can check an
expression without a build. Give it a `name` and an `expr` to try one without writing it.
`wails_data_simulate` (or `wails3 edit data simulate --write update
--values '{"id": 1, "done": true}' task`) tries a write on the samples and says what it would
do: the stored record with its computed values, what the rules set, their notices and the
records they create, or why it is refused. It writes nothing, so use it to check a rule
before building.

Before making an object, `wails_data_suggest` (or `wails3 edit data suggest <name>`) gives the
fields an object of that name usually has, shaped by the objects already there: a booking
beside members and classes holds a member and a class, with a status of Booked, Waitlisted
or Cancelled. Pass its `line` to `wails_data_new`, then each field's `settings` to
`wails_data_set_field`, and a field's `holds` to its `references`. It writes nothing.

A new view needs no change to `main.go`. Register already holds its type, and a button
shows it with the built-in action `open:<view>`:

```json
{ "id": "prefs", "type": "button", "props": { "label": "Settings" },
  "events": { "click": "open:settings" } }
```

That opens `views/settings.view.json` in its own window, or brings it forward if it is
showing. `wails3 edit check` reports a view that does not exist. From Go, call
`OpenView("settings")` on a view that is in a window. To pass state in, create the type in `main.go` and give it
to `views.Register`, as with the first view. `main.go` is a normal Wails application: it shows the first view with
`Content: view.Content(page)` in `app.Window.NewFluidUIWindow`, and a title or size left out there comes from the view file.
Menus, services and web windows go there too, as in any Wails application.

A new component or theme needs no compile even as the first of its kind: `views_gen.go`
embeds their folders whether or not they hold anything, and the running application reads
them from `views/`. Keep the `.gitkeep` in each folder, because that is what lets an empty
one compile. A new view does compile, because it adds a Go type. So does the first `.png`,
`.jpg`, `.jpeg` or `.gif` of each type placed directly in `views/`, because a Go embed
wildcard must match something. Use `views/assets/` to avoid that.

`wails3 edit add` keeps comments and layout, and refuses with a reason and writes nothing
if a file does not parse or the name is taken. `wails3 edit code set` and `set-file` add
the imports the code uses and drop the ones it stopped using. `set-file` also writes text
that does not parse, and says what is wrong with it, so a fix can be saved part way
through. `wails3 edit remove` keeps anything a person changed or that a view or any Go in
the project uses, including `main.go` and tests. Do not edit `views/views_gen.go`,
`views/views.manifest.json` or any `views/*_gen.go`. `wails3 edit sync` writes them.

## Finding out why something happened

A development run can record what it does, whether its windows come from view files or
from Go. Production builds cannot, because the recorder is not compiled in. **Run** in Constructor
turns it on and shows it in the Timeline panel, and `view_trace` on the same run returns
the same records as the panel shows, in the same order, with the same `seq`, values and
causes. Use `view_trace` rather than asking a person to read the panel, and open a
trace.jsonl from Save trace as the JSON Lines it is. Outside Constructor, recording is
off unless one of these is set for `wails3 dev`:

- `WAILS_FLUIDUI_TRACE=trace.jsonl` appends one JSON record per line as things happen.
- `WAILS_FLUIDUI_MCP=127.0.0.1:8765` adds the `view_trace` tool. Call it with `since`, and
  pass the `next` it returns to read on. `missed` counts records too old to return.

The latest 10,000 records are kept. Every record has `seq`, `t` (nanoseconds since the
run began), `kind` and, once it has one, `view`, which is empty for a window built in Go.
`cause` is the `seq` of the record that led to this one, so following it walks back from
any change to what started it. A Go control is recorded by its ID, an action from
`Element.Do` by its control's ID, and a bound property as `<id>.<target>` unless
`Property.Named` gave it a name.

| `kind` | Means | Also has |
| --- | --- | --- |
| `session` | Recording began; `seq` restarts | `format`, `wall`, `pid` |
| `event` | A control raised an event | `node`, `event`, `value` |
| `action` | An action started or ended | `name`, `phase`, at `start`: `in`, `arg`, and at `end`: `durationNs`, `error`, `out`, `panic` |
| `property` | A registered property changed | `name`, `before`, `after`, `attribution`, `also` |
| `control` | A change reached a control | `name`, `node`, `target`, `phase` |
| `component` | A component raised its event | `name`, `node`, `event`, `action` |
| `reload` | A view reloaded | `phase`, `reason` |
| `dropped` | The file missed some records | `dropped` |

A value is `{"type": "string", "value": "Ada"}`. One longer than 1 KiB is cut, and its
`length` gives the whole size.

`attribution` says how far to trust a property's `cause`:

- `certain`: a control wrote it through a two-way binding.
- `during`: it changed while `cause` was running, which does not prove `cause` did it. A
  goroutine could have done it at the same moment. `also` lists anything else running.
- `background`: nothing was running, so there is no `cause`.

The Timeline draws these the same way, and its graph stays within one run. A new process
starts `seq` and `t` again after a `session` record, so a `cause` only means something
within its run. Neither the panel nor the file can re-run an action. They show what was
recorded, and a value it does not hold is not known.

An action's `end` has its `start` as its `cause`. `in` is the value `fluidui.With` read when the
action was queued, `arg` the property it came from, and `out` what the action returned,
which is its error. A `control` record with phase `deferred` means the field has focus: it
takes the value on blur.

Values of a password input, and of any property bound to one, are not recorded: the
record has `"redacted": true` instead. Call `MarkSecret` on any other `fluidui.Property` that
holds a secret. An action given a secret through `fluidui.With` has its error redacted too.
Any other action's error is recorded as written, so keep secrets out of it.

## Actions

Actions run one at a time, in the order they were raised, on a queue the window owns, so
a slow one never freezes the window. An action that fails shows a toast and reaches
`view.OnError`. One that is stuck holds the queue, not the window: later actions
wait behind it, and after ten seconds the user is told it is still running. Go cannot
stop it, so a method that may block should use a timeout. A method reads properties when
it runs. To use what was on screen when the user pressed the button, register it as
`b.ActionWith("note.save", fluidui.With(&note.Title, note.Save))`.

## View files

A view holds one or more windows, each with a tree of nodes:

```json
{
  "id": "save",
  "type": "button",
  "props": { "label": "Save" },
  "style": { "margin-top": "8px" },
  "events": { "click": "preferences.save" },
  "bindings": { "enabled": { "source": "preferences.dirty", "mode": "oneWay" } }
}
```

- `id` is unique in the window and stays the same across edits.
- `bindings` connects a property to Go state. `mode` is `oneWay`, or `twoWay` for
  input controls.
- `events` connects an event to a Go action.
- `load` on the view's `page` is the startup hook: `"events": { "load": "notes.load" }`
  runs `func (n *Notes) Load() error` once, off the UI thread, when the view first opens
  in a running application. Read saved data there and `Set` properties, and the view
  follows. It needs no change to `main.go`. A save that reloads the view does not run it
  again, and nor does a window closed and opened again, because the state is still there.
  A process restart does, including the one `wails3 dev` does after a Go change, which
  keeps the window's place and the size the person gave it, and takes focus only if it
  had it. A `width` or `height` you change in the view is applied, as saved state only
  keeps what the person moved. An error goes to `view.OnError`. No action runs in Constructor, so the canvas and Preview
  show the page's own text; `wails3 edit shot` runs a stand-in that does nothing. In
  Constructor, right-click the page and choose On load.
- A name follows the Go beside the view: `preferences.name` means the `Name` field of
  type `Preferences`, and `preferences.save` means its `Save` method.
- A `list` of anything a person can edit, save or delete is rows of a struct. See Lists.
- Prefer the theme's colours to literal ones, in any colour, so a view follows light and
  dark, a skin and a theme at once. `var(--w-bg)`, `var(--w-surface)` and
  `var(--w-surface-2)` are backgrounds: the page, a card, and a quieter panel.
  `var(--w-text)` and `var(--w-muted)` are text, and `var(--w-muted-foreground)` is the
  same muted text. `var(--w-accent)`, `var(--w-border)` and `var(--w-danger)` are the
  brand, border and danger colours. `var(--w-muted)` is not a background: for a muted one
  use `var(--w-surface-2)`, which `wails3 edit check` suggests. `colorTokens` in
  `wails3 edit list --json` lists them with what each is for.

## Forms

A form needs one action. Put the fields and buttons in a `form` and connect its
`submit` event:

```json
{
  "id": "note",
  "type": "form",
  "props": { "reset": true },
  "events": { "submit": "notes.save" },
  "children": [
    { "id": "title", "type": "input", "props": { "label": "Title", "required": true },
      "bindings": {
        "value": { "source": "notes.title", "mode": "twoWay" },
        "error": { "source": "notes.titleError", "mode": "oneWay" } } },
    { "id": "save", "type": "button", "props": { "label": "Save" } }
  ]
}
```

- `submit` fires on Enter in a single-line field, not in a `textarea`, and from the
  form's submit button: any with `buttonType: submit`, otherwise its last primary
  button. Cancel with `variant: outline` beside Save needs nothing more.
- Rules run when a field is left and on submit: `required`, `requiredMessage`,
  `pattern` (the whole value), `minlength`, `maxlength`, `min`, `max`, `step` and
  `inputType` (`email`, `url`, `number`), and `required`, `min` and `max` on a `date`.
  A failing field shows why, submit does not fire, and focus moves to the first one.
- While the action runs the submit button is disabled, so it cannot save twice.
- Set the property bound to `error` from the action to show a message on that field.
  It counts as a failed submit, and an empty string clears it.
- `reset` clears the form after a submit that succeeds.
- A form whose `submit` is a data-source's `save`, in a `dialog` or `sheet`, closes it once
  the save stores the record; a refused save keeps it open. `"closeDialogOnSubmit": false`
  keeps it open for the next record. Constructor's Preview leaves it open for now.

## Lists

A list of records binds `rows` to a `fluidui.Property[[]Note]`, and its one child is the row:

```json
{
  "id": "notes",
  "type": "list",
  "props": { "rowKey": "id" },
  "bindings": {
    "rows": { "source": "home.notes", "mode": "oneWay" },
    "selected": { "source": "home.selected", "mode": "twoWay" }
  },
  "events": { "click": "home.opened" },
  "children": [
    { "id": "row", "type": "row", "children": [
      { "id": "title", "type": "text", "props": { "text": "{row.title}" } } ] }
  ]
}
```

- Run `wails3 edit add property home.Notes '[]Note'` and `wails3 edit add property
  home.Selected Note`. The first writes `type Note struct` if there is none. Add fields
  to it by hand, or with `wails3 edit code set-file`.
- `rowKey` names the field that identifies a row, and `selected` needs it. Use an ID, never
  a title: keys must be unique, not empty, and must not change as a record is edited. It is
  what follows a row, so it is what makes it safe to save or delete the chosen one.
- `selected` holds a copy of the whole row, and setting it chooses the row with that key.
  A value whose key no row has chooses nothing, which is how to start a new record.
- `sampleRows` is what Constructor's canvas shows in place of bound rows, which only a
  running application has: a list of objects named by the fields the row uses, such as
  `[{ "title": "Groceries", "when": "7 Nov" }]`. Without it the canvas shows `Title 1`.
- `{row.title}` in the row's text is the field `Title`, and `{row.id}` is `ID`. The first
  letters are lower-cased, as `URLPath` is `urlPath`. A row is built from its value, so
  nodes in it have no `bindings`, and `wails3 edit check` names a field the struct lacks.
- A `string`, `bool`, `float64` or `[]string` field of `selected` is a property of its own,
  as `home.selected.title`, and a two-way binding on it edits the copy.
- An action `func(row Note) error` is given the row, from the list's `click` or from a
  control in the row. On any other node, say where its value comes from, with
  `"with": { "click": "home.selected" }`, or use a `func() error` that reads `Selected`.
- In a page that scrolls, which is every page unless `scroll` is off, the list is as tall
  as its rows, up to the window. Elsewhere it fills its parent. `style.height` sets one.

`wails3 edit shot` shows three stand-in rows, such as `title 1`. `wails3 shot` shows what
`Load` put there.

## Tables, totals and charts on a data-source

A `table`, `stat`, `chart`, or a `list` with no row of its own, binds `rows` to a
data-source's rows, `"bindings": { "rows": { "source": "expenses.rows", "mode": "oneWay" } }`.
The canvas and Preview show the samples, and the application its records.

- A table's `columns` name fields or computed values, by name or label; one that names
  neither is a Problem with a fix. `columnFormats`, `highlight`, `where`, `sortBy`,
  `filterBy` and `searchBox` say how it shows and narrows its rows, and `rowEdit`,
  `rowDelete`, `rowToggle` and `rowActions` with `rowActionsSet` and `rowActionsShowWhen`
  give each row its buttons. A row button writes through the data-source, so the rules run.
- `"rowActions": ["next = @next"], "rowActionsSet": { "next": { "status": "@next" } }` moves a
  row to the next of the field's choices before its outcomes, names it on each row
  ("Approved →"), and hides at the last stage. A `where` reads `now`, this moment, and
  `now.weekStart` and `now.weekEnd`, `now.monthStart` and `now.monthEnd`, `now.quarterStart` and `now.quarterEnd`,
  and `now.yearStart` and `now.yearEnd`, and so do a data file's computed values, checks and
  rules; a week starts on a Monday in both. An unwritten yes or no is No.
- A stat takes `aggregate` (`count`, `sum`, `avg`, `min`, `max`), `column` or `expression`,
  `where`, the filter props and `format`; it must not also bind `value`. A chart takes `x`,
  `bucket` (`day`, `week`, `month`, `quarter`), `series` of `{ "label", "aggregate",
  "column", "expression", "where" }`, `sort`, `limit` and `showTable`. A bound list takes
  `itemColumn`. `wails3 edit list --json` lists each component's props.
- `groupBy` on a table or list shows its rows under a heading for each value of a field, with
  how many it holds; `groupTotal` adds a number field's total, and a date field groups by
  `groupByPeriod` (`day`, `week`, `month`, `quarter`). `rowActionIcons` gives a row button an
  icon before its label, by its ID: `{ "next": "arrow-right" }`. A stat's `aggregate` may be
  `streak`, the days in a row with a record, over a column of dates.
- A data-source with `"follows": "orders"`, another data-source of its window, holds only
  the records whose reference points at the record chosen there, the chosen order's lines;
  `followsBy` names the field when two reference it. A table bound to rows, grouped or not,
  chooses that record by binding `selected` to `orders.current`, two-way, with a `rowKey`. Until one is
  chosen, `<source>.waiting` reads "Choose an order", and the following source's tables,
  stats and charts say so in place of their empty text.
- A grouped, sorted or filtered table, a stat and a chart follow what their rows read
  through references: a total, a lookup, and the group a row falls in redraw when those
  records change. A group's heading cannot be chosen, and the keyboard passes over it.
- Money shows as money, in the field's currency and the object's locale, unless
  `columnFormats` or `format` says otherwise.

## Layout details

- A `grid` takes `columnWidths`, `"2:3"`, `"2fr 3fr"` or a list of numbers, one share for
  each column; widths that do not read leave equal columns, with an issue.
- `"side": "right"` puts a `sidebar` at the end of its row, wherever it is placed.
- A `page` with `maxWidth` holds its content in a centred column no wider than that.
- A `search` takes `label` and `helpText`, as an `input` does, and the check asks for a
  label when it has none.
- An icon name Lucide retired, such as `plus-circle`, still draws as the icon it became, and
  the check offers the `use-icon` fix to give the new name everywhere at once.

## A look that follows a row or Go

A row chooses how it looks with the same `{row.name}`, in a property of choices such as
`variant`, in a number, colour or icon, and in any `style` value:

```json
{ "id": "state", "type": "badge",
  "props": { "text": "{row.status}", "variant": "{row.tone}" },
  "style": { "background": "{row.colour}", "width": "{row.width}" } }
```

- Give the row a field whose value is what the property takes: a badge's `tone` is
  `neutral`, `accent`, `success`, `warning`, `danger`, `outline` and the like, so `Tone`
  is set in Go from the status, beside it. `wails3 edit list` shows each property's choices.
- A row's value is checked as the file's own would be, by the style parser for a style. One
  the component cannot take, such as `"loud"` for a variant or `"8 miles"` for a width, is
  left out, so it shows its default, and it is reported once to `view.OnError`, not on
  every frame. An empty value is no value: the default shows.
- A row whose data changes takes its new look in place, as its text does. Set the rows
  again with the changed record, keyed by `rowKey`, and nothing is rebuilt.
- A colour from a row or a binding can be a theme colour, such as `Ink: "var(--w-accent)"`
  for `"color": "{row.ink}"`. It follows a switch of light and dark, skin or theme at
  once, as the file's own does, without the row or the binding changing.
- Outside a row, bind the same things to a string property: `variant` on a badge,
  button, iconbutton, alert, toggle, toggle-group or dropdown, and
  `style.color`, `style.background`, `style.border-color`, `style.width`, `style.height`
  and `style.opacity`. They are one-way, and an empty value shows what the file says:
  `"bindings": { "style.background": { "source": "board.colour", "mode": "oneWay" } }`.
- `sampleRows` give the canvas real values. Put the field in them, as
  `{ "status": "New", "tone": "accent" }`. `wails3 edit check` warns when no sample row has a
  field the row names, or one has a value it cannot take, and does not reject the field.
- In Constructor, a control in a row has How it looks · from a row field in its Row field
  section, and outside a row How it looks · bind to Go. The Connections graph shows each
  field a row reads, as the rows and the field.
- `wails3 edit eject` writes a row's badge as `viewBadge(id, text, fmt.Sprint(row.Tone))`
  and a button's as `.Variant(viewVariant(...))`, which it adds beside the view. A row's
  style value, and a bound look, is a TODO. Set it in Go with `.Background` or `.Width`. A row's widgets in `inspect` are `design:<list>::rows:row:<slot>:design:<id>`. The slot is
a reused place on screen, not the row's position, so find a row by its `text`.

## Showing, enabling and remembering without Go

Any component but a window's root can show, or be usable, only while a condition holds,
worked out again as rows and values change, with no Go:

```json
{ "id": "empty", "type": "text", "props": { "text": "Nothing to do",
  "visibleWhen": { "source": "tasks", "count": "== 0" } } }
{ "id": "send", "type": "button", "props": { "label": "Send",
  "enabledWhen": { "node": "agree", "checked": true } } }
```

- `visibleWhen` and `enabledWhen` name one thing: `source`, a data-source, with `count` and
  optionally `filterBy`, `filterOp`, `filterValue` or `where`; `node`, another component in
  the window, with `value` (such as `"!= ''"`) or `checked`; or `window`, a view as `open:`
  names it, with `open`. `wails3 edit list` gives each component both, with what they take.
- `wails3 edit check` refuses one that does not read, and reports one that names a
  component, data-source, field or view there is none of, with a fix to the name it most
  likely meant that `wails_view_apply_fix` applies. Constructor's canvas dims what a
  condition hides, and its Inspector picks both from what the window has.
- `"remember": true` on a slider, switch, checkbox, input, textarea, select, radio-group or
  toggle-group keeps its value between launches, beside the application's data. A password
  field never does. Preview keeps it until Constructor closes, or until Forget remembered
  values.

## Pictures and figures that change

An `image` or `avatar` shows the picture its `src` names, and a `stat` shows a `value` and a
`delta`. All three bind one way to a string, so a picture or a figure that changes needs no
`go-element`:

```json
{ "id": "photo", "type": "image", "props": { "src": "assets/first.jpg", "alt": "Photo" },
  "style": { "width": "100%", "height": "200px" },
  "bindings": { "src": { "source": "gallery.current.file", "mode": "oneWay" } } }
{ "id": "revenue", "type": "stat", "props": { "label": "Revenue", "value": "£0" },
  "bindings": { "value": { "source": "sales.revenue", "mode": "oneWay" },
                "delta": { "source": "sales.change", "mode": "oneWay" } } }
```

- In a row of a list, use the row's field: `"src": "{row.picture}"`. Constructor's Row field
  offers it. Give the list `sampleRows` with real files, and the canvas shows them.
- A bound or row picture is a path like a picture in the file: a file under `views/`, such
  as `assets/<file>`, or a `data:image/...;base64,` URL. Nothing is downloaded, and a path
  outside the files the application embeds, an `http` URL or another scheme does not load.
- It loads off the UI thread, once for each path, so a long list of rows with pictures
  stays smooth. The picture shown stays until the next has loaded, so a change never
  flickers. A bound or row image is 160 high unless its `style` gives a `height`. Give it
  both a `width` and a `height`, and a new picture moves nothing.
- A picture that is missing or cannot be read shows the image placeholder, and is reported
  once to `view.OnError`, not on every frame. An empty value shows the file's own `src`, as
  an empty bound text shows the file's text, and a stat's `value` and `delta` do the same.
- A bound `delta` keeps its line while it is empty, so the stat does not grow when it fills.
- `wails3 edit shot` draws the file's own picture for a bound `src`, and a placeholder for
  a row's stand-in. `wails3 shot` waits for pictures to load before it draws.
- In Go, the same is `fluidui.NewImage(fluidui.ImageProps{Source: path})`, and `.BindImage(ref)`
  binds it. A Go UI loads from the working directory unless given a loader with
  `UI.SetImageLoader`, which is what `wails3 edit eject` notes.

## Lists of text

`items` and `value` are for a list that is only text, with `selectable` on, a
`fluidui.Property[[]string]` and a `fluidui.Property[string]`. A row of text is known only by what it
says, so two rows that say the same thing are one choice: `value` holds the text, nothing
can tell which was pressed, and both are marked. Do not find a record from `value`. `wails3
edit check` warns about matching sample rows, and a development run logs a warning when the
rows come from Go. Setting `value` moves the mark, and an empty string chooses nothing.

## Go and views together

A `go-element` node shows what a method of the view's type builds. The method's name is the
slot, and sync connects it:

```go
func (h *Home) Stamp() fluidui.Element { return fluidui.Button("Drawn by Go") }
```

```json
{ "id": "stamp", "type": "go-element", "props": { "slot": "home.stamp" } }
```

For a function that is not on the type, call `bindings.Slot("home.stamp", build)` before
`LoadView`. Constructor's canvas and `wails3 edit shot` show a stand-in, because they do not
run Go.

An Element may only be changed on the UI thread, and an action is not on it. To change one
from an action, keep `page.Post` on your type in `main.go` and call it there, as in
`h.Post(func() { _ = h.grid.SetItems(items) })`. Properties need none of this. `Set` works
from any goroutine.

`page.Element("home")` puts a loaded view in a tree built in Go, as in
`fluidui.FlexRow(side, page.Element("home"))`. Its bindings and actions work as in a
window, its node IDs share that window with the Go around it, and it can be used once.

`wails3 edit eject --view home.view.json` writes `views/home_view.go`, with `func
HomeView(home *Home) fluidui.Element`. It goes one way. The file is the person's, with no
generated header, and nothing reads it back. It prints what did not carry over, each also a
`TODO` in the code. Show the result with `Content: window.Content(...)` in
`app.Window.NewFluidUIWindow`, and delete the view.

## Motion

Any node can have a `motion` key. It is what Go's `MotionSpec`, component transitions and
morph states are, on the same widgets, so it works in every skin. `wails3 edit list` prints
what it takes under `motion`, and `wails3 edit check` validates it.

```json
{
  "id": "card", "type": "card",
  "motion": {
    "enter": { "preset": "fadeInUp", "duration": 0.3, "delay": 0 },
    "exit": { "preset": "fadeOutDown", "duration": 0.2 },
    "hover": { "scale": 1.03 },
    "tap": { "scale": 0.97 }
  },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

`enter` and `exit` each name one of 97 animations in `preset`, with `duration` and `delay` in
seconds. Leave a time out and the node's `transition` gives it, or the preset's own. In place
of a preset they can hold properties to start from or end at, such as
`"enter": { "opacity": 0, "y": 24 }`, but not both. `exit` plays as a `visible` binding hides
the node, and showing it plays the entrance. A file with `preset` and `exitPreset` beside
`enter` and `exit` is the older way of saying the same thing: it still works, and the next
edit in Constructor moves it. `hover`, `tap` and `focus` apply while they are true.
Properties are `opacity`, `x`, `y`, `xPercent`, `yPercent`, `scale`, `scaleX`, `scaleY`,
`rotate`, `blur`, `brightness`, `saturation`, `contrast`, `grayscale` and `sepia`. In
`transition`, `duration` and `delay` time whatever does not say, `ease` is a name such as
`backOut`, and `spring` replaces `duration` and `ease`: `gentle`, `wobbly`, `stiff`, `snappy`.

`"effect": "iris"` plays on the node's pixels as a `visible` binding changes, and it keeps its
place in the layout. The others are `fade`, `slide`, `scale`, `blur`, `wipe`, `dissolve`,
`pixelate` and `ripple`. A custom shader is Go only.

States are named looks. A `state` binding chooses one, and the change is a morph:

```json
{
  "id": "panel", "type": "card",
  "style": { "width": "220px", "background": "#3b4cca" },
  "motion": {
    "state": "small",
    "states": {
      "small": {},
      "large": {
        "style": { "width": "460px", "background": "#d64678" },
        "parts": { "panel-text": { "style": { "opacity": "0.6" } } }
      }
    },
    "transition": { "duration": 0.5, "ease": "easeInOut" }
  },
  "bindings": { "state": { "source": "home.look", "mode": "oneWay" } }
}
```

A state's `style` is what differs from the node's own, and `parts` is the same for nodes inside
it. An effect or a state takes `linear`, `easeOut`, `easeInOut` or a spring.

### Screens

A `pages` node shows one of its children at a time. Bind its `value` to the property a
`navigation-menu` or `toggle-group` sets, and name each page with `name`, or use its ID as
the value. `motion.scene` moves between them, and the nodes that match on two pages fly from
one to the other:

```json
{
  "id": "pages_1", "type": "pages",
  "bindings": { "value": { "source": "home.page", "mode": "oneWay" } },
  "motion": { "scene": { "effect": "slide", "angle": 90, "transition": { "duration": 0.5 } } },
  "children": [
    { "id": "column_1", "type": "column", "name": "Home", "children": [] },
    { "id": "column_2", "type": "column", "name": "Projects", "children": [] }
  ]
}
```

Pairs are suggested from the file: the same `motion.sceneKey`, then the same project component,
then each page's first heading, card, image, stat and so on, by place. Write `links` only to
change that: `{"from": "card_1", "to": "card_2", "off": true}` leaves a pair out, a link
between two other nodes adds one, and a link can say `fit`, `fade`, `delay` and
`transition`. `parts` gives a node its own entrance: `{"id": "text_3", "effect": "slide",
"delay": 0.15}`. The property behind `value` needs a field in the view's Go type, such as
`Page fluidui.Property[string]`.

Motion changes what is painted, so `wails3 edit shot` shows where it ends, and Constructor's
canvas shows a node at rest until someone presses Play in its Motion section. To watch it in
the application, use `start_video`, `input` and `stop_video` on the
running application. Reduced motion goes straight to where each animation ends, with nothing
for you to do. Text motion, particles, glass and shaders are Go only: put them in a `go-element`.

## Component files

A component is built from other components. `views/components/stat-tile.component.json`
becomes the type `stat-tile`:

```json
{
  "version": 1,
  "description": "A number with a caption",
  "category": "display",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value" }
  ],
  "events": ["press"],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}" } },
      { "id": "open", "type": "button", "props": { "label": "Open" }, "events": { "click": "{press}" } },
      { "type": "slot" }
    ]
  }
}
```

- `{name}` reads a property. A view can set it in `props` or bind it, and a binding
  reaches every inner property that is exactly `{name}`.
- `{press}` raises the component's own event. It fires even with no Go connected, and
  `wails3 dev` prints `component event` when it does, so you can test it by pressing
  the control. A view connects it to Go with `"events": { "press": "stats.open" }`.
- Bindings can name only properties the application already has. New state needs Go.
- `slot` is where the children given to the component go.
- `category` is the Library section it is listed in: `project`, which is the default,
  `layout`, `text`, `inputs` or `display`.
- Components work in every theme, because they only contain standard controls.

### Building a component in Constructor

A file can be written directly with `wails_view_write`. When a person is at Constructor,
build it there instead, so that they can watch and undo it. **New component** in the
Library and **Ask an agent...** in the Component Editor show the server's real address,
which is `http://127.0.0.1:8766/mcp` unless that port is taken. It listens on this computer
only, from when they ask until they close the component, and it needs the token Constructor
shows them. Ask them to run the command it gives, which for Claude Code has this shape:

```
claude mcp add --transport http constructor http://127.0.0.1:8766/mcp --header "Authorization: Bearer <token>"
```

This server offers these tools, and no others. Each change is one step of Undo for the
person, and nothing reaches the project until `component_save`:

| Tool | Does |
| --- | --- |
| `component_catalog` | Lists what a component can be built from. With `type`, that one's properties, options and events |
| `component_get` | Reads the open component: its name, file, whether it is saved, details, `props`, `events`, `root`, `ok` and `problems` |
| `component_create` | Starts a new one from `name`, with `label`, `description`, `category`, and `clone` to start from a type |
| `component_open` | Opens one of the project's components by `name` |
| `component_set_tree` | Replaces the whole tree with `root`. A node with no `id` gets one |
| `component_set_node` | Changes the node `id`: `props` and `style` set what they name and null removes it, and `children` replaces its children |
| `component_set_props` | Replaces whichever of `label`, `description`, `category`, `props` and `events` it is given |
| `component_expose` | Lets each use set `property` of the node `node`, as `name`, keeping its value as the default. With `event` instead, that event raises a component event called `name` |
| `component_preview` | Returns a PNG of the canvas and of every state, light and dark. It needs the Component stage on screen |
| `component_save` | Writes `views/components/<name>.component.json`, refusing what would not load. A running application has it with no rebuild |
| `component_delete` | Deletes `name`. It is refused while anything uses it, and says what does, unless `inline_uses` is true |

A tool that changes the component returns the same as `component_get`. As with
`wails_view_write`, a state that does not validate yet is not refused: read `ok` and
`problems`. Only `component_save` refuses it.

Cloning a project's component copies its data under the new name, so the copy is independent,
though the components it is built from stay shared. A built-in widget is Go and has no data
to copy, so its clone is a new component holding that widget with its default properties,
with its text exposed and, in a container, a slot. It looks the same and is that widget
underneath, so a later change to the widget reaches it.

Deleting a component that is in use does not break what uses it. A view naming a component
that is not there does not load. Each use becomes a plain copy of its controls, connected as
it was, in every view and component, and then the file goes. Undo in Design puts all of that
back until Constructor closes. After that, use version control.

## Choosing a look

A view's `theme` object picks the family and appearance, and can change two things on
top of it without a theme file:

```json
"theme": { "family": "australis", "mode": "system", "primary": "#2563eb", "radius": 14 }
```

- `mode` is `system`, which follows the desktop as it changes, or `light` or `dark`, which
  stay that way. Leaving it out means `system`. On macOS the title bar matches either way.
- `primary` is the brand colour, used for filled buttons, selection and focus rings, in
  both light and dark. Text on it turns black or white to stay readable.
- `radius` is the base corner radius in pixels. A button's corner is 0.8 of it, and a
  card's 1.4. Popup menus keep the family's own corners.
- `accent`, the hover and subtle-background colour, is a separate token. Set it in a theme
  file, like every other colour. An older view's `theme.accent` is read as `primary`.

The Project tab in Constructor edits all four. With a theme file chosen as the look, it
edits that file's `primary`, `background` and `radius` instead, and the canvas follows.

## Theme files

A theme changes a built-in look. `views/themes/brand.theme.json` is chosen with
`"theme": { "family": "brand" }` in a view:

```json
{
  "extends": "australis",
  "tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "12px" },
  "light": { "background": "#fafaf9" },
  "dark": { "primary": "#a78bfa" },
  "metrics": { "buttonHeight": 40 },
  "motion": { "control": "120ms" }
}
```

- `extends` is `borealis` or `australis`, and sets how controls are drawn.
- `tokens` apply to both appearances, and `light` and `dark` override them.
- `{primary}` is an alias to another token.
- A value can also use the Design Tokens form, `{ "$value": "#6d28d9" }`.

## Converting a shadcn/ui frontend

Do the mechanical parts with tools, then translate what remains:

1. `wails3 edit import theme <stylesheet> <name>` converts the `:root` and `.dark`
   variables, and lists anything it skipped. Set `"family": "<name>"` in the views.
2. `wails3 edit import shadcn <directory>` prints a JSON work list. Read `components`
   and `elements` for what each source item becomes, and `classes` for how each
   Tailwind class translates. An empty `use` needs judgement. Variants such as `hover:`
   and `md:` are usually dropped, because the skin styles states and a window is not a
   responsive page.
3. Convert one screen at a time. Each `.tsx` page becomes a view, and each repeated piece
   listed in `local` becomes a component file.
4. Move logic to Go using `logic`: `useState` becomes a `fluidui.Property`, a handler becomes
   a `func() error` method, and `fetch` becomes Go networking. Bind them in the view.
5. Say what you could not convert. Everything in `missing` has no equivalent yet, so
   tell the user rather than substituting something else.
6. Compare `wails3 edit shot` with a browser screenshot of the original, screen by
   screen, and run `wails3 edit check --json` after each one.
