---
title: "Connect views to Go"
description: "Bind a view to Go properties and actions, with forms, lists and data loaded at start, mix Go and views, and leave JSON behind."
slug: "experimental/constructor/go"
sourcePath: "experimental/constructor/go.md"
---

Views never contain logic. They name Go state and actions, and Wails connects them.

@image{light="/assets/constructor/events-light.webp" dark="/assets/constructor/events-dark.webp" alt="The Save button's Properties: its label, variant and bindings, and its Click event, which calls preferences.save" expand}

## Add a property and an action

Add a counter to `views/preferences.go`. There are two new fields in the struct, and one
new method below it:

```go
type Preferences struct {
	Name       fluidui.Property[string]
	Updates    fluidui.Property[bool]
	Appearance fluidui.Property[string]
	Status     fluidui.Property[string]
	Count      fluidui.Property[string]
	taps       int
}

// Tap counts presses of the Tap button.
func (p *Preferences) Tap() error {
	p.taps++
	p.Count.Set(fmt.Sprintf("Tapped %d times", p.taps))
	return nil
}
```

Exported fields are what a view can bind, and unexported ones are yours. A property's
`Get()` reads it and `Set()` changes it, and the view follows. Save, and the run
regenerates the bindings, rebuilds and restarts.

### Use the new names in the view

The new names are now available, and Constructor offers them too. Add these two nodes to
the `children` list of the page in your view, after the Save button:

```json
{
  "id": "tap",
  "type": "button",
  "props": { "label": "Tap" },
  "events": { "click": "preferences.tap" }
},
{
  "id": "count",
  "type": "text",
  "props": { "text": "" },
  "bindings": { "text": { "source": "preferences.count", "mode": "oneWay" } }
}
```

`preferences.tap` means the `Tap` method of type `Preferences`, and
`preferences.count` means its `Count` field. Changing Go is what needed a compile. The
view change after it did not.

## Forms, lists and data

### Forms

A form needs one action. Put the fields and buttons in a `form` and connect its `submit`
event:

```json
{
  "id": "note",
  "type": "form",
  "props": { "reset": true },
  "events": { "submit": "notes.save" },
  "children": [
    {
      "id": "title",
      "type": "input",
      "props": { "label": "Title", "required": true },
      "bindings": {
        "value": { "source": "notes.title", "mode": "twoWay" },
        "error": { "source": "notes.titleError", "mode": "oneWay" }
      }
    },
    { "id": "save", "type": "button", "props": { "label": "Save" } }
  ]
}
```

`submit` fires on Enter in a single-line field and from the form's last primary button.
Rules such as `required`, `pattern`, `minlength` and `inputType` run when a field is left
and on submit: a failing field shows why, and the action does not run. Set the property
bound to `error` from the action to show your own message on a field. `reset` clears the
form after a submit that succeeds. Each project's `AGENTS.md` has the full list.

### Lists

