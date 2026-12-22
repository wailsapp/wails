---
title: "Write a notes app"
description: "A notes app in one Go file: properties, actions and lists, then records in a database."
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

This is a whole application in one file: a list of notes, a form to edit one, and JSON
on disk. Replace everything in `main.go` with it, and save.

A slower, step-by-step version builds it one piece at a time and stores it in a database.
To follow it, read [Notes in Go with FluidUI](/tutorials/05-notes-fluidui/). To make a
notes app without writing Go, see [A notes app from a data file](/experimental/constructor/notes-app/).

## The whole application

<!-- compile: notes -->
```go
// Command notes is a notes application in one file: a list of structs, a form on a
// struct, and JSON kept under the user's config directory.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func noteID(n Note) string { return n.ID }

// The IDs of what a test presses, types into and reads. Nothing else needs one: a
// window names the rest by their place.
const (
	newButton    = "new"
	noteList     = "notes"
	noteCount    = "count"
	hint         = "nothing"
	noteForm     = "note"
	titleField   = "title"
	titleInput   = "title-input"
	bodyInput    = "body-input"
	saveButton   = "save"
	deleteButton = "delete"
)

func load(file string) ([]Note, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var notes []Note
	return notes, json.Unmarshal(data, &notes)
}

// store replaces the file in one step, so a failed write loses nothing.
func store(file string, notes []Note) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(notes, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(file+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}

// notes is the window. It reads the notes first, so a file it cannot read stops here.
func notes() fluidui.Element {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	file := filepath.Join(dir, "wails-notes", "notes.json")
	stored, err := load(file)
	if err != nil {
		log.Fatal(err)
	}
	rows := fluidui.NewProperty(stored)
	current := fluidui.NewProperty(Note{})
	fluidui.Keep(rows, func(all []Note) error { return store(file, all) })

	save := func(n Note) error {
		all := rows.Get()
		if i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID }); i >= 0 {
			all[i] = n
		} else {
			all = append(all, n)
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(rows.Get(), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}
	row := func(n Note) fluidui.Element {
		return fluidui.FlexColumn(fluidui.Text(n.Title).Weight(600), fluidui.Text(n.Body).FontSize(12)).Gap(2)
	}
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").ID(newButton).OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, row).ID(noteList).Key(noteID).Select(current).Grow(1),
			fluidui.Text("").ID(noteCount).BindText(count).FontSize(12),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").ID(hint).BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().ID(titleInput).BindValue(title)).ID(titleField).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().ID(bodyInput).BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save").ID(saveButton),
				fluidui.Button("Delete").ID(deleteButton).Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).ID(noteForm).BindVisible(editing).Grow(1).Padding(24),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/notes-light.webp" dark="/assets/fluidui/notes-dark.webp" alt="The notes app with three notes: Groceries chosen in the list, and its title and note open to edit with Save and Delete" expand}

## How the notes app works

### One type for everything

`Note` does four jobs: it is a row of the list, the value of the form, the argument of
the save, and what goes on disk. Nothing copies fields from one shape to another.

### Window and state

`notes` is the window, and `window.Content` takes it because a function that returns an
`Element` is all a window needs. `rows` holds every note. `current` holds the one being
edited, which is a draft. A change to it reaches `rows` when `save` runs.

### The list

`fluidui.List` shows `rows`, one `Element` per row, and only the rows in view exist, so ten
thousand notes cost what a screenful does. `Key` says what identifies a row. `Select`
copies the chosen row into `current`, so pressing a row fills the form. A value whose key
no row has chooses nothing, which is how **New note** starts a note that is not in the
list yet, and deleting a row empties `current`.

### IDs

Only what a test presses, types into or reads has an ID, and the IDs are constants, so a
typo fails to compile. Nothing else needs one: a window names the rest by their place,
and the rows of a list by their place in the row.

### Fields and derived values

`fluidui.FieldOf` presents one field of `current` as something a control can bind, so typing
in **Title** changes `Title` and leaves `Body` alone. `fluidui.Computed` derives a value, and
it stays up to date: here the note count, and which of the form and the hint to show.

### The form and its actions

`fluidui.FormOf` is a form on `current`. `Required` is all it takes: press **Save** with an
empty title and the field says why, and takes focus. Its last button of the default
variant submits, as Enter does in a single-line field, and `save` runs with the note as
it was at that moment. Actions run one at a time, in order and off the UI thread, so
`save` and `remove` can read `rows` and set it with no lock. `DoWith` and `fluidui.With` give
**Delete** the same treatment.

### Saving to disk

`fluidui.Keep` calls `store` after each change, off the UI thread, so the interface never
waits for the disk. If changes arrive while it is saving, only the latest is written.
`store` writes a new file and renames it, so a failed write loses nothing. Keep what you
save in `os.UserConfigDir()`, not beside the application, which may be somewhere it
cannot write.

### Errors

An action or a `Keep` that returns an error shows it in a toast, so `store` only has to
say what went wrong. The default can be replaced. `UI.OnActionError` receives every failure.

## Lists of records

A list of records is a `fluidui.Property` of a slice, a function that makes a row, and `Key`.
Replace `main.go` with this and run it. It has two notes with the same title:

<!-- compile: rows -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type Note struct {
	ID, Title, Body string
}

func main() {
	notes := fluidui.NewProperty([]Note{
		{"1", "Shopping list", "Milk and eggs"},
		{"2", "Shopping list", "Flour and butter"},
	})
	current, opened := fluidui.NewProperty(Note{}), fluidui.NewProperty("Nothing opened yet")
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	records := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.List(notes, func(n Note) fluidui.Element { return fluidui.Text(n.Title) }).
				Key(func(n Note) string { return n.ID }).
				Select(current).
				OnRow(func(n Note) error {
					opened.Set("Opened note " + n.ID)
					return nil
				}).Height(fluidui.Px(120)),
			fluidui.Input().BindValue(body).Fluid(),
			fluidui.Text("").BindText(opened).Muted(),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "Records",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Records", Width: 420, Height: 300,
		Content: window.Content(records),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/rows-light.webp" dark="/assets/fluidui/rows-dark.webp" alt="Two records with the same title, the second chosen, and the field below showing its body and which note was opened" expand}

### Why rows need keys

Press the second row and **Flour and butter** appears, because `Key` says that a row is
its `ID`, whatever it shows. That is what makes it safe to save or delete the chosen row.
Keys must be unique, must not be empty, and must not change as a record is edited, so use
an ID and never a title. `Select` needs `Key`, and refuses to start without it.

### Selecting and opening rows

`Select` keeps a copy of the whole row in `current`, which is what a form edits. `OnRow`
runs on the action queue with the row that was chosen, so it can be slow, and it is given
the row as it was at that moment.

### List height

A list fills its parent unless you give it a height. Inside something that scrolls there
is no height to fill, so it is as tall as its rows, up to the height of the window, and
scrolls the rest itself.

## Scroll back to the top

A scroll area keeps its offset when its content changes, so a page that shows another item
starts wherever the last one was left. Call `UI.ScrollTo` when the user navigates, with
`0, 0` for the top. `ui` is the window's `*fluidui.UI`, the `UI` field of its `window.View`:

```go
const pageArea = "page" // the ID given to the page's fluidui.ScrollArea

