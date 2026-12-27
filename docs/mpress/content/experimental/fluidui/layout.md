---
title: "Layout"
description: "Arrange a FluidUI window: rows and columns, spacing, sizing, wrapping, grids, scrolling and narrow screens."
slug: "experimental/fluidui/layout"
sourcePath: "experimental/fluidui/layout.md"
---

Layout in FluidUI is flexbox, as in CSS, with no style sheet. You put elements in rows and
columns, and call methods on them to space and size them. If you have not built a window
yet, start with the [Quick start](/experimental/fluidui/first-app/).

## Rows and columns

`fluidui.FlexRow` lays its children out from left to right, and `fluidui.FlexColumn` from top
to bottom. Each takes any number of elements, including other rows and columns:

```go
fluidui.FlexColumn(
	fluidui.Text("Delete this file?"),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Delete").Variant(fluidui.Destructive),
	).Gap(8),
).Gap(12).Padding(24)
```

The outermost element fills the window, unless you give it a width or height of its own.

@image{light="/assets/fluidui/guides/layout-rows-columns-light.webp" dark="/assets/fluidui/guides/layout-rows-columns-dark.webp" alt="On the left a FlexRow with boxes 1, 2 and 3 side by side; on the right a FlexColumn with the same boxes one above another"}

## Gap and padding

`Gap` is the space between children. `Padding` is the space inside an element's edges, and
`Margin` the space outside them. Sizes are logical pixels, so they look the same on a
high-density screen.

`Padding` and `Margin` take one value for all sides, two for top and bottom then left and
right, or four for top, right, bottom and left. Any other number of values is ignored.
`GapXY(row, column)` gives rows and columns different gaps.

@image{light="/assets/fluidui/guides/layout-gap-padding-light.webp" dark="/assets/fluidui/guides/layout-gap-padding-dark.webp" alt="A row of three boxes inside a shaded container: the 24-pixel band around them is marked Padding(24) and the 12-pixel spaces between them Gap(12)"}

## Chain methods and FlexStyle

The guides chain methods. The [component pages](/experimental/fluidui/reference/components/)
often use `fluidui.NewFlex` with a `fluidui.FlexStyle` instead. Both make the same thing:

```go
fluidui.FlexColumn(title).Gap(12).Padding(24).Align(fluidui.AlignCenter)

fluidui.NewFlex(fluidui.FlexStyle{
	Direction:  fluidui.Column,
	Gap:        12,
	Padding:    fluidui.AllEdges(24),
	AlignItems: fluidui.AlignCenter,
}, title)
```

| Method | `FlexStyle` field |
| --- | --- |
| `FlexRow`, `FlexColumn` | `Direction: fluidui.Row` or `fluidui.Column` |
| `Gap(12)` | `Gap: 12` |
| `Padding(24)` | `Padding: fluidui.AllEdges(24)` |
| `Align(a)` | `AlignItems: a` |
| `AlignSelf(a)` | `AlignSelf: a` |
| `Justify(j)` | `Justify: j` |
| `Wrap()` | `Wrap: fluidui.Wrap` |
| `Grow(1)` | `Grow: 1` |
| `NoShrink()` | `NoShrink: true` |
| `Basis(l)`, `Width(l)`, `Height(l)` | `Basis: l`, `Width: l`, `Height: l` |

A `FlexStyle` left empty is a row. `WithFlex(style)` replaces an element's whole layout
style, so fields you leave out are reset. To change one thing, use its method instead.

## Sizing

An element is as big as its content needs, unless you say otherwise. A size is a
`fluidui.Length`:

- `fluidui.Px(280)` is a fixed number of logical pixels.
- `fluidui.Percent(50)` is half of the parent. Write `50`, not `0.5`.
- `fluidui.TextPx(32)` is like `Px`, but grows with the system's text size. Use it for the
  height of a control that holds text.

Pass one to `Width`, `Height`, `MinWidth`, `MaxWidth`, `MinHeight` or `MaxHeight`. There are
shortcuts too:

| Method | Does |
| --- | --- |
| `Size(48, 48)` | Sets width and height in pixels |
| `Fluid()` | Width of 100% |
| `Fill()` | Width and height of 100% |

@image{light="/assets/fluidui/guides/layout-sizing-light.webp" dark="/assets/fluidui/guides/layout-sizing-dark.webp" alt="Four bars in the same container: one only as wide as its label, one 280 pixels wide, one half the container's width, and one filling it with Fluid()"}

## Growing and shrinking

In a row or column, `Grow` shares out the space left over. An element with `Grow(2)` takes
twice as much of it as one with `Grow(1)`. `Basis` is the size an element starts from, along
the row or column, before the space is shared.

