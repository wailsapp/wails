---
title: "State and binding"
description: "Properties, derived values and bindings: how a FluidUI window stays up to date."
slug: "experimental/fluidui/state"
sourcePath: "experimental/fluidui/state.md"
---

The function you give `window.Content` runs once, for each window, before the first
frame. FluidUI does not run it again when something changes. Instead you bind a widget
to a value, and when the value changes, the binding changes the widget where it is.

So a value read while the tree is being built stays as it was. `fluidui.Text(name.Get())`
shows the name as it was when the window opened. `fluidui.Text("").BindText(name)`
follows it.

## Property

A `fluidui.Property` holds one value of any type:

```go
count := fluidui.NewProperty(0)

count.Set(5)
n := count.Get() // 5
```

- `Set` stores the value and tells whoever is watching. Setting a value equal to the
  current one does nothing.
- It is safe to use from any goroutine. A binding takes the change to the UI thread
  for you.
- A slice is copied, by `NewProperty`, `Set` and `Get`. Changing your slice afterwards
  does not change the property.
- The copy is shallow. A map, a pointer, and whatever the items of a slice point to are
  shared with the property.

`Get` followed by `Set` is two steps. If two goroutines both add one to a count this way,
one addition can be lost. `Update` does the read and the write as one step, safe from any
goroutine:

```go
count.Update(func(n int) int { return n + 1 })
```

The function runs while the property is locked, so keep it quick, and do not use the same
property inside it.

### Watch a property

`Watch` calls your function after each change. It returns a function that stops it:

```go
cancel := count.Watch(func(n int) {
	log.Println("count is now", n)
})
defer cancel()
```

- It is not called for the value the property has when you start watching.
- It runs on the goroutine that called `Set`. When a control wrote the value, that is the
  UI thread. Keep it quick, and do not touch widgets from it.
- If several goroutines set the property, calls can arrive out of order. Call `Get` when
  you need the latest value.

To put a value on screen you do not need `Watch`. Bind it.

## Ref

`fluidui.Ref[T]` is anything that can be bound:

```go
type Ref[T any] interface {
	Get() T
	Set(T)
	Watch(func(T)) (cancel func())
}
```

A `*fluidui.Property` is the usual one. What `Computed`, `Mapped`, `FieldOf` and `Lens`
return is a `Ref` too, and so is a `fluidui.Nav`. You can write your own, such as a value
kept in a database. Its `Set` should not tell watchers about an equal value.

## Derived values

`fluidui.Computed` works a value out from another one. `Computed2` does the same from two:

```go
summary := fluidui.Computed(count, func(n int) string {
	return fmt.Sprintf("%d items", n)
})
greeting := fluidui.Computed2(first, last, func(a, b string) string {
	return "Hello, " + a + " " + b
})
```

- The result is a `Ref` that you can read but not write. Its `Set` does nothing.
- While something is bound to it or watching it, it works the value out again each time a
  source changes, and passes it on only if it differs. With nothing watching, it works
  the value out when you call `Get`.
- The function runs on whichever goroutine set the source or asked for the value. It
  should only compute. Do not set a property or touch a widget in it.

## Show a value as another type

`fluidui.Mapped` presents a `Ref` as another type, both ways, without keeping a copy. It
is how your own type reaches a control:

```go
type Mode string

mode := fluidui.NewProperty(Mode("light"))
choice := fluidui.Mapped(mode,
	func(m Mode) string { return string(m) },
	func(s string) Mode { return Mode(s) })
```

Bind `choice` to a `Select`, and picking an entry sets `mode`. Pass `nil` as the last
argument for a read-only value.

To edit one field of a struct, use `fluidui.FieldOf`. `fluidui.Lens` does the same where
you cannot take the address of the field: you give it a function that reads the part and
one that returns the whole with the part changed.

## Bind to elements

Each of these is a method on an element. It takes a `Ref` of the type shown.

