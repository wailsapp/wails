---
title: "Build and package"
description: "Build and package an application for your computer, and run one on a machine with no GPU."
slug: "experimental/fluidui/build"
sourcePath: "experimental/fluidui/build.md"
---

Run this:

```sh
wails3 build
```

The application is in `bin/`. It needs no other files, and it does not watch for changes.

## Package it

To hand it to someone, run this:

```sh
wails3 package
```

This makes a `.app` and a `.dmg` on macOS, the `.exe` and an installer on Windows, and the
program with `.deb`, `.rpm`, Arch and AppImage packages on Linux, all in `bin/`. The `.app` and
`.dmg` take the project's product name. A package this computer cannot make is skipped with
the reason, and the rest are still made. The installer is made in Go; it needs NSIS only if the project asks for what only NSIS
does, such as its own installer script. An AppImage can only be made on Linux.

### Choose package formats

Your code, views, images and themes are compiled into the application, so there are no files
to choose. What you can choose is what it is wrapped in, in `wails.yaml`:

```yaml
darwin:
  formats: [dmg]
windows:
  formats: [nsis]
linux:
  formats: [deb, rpm, archlinux, appimage]
```

Take a format out and `wails3 package` does not make it. The `.app`, `.exe` and program are always
made. Each computer reads its own list.

### What Linux packages ask for

A FluidUI window needs GTK 4.12 and nothing of WebKitGTK, so the Linux packages ask for GTK, and
an AppImage brings it. They have WebKitGTK as well when the application needs it: when it opens a
[web window](/experimental/fluidui/windows/#web-and-fluidui-windows-together), has a
[system web view](/experimental/fluidui/components-in-go/) in its layout, or is linked with
WebKitGTK. `wails3 package` says so, and why:

```text
web.go:7 opens a web window, so these packages ask for WebKitGTK or bring it: appimage, deb, rpm.
```

It finds web windows in the source that is compiled for Linux, that of other modules included. It
looks for `app.Window.New`, `app.Window.NewWithOptions` and `application.NewWindow`, and for an
updater whose window has `HTML` or `CSS` of your own, because that is a web page. In a program
without FluidUI windows, any window of the updater is one: `Window: updater.WindowNone` in its
`updater.Config{…}` turns it off, but not if it is set later. A
window inside `if runtime.GOOS == "darwin"` counts too. Put it in a file for that system, such as
`web_darwin.go`, and it does not.

Dependencies that you list in `wails.yaml` replace the usual ones, and so does a package `template`
of your own. `wails3 package` warns when the application needs WebKitGTK and neither names it. Name
it as well when the application opens a web window in a way that `wails3` misses, such as through an
interface of your own:

```yaml
packages:
  deb:
    dependencies: [libgtk-4-1 (>= 4.12), libwebkitgtk-6.0-4]
  rpm:
    dependencies: [gtk4 >= 4.12, webkitgtk6.0]
  archlinux:
    dependencies: [gtk4>=4.12, webkitgtk-6.0]
```

An AppImage has no such list. It brings WebKitGTK as well when one of these names it. A Void
package asks only for what you list: `gtk4`, and `libwebkitgtk60` for a web window.

On a computer without WebKitGTK, opening a web window ends the application, with a line in the
terminal that names the package.

The packages do not ask for GStreamer either, which [video](/experimental/fluidui/reference/components/video/)
needs. Add `gstreamer1.0-plugins-base` (deb), `gstreamer1-plugins-base` (rpm) or `gst-plugins-base`
(Arch) to the same lists, and the plugins for your kind of video. An AppImage uses the GStreamer of
the computer it runs on.

## Phones and tablets

The same project builds for iOS and Android: `wails3 build --targets ios/arm64` makes
`bin/<product_name>-ios.app` for the iOS Simulator, and `wails3 build --targets android/arm64` an AAB for Google Play. What each
needs, and how to run and sign one, is in [Phones and tablets](/experimental/fluidui/mobile/).

## Icons and the build

`build/appicon.png` is the application's icon on every platform: replace it, and the next
`wails3 package` uses it. Square, and 1024 × 1024 is best. The disk image's window shows
`build/darwin/dmg-background.png`, 540 × 380, which starts as the Wails one, so replace that
too before you hand it to anyone.

### Wake and build plans

A native project builds with Wake, the Wails build engine, and `project.native: true` in
`wails.yaml` is all it needs to. `wails3 build --plan` prints what a build would do without
doing it, and what a build generates is kept in `.wails/`, which is not in Git.

## On a machine with no GPU

A built application refuses to use a software renderer unless someone says it may. It writes
the reason to stderr at once, wherever stderr goes, and exits with status 1.
`WAILS_FLUIDUI_SOFTWARE=1` lets it run that once.

### The software rendering dialog

Started from a file manager, where nothing can read stderr, it also asks in a dialog: **Use
software rendering** starts it again, and it remembers that for this application, in
`Wails/software-rendering` in your user config folder. Delete the file there to be asked
again. The choice only lets it accept a software device. If the computer has a GPU, it uses
the GPU. There is no dialog when stderr is a terminal, a pipe or a file, or with `CI` or
`SSH_CONNECTION` set, or with no display, and SIGTERM or SIGINT ends one that is waiting.
On Windows, a built application run from PowerShell prints its reason after the prompt, and
PowerShell does not see its exit status.
macOS has no software renderer to offer.

Next: [Phones and tablets](/experimental/fluidui/mobile/).
