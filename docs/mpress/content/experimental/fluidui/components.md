---
title: "Component gallery"
description: "Make a project with a live gallery of FluidUI components, including buttons, charts, a map and a PDF viewer, and copy the Go for any of them."
slug: "experimental/fluidui/components"
sourcePath: "experimental/fluidui/components.md"
---

One template shows many of the components, each one working. Make a project from it:

```sh
wails3 init -n components -t fluid-components
cd components
wails3 dev
```

## Browse the gallery

@carousel{label="The component gallery"}
@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="The component gallery: a sidebar of sections with a search box above it, and a dashboard of stat tiles, charts, a calendar and a task table" expand}

**Dashboard.** The sidebar lists each section. Type in **Find a component** to narrow it, and choose a section to go to it.
---
@image{light="/assets/fluidui/components-buttons-light.webp" dark="/assets/fluidui/components-buttons-dark.webp" alt="Buttons in four variants, a hold-to-confirm button, avatar groups, an image comparison with a divider, inputs, a tag input, date and time pickers, sliders and a dial" expand}

**Controls.** Buttons, a button that confirms only when held, avatars, an image comparison, inputs, tags, date and time, sliders and a dial.
---
@image{light="/assets/fluidui/components-charts-light.webp" dark="/assets/fluidui/components-charts-dark.webp" alt="A bar chart of weekly activity by region, a donut chart with a total, and a treemap of workspace storage" expand}

**Charts.** Bars, a donut and a treemap, with hover, selection and legends.
---
@image{light="/assets/fluidui/components-data-grid-light.webp" dark="/assets/fluidui/components-data-grid-dark.webp" alt="A data grid of 800 files with resizable columns and paging, a pixel grid drawing a heart, and a rich text editor with its toolbar" expand}

**Data grid and rich text.** Sorting, resizing, reordering and paging, a pixel grid, and rich text you can edit.
---
@image{light="/assets/fluidui/components-graph-light.webp" dark="/assets/fluidui/components-graph-dark.webp" alt="A relationship graph, a workflow builder with connected nodes and a minimap, a virtual grid of cards and an editable grid" expand}

**Graphs and grids.** A relationship graph, a workflow builder, a virtual grid of 1,200 cards and a grid with cells you can edit.
---
@image{light="/assets/fluidui/components-inspectors-light.webp" dark="/assets/fluidui/components-inspectors-dark.webp" alt="An inspector with a search box, a path bar, an outline, a property list and a box model, above a dockable workspace" expand}

**Inspectors and docking.** Search, an outline, a property list and a box model, then panels you can drag apart and put back.
---
@image{light="/assets/fluidui/components-terminal-light.webp" dark="/assets/fluidui/components-terminal-dark.webp" alt="A terminal with ANSI colours, icon buttons and toggles, a dialog launcher, notifications in three tones, progress and a card stack" expand}

**Terminal and feedback.** A terminal, icon tools, dialogs, notifications, progress and a card stack.
---
@image{light="/assets/fluidui/components-conversation-light.webp" dark="/assets/fluidui/components-conversation-dark.webp" alt="Notifications, progress, a card stack, typography samples, and a conversation with messages, an activity row and a composer" expand}

**Conversation.** Messages with avatars and activity, and a composer to write the next one.
---
@image{light="/assets/fluidui/components-map-light.webp" dark="/assets/fluidui/components-map-dark.webp" alt="The map section: a search box for a city above OpenStreetMap tiles of Sydney, with a marker on the city and zoom buttons" expand}

**Map.** It loads OpenStreetMap tiles as you move it, and its search box finds a city.
---
@image{light="/assets/fluidui/components-pdf-light.webp" dark="/assets/fluidui/components-pdf-dark.webp" alt="The PDF viewer showing the brochure This is Wales: portrait page thumbnails on the left, numbered underneath, and the cover at 173% beside them, under page and zoom controls" expand}

**PDF viewer.** It reads and draws a document in Go, with page thumbnails, page and zoom controls.
@end

### Switch light and dark

The switch in the header changes between light and dark, and the window follows your
desktop's choice. After you use it, the switch holds until the desktop's setting next changes.

## What is in it

- Controls: buttons, a button that confirms only when held, toggles, sliders, a dial, inputs,
  tags, date and time, colour, menus and context menus.
- Data: data grids with sorting, resizing, reordering and paging, and one with cells you can edit, a virtual grid of
  1,200 cards, a tree, a property list and an outline.
- Charts: bars, a donut and a treemap, a tone curve and a relationship graph.
- Documents: rich text you can edit, Markdown, a unified diff, a terminal and a PDF viewer.
- Layout: docking panels you can drag apart and put back, a grid layout, card stacks and
  dialogs.
- Conversation: messages with avatars and activity, and a composer to write the next one.
- Media: an image comparison with a slider, avatars and icons.

## Find the code

`main.go` opens the window. Everything in it is the `gallery` package, built with
`github.com/wailsapp/wails/v3/pkg/fluidui` and nothing else of Wails. Each section is a method on
`Demo` that returns its part of the window. To see how one is made, find its method, such as
`func (d *Demo) maps()` in `gallery/maps.go`, and copy what you need into your own project.

The gallery uses the toolkit's own widgets throughout, so a widget you see here is one you can
use. `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid` and the like describe each one.

Next: [Components](/experimental/fluidui/reference/components/), a page for each one with its picture, an example and its API.
