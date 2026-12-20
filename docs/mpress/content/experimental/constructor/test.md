---
title: "Test and debug"
description: "Run your application from Constructor, read its Console, watch its state, and debug its Go with breakpoints, stepping and values in the code."
slug: "experimental/constructor/test"
sourcePath: "experimental/constructor/test.md"
---

The **Test** stage is where your application runs. Press **Run**, on any stage, and
Constructor saves what is unsaved, builds the application and opens it in a window of its
own. While it runs, every save rebuilds it.

@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Test: the Timeline of a running application, with a Save click selected and the action, property change and control it led to" expand}

## Run

Run is `wails3 dev`, in the project's folder. The **Console** shows what it prints, and
its headline says where things are: "Starting…", "Running", or why it stopped.

- **Stop** takes Run's place while the application runs.
- **Restart fresh** stops it and starts it again with its state cleared.
- **Show app**, on Test, brings its window forward. On Windows, the system may keep it
  behind and flash its taskbar button instead.
- One command runs at a time. Run is dimmed while Build or Package runs. Pressing Build or
  Package while the application runs offers to stop it first.
- If `wails3 dev` is already running the project in a terminal, the Console says so, with
  **Stop it and run**.

If what you changed does not compile, the application keeps running its last good build.
The Console says "Running the last build that compiled", with **Open file** to go to the
problem, and **Problems**, on Code, lists every line.

If the application finds no GPU, as in a virtual machine, it stops, and the Console offers
**Use software rendering**.

## See what it did

Run also records what the application does. The **Timeline**, beside the Console, shows
each click, action and property change on a time axis, and for the one you select, what led
to it and where its code is. The **State** panel lists the application's named properties,
and you can change one while it runs. Both are explained in
[Debug with the Timeline](/experimental/constructor/visual-editor/#debug-with-the-timeline)
and [The State panel](/experimental/constructor/visual-editor/#the-state-panel).

Recording stays on your computer, and a production build cannot record.

## Debug the Go

**Debug** runs the application under [Delve](https://github.com/go-delve/delve), the Go
debugger, built without optimisations so that every variable can be read. The first time,
if Delve is missing, the Console offers **Install Delve**, which runs
`go install github.com/go-delve/delve/cmd/dlv@latest`.

To stop somewhere, open the file on **Code** and click a line number, or put the caret on
the line and press F9. Then press **Debug**, or F5, and use the application until it gets
there. Constructor moves to Code, with the line marked, and three panels open below the
editor:

- **Threads & Variables**: the goroutine that stopped, its call stack, and its locals and
  arguments. Type an expression in the box to evaluate it, or press Enter to watch it.
- **Goroutines**: every goroutine, grouped by where it is. **Show the runtime's
  goroutines** adds Go's own.
- **Breakpoints**: each breakpoint, with a box to turn it off and **×** to remove it.
  Select one to make it conditional ("Stop only when this is true, such as count > 3"),
  to stop only after so many passes, or to log a message and carry on.

While paused, values appear beside the code, and resting the pointer on a name shows its
value. **Settings** can turn either off.

| Key | What it does |
| --- | --- |
| F5 | Debug, or continue when paused |
| Shift+F5 | Stop |
| F6 | Pause |
| F9 | Breakpoint on the caret's line |
| F10 | Step over |
| F11 | Step into |
| Shift+F11 | Step out |

**Pause on panics**, in the debugger's toolbar and in Settings, stops at a panic before
the application dies, so you can see why.

If you save while paused, the application has to run on for its state to be kept, so
breakpoints are off until the rebuilt application starts.

## Try a size

The application's window size is set in Design. Select the window and, in the Inspector,
choose a **Viewport preset**, from "Compact desktop · 800 × 600" to "Phone · 390 × 844"
and "Tablet · 820 × 1180", or type a width and height. **Rotate orientation** swaps them.
Window sizes are in logical pixels.

Next: [Build, package and sign](/experimental/constructor/deploy/).