| Method | Value | Elements | Direction |
| --- | --- | --- | --- |
| `BindText` | `string` | text and typography, label, badge, button, toggle, keyboard key, alert, dropdown button, textarea, text view, markdown view | shows |
| `BindValue` | `string` | input, textarea, prompt input, select, radio group, toggle group, tabs, combobox, command, input OTP, pagination, breadcrumb, tree view, sidebar, date picker, calendar, time picker, accordion | both ways |
| `BindValue` | `string` | dropdown menu, context menu | writes each pick |
| `BindChecked` | `bool` | checkbox, switch, toggle | both ways |
| `BindNumber` | `float64` | slider, carousel | both ways |
| `BindNumber` | `float64` from 0 to 1 | progress bar | shows |
| `BindItems` | `[]string` | select, dropdown menu, context menu, combobox, command | shows |
| `BindItems` | `[]string` | tag input | both ways |
| `BindOptions` | `[]fluidui.SelectOption` | select, dropdown menu, context menu | shows |
| `BindEnabled` | `bool` | any element | shows |
| `BindVisible` | `bool` | any element; a dialog or other overlay opens and closes | shows |
| `BindOpen` | `bool` | dialog, alert dialog, sheet, drawer, popover, hover card, collapsible, accordion | both ways |
| `BindTitle` | `string` | dialog, alert dialog, sheet, popover, hover card (a drawer takes its title from `DrawerOptions`) | shows |
| `BindDescription` | `string` | dialog, alert dialog, sheet, popover, hover card | shows |
| `BindError` | `string` | input, textarea, date picker or time picker that is in a form; empty clears it | shows |
| `BindImage` | `string`, an image source | image, avatar | shows |
| `BindMorphState` | `string` | an element with morph states | shows |
| `BindMotionVariant` | `string` | an element with `WithMotion`; call it after `WithMotion` | shows |

- A date is `YYYY-MM-DD` and a time `HH:MM:SS`. Several dates, toggles or accordion
  sections are one string, separated by commas.
- A focused text field keeps what the user is typing. It takes a new value when it loses
  focus or at the next edit.
- Binding something an element cannot show is an error, and the window does not open.
- A colour picker is not an element. It has its own `BindValue` method.

## Bind after the window is up

`fluidui.Bind` connects a widget that is already in a window. It needs the window's
`*fluidui.UI`, the widget's ID, a `Ref` and a `Target` that names what to change. Call it
on the UI thread:

```go
_, err := fluidui.Bind(ui, "status", status, fluidui.Target[string]{Name: "text"})
```

It returns a function that unbinds, and an error for an unknown ID or a widget that
cannot show the target. [Events and actions](/experimental/fluidui/events/#reach-the-window-from-your-code)
shows how to get `ui`.

## Forms

To edit a struct, bind each control to a `fluidui.FieldOf` of one property, and put them
in a `fluidui.FormOf`, which checks and submits the whole value. See
[Lists, forms and data](/experimental/fluidui/notes-app/).

## Names and secrets

`Named` keeps a property's value across a rebuild under `wails3 dev`, and `MarkSecret`
keeps it out of development recordings. See
[Keep state across a rebuild](/experimental/fluidui/rebuild-state/).

## A complete program

Press the button to count. Untick the box to hide the count.

<!-- compile: state -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const showBox = "show"

func main() {
	count, show := fluidui.NewProperty(0), fluidui.NewProperty(true)
	label := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("Pressed %d times", n)
	})
	counter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(label).BindVisible(show).FontSize(24),
			fluidui.Button("Add one").OnClick(func() {
				count.Set(count.Get() + 1)
			}),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(showBox).BindChecked(show),
				fluidui.NewLabel("Show the count").For(showBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "counter",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "counter", Width: 420, Height: 220,
		Content: window.Content(counter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- `count` and `show` are the state. `label` is derived from `count`, so nothing has to
  keep the two in step.
- The button only changes `count`. The text follows.
- The checkbox writes `show` when pressed, and `BindVisible` hides or shows the text.
- `NewLabel` with `For` makes the words part of the checkbox: pressing them ticks it.

## Common mistakes

- **Reading a value while building the tree.** `.Disabled(busy.Get())` is decided once.
  Use `BindEnabled` with a `Ref`.
- **Changing what `Get` returned and stopping there.** The property has not been told.
  Call `Set`.
- **Changing a map or a pointed-to struct in place, then calling `Set` with it.** The
  property already holds that map or pointer, so the two are equal and nobody is told.
  The same goes for a slice of pointers. Make a new value instead:

  ```go
  next := maps.Clone(scores.Get())
  next["Ada"] = 10
  scores.Set(next)
  ```

- **Doing slow work in `Watch` or in a `Computed` function.** They run on the goroutine
  that called `Set`, which may be the UI thread, and the window freezes.

Next: [Events and actions](/experimental/fluidui/events/)
