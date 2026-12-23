---
title: "FluidUI examples"
description: "Six small native applications to read, run and keep: notes, a task board, a dashboard, a chat, a gallery and themed settings"
slug: "tutorials/06-fluidui-examples"
sourcePath: "tutorials/06-fluidui-examples.md"
---

Each example is a small, finished FluidUI application with its own sample data, so it looks alive on first run with no account and no network. Each is short enough to read in a sitting, and each project's `README.md` says what to look at.

@note{type="caution" title="Experimental"}
FluidUI is an opt-in experiment. [Turn it on](/experimental/fluidui/#turn-it-on) before you follow this page.

@end

## Get one

In Constructor, open the **Examples** tab on the Start screen, choose one, and give it a name and a folder. From a terminal:

```bash
wails3 init -n tasks -t demo-tasks
cd tasks
wails3 dev
```

`wails3 init -l` lists them all once FluidUI is [turned on](/experimental/fluidui/#turn-it-on), and `wails3 constructor` opens a project with the Connections graph showing what is wired to what.

## The examples

| Template | What it is | What it shows |
| --- | --- | --- |
| `demo-notes` | Notes with search, an editor and Save | Lists, text, `{row.title}` rows, a custom component with no compile, a file on disk |
| `demo-tasks` | A three-column task board | Drag and drop with a mouse or keyboard, reordering, a dialog with a form, Go inside a view, a test that drags with no window |
| `demo-dashboard` | A sales dashboard with live figures | Charts bound to Go, a goroutine feeding properties, a component with bound values, a custom element that paints itself |
| `demo-chat` | A chat that answers from a bundled bird guide | A conversation that follows as it grows, replies that arrive a word at a time, a form, motion |
| `demo-gallery` | An image gallery with favourites | Images, a virtual grid, a details panel, a full-size dialog, keyboard navigation |
| `demo-settings` | Settings with live skins, light and dark, and accents | Forms with validation, theme files with no compile, `SetFamily` and `SetAppearance`, saving to disk |

Each one is written with the public API in `pkg/fluidui`, as a view file and the Go beside it, so copy whatever is useful.
