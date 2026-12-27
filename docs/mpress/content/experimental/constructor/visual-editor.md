---
title: "Using the editor"
description: "Design, Code, Test and Deploy: the stages of Constructor, and the Timeline that says what a running application did."
slug: "experimental/constructor/visual-editor"
sourcePath: "experimental/constructor/visual-editor.md"
---

Constructor has four stages, along the top of its window. Each shows the panels for one
part of the work. **Run** is there on every one, and **Debug** on all but Deploy.

@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Design: the Library of components on the left, the canvas in the middle with the view and what it is wired to, and the Inspector on the right" expand}

**Design** is the canvas. Drag components from the Library on the left onto the window,
select one to change it in the Inspector on the right, and turn on **Connections** to see
what each control is wired to in your Go.

@image{light="/assets/constructor/code-light.webp" dark="/assets/constructor/code-dark.webp" alt="Code: the project's files on the left, and a Go file open in the editor" expand}

**Code** is the workspace for Go: the project's files, an editor with tabs, and the
Problems panel, a table of what does not compile, where pressing a row opens its line.

@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Test: the Timeline of a running application, with a Save click selected and the action, property change and control it led to" expand}

**Test** has the running application's Console and its Timeline: each click, action and
property change on a time axis, and for the one you select, what it was, where its code is,
and what led to what. [Debug with the Timeline](#debug-with-the-timeline) explains it.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy: the application's identity and what Package makes on the left, with Build and Package at its foot, and on the right the Pipeline, from the views through the compile to each Linux package" expand}

**Deploy** has the application's name, identifier, version and icon, what Package makes,
and **Build** and **Package** at the foot of that panel. The Pipeline follows each step as it
runs.

## Change the view

Constructor is still open on your view. If you closed it, run this in the project folder:

```sh
wails3 constructor
```

Drag a Divider from the Library into the window, change something in the Inspector, and
press **Save all**. The running application follows. Constructor
writes the file in its own tidy order, so it will look different from what you typed,
and it picks up changes other tools make while it is open. Closing it with unsaved work
asks first, and if the file changed underneath you, Save all lets you choose which to keep.

@image{light="/assets/constructor/inspector-style-light.webp" dark="/assets/constructor/inspector-style-dark.webp" alt="The Save button selected on the canvas, and its Style tab in the Inspector: fill, size, padding, gap and border" expand}

### When changes are saved

What you change on the canvas stays there until Save all: a binding or a look changes the
design, and the file and the running application follow when you press it. Run and
Build save first. Adding a new property or action from a control's menu is the exception,
because it writes Go, so that saves the view at once as well.

### Edit the Go behind a control

To work on the Go itself, right-click a control or the page and choose **Edit code** for
an action, or **Edit file** for the whole file, and it opens in the **Code** workspace.
Save all rebuilds a running application and compiles the whole project, `main.go` included,
so a change that breaks something elsewhere says so. A file that does not parse is saved
anyway, so you can finish a fix later. Unsaved text gets one warning: Save all, or press
what you pressed again to throw it away. Saving keeps your import block as you
typed it, unless an import has to be added or dropped.

### Wire a control without JSON

Select the Save button and open Properties in the Inspector. **Events** shows that
`click` runs `preferences.save`, and **Bindings** connects properties to Go state, so
you can wire up an interface without touching JSON.

**Edit data in the Data and Rules tabs.** The Inspector's **Data** tab edits the project's data objects, the files in `views/data/`,
and writes what `wails3 edit data` writes. **New object** takes a name, offers the fields an
object of that name usually has, and makes it in one step, or takes fields after a colon.
Each object lists its fields, and a field's page has its label, type and key, and these
sections:

- the checks: a text field's choices and the most characters it may hold, a number's
  bounds, and **No two records share it**;
- what a new record starts with, typed or chosen from now, today, the choices, or yes and
  no, and **Set to now on every change**;
- a money field's currency, and for a field with choices, **Only moves forward through its
  choices**;
- **Holds a record of**, which makes the field a reference to another object, and **Shows**,
  which of that object's fields stands for the record. A field named after another object,
  such as a line's customer, offers **Make it a reference to Customer** in one press. Taking
  a reference away is refused while a computed value reads through it;
- **Used by**: every view, computed value and rule that names the field, with a
  **Go to rule** button for each rule. Remove is off while anything does.

The object itself has its locale, its computed values with the ones its fields and the
records that refer to it suggest, its samples with **Suggest samples**, which adds five that
fit, and its schedules, each read as a sentence. It lists the links its records pick many
through, such as **Picks many Course records through Enrolment**, each opening the link
object, whose page says what it links, and **Link to…** makes a new link object to another
object. With a form on a data-source selected, the Inspector's **Form** tab lists the fields
it saves and the control that edits each, offers **Add …** for each field it leaves out, and
**Pick many: Courses** for each link it does not pick through yet. Each adds the control
`wails3 edit data scaffold` would write, before the form's buttons. The **Rules** tab, beside **Data**, holds the object's rules, each as a sentence
with the controls that set it off.
[A notes app from a data file](/experimental/constructor/notes-app/) says what each of these
does. Each change is one step of Undo, and one the application would refuse is not written
and says why.

## Debug with the Timeline

Run records what the application does, and the Console says so. Open the **Timeline** tab
beside it, use the application, and each click, action and property change appears on a
time axis, in rows for Events, Actions and Properties. The Run row marks where the
application started, and a rebuild adds a second run after the first. Both tabs are in
the **Test** workspace.

### Read the Timeline

Scroll to zoom, drag to pan, and press **Fit** to see it all. An action is a bar as long as
it took, red if it failed, and an action still running is an outline. Click a record, drag
along the ruler to scrub, or use the arrow keys, Home and End. **Pause** holds new records
until you resume. Filter by kind, or by the name of a control, action or property.

### Inspect a record

The selected record shows what was sent, what came back, how long it took, the error if
there was one, and the file and line of an action. **Show on canvas** selects the control
and **Open code** opens the action's method. Beside it is a graph of what led to the
record and what it led to. Click a node to select that record. A solid line is a cause the
toolkit knows about, and **certain** marks a control writing a property through a two-way
binding. A dashed line marked **during** only means a property changed while that action
was running. Go cannot say which goroutine changed it, so it may be a coincidence, and
dotted lines marked **also** are whatever else was running. A **background** change has no
line, because nothing was running.

### Values at a record

**State** lists the property values at the selected record, so scrubbing shows how they
changed. They come from the recording. A property is listed once it has changed, and the
value it had before that comes from its first change. Values longer than 1 KiB are cut,
and only the latest 10,000 records are kept.

### Save and open traces

**Save trace…** writes what the panel holds to a file, and **Open trace…** shows such a
file with nothing running, so someone testing your application can send you one. A saved
trace is the application's real data. Password fields and anything bound to them are
never recorded, and show as redacted. A production build cannot record, and the Timeline
only follows what Run started.

### What the Timeline does not do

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

### Refused values and secrets

A value of the wrong type is refused, with the reason under its row. A secret shows as
secret, and cannot be changed.

### Values at a breakpoint

At a breakpoint the application cannot answer, so the panel shows the values from before
it stopped, and an edit waits, marked pending, until you continue or step. Saving Go while
the application is stopped first lets it run, with its breakpoints off, so it can hand over
its state. The rebuilt application gets the breakpoints back.

Next: [View files](/experimental/constructor/views/).
