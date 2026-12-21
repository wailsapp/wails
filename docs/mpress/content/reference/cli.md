---
title: "CLI Command Overview"
description: "Find Wails CLI commands by purpose: projects, builds, signing, tools and services"
slug: "reference/cli"
sourcePath: "reference/cli.md"
---

Start here to find a command by purpose. For command-specific flags and usage examples, see [CLI Flags and Examples](/guides/cli/).

## Overview

The Wails CLI (`wails3`) is the command-line entry point for creating, developing, building, signing, packaging, and inspecting Wails 3 applications. Most build orchestration is delegated to per-project Taskfiles (under `build/` in your project) — many `wails3` commands are thin wrappers that invoke a specific task.

For the most up-to-date help on any command, run:

```bash
wails3 --help
wails3 <command> --help
```

## Project lifecycle

| Command | Description |
| --- | --- |
| `wails3 init` | Create a new project from a template. Flags: `-n` (project name), `-t` (template, default `vanilla`), `-p` (Go package name, default `main`), `-d` (project directory, default `.`), `-q` (quiet), `-l` (list templates), `-mod` (Go module path), `--git` (Git repository URL), `--skipgomodtidy`, `-s` (skip remote-template warning), `--productname`/`--productdescription`/`--productversion`/`--productcompany`/`--productcopyright`/`--productcomments`/`--productidentifier`. |
| `wails3 dev` | Run the application in development mode with frontend hot reload. Flags: `--config` (default `./build/config.yml`), `--port` (Vite dev port), `-s` (enable HTTPS). |
| `wails3 build` | Build the project. Thin wrapper around the Taskfile `build` task. Flags: `--tags` (forwarded as `EXTRA_TAGS=`), `--obfuscated` (build with Garble; see [Obfuscated Builds](/guides/build/obfuscation/)), `--garbleargs` (extra flags forwarded to `garble` before the `build` subcommand). |
| `wails3 package` | Run the platform-specific `package` Taskfile task. |
| `wails3 task [name]` | Run any Taskfile task; with no name, `--list` shows every registered task. |
| `wails3 mcp` | Start the project MCP server. Automatically uses stdio for agent-launched processes or loopback Streamable HTTP for interactive terminal use. |
| `wails3 doctor` | Print a diagnostic report of your environment. |
| `wails3 doctor-ng` | Newer TUI variant of `doctor`. |
| `wails3 version` | Print the CLI version. |
| `wails3 releasenotes` | Print recent release notes. |
| `wails3 docs` | Serve the docs on this computer and open them in your browser. |
| `wails3 sponsor` | Open the sponsor page. |

## Generation

`wails3 generate <subcommand>`:

| Subcommand | Description |
| --- | --- |
| `generate bindings` | Generate Go-to-frontend bindings. Flags: `-d` (output dir), `-models`, `-index`, `-ts`, `-i` (interfaces), `-b` (bundle), `-names` (emit `Call.ByName`), `-noevents`, `-noindex`, `-dry`, `-silent`, `-v`, `-clean` (default `true`), `-f`, `-obfuscated` (generate `wails_obfuscated.gen.go` with stable binding IDs for Garble builds; see [Obfuscated Builds](/guides/build/obfuscation/)), `-obfuscated-output` (directory for the generated file; defaults to the main package directory). Accepts package patterns (e.g. `./...`); falls back to the current directory if none given. |
| `generate icons` | Convert a source PNG into the platform icon formats. Flags: `-input`, `-windowsfilename`, `-macfilename`, `-iconcomposerinput`, `-macassetdir`. |
| `generate build-assets` | Generate the `build/` directory contents (Taskfile snippets, NSIS files, `Info.plist`, `.desktop` template, etc.) from `build/config.yml`. |
| `generate runtime` | Export the CLI's embedded production/debug JavaScript bundles (`-d` selects the destination). |
| `generate syso` | Generate the Windows `.syso` resource file (icon + manifest + version info). |
| `generate webview2bootstrapper` | Generate a WebView2 bootstrap installer for Windows. |
| `generate constants` | Generate JS event-name constants from Go event types. |
| `generate template` | Scaffold a new project template. |
| `generate .desktop` | Generate a Linux `.desktop` file (used by AppImage/DEB/RPM). |
| `generate appimage` | Generate the AppImage build directory. |

