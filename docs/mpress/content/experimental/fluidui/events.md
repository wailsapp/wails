---
title: "Events and actions"
description: "Respond to clicks, changes and keys, run slow work off the UI thread, and report errors."
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

There are two ways to respond to the user. A handler such as `OnClick` runs at once, on
the UI thread. An action given to `Do` waits its turn and runs off it.

| | Runs on | Use it for |
| --- | --- | --- |
| `OnClick`, `OnChange`, `OnCommit` | the UI thread | quick changes: set a property, open something |
| `Do`, `DoWith` | the window's action queue | work that may block: saving a file, calling a service |

The UI thread draws the window and handles input. A handler that blocks freezes it.

## Handlers

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick` takes a `func()`.
- `OnChange` runs each time a value changes. It takes a `func(string)`, `func(bool)` or
  `func(float64)`, to match the control. Tabs take a `func(string)` and an accordion a
  `func([]string)`. A function of any other type panics on most controls.
- `OnCommit` runs when editing ends: Enter in a single-line field, or letting go of a
  slider.
- Some elements have handlers of their own, such as `OnScroll`, `OnOpenChange` and
  `OnFileDrop`. A list has `OnRow`. `OnFileDrop` and `OnRow` run on the action queue.

A handler runs **before** bindings write the new value. In `OnChange`, use the argument.
A property bound to the same control still holds the old value. An action runs after the
write, so it reads the new one.

## Actions

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

`Do` runs its function when the control is used: a click on a button, Enter in a
single-line field, letting go of a slider, or a change to a checkbox, switch, select and
the like. An element with nothing to act on, such as a line of text, is an error.

- Each window has one queue. Actions run one at a time, in the order they happened. A
  slow one does not freeze the window, but the ones behind it wait.
- An action still running after 10 seconds shows a "Still working" toast. It carries on.
- When 256 actions are waiting, new ones are refused.

An action reads its values when it runs, which may be after the user has typed something
else. `DoWith` takes the value as it was when the button was pressed:

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## Get back to the UI

To change what is on screen from an action, or from any goroutine, set a property. The
bindings do the rest.

For something a property cannot express, such as moving focus, use `Post`. It runs a
function on the UI thread, and may be called from any goroutine:

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

`Post` returns `false` once the window has closed.

### Reach the window from your code

`ui` is the window's `*fluidui.UI`. `window.WithView` hands it to you before the window
shows:

```go
var ui *fluidui.UI

content := window.Content(form, window.WithView(func(v *window.View) {
	ui = v.UI
}))
```

Each window has its own, so give each window its own variable.

## Errors

Return an error from an action, and the user sees a toast titled "That did not work" with
the error's text. Later actions still run. An action that panics is reported the same way.

To handle failures yourself, set `OnActionError`, and return `true` to say you have told
the user. Return `false` to keep the toast. Set it before the window shows:

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

It can run on any goroutine, so only set properties or `Post` in it. It also hears the
10-second report: `errors.Is(failure, fluidui.ErrActionStalled)` tells you which it is.

Handlers such as `OnClick` return nothing. Show their failures with a property.

Work that is not an action, such as a goroutine of your own, can report its errors the same
way with `ReportError`, which is safe from any goroutine. `ui` is the window's UI, from
[Reach the window from your code](#reach-the-window-from-your-code):

```go
go func() {
	if err := syncNow(); err != nil {
		ui.ReportError("sync", err) // OnActionError hears it, or a toast shows it
	}
}()
```

## Keyboard shortcuts

For a shortcut that runs your own code, add `KeyBindings` to the window's options:

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "form", Width: 420, Height: 220,
	Content: content,
	KeyBindings: map[string]func(application.Window){
		"CmdOrCtrl+S": func(application.Window) {
			ui.Post(func() {
				ui.Enqueue(fluidui.Action{Name: "save", Run: save})
			})
		},
	},
})
```

