---
title: "Install"
description: "Install Go and wails3, turn FluidUI on, and check that your computer can run it, on macOS, Windows or Linux."
slug: "experimental/fluidui/install"
sourcePath: "experimental/fluidui/install.md"
---

This page gets your computer ready. At the end of it, `wails3` can make and run a FluidUI
project.

## What you need

You need [Go 1.26](https://go.dev/dl/) or later, and Git. The renderer and the text shaper
are part of the toolkit, so there is nothing else to download for them.

Your system also needs this:

@tabs{sync-key="platform"}
[macOS]
The Xcode Command Line Tools:

```sh
xcode-select --install
```

[Windows]
Nothing else. No C compiler.

[Linux]
A C compiler, and GTK 4, which a desktop already has. On Ubuntu or Debian:

```sh
sudo apt install build-essential libgtk-4-1
```

On another distribution, `wails3 doctor` says how to install the compiler, once `wails3` is
installed.

FluidUI windows require GTK 4.12 or newer (for example Debian 13 or Ubuntu 24.04+), so `wails3` refuses `-tags gtk3` in FluidUI projects.

Only an application that shows a web view needs WebKitGTK 6.0 (`libwebkitgtk-6.0-4`), and
only to run.

@end

To run on a phone or tablet as well, which is optional, see
[Phones and tablets](/experimental/fluidui/mobile/) for what else you need.

## Install Go and wails3

Install [Go](https://go.dev/dl/), open a new terminal and check it:

```sh
go version
```

Then install the `wails3` command:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

Go puts it in the `bin` folder of your `GOPATH`. That folder must be on your `PATH`. If
your terminal cannot find `wails3`, see [Check your PATH](#check-your-path).

## Turn FluidUI on

FluidUI is an experiment, so `wails3` does not offer it until you ask. Making a project
from a FluidUI template is asking:

```sh
wails3 init -n myapp -t fluid-starter
```

The project's `wails.yaml` says it is a FluidUI project (`native: true`), so in that folder
you set nothing else. The application you build runs on a computer with no setting at all.

To also see the FluidUI templates in `wails3 init -l`, set `WAILS_EXP_FLUIDUI`:

@tabs{sync-key="platform"}
[macOS]
```sh
export WAILS_EXP_FLUIDUI=1
```

[Windows]
In PowerShell:

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

[Linux]
```sh
export WAILS_EXP_FLUIDUI=1
```

@end

`wails3 constructor` and `wails3 mcp` turn FluidUI on themselves. Setting the variable to
`0` or `false` turns FluidUI off, in FluidUI projects and for `wails3 mcp` too.
`wails3 constructor` is the exception: it always turns it on. Your web projects do not
change.

FluidUI projects build with [Wake](/experimental/yaml-builds/), an opt-in build system.
`wails3` turns it on for them, so you do not set `WAILS_EXP_USE_WAKE` yourself.

## Check your setup

Now that `wails3` is installed, ask it what it finds:

```sh
wails3 doctor
```

Inside a FluidUI project, it marks npm, which only web projects use, as not needed. Run
elsewhere, it asks for npm too. FluidUI does not need it.

## Machines with no GPU

FluidUI draws with the GPU. In a Windows or Linux virtual machine with no GPU, turn on
software rendering in every terminal you use. Without it, the application refuses to start
and says why. macOS has no software renderer, so it needs a GPU.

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

## Check your PATH

If Wails was already installed, check which `wails3` runs. An older one earlier on your
`PATH` does not know `constructor` or `edit`, and it does not say so: it prints its help
and exits as if nothing were wrong. Put Go's `bin` folder first, and check:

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

## Cgo and cross-compiling

You can skip this until you want to build for another system.

`wails3 build`, `wails3 dev` and Constructor build your project with cgo on macOS and
Linux, as they do a web project, and without it on Windows. On Linux they also set the
experimental `fluidui` tag, which has your application load GTK 4 as it starts, and WebKitGTK
only once it shows a web view. A plain `go build` works too, and on Linux needs that tag from
you:

```sh
go build -tags fluidui .
```

Without the tag, the application is linked with GTK 4 and WebKitGTK as a web project is: it
needs their development packages to build, and does not start where WebKitGTK is missing.

Building for another system works as it does for a web project: from macOS or Linux with
Docker or Podman, and from Windows only for Windows, since the containers do not run there.
Constructor's **Tools** tab says what is missing.

To build without cgo, with no C compiler, set `CGO_ENABLED: "0"` on each macOS and Linux
target in `wails.yaml`. Phones always build with cgo, so it goes on the desktop targets
rather than the whole build:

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
imports a package written with cgo cannot build this way.

Next: [Quick start](/experimental/fluidui/first-app/).
