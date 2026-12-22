---
title: "FluidUI"
description: "Build a native desktop application in Go with no web frontend: one Go file, drawn by the GPU, that an AI agent can see."
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="A sales dashboard drawn by FluidUI: stat tiles, a line chart, a donut chart, a bar chart and a table of recent orders, in the dark theme" expand}

*The `demo-dashboard` example, drawn on the GPU. `wails3 init -n dashboard -t demo-dashboard` makes one of your own.*

@note{type="caution" title="Experimental"}
FluidUI is an opt-in experiment. It is off until you [turn it on](#turn-it-on), and its
APIs and file formats may change between releases.

@end

FluidUI lets you build a native desktop application in Go
with no web frontend. You write
the whole interface by hand in one Go file, the GPU draws it, and an AI agent can do the
same and look at what it made.

**This guide takes about 15 minutes.** You will install the toolkit, create an
application, read its code line by line, write a notes app in one file, change how it looks,
let an agent see it, and build it. Views, the same widgets described in plain files, and
[Constructor](/experimental/constructor/), the visual editor for them, are optional and
have a page of their own.

## Requirements

You need [Go 1.26](https://go.dev/dl/) or later and Git. Go downloads any newer toolchain
it needs by itself. The renderer, a patched Ebitengine, and the text shaper are part of the
toolkit, so there is nothing else to install or prepare. If Go is missing, `wails3` says so
and where to get it. Install it, open a new terminal and run the command again.

### System requirements

What else your system needs:

@tabs{sync-key="platform"}
[macOS]
The Xcode Command Line Tools:

```sh
xcode-select --install
```

[Windows]
Nothing else. No C compiler.

[Linux]
A C compiler, `pkg-config`, and the GTK 4 and WebKitGTK 6.0 development packages. On
Ubuntu or Debian:

```sh
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

`wails3 doctor` lists them for your distribution.

GPU windows need GTK 4, so `wails3` refuses `-tags gtk3` on these projects.

@end

`wails3 build`, `wails3 dev` and Constructor build your projects with cgo on macOS and Linux,
as they do a web project, and without it on Windows. Building for another system works as it
does for a web project: from macOS or Linux with Docker or Podman, and from Windows only for
Windows, since the containers do not run there. Constructor's **Tools** tab says what is
missing.

A plain `go build` works too.

To build without cgo, with no C compiler or development packages, set `CGO_ENABLED: "0"` on
each macOS and Linux target in `wails.yaml`. Phones always build with cgo, so it goes on the
desktop targets rather than the whole build:

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

Those targets then use the Go-only backend, which builds and packages them from any other
system without a container, Windows included. A target left out keeps cgo. A project that
imports a package written with cgo can't build this way.

### Phones and tablets

To run on a phone or tablet as well, which is optional, you need Xcode on a Mac, or the
Android SDK, NDK and a JDK. See [Phones and tablets](/experimental/fluidui/mobile/).

### Check your setup

`wails3 doctor` shows what it finds. Run it inside a FluidUI project and it marks npm, which
only web projects use, as not needed, and does not count it against being ready. Run
elsewhere, it asks for npm too.

### Machines with no GPU

Views are drawn by the GPU. In a Windows or Linux virtual machine with no GPU, run this in
every terminal you use, or the application refuses to start and tells you why. macOS has no
software renderer, so it needs a GPU.

@tabs{sync-key="platform"}
[Windows]
In PowerShell:

```powershell
$env:WAILS_FLUIDUI_SOFTWARE = "1"
```

[Linux]
```sh
export WAILS_FLUIDUI_SOFTWARE=1
```

@end


Constructor's Console offers the same switch as a button when your application refuses,
and a built application started from a desktop offers it in a dialog: see
[Build and package](/experimental/fluidui/build/).

## Turn it on

FluidUI is an experiment, so `wails3` leaves it off until you ask. Install `wails3` the
usual way:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

Making a project from a FluidUI template is how you opt in:

```sh
wails3 init -n myapp -t fluid-starter
```

The project's `wails.yaml` says it is a FluidUI project (`native: true`), so in that
folder `wails3 build`, `wails3 dev`, `wails3 edit` and `wails3 constructor` work with
nothing else to set. An application you build with FluidUI runs on any computer, with no
setting at all.

`wails3 constructor` works anywhere, with nothing to set. To see the FluidUI templates in
`wails3 init -l`, set `WAILS_EXP_FLUIDUI`. For Bash or Zsh:

```sh
export WAILS_EXP_FLUIDUI=1
```

In PowerShell on Windows:

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

Setting it to `0` or `false` turns FluidUI off, in projects and for `wails3 mcp` too.
`wails3 constructor` is the exception: it always turns FluidUI on. Without a FluidUI
project or the setting, nothing about your existing projects or workflow changes.

FluidUI projects build with [Wake](/experimental/yaml-builds/), the same opt-in build
system, and `wails3` turns that on for them automatically. You do not set
`WAILS_EXP_USE_WAKE` yourself.

### Check your PATH

If Wails is already installed, check which `wails3` runs. An older one earlier on your
`PATH` does not know `constructor` or `edit`, and it does not say so: it prints its help
and exits as if nothing were wrong. Put Go's bin folder first, and check:

@tabs{sync-key="platform"}
[macOS]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

[Windows]
In PowerShell:

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
wails3 version
```

[Linux]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

@end

If `wails3` is not found, or is not the one you just installed, the `PATH` line did not
apply to this terminal. `which -a wails3` (`where.exe wails3` in PowerShell) lists every
copy in the order they are tried.

## Create an application

Make a project:

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

### The first run

The first time, `wails3 init` resolves the Go modules, and the first build compiles the
toolkit, so this takes a minute or two. Then a window opens and asks who you are. Type a
name and press **Greet**. Leave it running for the next page.

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="The starter application: a heading that asks who you are, a name field and a Greet button" expand}

### Project files

These are the files you will work with:

| File | What it is |
| --- | --- |
| `main.go` | The whole application |
| `AGENTS.md` | Instructions for AI agents working on the project |
| `wails.yaml`, `build/` | How it builds and packages, and the pictures it uses |

### Project options

The project has a Git repository and a first commit. Add `--no-git` to leave that out,
and `--look australis` to start from the other look. `wails3 init -l` lists the rest. With
no `-t`, `wails3 init` makes the usual Wails web frontend, or the template you saved in your
Wails defaults.

### Start from a layout

These templates are `main.go` too, each with a common shape of application already laid
out, ready to fill in. Use one in place of `fluid-starter`, as in
`wails3 init -n hello -t fluid-sidebar`:

| Template | What it is |
| --- | --- |
| `fluid-sidebar` | A standard window: a sidebar of pages on the system's frosted backdrop, beside a solid content area |
| `fluid-tray` | An application in the system tray, or the menu bar on macOS, whose icon opens a small panel |
| `fluid-navbar` | A navbar across the top, over a sidebar of pages and the page you chose |
| `fluid-list-detail` | A list beside the chosen entry's details, with a divider you can drag |
| `fluid-wizard` | A setup assistant: steps, a progress bar, Back and Next |
| `fluid-launcher` | A frameless command launcher, in the way of Spotlight, that a global shortcut brings back |

Each project's README says what is where and what to change first.

## The guide

Read it in order: each page builds on the one before.

1. [Quick start](/experimental/fluidui/first-app/)
2. [Write a notes app](/experimental/fluidui/notes-app/)
3. [Windows](/experimental/fluidui/windows/)
4. [Themes and skins](/experimental/fluidui/themes/)
5. [Screenshots and AI agents](/experimental/fluidui/agents/)
6. [Build and package](/experimental/fluidui/build/)
7. [Phones and tablets](/experimental/fluidui/mobile/)
8. [Command reference](/experimental/fluidui/reference/) and [components](/experimental/fluidui/reference/components/)
9. [Known limits](/experimental/fluidui/what-to-expect/)

Three guides go further than the tutorial: [Backgrounds](/experimental/fluidui/backgrounds/),
for the colour, gradient or image behind anything, [Motion](/experimental/fluidui/motion/),
for making it move, and the [Component gallery](/experimental/fluidui/components/), a
project with every component in it.

Next: [Quick start](/experimental/fluidui/first-app/).

## Tell us what you find

FluidUI is an experiment, so we want to hear how it goes. Post in the
[Experiments category on GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments).
Say what you tried, what happened and your platform. Screenshots help.
We especially want to hear where this guide stopped working, and what you tried to build
that you could not.
