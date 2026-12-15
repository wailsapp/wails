---
title: "Command reference"
description: "Every wails3 command for FluidUI projects, and how to update."
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

| Command | What it does |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | Create a project in Go, as in [Create an application](/experimental/fluidui/#create-an-application). Add `--look australis` for the other look, or `--no-git` to leave out the repository |
| `wails3 init -n <name> -t fluid-sidebar` | Create a project from a layout: `fluid-sidebar`, `fluid-tray`, `fluid-navbar`, `fluid-list-detail`, `fluid-wizard` or `fluid-launcher`, as in [Start from a layout](/experimental/fluidui/#start-from-a-layout) |
| `wails3 init -n <name> -t fluid-motion` | Create the motion tour, one `main.go` with every kind of animation in it |
| `wails3 init -n <name> -t fluid-components` | Create the component gallery: [every component](/experimental/fluidui/components/), live, in Go you can copy from |
| `wails3 init -n <name> -t demo-notes` | Create an example: `demo-notes`, `demo-tasks`, `demo-dashboard`, `demo-chat`, `demo-gallery` or `demo-settings`. Each comes with sample data and a README saying what to look at |
| `wails3 init -l --json` | List the templates as JSON |
| `wails3 docs` | Serve the documentation on this computer and open it in a browser. Add `--page <path>` for one page |
| `wails3 dev` | Run with live reload, as Run does. One run per project. A rebuild keeps the app's state; `--fresh` keeps nothing, and `n` then Enter restarts once with nothing kept: see [Keep state across a rebuild](/experimental/fluidui/rebuild-state/) |
| `wails3 build` | Build the application |
| `wails3 package` | Make a `.app`, installer or Linux packages |
| `wails3 shot` | Draw the first window to `shot.png` with no visible window, and with no GPU needed. Without Cairo, a real window off screen takes the picture at display scale. `--out`, `--dark`, `--width` and `--height` are optional, and `--view <file>` draws a view without running the project |
| `wails3 mcp` | Run the project MCP server: 34 tools, including the view tools and the `wails_data_*` tools, which do what `wails3 edit data` does |

The commands for views and Constructor are in [Constructor commands](/experimental/constructor/commands/).

To update, run `git pull` in the checkout, then `go install ./cmd/wails3` in `v3`. The renderer
comes with the pull, like the rest of the toolkit.

If your checkout is from before the renderer was part of the repository, a plain `git pull`
stops with "Permission denied", because the copies an earlier `wails3` prepared are
read-only. Delete them first, from the checkout's root, and the pull brings them back. On
macOS or Linux:

```sh
chmod -R u+w v3/internal/fluidui/native
rm -rf v3/internal/fluidui/native/ebiten v3/internal/fluidui/native/typesetting
git reset --hard && git pull
```

In PowerShell on Windows:

```powershell
Remove-Item -Recurse -Force v3\internal\fluidui\native\ebiten, v3\internal\fluidui\native\typesetting
git reset --hard; git pull
```

`git reset --hard` puts back what a pull that already stopped part way left behind. It also
discards any changes of your own in the checkout, so keep a copy of those first.

Next: [Known limits](/experimental/fluidui/what-to-expect/).