For columns of equal width, whatever they contain, start each from nothing:

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("One")).Grow(1).Basis(fluidui.Px(0)),
	fluidui.Card(fluidui.Text("A much longer second card")).Grow(1).Basis(fluidui.Px(0)),
).Gap(12)
```

When there is not enough room, elements shrink. They can shrink to nothing, so set
`MinWidth` or `MinHeight` where that matters, or call `NoShrink` to keep an element at its
size:

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("Fixed")).Width(fluidui.Px(120)).NoShrink(),
	fluidui.Card(fluidui.Text("The rest")).Grow(1),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grow-light.webp" dark="/assets/fluidui/guides/layout-grow-dark.webp" alt="Three rows: two boxes that grow equally from a basis of zero; a box beside one that grows twice as fast and ends up wider; and a fixed 120-pixel box that does not shrink beside one that grows into the rest"}

## Alignment

`Justify` places children along the row or column. `Align` places them across it. Both are
set on the parent.

- `Justify`: `JustifyStart`, `JustifyCenter`, `JustifyEnd`, `SpaceBetween`, `SpaceAround`
  and `SpaceEvenly`.
- `Align`: `AlignStretch`, `AlignStart`, `AlignCenter`, `AlignEnd` and `AlignBaseline`. If
  you set none, children stretch across.

Each name is in the `fluidui` package, as in `fluidui.SpaceBetween`. `AlignSelf` lets one
child differ from the others, and `Center()` centres the children both ways.

@image{light="/assets/fluidui/guides/layout-justify-light.webp" dark="/assets/fluidui/guides/layout-justify-dark.webp" alt="Six rows of three boxes, placed along the row by JustifyStart, JustifyCenter, JustifyEnd, SpaceBetween, SpaceAround and SpaceEvenly"}

@image{light="/assets/fluidui/guides/layout-align-light.webp" dark="/assets/fluidui/guides/layout-align-dark.webp" alt="Four rows of three boxes of different heights, placed across the row by AlignStretch, where they fill its height, AlignStart, AlignCenter and AlignEnd"}

## Wrapping

`Wrap()` lets a row carry on to a new line when its children do not fit. Give each child a
`Basis`, the width it would like, and `Grow(1)` to fill out its line.

@image{light="/assets/fluidui/guides/layout-wrap-light.webp" dark="/assets/fluidui/guides/layout-wrap-dark.webp" alt="Seven boxes in a row with Wrap(): four fit on the first line and three carry on to a second, each line's boxes growing to fill it"}

## Grids

For rows and columns that line up with each other, use `fluidui.NewGrid`. You say how wide
each column is, and the children fill the cells in order:

```go
fluidui.NewGrid(fluidui.GridStyle{
	Columns: []fluidui.GridTrack{fluidui.FixedTrack(120), fluidui.FractionTrack(1)},
},
	fluidui.Text("Name"),
	fluidui.Input().Fluid(),
	fluidui.Text("Email"),
	fluidui.Input().Fluid(),
	fluidui.Button("Save").InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1}),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grid-light.webp" dark="/assets/fluidui/guides/layout-grid-dark.webp" alt="A form drawn by the grid example: Name and Email labels in a 120-pixel column beside inputs that fill the rest, and a Save button across both columns below"}

`FixedTrack` is a width in pixels, `FractionTrack` a share of what is left, and
`ContentTrack` as wide as its content. `InGrid` places one child. Columns count from one, and
a `ColumnSpan` of `-1` runs to the last column.

**Tables.** A grid's columns are as wide as you say. A table of records needs columns as wide as what
they hold, and its rows are often separate rows, made as they scroll into view. `TableOf`
sizes its columns by their content when you call `FitColumns`, the way a browser sizes an
HTML table:

```go
fluidui.TableOf(tickets).Key(ticketID).FitColumns(
	fluidui.ColumnSizing{Words: 2},     // Subject: two words a line
	fluidui.ColumnSizing{Fold: 1},      // Owner
	fluidui.ColumnSizing{Fold: 2},      // Due
	fluidui.ColumnSizing{Number: true}, // Total
)
```

- While every value fits, the columns share the width in proportion to what they hold.
- When the values don't fit, each column keeps its longest word. Short headings and short
  values, such as "Ada Lovelace", stay on one line while there is room, and the rest goes
  to the columns that wrap.
- A value that does not fit ends in "…", and gives way down to its first eight characters.
  `Number` keeps a column's values whole.
- `Words` keeps that many words a line, and `BreakAfterComma` wraps a date and time,
  "18 Mar 2026, 07:00", only after its comma.
- In a table too narrow even for that, the columns with a `Fold` leave it, the highest
  first. The heading counts them, "+2", and a menu on each row shows their values.

Without `FitColumns`, a `TableOf` shares its width evenly, as it always has.

