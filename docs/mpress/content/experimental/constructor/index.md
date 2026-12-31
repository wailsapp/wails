---
title: "Constructor"
description: "Lay out views visually with Constructor, wire them to Go, and build and package the application, on the FluidUI toolkit."
slug: "experimental/constructor"
sourcePath: "experimental/constructor/index.md"
---

@note{type="caution" title="Experimental"}
Constructor is an experiment, so expect the file formats to change between releases. There is
nothing to turn on first: `wails3 constructor` turns FluidUI on for itself and for the
projects it makes.

@end

Constructor is the visual editor for views: screens described in plain JSON files, made of
the same widgets as [FluidUI](/experimental/fluidui/) applications written in Go.
It runs on macOS, Windows and Linux, because it uses Go, gopls and a debugger on your
computer. The applications it makes can also run on [phones and tablets](/experimental/fluidui/mobile/).

This page assumes the `hello` project from
[Create an application](/experimental/fluidui/#create-an-application) is beside you, and
the [commands](/experimental/constructor/commands/) and
[what to expect](/experimental/fluidui/what-to-expect/) there apply here too.

## Open Constructor

Constructor is a visual editor for views, the JSON files that [View files](/experimental/constructor/views/) describes. It is a
quick way to lay out a screen, on the same toolkit and the same widgets as your Go. It
does not edit Go-built UI, so it has nothing to open in `hello`, and says so.

### What it needs to compile

Constructor is a Wails application, compiled on your machine the first time it runs. If
what it needs is missing, it says so.

@tabs{sync-key="platform"}
[macOS]
It needs the Xcode Command Line Tools:

```sh
xcode-select --install
```

[Windows]
It needs nothing else, and no compiler.

[Linux]
It needs no compiler, and only GTK 4, not WebKitGTK.

@end

### Start Constructor

Move out of `hello` and start Constructor:

```sh
cd ..
wails3 constructor
```

If `wails3` prints its list of commands instead, an older `wails3` comes first on your
`PATH`. `wails3 version` says which one
runs, and `which -a wails3` (`where.exe wails3` in PowerShell) lists every copy.

### The Start screen

The first time, this compiles Constructor, which takes a minute. Then the Start screen opens.
The first time it has the tutorials, and under them the templates, each a picture of its
window. Once you have projects, they come first, with the templates beside them.

@image{light="/assets/constructor/start-light.webp" dark="/assets/constructor/start-dark.webp" alt="The Start screen the first time: a welcome, the six tutorials, and the templates as pictures of their windows" expand}

The templates come in three tabs: **Starters** to begin from, **Layouts**, and **Examples**.

@image{light="/assets/constructor/start-examples-light.webp" dark="/assets/constructor/start-examples-dark.webp" alt="The Start screen with the Examples tab open, a picture of each example's window" expand}

### Create a project

Choose **Settings**, name the project `prefs` and press **Create project**. You can see the
path it will use before you commit to it, and pick a look: the dialog pictures the template
in the look you choose. The project is
created with a Git repository and a first commit, and opens in Constructor straight away.

@image{light="/assets/constructor/new-project-light.webp" dark="/assets/constructor/new-project-dark.webp" alt="The New project dialog: a picture of the template in the look chosen, beside a name, the folder it goes in, the template and the look, and a Git repository" expand}

### Run the application

You do not need a terminal to run it. Press **Run** in Constructor's toolbar.

A window called Preferences opens behind Constructor, so you stay where you are working.
Switch to **Test** and press **Show app** to bring it forward. The first build takes a little longer. Leave it
running for the rest of the tutorial. If your code does not compile, the error appears in
the Console with a button that opens the file at that line in Constructor's Code workspace,
the application stays open, and it rebuilds when you fix it. Closing the window ends the run.

### Window position and size

Each Run after the first, and `wails3 dev` in a terminal, puts the window back where you
left it, at that size. A rebuild does the same, and the window takes focus only if it had
it. A first `wails3 dev` in a terminal opens in front, as any application does. Change a
window's **Width** or **Height** in the Project tab and that size wins once the application
has it: saved state only keeps what you dragged.

### What Constructor can do

This is what Constructor can do for you:

| In Constructor | What it does |
| --- | --- |
| **Run** and **Stop** | Save everything, then start the application with live reload, or stop it. The same as `wails3 dev`. A rebuild keeps what the application held. See [Keep state across a rebuild](/experimental/fluidui/rebuild-state/) |
| **Restart fresh** | While the application runs, stop it and start it again with nothing kept |
| **Build** | Make the application in `bin/`. The same as `wails3 build` |
| **Package** | Make what you hand to someone, and list it with **Open** and **Reveal** for each. The same as `wails3 package` |
| **Show app** | While the application runs, bring its window forward. If Windows refuses, the status says so and the taskbar button flashes |
| **Code** | The workspace for Go: an editor, and a list that reaches every Go file in the project, `main.go` included |
| **Console** | The running application's output, its logs, and compile errors. **Open built app** runs what Build or Package made, and **Reveal** selects it in a file manager |
| **Timeline** | What the running application did, and why: events, actions and property changes on a time axis. See [Debug with the Timeline](/experimental/constructor/visual-editor/#debug-with-the-timeline) |
| **State** | The running application's named properties and their values. Type a new value and press Enter to change one while it runs. See [The State panel](/experimental/constructor/visual-editor/#the-state-panel) |
| **Preview** | Try the interface on the canvas instead of editing it. Its forms and row buttons save to the view's data files' samples in memory, through their rules, its schedules run, and **Undo in Preview** steps back through them. Your Go only runs after **Run** |
| **Deploy** | The application's name, version, identifier and icon, what Package makes, and a **Pipeline** that follows Build and Package step by step. Click a finished step to reveal what it made, or a failed one to see the Console. Pinch or Ctrl-scroll to zoom it |
| The **Project** tab in the Inspector | The look, the window's title and size, and new views, components and themes. With a project theme chosen as the look, its primary colour, background and corner radius are edited here, written to the theme file and shown on the canvas as you change them |
| Right-click a project component in the Library | **Edit**, **Clone…** or **Delete…** it. Delete says first what it will do, and Undo in Design brings the component back. The info button on a row shows its preview, with Edit and Delete there too |
| Right-click a control, on the canvas or in Layers | Connect it without touching JSON: **On click…** chooses or creates an action, and **Bind text…** chooses or creates a property. The same menu has **Edit code**, **Go to definition**, and **Make component…**, which puts a new component in the control's place, with its text as properties and its events and bindings still connected. Undo brings the control back, and the component stays in the Library |
| **Edit code** | Open an action's Go in the **Code** workspace. It saves to `views/`, and tells you whether it compiles |

Use Run or `wails3 dev`, not both, because a project runs once. If `wails3 dev` is already running
it, Run says so and offers to stop it, and a second `wails3 dev` refuses to start. Closing
Constructor stops what it started, and asks first.

### The same from a terminal

Constructor does nothing the command line cannot. Underneath, the Start screen ran:

```sh
wails3 init -n prefs -d . -t fluid-views -mod prefs -productname prefs --look borealis
```

Use that yourself if you prefer, or in a script. `wails3 init -l` lists the templates:
`fluid-views` is Settings, `views-blank` is one page with one Go property and one
action, and `fluid-starter` is Blank Go. In a folder that holds a project, `wails3 constructor` opens it, as `wails3 edit`
does. Add `--start` for the Start screen instead, and give it a path to begin New Project
there.

### Example projects

The **Examples** tab on the Start screen has eight small finished applications, each with
sample data and a README saying what to look at. In a terminal they are templates like any
other:

| Template | What it is | What it shows |
| --- | --- | --- |
| `demo-notes` | Notes with search, an editor and Save | Lists, text, a custom component, saving to disk |
| `demo-tasks` | A three-column task board | Drag and drop, reordering, a dialog with a form, Go inside a view |
| `demo-dashboard` | A sales dashboard with live figures | Charts bound to Go, a goroutine feeding properties, a custom element |
| `demo-chat` | A chat that answers from a bundled bird guide | A conversation that follows as it grows, streaming text, motion |
| `demo-gallery` | An image gallery with favourites | Images, a virtual grid, a details panel, a full-size dialog |
| `demo-settings` | Settings with live skins, light and dark, and accents | Validated forms, theme files, saving to disk |
| `demo-contacts` | An address book with search, groups and favourites | A data file with checks and a rule, a table that edits a record in a form beside it, with no Go |
| `demo-expenses` | An expenses log with VAT and a Paid back button | Computed values, formatted columns, a row button that runs a rule, and CSV export |

### Blank Go and layouts

**Blank Go**, under **Starters**, is the project from
[Create an application](/experimental/fluidui/#create-an-application). Constructor makes it, then
stays on the Start screen and tells you where to go next, because it has no views to draw.

The **Layouts** tab has six more projects written in Go, each a common shape of application
already laid out: a translucent sidebar, a tray application, a navbar over a sidebar, a list
beside its details, a step-by-step setup and a command launcher. Choose one and Constructor
makes it as it makes Blank Go.
[Start from a layout](/experimental/fluidui/#start-from-a-layout) says what each one is.

## What's new

The first time you start Constructor after an update, a **What's new in FluidUI** window
lists what changed. It shows once for each set of notes. To read it again, choose
**Help**, **What's New in FluidUI**.

## Next

1. [Using the editor](/experimental/constructor/visual-editor/): the four stages, changing
   a view while the application runs, and the Timeline.
2. [The Constructor window](/experimental/constructor/window/): every panel, where things
   are kept, and the keyboard shortcuts.
3. [View files](/experimental/constructor/views/): what a view is, and editing one by hand.
4. [Connect views to Go](/experimental/constructor/go/): properties, actions, forms, lists
   and data, and mixing Go with views.
5. [A notes app from a data file](/experimental/constructor/notes-app/).
6. [Components and themes](/experimental/constructor/components-themes/) of your own.
7. [Work with an AI agent](/experimental/constructor/agents/).
8. [Test and debug](/experimental/constructor/test/): Run, the Console, breakpoints and
   stepping.
9. [Build, package and sign](/experimental/constructor/deploy/): the application's
   identity, packages for each system, signing and the Pipeline.
10. [Backgrounds, shadcn import, motion, windows and builds](/experimental/constructor/more/): backgrounds, shadcn/ui, motion, more
   windows and building.
11. [Settings, tutorials and the Start screen](/experimental/constructor/settings/).

## Tell us what you find

Constructor is an experiment, so we want to hear how it goes. Post in the
[Experiments category on GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments).
Say what you tried, what happened and your platform. Screenshots help.
We especially want to hear where this guide stopped working, and what you tried to build
that you could not.
