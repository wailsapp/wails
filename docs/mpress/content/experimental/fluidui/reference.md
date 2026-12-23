---
title: "Command reference"
description: "Every wails3 command for FluidUI projects, and how to update."
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## Commands

| Command | What it does |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | Create a project in Go, as in [Create an application](/experimental/fluidui/#create-an-application). Add `--look australis` for the other look, or `--no-git` to leave out the repository |
| `wails3 init -n <name> -t fluid-sidebar` | Create a project from a layout: `fluid-sidebar`, `fluid-tray`, `fluid-navbar`, `fluid-list-detail`, `fluid-wizard` or `fluid-launcher`, as in [Start from a layout](#start-from-a-layout) |
| `wails3 init -n <name> -t fluid-motion` | Create the motion tour, one `main.go` with every kind of animation in it |
| `wails3 init -n <name> -t fluid-components` | Create the component gallery: [a gallery of components](/experimental/fluidui/components/), live, in Go you can copy from |
| `wails3 init -n <name> -t demo-notes` | Create an example: `demo-notes`, `demo-tasks`, `demo-dashboard`, `demo-chat`, `demo-gallery` or `demo-settings`. Each comes with sample data and a README saying what to look at |
| `wails3 init -l --json` | List the templates as JSON |
| `wails3 docs` | Open the Wails documentation in a browser, at its first-application guide |
| `wails3 dev` | Run with live reload, as Run does. One run per project. A rebuild keeps the app's state; `--fresh` keeps nothing, and `n` then Enter restarts once with nothing kept: see [Keep state across a rebuild](/experimental/fluidui/rebuild-state/) |
| `wails3 build` | Build the application |
| `wails3 package` | Make a `.app`, installer or Linux packages |
| `wails3 shot` | Draw the first window to `shot.png` with no visible window: a real window off screen takes the picture at display scale, on whatever graphics device there is. `--out`, `--dark`, `--width` and `--height` are optional, and `--view <file>` draws a view without running the project |
| `wails3 mcp` | Run the project MCP server: 34 tools, including the view tools and the `wails_data_*` tools, which do what `wails3 edit data` does |

The commands for views and Constructor are in [Constructor commands](/experimental/constructor/commands/).

## Start from a layout

These templates are a `main.go` too, each with a common shape of application already laid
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

@carousel{label="The layout templates, as wails3 init makes them"}
@image{light="/assets/fluidui/templates/fluid-sidebar-light.webp" dark="/assets/fluidui/templates/fluid-sidebar-dark.webp" alt="A new fluid-sidebar project: a sidebar with the project name and Home, Projects and Settings, beside the Home page"}

**`fluid-sidebar`.** A sidebar of pages beside the page you chose.
---
@image{light="/assets/fluidui/templates/fluid-tray-light.webp" dark="/assets/fluidui/templates/fluid-tray-dark.webp" alt="The fluid-tray panel: the project name, how long it has been running, Running and Notifications switches, and Quit"}

**`fluid-tray`.** The small panel the tray icon opens.
---
@image{light="/assets/fluidui/templates/fluid-navbar-light.webp" dark="/assets/fluidui/templates/fluid-navbar-dark.webp" alt="A new fluid-navbar project: a top bar with search, Help and an avatar, over a sidebar of pages and an Overview with three figures"}

**`fluid-navbar`.** A navbar across the top, over a sidebar and the page.
---
@image{light="/assets/fluidui/templates/fluid-list-detail-light.webp" dark="/assets/fluidui/templates/fluid-list-detail-dark.webp" alt="A new fluid-list-detail project: a list of contacts on the left and the chosen contact's details on the right, with a divider between"}

**`fluid-list-detail`.** A list beside the chosen entry, with a divider to drag.
---
@image{light="/assets/fluidui/templates/fluid-wizard-light.webp" dark="/assets/fluidui/templates/fluid-wizard-dark.webp" alt="The first step of a new fluid-wizard project: Step 1 of 4 with a progress bar, a Welcome page, and Back and Next buttons"}

**`fluid-wizard`.** Steps with a progress bar, Back and Next.
---
@image{light="/assets/fluidui/templates/fluid-launcher-light.webp" dark="/assets/fluidui/templates/fluid-launcher-dark.webp" alt="The fluid-launcher window: a search field over a list of commands, and a hint that Ctrl+Shift+Space brings it back"}

**`fluid-launcher`.** A command launcher that a global shortcut brings back.
@end

Each project's README says what is where and what to change first.

## Update FluidUI

To update, run `go install github.com/wailsapp/wails/v3/cmd/wails3@latest` again. The renderer
comes with the release, like the rest of the toolkit.

Next: [State across a rebuild](/experimental/fluidui/rebuild-state/).
