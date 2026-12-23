---
title: "Notes in Go with FluidUI"
description: "Write a notes application by hand in one Go file, drawn by the GPU, stored in SQLite, with no web frontend"
slug: "tutorials/05-notes-fluidui"
sourcePath: "tutorials/05-notes-fluidui.md"
---

In this tutorial, you'll write a notes application in one Go file. There is no HTML, no JavaScript and no web view: the GPU draws every widget, and your Go is the whole interface.

![The finished notes application](/assets/tutorials/notes-fluidui/finished.png)

@note{type="caution" title="Experimental"}
FluidUI is an opt-in experiment. [Turn it on](/experimental/fluidui/#turn-it-on) before you follow this tutorial.

@end

@note{type="tip"}
For a similar app in one step, which saves to a JSON file, see [Lists, forms and data](/experimental/fluidui/notes-app/). To make one without writing Go, see [A notes app from a data file](/experimental/constructor/notes-app/).

@end

## What you'll build

- A list of notes on the left and a form to edit one on the right
- New, save and delete
- Storage in SQLite, with no SQL
- A packaged application you can hand to someone
- The same application on iOS and Android

## What you'll learn

- Why one struct is enough for the row, the form and the stored record
- How properties connect state to widgets
- How actions keep slow work away from the interface
- How a Wails application is put together: `application.New`, windows from `app.Window`, and `app.Run`
- How one layout fits both a window and a phone
- How to look at your application from the terminal, the way an agent does

## Install FluidUI

You need [Go 1.26](https://go.dev/dl/) or later and Git, and then what your system needs. Install `wails3`. Making the project from a FluidUI template in the next step is what turns FluidUI on for it, as [Turn it on](/experimental/fluidui/#turn-it-on) describes:

@tabs{sync-key="platform"}
[macOS]
You also need the Xcode Command Line Tools, from `xcode-select --install`.

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Windows]
In PowerShell:

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Linux]
You also need a C compiler and the GTK 4 and WebKitGTK 6.0 development packages. On Ubuntu or Debian: `sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`.

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

@end

If `wails3` prints anything unexpected, an older `wails3` may be ahead of the new one on your `PATH`, and `which -a wails3` (`where.exe wails3` in PowerShell) shows every copy in the order they are tried.

@note{type="tip" title="In a virtual machine with no GPU"}
On Windows or Linux, run `export WAILS_FLUIDUI_SOFTWARE=1` in every terminal you use, or the application stops and tells you why. In PowerShell, that is `$env:WAILS_FLUIDUI_SOFTWARE = "1"`.

@end

## Build the app

@steps
### Create the project

Ask for the Go template by name. With no `-t`, `wails3 init` makes a web frontend.

```bash
wails3 init -n notes -t fluid-starter
cd notes
wails3 dev
```

The first time, this prepares the renderer and compiles the toolkit, so it takes a minute or two. Then a window opens and asks who you are. Type a name and press **Greet**.

![The starter application](/assets/tutorials/notes-fluidui/hello.png)

Leave `wails3 dev` running. Each time you save a `.go` file it rebuilds and restarts the application. If your code does not compile, the error appears in the terminal and the application stays open until you fix it.

Open `main.go`. That one file is the whole application.

### Show a list of notes

Replace everything in `main.go` with this, and save:

<!-- compile: list -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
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

![Three notes in a list](/assets/tutorials/notes-fluidui/list.png)

Start at `main`, because it is the same in every Wails application. `application.New` makes the application, which owns everything that is not a window's content: its name, menus, dialogs, services and events. `app.Window` is where windows come from, and `NewFluidUIWindow` asks for one, with a title and a size. `app.Run` starts the application and runs until it quits; on macOS it does not return. On macOS an application keeps running when its last window closes unless it asks not to, and the `Mac` line asks. Windows and Linux quit by themselves.

`window.Content` is what the window shows. It takes your function, which runs before the first frame and returns everything in the window.

A `fluidui.Property` is state, and it is safe to use from any goroutine. Every widget is an `Element`: a constructor, then chained modifiers. Layout is flexbox, so `FlexRow` puts its children side by side and `Grow(1)` gives the list the spare height.

`fluidui.List` draws one `Element` per note, and only the rows in view exist, so ten thousand notes cost what a screenful does. `Key` says what identifies a row. That is why two notes can share the title "Shopping" and stay two notes.

### Edit a note in a form

Replace `main.go` again. This adds `current`, the note being edited, and a form on it:

<!-- compile: form -->
```go
package main

import (
	"log"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(fluidui.Button("Save")),
		).Grow(1).Padding(24),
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

Press the second "Shopping" row. The form shows "Bread". Change it and press **Save**, and the row follows. Clear the title and press **Save**, and the field says why it can't.

![A note open in the form](/assets/tutorials/notes-fluidui/form.png)

`Select` copies the chosen row into `current`. `current` is a draft: what you type changes it, and the list is untouched until `save` runs.

`fluidui.FieldOf` presents one field of a struct as something a control can bind, so typing in **Title** changes `Title` and leaves `Body` alone. `BindValue` connects the control both ways.

`fluidui.FormOf` is a form on `current`. `Required` is all validation takes. The form's last default button submits, as Enter does in a single-line field, and `save` receives the note as it was at that moment.

### Add new and delete

Replace `main.go` once more:

<!-- compile: actions -->
```go
package main