## Update

`wails3 update` updates the running CLI in place. It keeps stable installs on stable releases and prerelease/dev installs on the nightly channel. A Go toolchain and write access to the installation directory are required.

| Command | Description |
| --- | --- |
| `update` | Install the latest version on the current stable/nightly channel. |
| `update -nightly` | Switch to the latest nightly version. |
| `update -stable` | Switch to the latest stable version. |

The channel switches are mutually exclusive. Switching channels may install a lower version. If the requested channel has no release, the command reports an error. The update follows symlinks, preserves executable permissions, and replaces the binary only after a successful build. On Windows, the running image is renamed aside during replacement; a backup may remain until a subsequent update can remove it.

Additional update subcommands:

| Subcommand | Description |
| --- | --- |
| `update build-assets` | Refresh the `build/` directory from `build/config.yml` (preserves user edits where possible). |
| `update cli` | Self-update the `wails3` binary. |

## Code signing & packaging

| Command | Description |
| --- | --- |
| `wails3 signing` | Interactive wizard that configures signing for the platforms it detects in `build/`. Flags: `--platform` (repeatable; defaults to auto-detect from build directory). |
| `wails3 entitlements` | Interactive wizard for macOS entitlements. Flag: `--output` (path; default `build/darwin/entitlements.plist`). |
| `wails3 sign [GOOS=…]` | Wrapper that runs the platform-specific `*:sign` Taskfile task for the current OS (or the one specified via `GOOS`). |
| `wails3 tool sign` | Low-level direct signing entry point. Flags: `--input`, `--output`, `--verbose`, `--certificate`, `--password`, `--thumbprint`, `--timestamp`, `--identity`, `--entitlements`, `--hardened-runtime`, `--notarize`, `--keychain-profile`, `--pgp-key`, `--pgp-password`, `--role`. |

In this release, the CLI parser exposes `signing` and `entitlements` at the top level. Check `wails3 signing --help` and `wails3 entitlements --help`; `wails3 setup signing` does not select the signing wizard. For direct credential management, use `xcrun notarytool store-credentials` or `gpg`.

## Tools

`wails3 tool <subcommand>`:

| Subcommand | Description |
| --- | --- |
| `tool checkport` | Check whether a TCP port is open (useful for waiting on Vite). |
| `tool watcher` | Run a command whenever watched files change. |
| `tool cp` | Cross-platform file copy. |
| `tool buildinfo` | Print the embedded Go build info from a binary. |
| `tool package` | Build a Linux package (`deb`, `rpm`, `archlinux`) from `build/linux/nfpm`. |
| `tool version` | Bump a project's semantic version. |
| `tool lipo` | Combine multiple macOS architecture binaries into a universal binary. |
| `tool capabilities` | Probe the system for GTK3/GTK4 / WebKit availability. |
| `tool sign` | (See [Code signing & packaging](#code-signing--packaging).) |

## Services

`wails3 service <subcommand>`:

| Subcommand | Description |
| --- | --- |
| `service init` | Scaffold a new service package. |

## iOS

`wails3 ios <subcommand>`:

| Subcommand | Description |
| --- | --- |
| `ios overlay:gen` | Generate the Go overlay for the iOS bridge shim. |
| `ios xcode:gen` | Generate an Xcode project in the output directory. |

## Build output paths

- Native binaries land in `bin/<APP_NAME>` (or `bin/<APP_NAME>.exe` on Windows). There is no `build/bin/`.
- Packaged outputs (`.app`, `.dmg`, NSIS installer, MSIX, DEB/RPM/AppImage) likewise land in `bin/` (or under platform-specific subdirectories created by the relevant Taskfile task).

## Shared flags

| Flag | Applies to | Description |
| --- | --- | --- |
| `-nocolour` | Commands that expose it in `--help` (for example `init` and `update cli`) | Disable ANSI colour in CLI output. It is not accepted by every command, including `version`. |

---

**Questions?** Ask in [Discord](https://discord.gg/JDdSxwjhGf) or check the [examples](https://github.com/wailsapp/wails/tree/v3.0.0/v3/examples).