For rows of your own, make a `Columns` for the table and put each cell in it with
`Column`. Every row is laid out with the same widths, so the columns line up:

```go
columns := fluidui.NewColumns(fluidui.ColumnSizing{}, fluidui.ColumnSizing{Number: true})
row := func(name, total string) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Text(name).Column(columns, 0),
		fluidui.Text(total).Column(columns, 1),
		fluidui.NewButton("Edit", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: lucide.Pencil}}).
			Width(fluidui.Px(80)).CompactWidth(36),
	)
}
```

The first row is the table's heading. `CompactWidth` lets a row's button narrow to its icon
before a value has to wrap. `FoldMenu` marks the item that shows in place of folded
columns, and `Columns.Folded` says which they are.

A row's actions can fold too. Mark each action button with `Folds()`, and in a row too
narrow even for its compact items and its columns' shortest widths, they all leave the row
for its `FoldMenu` at once, before any column with a `Fold`. A heading row keeps the room
of its rows' actions in one item that `Folds()`, so that it folds as they do. `KeepWidth(w)`
keeps one item, such as the button for a record's next step, labelled at that width in a
crowded row: the row folds its `Folds()` items first, and narrows that one to its
`CompactWidth` only when the columns still do not fit. Give every row's kept item the same
width, so the columns line up. A row without a `FoldMenu` never folds its actions.

Rows of your own in a `fluidui.List` keep their own padding and dividers, as a table's do,
when the list's `RowPadding` is `fluidui.Edges{}`, so they line up with a heading above the
list. A list's rows otherwise have 4 above and below and 10 at the sides.

## Scrolling

A window does not scroll by itself. Put what may not fit in a `fluidui.ScrollArea`:

```go
fluidui.ScrollArea(
	fluidui.FlexColumn(rows...).Gap(8).Fluid(),
).Fill()
```

- A scroll area starts at 300 by 200. Give it a size with `Fill`, `Size` or `Height`.
- Put one row or column inside it, and hang everything else on that.
- The content is only as wide as it asks to be, so add `Fluid()` to fill the area.

For a long list of records, use `fluidui.List`. It scrolls by itself and only builds the
rows in view: see the [notes app](/experimental/fluidui/notes-app/).

## Narrow windows and phones

The same layout runs on a desktop and a phone, so let it wrap. This program is a sidebar
beside some cards. In a wide window the two sit side by side. When there is not room for
both, the content moves below the sidebar:

<!-- compile: layout -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// bookCard is one book in the list.
func bookCard(title, author string) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(title).Weight(600),
		fluidui.Text(author).FontSize(12).Muted(),
	).Gap(4).Padding(16).Basis(fluidui.Px(180)).Grow(1)
}

func library() fluidui.Element {
	sidebar := fluidui.FlexColumn(
		fluidui.Text("Library").FontSize(20).Weight(700),
		fluidui.Button("All books").Variant(fluidui.Secondary),
		fluidui.Button("Reading now").Variant(fluidui.Ghost),
		fluidui.Button("Finished").Variant(fluidui.Ghost),
	).Gap(8).Padding(16).Basis(fluidui.Px(200)).Grow(1).
		Background(fluidui.Solid(fluidui.ColorMuted))

	content := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("All books").FontSize(24).Weight(600),
			fluidui.Button("Add book"),
		).Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(12),
		fluidui.FlexRow(
			bookCard("Middlemarch", "George Eliot"),
			bookCard("Kindred", "Octavia E. Butler"),
			bookCard("Stoner", "John Williams"),
			bookCard("Beloved", "Toni Morrison"),
			bookCard("Orlando", "Virginia Woolf"),
		).Wrap().Gap(12),
	).Gap(16).Padding(24).Basis(fluidui.Px(400)).Grow(4)

	return fluidui.ScrollArea(
		fluidui.FlexRow(sidebar, content).Wrap().Fluid().MinHeight(fluidui.Percent(100)),
	).Fill()
}

func main() {
	app := application.New(application.Options{
		Name: "Library",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Library", Width: 900, Height: 560,
		Content: window.Content(library),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- The sidebar asks for 200 pixels and the content for 400. When the window has less than
  600, `Wrap` puts them on two lines. `Grow` then stretches each across the window.
- In a wide window the content grows four times as much as the sidebar.
- The cards wrap in the same way, three or two or one to a line.
- `MinHeight(fluidui.Percent(100))` makes the page at least as tall as the window.

To see the narrow layout without resizing a window, take a picture of it:

```sh
wails3 shot --width 390 --height 800
```

[Phones and tablets](/experimental/fluidui/mobile/) says how to run it on a device.

Next: [State and binding](/experimental/fluidui/state/).