import (
	"log"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(slices.Clone(rows.Get()), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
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

Press **New note**, fill it in and save it. Then select it and press **Delete**.

![The application with nothing selected](/assets/tutorials/notes-fluidui/actions.png)

`fluidui.Computed` derives a value and keeps it up to date. Here it decides whether you see the form or the hint. A new note gets its ID straight away but is not in the list yet, because a value whose key no row has selects nothing. Deleting the selected row empties `current`, which brings the hint back.

Actions run one at a time, in order and off the UI thread. That is why `save` and `remove` can read `rows` and set it with no lock, and why they could take as long as they like. `DoWith` and `fluidui.With` give **Delete** the note as it was when you pressed the button.

If an action returns an error, the application shows it in a toast.

### Store the notes in a database

Close the application and your notes are gone. Fix that by replacing `main.go` with this:

<!-- compile: data -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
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

`pkg/data` is a new import, so `go.mod` needs its driver. In a second terminal, in the same folder, run this once:

```bash
go mod tidy
```

`wails3 dev` sees `go.mod` change and rebuilds. In a project made with an older `wails3`, it only watches Go files, so save `main.go` again. The application starts with an empty list. Add a note, close the window and run it again, and the note is still there.

Compare this with the last step. `save` and `remove` are gone, and so is the sample data. The struct is the schema: `data.Open` makes the table, or adds what is new, and there is no SQL. `store.Rows` is a live list that binds as any property does, so the list follows every write. `store.Put` and `store.Delete` have the shape `FormOf` and `With` take, so they plug straight in.

`data.OpenApp("notes")` keeps a `data.db` in your user config folder, not beside the application, which may be somewhere it can't write. It is SQLite in pure Go, so it adds no C library to the build, and a project that never imports `pkg/data` does not contain it.

### Change how it looks

There is one set of widgets. A skin changes how they look and move, never what they do. The look belongs to the content, not the window, so it is an option of `window.Content`. Add `"github.com/wailsapp/wails/v3/pkg/fluidui/skins"` to your imports, and replace `main` with this:

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Every control follows, because a theme changes the same widgets rather than replacing them. A misspelt token is reported with the names you can use. The window follows your system's light or dark appearance.

### Open a second window

A second window is a second call. This one shows how many notes there are, from the same live list, so it follows every save. The database moves into `main` so that both windows can share it, and `OnShutdown` closes it. On macOS `app.Run` does not return when the application quits, so a `defer` in `main` may never run. Saves in progress have finished by the time `OnShutdown` runs. Replace `main.go` with this:

<!-- compile: windows -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
	)
}

func stats(rows fluidui.Ref[[]Note]) fluidui.Element {
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	return fluidui.Text("").BindText(count).FontSize(24).Weight(600).Padding(24)
}

