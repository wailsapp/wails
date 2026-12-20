---
title: "Known limits"
description: "What this early preview does not do yet, and moving an older project across."
slug: "experimental/fluidui/what-to-expect"
sourcePath: "experimental/fluidui/what-to-expect.md"
---

This is an early preview, and the file formats may change.

## Editing and toolkit limits

- **Lists in Go:** the rows of `fluidui.List` and `fluidui.TableOf` are all one height, that of
  the tallest shown so far.
- **Mixing:** Constructor draws a Go element as a placeholder, and does not edit Go-built UI.
  Eject has no way back.
- **Custom drawing:** components combine existing controls. To paint your own, `Widget`
  and `Renderer` are public, but they are not stable yet.
- **New state needs Go:** a component can use properties your application already has,
  but a new one means editing Go and a rebuild.

## Linux desktops

- **Linux with no desktop session:** GTK waits about 25 seconds for the desktop portal when
  nothing can start it, as over SSH or on a bare X server, so Constructor and each run of an
  application take that long to open. A desktop starts the portal, and they open in seconds.
- **Translucent windows on Linux:** the desktop blurs what is behind a translucent window
  only where the compositor offers it, which we have seen on KDE Plasma 6.8 with GTK 4.24.
  Elsewhere, on GNOME or an X11 session, a sidebar in one is a tint that lets the desktop
  show through unblurred. macOS shows its frosted glass, and Windows 11 its Mica. See [How a window looks](/experimental/fluidui/windows/#how-a-window-looks).
- **Tray icons on GNOME:** GNOME shows no tray icons without the AppIndicator extension,
  so the `fluid-tray` template's icon does not appear there until it is installed. KDE shows
  them as they are.
- **Global shortcuts on Wayland:** the desktop may refuse a shortcut that works while
  another application has the focus, as `app.GlobalShortcut` registers, and says so only
  after the application has started, through `ErrorHandler`. Under `wails3 dev` on KDE it is
  refused with "An app id is required". The `fluid-launcher` template notices, and Esc then
  quits it rather than hiding it, so it is never left hidden with no way back.

## Views, phones and tablets

- **`dropzone` and `database-form`:** these do not run in a view yet, so the Library
  does not offer them.
- **Phones and tablets:** nothing has run on an Android device yet, and on an iPhone only
  typing and installing have been tried: an application installed there has not yet been
  seen to launch, and keeping a field clear of the keyboard has not run on one. Rotating an
  Android device drops a field's selection, and undo there goes back a letter at a time. An
  iPad window floating over others keeps the status bar's text white. Only the first window
  shows, and a system web view inside a FluidUI window does not show yet: see
  [Phones and tablets](/experimental/fluidui/mobile/).

## Signing on macOS

- **Signing:** `wails3 package` signs a macOS app ad hoc. That runs on your own Mac, but
  someone you send it to sees a dialog titled "Not Opened", saying Apple could not verify
  the app, with only **Move to Trash** and **Done**. System Settings > Privacy & Security
  then lists the app with an **Open Anyway** button; we have seen it offered, and have not
  checked that pressing it opens the app. The real answer is a Developer ID certificate and
  notarisation: put them under `signing` and `notarization` in the `darwin` block of
  `wails.yaml`, then run `wails3 sign`.

## GNOME on Wayland

- **A covered window stops drawing.** GNOME stops asking a window that nothing shows for
  new frames, so an MCP automation tool that needs a frame, such as a screenshot, cannot
  run while another window covers the application's. Uncover it first.
- **`raise_window` cannot bring a window forward.** GNOME's focus-stealing prevention
  refuses a request from the application itself, so the window stays where it is.
- **The clipboard is private to the session.** Under MCP automation, what a tool copies
  or pastes stays inside the session by default and does not touch the desktop clipboard.

## Older projects

### Made before FluidUI

Early-access builds of FluidUI used the names "GPU UI" and "Aurora". A project made with one of them imports
`github.com/wailsapp/wails/v3/pkg/ui` and stops building. One command moves it across:

```sh
wails3 migrate fluidui --dry-run   # list what would change
wails3 migrate fluidui
```

It rewrites the imports and every use of the package, as `fluidui.Text` for `ui.Text`,
and leaves a variable called `ui` alone. `app.Window.NewGPUWindow` becomes `NewFluidWindow`
and `application.GPUWindowOptions` `FluidWindowOptions`. It also fixes go.mod's paths into
the toolkit, the environment variables (`WAILS_AURORA_MCP` is now `WAILS_FLUIDUI_MCP`, and
`GPU_UI_` settings start `FLUIDUI_`), the template names (`gpu-starter` is `fluid-starter`)
and the project's Markdown. Run `wails3 edit sync` afterwards if the project has views.

To have an AI agent do it, and check its work, give it what `wails3 migrate fluidui
--prompt` prints. It runs the command, builds, finds what the command cannot see in comments
and scripts, and compares a `wails3 shot` from before with one from after.

### Made before FluidUI windows

A window is now opened the way Wails opens any other. `view.NewWindow` and
`view.WindowOptions` have gone, so a project made before that stops building, with
`undefined: view.NewWindow` and nothing to say why. Replace the call with this line:

```go
app.Window.NewFluidWindow(application.FluidWindowOptions{Content: view.Content(page)})
```

An `OnError` moves to `view.Content(page, view.OnError(handler))`, and a title or size
goes in `FluidWindowOptions`.

### Taskfile and build files

A project made before native projects used Wake has a `Taskfile.yml` and `build/config.yml`,
and goes on building with them: Build, Package, Run and the Deploy page all still work, and
nothing moves a project without being asked. Those files do not update themselves, so if a
task behaves differently from this guide, compare them with `wails3 init`'s from before.

`wails3 migrate` does not yet carry such a project across: it treats the native Taskfile as
customised, and tells you to keep it. To move one by hand, make a new project with `wails3
init`, then copy in your `main.go`, `views/` and pictures, and your name and version.

Next: [Backgrounds](/experimental/fluidui/backgrounds/).