A key binding runs on its own goroutine, not on the UI thread. `Enqueue` puts work on the
same queue as `Do`, and must be called on the UI thread, hence the `Post`. `app.KeyBinding`
and menu accelerators work too. A key that is being typed into a field is left to the
field.

`UI.OnKey` sees keys on the UI thread, before the window's key bindings. Return `true`
when you have handled one. Set it in `window.WithView`:

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

An open menu or dialog gets the key first, and so does a focused widget that handles it.
Returning `true` for a key such as Enter or Backspace takes it from the focused field.

## Wails events

A FluidUI window does not need events to change what it shows: a property does that. Wails
events are still there for what happens outside the window, as in any Wails application.
`app.Event.On` hears a custom event from a service, another window or a web page, and
`OnWindowEvent` hears a window's own events, such as focus:

```go
status := fluidui.NewProperty("Waiting")

app.Event.On("sync-finished", func(e *application.CustomEvent) {
	status.Set("Synced")
})

w := app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title:   "events",
	Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(status) }),
})
w.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) {
	status.Set("Focused")
})
```

A callback runs on a goroutine of its own, not the UI thread, so set a property in it, as
here, or use `Post`. To tell others, call `app.Event.Emit("name", data)` from an action or
a handler. A web window in the same application hears it too: see
[Web and FluidUI windows together](/experimental/fluidui/windows/#web-and-fluidui-windows-together).

## Long work, progress and cancel

A `fluidui.Job` runs long work as an action that can be cancelled and shows how far it is.
`job.Run` makes the action for `Do`. Your work gets a `context.Context` that `job.Cancel`
ends, and a function that sets `job.Progress`, from 0 to 1. `job.Running` is true while it
runs. Bind both.

The button that cancels must use `OnClick`. An action would wait in the queue behind the work
it is meant to stop. Work that stops because it was cancelled, by returning the context's
error, is not a failure, so no toast shows.

This program pretends to export a file. Tick the box first to see it fail.

<!-- compile: events -->
```go
package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const failBox = "fail"

func main() {
	job := fluidui.NewJob()
	fail := fluidui.NewProperty(false)
	status := fluidui.NewProperty("Ready")
	idle := fluidui.Computed(job.Running, func(b bool) bool { return !b })

	export := job.Run(func(ctx context.Context, progress func(float64)) error {
		status.Set("Exporting")
		const steps = 20
		for step := 1; step <= steps; step++ {
			select {
			case <-ctx.Done():
				status.Set("Cancelled")
				return ctx.Err()
			case <-time.After(200 * time.Millisecond): // the slow part
			}
			if step == steps/2 && fail.Get() {
				status.Set("Failed")
				return errors.New("the disk is full")
			}
			progress(float64(step) / steps)
		}
		status.Set("Exported")
		return nil
	})

	exporter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(status).FontSize(24),
			fluidui.NewProgress(0).BindNumber(job.Progress).Fluid(),
			fluidui.FlexRow(
				fluidui.Button("Export").BindEnabled(idle).Do(export),
				fluidui.Button("Cancel").Variant(fluidui.Outline).BindEnabled(job.Running).
					OnClick(job.Cancel),
			).Gap(8),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(failBox).BindChecked(fail),
				fluidui.NewLabel("Make it fail").For(failBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "export",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "export", Width: 420, Height: 260,
		Content: window.Content(exporter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- The work runs off the UI thread, so it can wait, and the window stays live.
- `job.Running` enables **Cancel** while it runs, and `idle` disables **Export**.
- The work waits with `select`, so it sees a cancel at once rather than after the next step.
- The returned error becomes a toast. A cancel does not.

A job is an action, so the window's later actions wait while it runs, and after ten seconds
a "Still working" toast says so. That is why `idle` disables **Export**: a second press
would wait in the queue and export again once the first finished. Closing the window does
not cancel the work: call `job.Cancel` when the window closes if it should stop.

Work that should not hold up other actions can go in a goroutine of your own, started from
`OnClick`. Report its errors with `ReportError`, as above.

Next: [Lists, forms and data](/experimental/fluidui/notes-app/)
