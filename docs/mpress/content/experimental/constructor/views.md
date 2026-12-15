---
title: "View files"
description: "Views are screens described in plain JSON files, made of the same widgets as FluidUI in Go, and change while the application runs."
slug: "experimental/constructor/views"
sourcePath: "experimental/constructor/views.md"
---

A view is a plain file that describes a screen. It compiles to the same widgets as
your Go, and the running application redraws it on save with no compile. This section uses
the project you made with Constructor.

![preferences.view.json open in Constructor's Code stage: the view's JSON, with the project's files beside it](/assets/constructor/view-json-dark.webp?theme=dark)
![preferences.view.json open in Constructor's Code stage: the view's JSON, with the project's files beside it](/assets/constructor/view-json-light.webp?theme=light)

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

Now make a mistake: change `"heading"` to `"headng"` and save. The window keeps the
last good version and shows what went wrong. Fix it and save again.

Next: [Connect views to Go](/experimental/constructor/go/).
