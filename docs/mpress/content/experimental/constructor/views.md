---
title: "View files"
description: "Views are screens described in plain JSON files, made of the same widgets as FluidUI in Go, and change while the application runs."
slug: "experimental/constructor/views"
sourcePath: "experimental/constructor/views.md"
---

A view is a plain file that describes a screen. It compiles to the same widgets as
your Go, and the running application redraws it on save with no compile. This section uses
the project you made with Constructor.

@image{light="/assets/constructor/view-json-light.webp" dark="/assets/constructor/view-json-dark.webp" alt="preferences.view.json open in Constructor's Code stage: the view's JSON, with the project's files beside it" expand}

## The files in a project

Have a look around the project. These are the files you will work with:

| File | What it is |
| --- | --- |
| `views/preferences.view.json` | The interface |
| `views/preferences.go` | The state and actions behind it |
| `main.go` | Starts the application and opens the window |
| `AGENTS.md` | Instructions for AI agents working on the project |

Everything else in `views/` is generated.

## Change it while it runs

Leave the application running. Open `views/preferences.view.json` in your editor, find
the heading and change its text:

```json
{ "id": "title", "type": "heading", "props": { "text": "Hello from a file", "level": 2 } }
```

Save. The window updates straight away, with no compile, and what you typed into the
form stays there, because state lives in Go and the view was only redrawn. A change to Go
restarts the application, and most of what it held comes back, as
[Keep state across a rebuild](/experimental/fluidui/rebuild-state/) describes.

### Make a mistake

Now make a mistake: change `"heading"` to `"headng"` and save. The window keeps the
last good version and shows what went wrong. Fix it and save again.

## Show, enable and remember without Go

Any component but a window's root can show, or be usable, only while a condition holds,
worked out again as rows and values change:

```json
{ "id": "empty", "type": "text", "props": { "text": "Nothing to do",
  "visibleWhen": { "source": "tasks", "count": "== 0" } } }
{ "id": "send", "type": "button", "props": { "label": "Send",
  "enabledWhen": { "node": "agree", "checked": true } } }
{ "id": "hint", "type": "text", "props": { "text": "Settings are open",
  "visibleWhen": { "window": "settings", "open": true } } }
```

`visibleWhen` and `enabledWhen` each name one thing: a data-source, with `count` and
optionally `filterBy`, `filterOp`, `filterValue` or `where`; another component, with its
`value`, such as `"!= ''"`, or whether it is `checked`; or a view's window, named as
`open:settings` names it, and whether it is `open`. The canvas dims what a condition hides.
In the Inspector, **Visible when** and **Enabled when** pick the condition from what the
window has. A condition that names a component, data-source, field or view there is none
of is a problem, with a fix to the name it most likely meant.

`"remember": true` on a slider, switch, checkbox, input, textarea, select, radio group or
toggle group keeps its value between launches, in `remembered.json` beside the
application's data. A password field never remembers. Preview keeps the values until
Constructor closes, and the command palette's **Forget remembered values** clears them,
and the project's `remembered.json` on this computer, so each starts from the design again.

## Layout and labels

- A `grid` takes `columnWidths`, such as `"2:3"`, `"2fr 3fr"` or `[2, 3]`, one share for each
  column. Widths that do not read leave equal columns, and the check says which part.
- A `sidebar` with `"side": "right"` sits at the end of its row, wherever it is placed.
- A `page` with `"maxWidth": "960px"` holds its content in a centred column no wider than
  that, and its background still reaches the window's edges.
- A `search` takes a `label` and `helpText`, as an `input` does.
- An icon name that Lucide has retired, such as `plus-circle`, still draws as the icon it
  became. The check notes it, with a **Use "circle-plus"** fix that can change every use at
  once.
- A form in a `dialog` or `sheet` that saves a data-source's record closes it once the save
  works, as [Names the data source gives](/experimental/constructor/notes-app/#names-the-data-source-gives)
  says.

Next: [Connect views to Go](/experimental/constructor/go/).
