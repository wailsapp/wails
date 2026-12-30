---
title: "A notes app from a data file"
description: "Build a notes application from views and a data file, with no Go of your own."
slug: "experimental/constructor/notes-app"
sourcePath: "experimental/constructor/notes-app.md"
---

Everything so far began with Go. This one does not. Four commands make a notes app that
stores what you write:

@image{light="/assets/constructor/notes-design-light.webp" dark="/assets/constructor/notes-design-dark.webp" alt="The Notes example in Constructor: the list, the editor and the status bar on the canvas, each wired to its property or action" expand}

```sh
wails3 init -n notes -t views-blank
cd notes
wails3 edit data new note --fields 'title!,body:text,done:bool'
wails3 edit data scaffold note --view home --replace
wails3 dev
```

## What you get

You get a list of notes beside a form, with New, Save and Delete. Notes go in `data.db` in
the application's folder under `os.UserConfigDir()`, and are there when it next starts.
The first object runs `go mod tidy`, because it is what brings the database into the
project. A project with no data file has no SQLite in it.

## Make the data object

`wails3 edit data new` wrote `views/data/note.data.json`, which is the source of truth for a note.
It is plain JSON, one object in a file, always in the same order:

```json
{
  "version": 1,
  "name": "Note",
  "table": "note",
  "fields": [
    { "id": "id", "name": "ID", "type": "string", "key": true },
    { "id": "title", "name": "Title", "type": "string", "required": true },
    { "id": "body", "name": "Body", "type": "text" },
    { "id": "done", "name": "Done", "type": "bool" }
  ]
}
```

## Generate the Go struct

From that, `wails3 edit sync` writes `views/note_gen.go`, a struct like one you would
write, and that struct is what ships:

```go
type Note struct {
	ID    string `data:"id,key"`
	Title string `data:"title"`
	Body  string `data:"body"`
	Done  bool   `data:"done"`
}
```

## Scaffold the view

`wails3 edit data scaffold` wrote an ordinary view, so change it as you would any other. A
`data-source` node, like Delphi's `TDataSource`, is what connects it. It draws nothing:

```json
{ "id": "data", "type": "data-source", "props": { "object": "note", "name": "notes" } }
```

### Names the data source gives

A list and a form bind what it gives, with the names a model of your own would have:

| Name | What it is |
| --- | --- |
| `notes.rows` | A list's `rows` |
| `notes.current` | A list's `selected`, and the note a form edits |
| `notes.current.title` | One of its fields |
| `notes.new` | Starts a new note |
| `notes.save` | Saves `notes.current`. Give it to a form's `submit` or a button's `click` |
| `notes.delete` | Deletes `notes.current` |
| `notes.remove` | Deletes the row it is used in |

Add `"order": "-title"` to sort, with commas between fields, and `"limit": 50` for the
first fifty. Two views with the same node share the rows.

## Change the object while it runs

Change the object while the application runs:

```sh
wails3 edit data add-field note mood
wails3 edit data scaffold note --view home --replace
```

The field appears in the running window in under a second, with nothing compiled, and
`wails3 dev` rebuilds behind it. Until that finishes, the window runs on a type made from
the file and the log says so. Each command prints whether a running application can show
the change, and why, as `rebuild` and `why`. The first object says it needs a build,
because there was no database in the application yet.

### Rename a field

To rename a field:

```sh
wails3 edit data rename-field note title heading
```

The ID stays, so the column and its values stay, and the data file remembers the old name.
The views that use it change to match, but only where they name the field: a control's
label, such as **Title** above the input, is text you can change to suit. A view with lists of something else as well as
notes is left for you, because `{row.title}` does not say which list it means, and the
command says so.

`wails3 edit sync` reads your Go for the field names in `data.Where`, `data.OrderBy`,
`data.Condition` and `data.Query`, and an old name stops the build with what it is called
now. It can only be sure of a query it can tie to a store: one made somewhere else is
reported only if no struct has that name.

### Remove a field

`wails3 edit data remove-field` refuses a field a view uses or that records hold a value
in. With `--force`, the field leaves the struct, and its column and values stay in the
database. `add-field` with the same name and type brings it back, values and all.

## Add a hook

For what no-code cannot do, add a hook. It is a method on the generated struct, in a file
of your own beside it:

```sh
wails3 edit data hook note BeforeSave
```

```go
func (n *Note) BeforeSave() error {
	n.Mood = "checked by a hook"
	return nil
}
```

A hook is Go, so this one does need a build. `BeforeSave` can change the note or return an
error to stop the save, and `BeforeDelete` is its counterpart for deleting. A type made from a file has no
methods, so while the file is ahead of the build a hook does not run, and the log and the
command both say so.

## Leave no-code

To leave no-code altogether, write a model with the same names. A type `Notes` beside
`note_gen.go` with `Rows` and `Current` properties and `New`, `Save`, `Delete` and `Remove`
takes the data-source over, and the view does not change. One action in Go replaces just
that action. `datasource.New` and `datasource.Bind` in `pkg/fluidui/view/datasource` give you a
`data-source` in plain Go, and `fluidui.List` and `fluidui.FormOf` take its parts as they are.

## When a build does not match its files

A `production` build with no `note_gen.go` for a data file does not compile, because
nothing defines what the views use. One whose `note_gen.go` is older than the data file
refuses to start and says why. `wails3 build` generates them first, so you only see this
from a bare `go build` that did not.
Sync refuses two objects with one name, two fields with one ID, a struct you also wrote
by hand, and a field that left a data file without `remove-field`.

The same app written in Go is [Write a notes app](/experimental/fluidui/notes-app/), in one
file, and [Notes in Go with FluidUI](/tutorials/05-notes-fluidui/), step by step.

Next: [Components and themes](/experimental/constructor/components-themes/).
