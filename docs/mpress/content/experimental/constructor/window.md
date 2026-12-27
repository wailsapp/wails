---
title: "The Constructor window"
description: "A map of Constructor's window: the top bar, the four stages and their panels, how panels dock and hide, and every keyboard shortcut."
slug: "experimental/constructor/window"
sourcePath: "experimental/constructor/window.md"
---

This page is a map of Constructor's window, to come back to when you want to know where
something is. [Using the editor](/experimental/constructor/visual-editor/) walks through
it with a project open.

@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Design: the Library of components on the left, the canvas in the middle with the view and what it is wired to, and the Inspector on the right" expand}

## The top bar

The top bar is the window's title bar, so drag any empty part of it to move the window.

- **The menu.** On Windows and Linux, the button at its left end opens the application
  menu: File, Edit, View and Help. On macOS they are in the system's menu bar.
- **The stages**, in the middle: Design, Code, Test and Deploy. A coloured dot on one says
  something about it:
  - Design: unsaved changes.
  - Code: red when the project does not compile, amber when code is unsaved.
  - Test: green while the application runs.
  - Deploy: amber while a build or package runs.

  A fifth stage, **Component**, is there while a component is open. A project that is only
  a `constructor.json`, with no Go, has Design alone.
- **The window picker**, beside the brand, when the project has more than one window.
- **On the right**, from left to right:
  - **Run**, which becomes **Stop** while the application runs.
  - **Debug**, while nothing runs, except on Deploy.
  - **Restart fresh**, while the application runs, except on Deploy, which stops it and starts it again
    with its state cleared.
  - On Test, **Show app**, which brings the running application's window forward.
  - **Save all**, which is dimmed when there is nothing to save.
  - **Appearance**: System, Light or Dark.
  - **More** (**⋯**): Project…, Settings…, Start screen…, Reset layout, the tutorials and
    What's new.

Each stage shows a hint when you arrive at it, such as "Drag components into your window ·
Double-click text to change it · Right-click for more" on Design.

## The stages and their panels

| Stage | Panels | What it is for |
| --- | --- | --- |
| **Design** | Library, Canvas, Inspector | Laying out views. Drag from the Library, select on the canvas, change in the Inspector |
| **Code** | Files, Editor, Problems | Go. The debugger's panels and the Console join Problems while you debug |
| **Test** | Console, Timeline, State | The running application: its output, what it did, and its properties now |
| **Deploy** | Deploy, Pipeline, Console; Targets in place of the last two while it is open | Naming, building, packaging and signing the application |
| **Component** | Library, Canvas, Component, Inspector | One component on its own |

### What each panel holds

What each panel holds:

- **Library**: the components to drag onto the canvas, with a search box and **New
  component…**. Its drop-down switches to **Layers**, the tree of the page.
- **Canvas**: the view, with undo, redo, zoom and **Preview**, which lets you try the
  interface as it will work. **Connections** draws what each control is wired to in Go.
  Right-click a control for Cut, Copy, Paste, Duplicate, Move earlier, Move later,
  Delete and **Make component…**.
- **Inspector**: the selected control's **Properties**, **Style** and **Motion**, the
  **Data** and **Rules** tabs for the project's data objects, the **Project** tab for the
  look and theme, and **History**.
- **Files**: the project's files. Double-click one to open it in the Editor. The
  drop-down switches to **Project**.
- **Editor**: Go files in tabs, with completion and find.
- **Problems**: a table of what does not compile, with the file and line of each; pressing a row opens it.
- **Console**: the output of Run, Build and Package, with **Clear** and **Copy**.
  Harmless warnings from GTK and GLib are folded away behind a button.
- **Timeline** and **State**: see [Test and debug](/experimental/constructor/test/).
- **Threads & Variables**, **Goroutines** and **Breakpoints**: the debugger's, also in
  [Test and debug](/experimental/constructor/test/).
- **Deploy**, **Pipeline** and **Targets**: see
  [Build, package and sign](/experimental/constructor/deploy/).

## Arrange the panels

Each stage keeps its own arrangement, and a project opens in the stage you left it in.

- Drag a tab to move it into another group, or to the edge of one to split it.
- A tab's **×** closes it. The group's tab-list button, **Reopen a tab…**, lists the open
  tabs and brings back closed ones.
- A group's menu can float it, maximise it (Ctrl+Shift+Enter, ⌘⇧Enter on macOS), set it
  to **Auto-hide**, so that it folds to a strip until you need it. Escape puts a revealed strip away, and leaves a maximised group.
- **Reset layout**, in the More menu, puts the current stage back as it came.

## Where Constructor keeps things

Constructor keeps what is yours rather than a project's in a folder of its own. In it:

- `settings.json` holds your settings.
- `panels.json` holds the layout of each stage.
- `recent-projects.json` holds the Start screen's list.
- `tour.json` holds how far you are through the tutorials.
- `agent-token` holds the key a coding agent uses to reach Constructor, readable only by you.

### Folder locations

@tabs{sync-key="platform"}
[macOS]
`~/Library/Application Support/FluidUI/Constructor`

