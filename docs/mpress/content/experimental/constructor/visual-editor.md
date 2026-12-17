---
title: "Using the editor"
description: "Design, Code, Test and Deploy: the stages of Constructor, and the Timeline that says what a running application did."
slug: "experimental/constructor/visual-editor"
sourcePath: "experimental/constructor/visual-editor.md"
---

Constructor has four stages, along the top of its window. Each shows the panels for one
part of the work, and **Run** and **Debug** are there on every one.

![Design: the Library of components on the left, the canvas in the middle with the view and what it is wired to, and the Inspector on the right](/assets/constructor/design-dark.webp?theme=dark)
![Design: the Library of components on the left, the canvas in the middle with the view and what it is wired to, and the Inspector on the right](/assets/constructor/design-light.webp?theme=light)

**Design** is the canvas. Drag components from the Library on the left onto the window,
select one to change it in the Inspector on the right, and turn on **Connections** to see
what each control is wired to in your Go.

![Code: the project's files on the left, and a Go file open in the editor](/assets/constructor/code-dark.webp?theme=dark)
![Code: the project's files on the left, and a Go file open in the editor](/assets/constructor/code-light.webp?theme=light)

**Code** is the workspace for Go: the project's files, an editor with tabs, and the
Problems panel, which lists what does not compile with a button to each line.

![Test: the Timeline of a running application, with a Save click selected and the action, property change and control it led to](/assets/constructor/test-dark.webp?theme=dark)
![Test: the Timeline of a running application, with a Save click selected and the action, property change and control it led to](/assets/constructor/test-light.webp?theme=light)

**Test** has the running application's Console and its Timeline: each click, action and
property change on a time axis, and for the one you select, what it was, where its code is,
and what led to what. [Debug with the Timeline](#debug-with-the-timeline) explains it.

![Deploy: the application's identity and what Package makes on the left, with Build and Package at its foot, and on the right the Pipeline, from the views through the compile to each Linux package](/assets/constructor/deploy-dark.webp?theme=dark)
![Deploy: the application's identity and what Package makes on the left, with Build and Package at its foot, and on the right the Pipeline, from the views through the compile to each Linux package](/assets/constructor/deploy-light.webp?theme=light)

**Deploy** has the application's name, identifier, version and icon, what Package makes,
and **Build** and **Package** at the foot of that panel. The Pipeline follows each step as it
runs.

## Change the view

Constructor is still open on your view. If you closed it, run this in the project folder:

![The Save button selected on the canvas, and its Style tab in the Inspector: fill, size, padding, gap and border](/assets/constructor/inspector-style-dark.webp?theme=dark)
![The Save button selected on the canvas, and its Style tab in the Inspector: fill, size, padding, gap and border](/assets/constructor/inspector-style-light.webp?theme=light)

```sh
wails3 constructor
```

Drag a Divider from the Library into the window, change something in the Inspector, and
press **Save all**. The running application follows. Constructor
writes the file in its own tidy order, so it will look different from what you typed,
and it picks up changes other tools make while it is open. Closing it with unsaved work
asks first, and if the file changed underneath you, Save all lets you choose which to keep.

What you change on the canvas stays there until Save all. A binding or a look changes the
design, and the file and the running application follow when you press it. Run and
Build save first. Adding a new property or action from a control's menu is the exception,
because it writes Go, so that saves the view at once as well.

To work on the Go itself, right-click a control or the page and choose **Edit code** for
an action, or **Edit file** for the whole file, and it opens in the **Code** workspace.
Save all rebuilds a running application and compiles the whole project, `main.go` included,
so a change that breaks something elsewhere says so. A file that does not parse is saved
anyway, so you can finish a fix later. Unsaved text gets one warning: Save all, or press
what you pressed again to throw it away. Saving keeps your import block as you
typed it, unless an import has to be added or dropped.

Select the Save button and open Properties in the Inspector. **Events** shows that
`click` runs `preferences.save`, and **Bindings** connects properties to Go state, so
you can wire up an interface without touching JSON.

## Debug with the Timeline

Run records what the application does, and the Console says so. Open the **Timeline** tab
beside it, use the application, and each click, action and property change appears on a
time axis, in rows for Events, Actions and Properties. The Run row marks where the
application started, and a rebuild adds a second run after the first. Both tabs are in
the **Test** workspace.

Scroll to zoom, drag to pan, and press **Fit** to see it all. An action is a bar as long as
it took, red if it failed, and an action still running is an outline. Click a record, drag
along the ruler to scrub, or use the arrow keys, Home and End. **Pause** holds new records
until you resume. Filter by kind, or by the name of a control, action or property.

The selected record shows what was sent, what came back, how long it took, the error if
there was one, and the file and line of an action. **Show on canvas** selects the control
and **Open code** opens the action's method. Beside it is a graph of what led to the
record and what it led to. Click a node to select that record. A solid line is a cause the
toolkit knows about, and **certain** marks a control writing a property through a two-way
binding. A dashed line marked **during** only means a property changed while that action
was running. Go cannot say which goroutine changed it, so it may be a coincidence, and
dotted lines marked **also** are whatever else was running. A **background** change has no
line, because nothing was running.

**State** lists the property values at the selected record, so scrubbing shows how they
changed. They come from the recording. A property is listed once it has changed, and the
value it had before that comes from its first change. Values longer than 1 KiB are cut,
and only the latest 10,000 records are kept.

**Save trace…** writes what the panel holds to a file, and **Open trace…** shows such a
file with nothing running, so someone testing your application can send you one. A saved
trace is the application's real data. Password fields and anything bound to them are
never recorded, and show as redacted. A production build cannot record, and the Timeline
only follows what Run started.

The Timeline does not re-run anything. Going back in time for real would need every action
to be a pure function of recorded inputs, or the outside world it touches to be recorded
too, and today only `fluidui.With` arguments and returned errors are captured, cut at 1 KiB. It
would also need the widget tree to be restored at a record, and a recording that is
complete rather than the latest 10,000 records.

An agent gets the same records from the `view_trace` tool. See the project's `AGENTS.md`.

## Rebuilds on the Timeline

Saving Go rebuilds and restarts the application, and the build that was running hands its
state to the one that replaces it.
[Keep state across a rebuild](/experimental/fluidui/rebuild-state/) says what comes back.
Each rebuild puts a **rebuild** record on the Run lane, and each value that could not come
back gets one too, with the reason. **Restart fresh**, beside Stop, starts the application
again with nothing kept.

## The State panel

The **State** panel, beside the Console and the Timeline, lists the running application's
named properties, with each one's Go type and value. To change one while the application
runs, type a new value and press Enter or **Set**. The value is written as JSON: `"Ada"`
with its quotes for a string, `5` for a number, `true` for a bool. The application takes
it as if a control had changed it, so what is bound to it follows. On the Timeline, the
change's cause is a **set from outside** record on the Events lane.

A value of the wrong type is refused, with the reason under its row. A secret shows as
secret, and cannot be changed.

At a breakpoint the application cannot answer, so the panel shows the values from before
it stopped, and an edit waits, marked pending, until you continue or step. Saving Go while
the application is stopped first lets it run, with its breakpoints off, so it can hand over
its state. The rebuilt application gets the breakpoints back.

Next: [View files](/experimental/constructor/views/).
