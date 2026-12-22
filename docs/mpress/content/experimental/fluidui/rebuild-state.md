---
title: "Keep state across a rebuild"
description: "What wails3 dev hands from the build that was running to the one that replaces it, what it leaves out, and how to start with nothing kept."
slug: "experimental/fluidui/rebuild-state"
sourcePath: "experimental/fluidui/rebuild-state.md"
---

When you save a Go file, `wails3 dev` rebuilds the application and starts the new build.
Before the old one stops, it hands its state to the new one. The new window opens with
the values you entered, the tab you were on, where you had scrolled, and where the caret
was.

This happens only under `wails3 dev`, and Constructor's **Run**, which uses it. Saving a
view file does not rebuild at all, so nothing is lost then either: see
[View files](/experimental/constructor/views/). A built application keeps nothing.

## Try it

Start the starter application with `wails3 dev`, type your name into the field, and
press **Greet**. Then change `"Greet"` to `"Say hello"` in `main.go` and save. The
application restarts with your name still in the field and the greeting still showing,
and the terminal says:

```text
[backend] Kept 2 values and 2 widget states across the rebuild
```

The two values are the field's text and the greeting. The two widget states are the
caret in the field and the focus, still on the button.

## Properties come back by name

A property comes back when it has a name. A property gets one in either of two ways.

- **Binding it to a control names it** after the control's ID and what the binding sets.
  `fluidui.Input().ID("name").BindValue(name)` names the property `name.value`. The
  starter's controls have no IDs, so they are named by their place: its field's property
  is `@flex1/input1.value`, and its heading's is `@flex1/text1.text`. A name by place
  changes when the control moves, such as when another field goes above it, so give a
  control an ID if its value must survive that. A property bound to several controls
  keeps the first name.
- **`Named` names a property that nothing binds**, such as a count your code keeps:

```go
count := fluidui.NewProperty(0).Named("count")
```

A property with no name starts again from the value `main` gives it.

A `fluidui.Nav`, which holds the page the user is on and their back and forward history,
comes back the same way, once it is bound to a control.

### Changing the code

Each property's starting value is the value the code gives it, such as the `0` in
`fluidui.NewProperty(0)`. A property comes back only if its starting value is the same in
both builds.

| You change | After the rebuild |
| --- | --- |
| Nothing about the property | It has the value it had |
| Its starting value, say `fluidui.NewProperty(0)` to `fluidui.NewProperty(5)` | It starts at 5, so your edit shows |
| A field of the struct it holds, added or removed | It usually starts at its new starting value, because that changed too |
| Its type, say `int` to `string` | It starts at its starting value, and the terminal says `count: its type changed from int to string, so it started fresh` |
| You add a property | It starts at its starting value |

## What you did to the window comes back by ID

Every widget has an ID: the one you give it with `.ID(...)`, or else one from its place in
the window, such as `@flex1/input2`. Within each window, what you did to a widget comes
back to the widget with the same ID:

- where a scroll area was scrolled
- which widget had the focus
- the caret and selection in a text field
- the value of a control that nothing binds, if its starting value is the same in both
  builds

| Control | Its value |
| --- | --- |
| Input, Textarea | The text |
| Checkbox, Switch, Toggle | Ticked or not |
| Slider | The number |
| Select | The choice |
| Radio group, Pagination | The choice |
| Tabs | The tab on show |
| Collapsible, Accordion | Which are open |

### How a control is restored

A control that comes back is set the way a person would set it, so your code hears it:
an `OnChange` or `OnOpenChange` handler runs, and a search box filters again. A control
that a binding fills gets its value from its property instead, which comes back by
name.

### Late widgets and window names

A widget that the window adds after it opens, such as a row a list adds as its data
arrives, gets its state back when the new build adds it.

Windows are told apart by name, then by title. Two open windows with one name are kept
in the order they opened, as `Notes` and `Notes (2)`.

## What is never kept

- A property with no name. Give it one with `Named`.
- A secret: a property bound to a password field, or one marked with `MarkSecret`. A
  password field keeps no caret or selection either.
- A computed value, made with `fluidui.Computed`. It is worked out again from what it follows.
- A value that does not come back the same once written out as JSON, such as one holding
  a pointer or a function. State passes between the builds as JSON, in memory, and is
  never written to disk.
- Two properties with the same name, such as one that each of two windows makes for
  itself and binds to a control with the same ID. Neither is kept, and the terminal says
  `count: two properties have this name, so neither was kept; give one its own with Named`.
- Anything that is not a value: open files, network connections, goroutines.
- A web page's state. The frontend dev server's own reload covers that.

The terminal says what could not be kept once a session, not on every save.

## When a value does not come back

Look in the terminal first: anything that could not be kept is said there the first
time. Then check:

1. **Does the property have a name?** Bind it to a control, or call `Named`.
2. **Did its starting value change?** Then the new starting value is meant to show.
3. **Does the widget have the same ID in both builds?** An ID built from a counter or a
   random value is new each build.
4. **Is it a secret?** Secrets never come back.

### When the old build is slow

When the build that was running does not answer within 1.5 seconds, the new one starts
with nothing kept, and the terminal says
`the build that was running did not answer in time (paused in a debugger?), so this one started fresh`.
That happens when the application is stopped at a breakpoint, or too busy to answer.
Constructor lets an application stopped at a breakpoint run before it rebuilds, so its
state is kept.

### Windows and mobile

On Windows the running build stops before the new one starts, so its state is taken
just before it stops. It comes back the same way.

Phones and tablets keep nothing: the application runs on the device, out of reach of
`wails3 dev`.

## Start with nothing kept

| To | Do |
| --- | --- |
| Restart once with nothing kept | Type `n` and press Enter in the `wails3 dev` terminal |
| Keep nothing for a whole session | Run `wails3 dev --fresh` |
| Restart with nothing kept in Constructor | Press **Restart fresh**, beside Stop |

## See and change values while it runs

The same names let you see and change a running application's properties without a
rebuild. Constructor's **State** panel lists them: see
[The State panel](/experimental/constructor/visual-editor/#the-state-panel). An AI agent
does the same through the application's tools: see
[Screenshots and AI agents](/experimental/fluidui/agents/).

Next: [Known limits](/experimental/fluidui/what-to-expect/).