func main() {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:       "Notes",
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: func() { db.Close() },
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(func() fluidui.Element { return notes(store, rows) }),
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Name: "stats", Title: "Stats", Width: 260, Height: 120,
		Content: window.Content(func() fluidui.Element { return stats(rows) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Both windows open in the middle of the screen, the last one made on top, so move Stats aside. Save a note in one window and the count changes in the other. Each window has its own widgets, and a value bound in both is one value.

`NewFluidUIWindow` works at any time, so a button's `Do` can open a window too. Instead of a `Width` and `Height`, a small window like this one can set `SizeToContent: true`, and it opens at the size of what it shows. A `Width` you give stays fixed and the height is calculated, so text from `fluidui.Text` or `fluidui.NewTypography` wraps there, unless `.Truncate()` keeps it to one line. What it returns is a Wails window, so `SetTitle`, `Close` and the rest of the window API are there, and `app.Window.GetByName("stats")` finds it. The options have the same names as for a web window, such as `MinWidth`, `X`, `Frameless` and `Mac`, and a web window can sit in the same application beside these with `app.Window.NewWithOptions`.

This is a normal Wails application, so the rest of Wails is there too. A menu goes in `app.Menu.Set`, with `UseApplicationMenu: true` on a window that shows it on Windows and Linux. A service goes in `application.Options`, and events go through `app.Event`, in the same way as in the rest of these tutorials.

### Look at it from the terminal

Stop `wails3 dev` with Ctrl+C. An agent checks its work this way, and so can you:

```bash
wails3 shot --out notes.png
wails3 shot --dark --width 800 --height 600 --out dark.png
```

`wails3 shot` builds and runs the project, draws its first window in a window off the screen and stops. A build error comes back as text. `go doc` is the reference, and it covers every widget:

```bash
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/data Store
```

The project's `AGENTS.md` teaches an agent the same things, so you can ask one for a change, such as "add a word count under the note". To let it drive the running application as well, start it with an address:

@tabs{sync-key="platform"}
[macOS]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
In PowerShell:

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

This serves [MCP](https://modelcontextprotocol.io) at `http://127.0.0.1:8765/mcp`, with tools to list every widget, click, type, take a screenshot and read what happened. It is off unless you set the address, and a built application can't serve it at all.

### Run it on a phone

The same file runs on iOS and Android. Two things are different on a phone: the screen is narrow, and a phone shows only an application's first window, so Stats does not appear.

The list is 280 pixels wide and the form takes the rest, which on a phone leaves the form almost no room. Let the row wrap instead. `Basis` is the width a part would like, `Grow` is its share of what is left over, and `Wrap` moves a part that does not fit onto a line of its own. In a wide window the list and the form sit side by side as before, and on a phone the list goes above the form. Replace the `notes` function with this:

<!-- compile: phone -->
```go
func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Basis(fluidui.Px(280)).Grow(1).Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Basis(fluidui.Px(320)).Grow(2).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Basis(fluidui.Px(320)).Grow(2).Padding(24),
	).Wrap()
}
```

Four things changed: `.Width(fluidui.Px(280)).NoShrink()` on the list is now `.Basis(fluidui.Px(280)).Grow(1)`, the text and the form have `.Basis(fluidui.Px(320)).Grow(2)` in place of `.Grow(1)`, and the row ends in `.Wrap()`. Run `wails3 dev` and make the window narrow, and the form moves under the list.

To put it on a phone, install what [Phones and tablets](/experimental/fluidui/mobile/#what-you-need) lists: Xcode on a Mac for an iPhone, and the Android SDK with its NDK for Android. Then, from the project:

```bash
# The iOS Simulator
wails3 run --target ios/arm64
# The Android Emulator on a Mac with Apple silicon, or an Android phone (not yet tried)
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

Each builds the application, installs it and starts it. The notes are kept on the phone, in the application's own storage.

The Android Emulator on a PC runs x86_64 Android, which stops an application that makes some of the system calls x86_64 kept from before the newer ones, and the SQLite that `data` uses makes them. Until that is fixed upstream, point the project at a patched copy before you run `android/amd64`:

```bash
go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1
go mod tidy
```

A phone, and the emulator on a Mac with Apple silicon, run arm64 Android and need none of this.

@video{src="/assets/videos/notes-phones-av1.mp4, /assets/videos/notes-phones-h264.mp4" poster="/assets/videos/notes-phones-poster.webp" title="The notes application on the iOS Simulator and the Android Emulator: two notes are added, opened and one is deleted" width="1248" height="1320"}

@image{light="/assets/tutorials/notes-fluidui/phones-light.webp" dark="/assets/tutorials/notes-fluidui/phones-dark.webp" alt="The notes application on the iOS Simulator and the Android Emulator, with two notes in the list above the form, which shows the first of them"}

On an iPhone, tap an empty part of the screen to put the keyboard away; Android's keyboard has a key for it. `wails3 shot` and the MCP address are for the desktop: a phone build has neither.

### Build it and hand it over

```bash
wails3 build
wails3 package
```

`wails3 build` puts the application in `bin/`, and it needs no other files. `wails3 package` adds what you hand to someone: a `.dmg` on macOS, an installer on Windows, which needs nothing else installed, and `.deb`, `.rpm`, Arch and AppImage packages on Linux, all in `bin/`. It makes what `wails.yaml` lists under `formats`, and skips with the reason any this computer cannot make.

Open the packaged application from your file manager, add a note, close it and open it again.

@end

## If something goes wrong

| What you see | What it means |
| --- | --- |
| `invalid remote git URL` from `wails3 init` | Your `wails3` doesn't know `fluid-starter`, so it is an older copy. Check `wails3 version` |
| `wails3` prints its help and does nothing | The same older copy, which doesn't know the command |
| `no required module provides package` or `missing go.sum entry` for `pkg/data` | Run `go mod tidy` in the project. The `go get` line Go suggests is not what you need here |
| The application opens and closes at once on the Android Emulator, and its log says `hardware GPU required` | The emulator is drawing in software. Start it with your computer's GPU: `emulator -avd <name> -gpu host` |
| `requires an Android NDK` from `wails3 run` | Install the NDK, as [Phones and tablets](/experimental/fluidui/mobile/#android-tools) shows, and set `ANDROID_HOME` |
| The application refuses to start and mentions rendering | This computer has no GPU the toolkit can use. On Windows or Linux, set `WAILS_FLUIDUI_SOFTWARE=1` to run it once; macOS needs a GPU |

## Next steps

- [How FluidUI works](/experimental/fluidui/how-it-works/) explains the ideas this tutorial used, and the guides after it go deeper into each one
- Run `wails3 docs` to open the documentation website in your browser
- The [Windows guide](/experimental/fluidui/windows/) covers menus, dialogs and the tray, which are the same as in any Wails application
- Constructor, the visual editor, builds the same widgets with drag and drop: run `wails3 constructor`
- [Tell us what you find](https://github.com/wailsapp/wails/discussions/categories/experiments), including anywhere this tutorial made you guess
