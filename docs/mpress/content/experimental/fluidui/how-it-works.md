---
title: "How FluidUI works"
description: "The mental model: elements, the content function, state and bindings, IDs, threads, and what a rebuild keeps."
slug: "experimental/fluidui/how-it-works"
sourcePath: "experimental/fluidui/how-it-works.md"
---

This page explains the ideas behind a FluidUI application. It is not a set of steps. Read it
after the [Quick start](/experimental/fluidui/first-app/), when you want to know why the
code looks as it does.

## A window is a tree of elements

You describe a window as a tree. Each node is a `fluidui.Element`, and you make one by
calling a function:

```go
fluidui.FlexColumn(
	fluidui.Text("Settings").FontSize(24),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Save"),
	).Gap(8),
).Padding(24).Gap(12)
```

A method on an element, such as `Padding` or `Variant`, sets something about it and returns
it, so calls chain. Layout is flexbox: see [Layout](/experimental/fluidui/layout/).

A component of your own is a function that returns an element. See
[Your own components](/experimental/fluidui/components-in-go/).

## Two ways to make an element

Many widgets have a short name and a `New` name.

```go
fluidui.Button("Save").Variant(fluidui.Outline).OnClick(save)
fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: save})
```

- The **short name** takes what the widget shows, and you add the rest with chained methods.
  The guides use this style.
- The **`New` name** takes a props or options struct. The
  [component pages](/experimental/fluidui/reference/components/) use this style, and some
  larger widgets, such as `NewDataTable`, have only this form.

Both return an `Element`, both accept the same methods, and you can mix them in one tree.

## The content function runs once

`window.Content` takes a function that returns the tree. FluidUI calls it **once for each
window**, as the window opens. It is not a render function: changing a value does not call
it again, and nothing compares an old tree with a new one.

What the function returns becomes real widgets, and they stay. Each keeps its own state,
such as the text in a field or how far a list is scrolled. To change what the window shows,
you change a value that a widget is bound to. The methods on an element are for building it,
so call them before the window has it.

A list is one place where your code runs again. `fluidui.List` calls your row function for
each row that comes into view or changes. See
[Lists, forms and data](/experimental/fluidui/notes-app/).

## State lives in properties

A `fluidui.Property` holds a value. A **binding** connects a property to one thing about a
widget: when the property changes, that widget updates in place.

```go
name := fluidui.NewProperty("")

fluidui.Input().BindValue(name) // both ways: typing sets name, and setting name fills the field
fluidui.Text("").BindText(name) // one way: the text follows name
```

Make properties outside the content function, or inside it if only that window uses them.
A property that two windows bind is one value, so both follow it.

`Set` does nothing if the new value equals the old one. So do not change what a pointer or a
map points to and `Set` it again: nothing is told. Make a changed copy and `Set` that. A
slice from `Get` is a copy of the slice, so you can append to it and `Set` the result.

[State and binding](/experimental/fluidui/state/) covers the other bindings, and values
worked out from other values.

## IDs

Most elements need no ID. FluidUI names each widget by its place in the tree. Give an element
an ID with `.ID(...)` when something has to find it again: your code, another element (such
as a button that opens a dialog), a test or an AI agent.

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name")
```

IDs are unique in a window.

## Actions and threads

A window has a **UI thread**, which draws and handles input. There are two ways to respond to
a widget, and they run in different places.

| You write | It runs | Use it for |
| --- | --- | --- |
| `OnClick`, `OnChange` | On the UI thread | Quick work, such as setting a property or moving focus |
| `Do`, `DoWith` | Off the UI thread, one action at a time for each window, in order | Anything that can be slow or fail: files, the network, a database |

A slow `OnClick` freezes the window. A slow action does not, though actions behind it wait.
An error from an action is shown to the user.

```go
fluidui.Button("Clear").OnClick(func() { name.Set("") })
fluidui.Button("Save").DoWith(fluidui.With(name, save))
```

`DoWith` gives your function the value as it was when the button was pressed. Here `save` is
a `func(string) error`.

Setting a property is safe from any goroutine, so an action, or a goroutine of your own, can
just call `Set`. Calls on the window itself, such as `Focus`, belong on the UI thread. From
anywhere else, pass them to `Post`, as the next section shows. See
[Events and actions](/experimental/fluidui/events/).

## Element, Widget and UI

Three names appear in the API. You mostly need the first.

- An **`Element`** describes what to make. You build the tree from these.
- A **`Widget`** is the live control behind an element. It is public but not stable, so
  prefer bindings.
- A **`UI`** is one window's set of live widgets. Use it to act on a widget by ID, or to get
  work onto the UI thread.

`window.WithView` gives you a window's `UI` as it opens:

```go
var ui *fluidui.UI

content := window.Content(build, window.WithView(func(v *window.View) { ui = v.UI }))
```

Later, from an action:

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

## When you rebuild

Under `wails3 dev`, saving a Go file builds a new program and restarts it. The content
function runs again in the new program. Before the old one stops, it hands over its state:
named properties, and what was typed, chosen and scrolled. Binding a property names it.
See [Keep state across a rebuild](/experimental/fluidui/rebuild-state/) for what comes back
and what does not.

## If you come from React, Flutter or SwiftUI

The code looks familiar, a tree built by functions, but it behaves differently.

| You may expect | In FluidUI |
| --- | --- |
| A render, `build` or `body` function that runs again when state changes | The content function runs once for each window |
| The framework compares trees and updates what differs | A binding updates its widget directly |
| State declared inside a component | A `Property` is an ordinary Go value: keep it where you like and pass it in |
| Derived values recalculated during a render | `fluidui.Computed` follows the values it reads from |
| Showing something with an `if` in the tree | Build it, and show or hide it with `BindVisible` |

An `if` or a loop in the content function still works. It decides what the window starts
with, and does not run again.

Next: [Layout](/experimental/fluidui/layout/).