A list of records is the `fluidui.List` of [Lists of records](/experimental/fluidui/notes-app/#lists-of-records), written as a
view. Build one in Constructor, in the project from the **Blank** template or any other:

1. Add a **List** from the Library, right-click it and choose **Bind rows (records)…**.
2. Type a name such as `notes` and press Enter. `views/home.go` gets a property of rows, and
   a struct for them if there is none:

   ```go
   type Home struct {
   	Message fluidui.Property[string]
   	Notes   fluidui.Property[[]Note]
   }

   // Note is one record. ID identifies it, so keep it unique and unchanging: a list
   // follows its rows, and finds the chosen one, by this and never by what they say.
   type Note struct {
   	ID    string
   	Title string
   }
   ```

   The struct's name comes from the property's. If the project already has one, the
   popover also offers **New rows of** each struct. The list is connected in the same step:
   `id` becomes its row key, and a Row with a Text showing `{row.title}` becomes the row it
   repeats. One Undo takes all of it away, Go included, unless you have changed the struct
   by then. The canvas and Preview show three sample rows, and the first is the one to edit.
3. Right-click the list and choose **Bind selected (the chosen record)…**, then press Enter.
   That adds `Selected fluidui.Property[Note]`, and the chosen row's value is kept there.
4. Add a field to `Note`, and it is offered wherever it can go. Right-click a control in the
   row and choose **Show a row field…** for `{row.title}` without typing it, or use **Row
   field** in the Inspector. Right-click an Input elsewhere and **Bind value…** offers
   `home.selected.title`, which edits that field of the chosen record.
5. **On click…** on the list makes an action that is given the row: `func (h *Home)
   Opened(row Note) error`. So does a button in the row, which is how a row gets a Delete.

#### Choose a row key

**Row key** in the Inspector is a choice among the struct's fields. Constructor picks
`id`, then `uuid` or `guid`, then the struct's own such as `noteID`, then a field ending in
`ID`, then `key` or `slug`. With none of those it picks nothing and says so, and it will not
use a title: that is how two notes with one title become one row.

#### The list in a view file

The same list in a view file:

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
    {
      "id": "row",
      "type": "row",
      "children": [{ "id": "title", "type": "text", "props": { "text": "{row.title}" } }]
    }
  ]
}
```

- The one child is the row. To have more than one control in it, use a `row` or a `card`.
- `{row.title}` in any of its text is the row's `Title`, and `ID` is `{row.id}`. A row is
  built from its value, so it has these and no `bindings`. The application names a field
  the struct does not have when it loads the view. `wails3 edit check` cannot see the
  struct, so it only warns when no sample row has the field.
- A row chooses its look the same way: `"variant": "{row.tone}"` on a badge, or
  `"background": "{row.colour}"` in its `style`. A value the component cannot take shows its
  default and is reported once. Outside a row, bind `variant` or `style.background` to a
  string property instead.
- `rows` is one-way, and `selected` needs `rowKey`. A field of `selected` that is a
  `string`, `bool`, `float64` or `[]string` can be bound by name, as `home.selected.title`.
- An action that takes a struct is given the row, from the list's `click` or from a control
  in the row. Anywhere else, name where its value comes from, with
  `"with": { "click": "home.selected" }`.

#### A list of plain text

A list that is only text can still be a `fluidui.Property[[]string]`, with `items` for the rows,
`value` for a `fluidui.Property[string]` that holds the chosen one, and **Selectable** on.
Constructor turns Selectable on when you bind `value`. The `items` in `props` are sample rows
for the canvas, and the application shows the property instead:

```json
{
  "id": "tags",
  "type": "list",
  "props": { "selectable": true, "items": ["Home", "Work"] },
  "bindings": {
    "items": { "source": "home.tags", "mode": "oneWay" },
    "value": { "source": "home.tag", "mode": "twoWay" }
  }
}
```

A row of text is known by what it says, and by nothing else. Two rows that say the same
thing are one choice: `value` holds the text, so nothing can tell which was pressed, and both
are marked to show it. Do not use this form for anything a person can save or delete. If two
rows match, `wails3 edit check` warns about the sample rows, and a development run prints a
warning to the terminal and the Console when the rows come from Go.

Setting `value` from Go moves the mark, as setting `selected` does, and clearing it chooses
nothing.

### Load data when the application starts

Right-click the page and choose **On load…**. That adds an empty method to your view's type:

```go
// Load is an action home.view.json can call.
func (h *Home) Load() error {
	return nil
}
```

Fill it in with what to load, such as
`h.Notes.Set([]Note{{ID: "1", Title: "First note"}})`.

It runs once, off the UI thread, when the view first opens. A save that reloads the view
does not run it again, and nor does a window closed and opened again. You can also do it
in `main.go` before `LoadView`, which is how Settings calls `preferences.Open()`.

Keep what you save in `os.UserConfigDir()`, not beside the application, which may be
somewhere it cannot write. `views/preferences.go` in Settings does this.

## Mix Go and views

### Put Go inside a view

A view can hold Go. Add a method that returns a `fluidui.Element` to the view's type:

```go
// Stamp is Go inside the view.
func (h *Home) Stamp() fluidui.Element {
	return fluidui.Button("Drawn by Go").Do(func() error {
		h.Message.Set("Pressed in Go")
		return nil
	})
}
```

Add a **Go element** from the Library, and choose `home.stamp` for **Slot** in the Inspector.
Constructor does not run your Go, so the canvas and Preview show a placeholder that says
`Go element · home.stamp`, and the running application shows the button. In a view file it
is one node:

```json
{ "id": "stamp", "type": "go-element", "props": { "slot": "home.stamp" } }
```

`views.Register` connects the method for you. For a function that is not on the view's
type, call `bindings.Slot("home.stamp", build)` before `LoadView`.

### Put a view inside Go

Go can hold a view too. `Element` puts a loaded view in a tree you built, where it takes the
skin of what is around it, and its bindings and actions work as they do in a window:

```go
home := &views.Home{}
bindings := view.NewBindings()
views.Register(bindings, home)
page, err := view.LoadView(views.Files, "home.view.json", bindings)
if err != nil {
	log.Fatal(err)
}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 760, Height: 640,
	Content: window.Content(func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.Button("From Go").Do(func() error {
				home.Message.Set("Set by the Go around it")
				return nil
			}),
			page.Element("home"),
		).Gap(12).Padding(12)
	}),
})
```

## Convert a view to Go (eject)

When a screen has outgrown its view, write it as Go, once:

```sh
wails3 edit eject --view home.view.json
```

That writes `views/home_view.go` with `func HomeView(home *Home) fluidui.Element`, in the
constructors you would have typed. A list of rows comes out as a `fluidui.List` with its `Key`,
`Select` and `OnRow`. The file is yours: it has no generated header and nothing reads it
back, so it only goes one way, and eject refuses to overwrite it. Show it from `main.go`:

```go
home := &views.Home{}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 560, Height: 620,
	Content: window.Content(func() fluidui.Element { return views.HomeView(home) }),
})
```

### What does not carry over

Eject prints what did not carry over, and each of those is a `TODO` in the code. A bound text
is the usual one: a view shows its own text until the property has a value, and Go shows the
property, so set it from Go. Constructor has no button for this, so run it in a terminal.

Next: [A notes app from a data file](/experimental/constructor/notes-app/).