nav := fluidui.NewNav("notes") // the name of the page to start on, not an ID
nav.Watch(func(string) {
	ui.Post(func() { _ = ui.ScrollTo(pageArea, 0, 0) })
})
```

`ScrollToSmooth` takes the same arguments and eases there instead. Both clamp the offset to
the content, and both return an error for an ID that is not a scroll area.

## Store it in a database

### Define the table

`pkg/data` keeps structs in SQLite, in pure Go, so it adds no C library to a build. The
struct is the schema and there is no SQL, so the form, the row and the record are one value:

```go
type Note struct {
	ID    string
	Title string
	Body  string
}

db, err := data.OpenApp("notes") // data.db in the user's config folder
if err != nil {
	log.Fatal(err)
}
notes, err := data.Open[Note](db) // makes the table, or adds what is new
if err != nil {
	log.Fatal(err)
}
all, err := notes.Rows(data.OrderBy("Title")) // a live list, loaded before the window opens
if err != nil {
	log.Fatal(err)
}
```

### Bind it to the interface

`all` binds as any `Ref` does, and `notes.Put` and `notes.Delete` are the functions a form
and an action take, with nothing in between:

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, notes.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, notes.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

A write runs off the UI thread, as any action does, and the list has followed it by the
time the action ends. A failure is the action's error. Give a draft its ID when you make
it, so that saving twice updates one record.

### Dependencies and renames

Run `go mod tidy` after the first import, which adds the driver to `go.mod`. A project that
never imports `pkg/data` does not contain SQLite. To rename a field, keep its ID with a tag
holding the old name, as in ``Heading string `data:"Title"` ``, and the column and its values
stay. `go doc github.com/wailsapp/wails/v3/pkg/data` has the rest.

Next: [Windows](/experimental/fluidui/windows/).