[Windows]
`%AppData%\FluidUI\Constructor`

[Linux]
`~/.config/FluidUI/Constructor`, or under `$XDG_CONFIG_HOME` if you set it.

@end

### Use a different folder

Set `WAILS_CONSTRUCTOR_STATE` to a folder of your own to use that instead, for example to
try something without touching your Start screen.

## Keyboard shortcuts

@tabs{sync-key="platform"}
[macOS]
| Keys | What they do |
| --- | --- |
| ⌘1, ⌘2, ⌘3, ⌘4 | Design, Code, Test, Deploy. ⌘5 is Component, while one is open |
| ⌘S | Save all |
| ⌘O | Project… |
| ⌘, | Settings… |
| ⌘Z, ⌘⇧Z | Undo, redo. In a text field, the field's own |
| ⌘C, ⌘X, ⌘V | Copy, cut and paste components, on the canvas or in Layers |
| ⌘D | Duplicate the selected component |
| Delete | Delete the selected component |
| ⌥↑, ⌥↓ | Move the selected component earlier or later |
| Arrows | Move it along its parent's direction: left and right in a row, up and down in a column |
| Hold Space | Pan the canvas |
| ⌘0, ⌘⇧0 | Zoom to fit, actual size |
| ⌘=, ⌘- | Zoom in, zoom out |
| ⌘F | Find in the open file. ⌘G and ⌘⇧G go to the next and previous match |
| Control-Space | Ask for completions in the Editor |
| F5 | Debug, or continue when paused |
| ⇧F5 | Stop debugging |
| F6 | Pause |
| F9 | A breakpoint on the caret's line, in Code |
| F10, F11, ⇧F11 | Step over, into, out |
| ⌘⌃F | Full screen |
| Escape | Cancel a drag, a resize, an edit or a completion list |

[Windows]
| Keys | What they do |
| --- | --- |
| Ctrl+1, Ctrl+2, Ctrl+3, Ctrl+4 | Design, Code, Test, Deploy. Ctrl+5 is Component, while one is open |
| Ctrl+S | Save all |
| Ctrl+O | Project… |
| Ctrl+, | Settings… |
| Ctrl+Z, Ctrl+Shift+Z or Ctrl+Y | Undo, redo. In a text field, the field's own |
| Ctrl+C, Ctrl+X, Ctrl+V | Copy, cut and paste components, on the canvas or in Layers |
| Ctrl+D | Duplicate the selected component |
| Delete or Backspace | Delete the selected component |
| Alt+Up, Alt+Down | Move the selected component earlier or later |
| Arrows | Move it along its parent's direction: left and right in a row, up and down in a column |
| Hold Space | Pan the canvas |
| Ctrl+0, Ctrl+Shift+0 | Zoom to fit, actual size |
| Ctrl+=, Ctrl+- | Zoom in, zoom out |
| Ctrl+F | Find in the open file. Ctrl+G and Ctrl+Shift+G go to the next and previous match |
| Ctrl+Space | Ask for completions in the Editor |
| F5 | Debug, or continue when paused |
| Shift+F5 | Stop debugging |
| F6 | Pause |
| F9 | A breakpoint on the caret's line, in Code |
| F10, F11, Shift+F11 | Step over, into, out. F11 is full screen when not paused |
| Ctrl+Q | Quit |
| Escape | Cancel a drag, a resize, an edit or a completion list |

[Linux]
| Keys | What they do |
| --- | --- |
| Ctrl+1, Ctrl+2, Ctrl+3, Ctrl+4 | Design, Code, Test, Deploy. Ctrl+5 is Component, while one is open |
| Ctrl+S | Save all |
| Ctrl+O | Project… |
| Ctrl+, | Settings… |
| Ctrl+Z, Ctrl+Shift+Z or Ctrl+Y | Undo, redo. In a text field, the field's own |
| Ctrl+C, Ctrl+X, Ctrl+V | Copy, cut and paste components, on the canvas or in Layers |
| Ctrl+D | Duplicate the selected component |
| Delete or Backspace | Delete the selected component |
| Alt+Up, Alt+Down | Move the selected component earlier or later |
| Arrows | Move it along its parent's direction: left and right in a row, up and down in a column |
| Hold Space | Pan the canvas |
| Ctrl+0, Ctrl+Shift+0 | Zoom to fit, actual size |
| Ctrl+=, Ctrl+- | Zoom in, zoom out |
| Ctrl+F | Find in the open file. Ctrl+G and Ctrl+Shift+G go to the next and previous match |
| Ctrl+Space | Ask for completions in the Editor |
| F5 | Debug, or continue when paused |
| Shift+F5 | Stop debugging |
| F6 | Pause |
| F9 | A breakpoint on the caret's line, in Code |
| F10, F11, Shift+F11 | Step over, into, out. F11 is full screen when not paused |
| Ctrl+Q | Quit |
| Escape | Cancel a drag, a resize, an edit or a completion list |

@end

Next: [Test and debug](/experimental/constructor/test/).
