---
title: "Screenshots and AI agents"
description: "An AI agent can inspect, screenshot and drive a running application, and draw a window with no screen."
slug: "experimental/fluidui/agents"
sourcePath: "experimental/fluidui/agents.md"
---

Everything so far is one Go file, so an agent can do it too, and each project includes an
`AGENTS.md` that explains how: how to run it, how to find a widget, and how elements and
bindings work. Try asking for a change, such as "add a word count under the note".
[Tutorial: build with an AI agent](/experimental/fluidui/agent-tutorial/) takes you through
connecting one, from creating an application to adding components and pressing what it
built.

@image{light="/assets/fluidui/agent-light.webp" dark="/assets/fluidui/agent-dark.webp" alt="An agent at work, with show_input on: its pointer in the name field, and the letters it typed shown below the window" expand}

The agent looks at its work the way you can:

@tabs{sync-key="platform"}
[macOS]
```sh
wails3 shot                  # draw the first window to shot.png
wails3 shot --dark           # the same in dark mode
wails3 shot --width 800 --height 900 --out tall.png
```

@image{light="/assets/fluidui/wails3-shot-light.webp" dark="/assets/fluidui/wails3-shot-dark.webp" alt="What wails3 shot draws of the starter application, with no window on screen" expand}

`wails3 shot` builds and runs the project with no visible window and needs no GPU, draws the
first window, and stops, so it works in a terminal and in a virtual machine. It uses the CPU
renderer when Cairo is installed. Without Cairo, a real window off screen takes the picture
at display scale. A build error comes back as text. It shows the first frame: properties
hold what `main` gave them, and no button has been pressed. Set a property before
`app.Run` to see a state.

## Connect an agent

`wails3 mcp` is an MCP server the agent starts itself, for working on projects. It creates
them from a template, draws them, and edits views and data files. Add it in the folder the
agent will work in, because it works only inside that folder:

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

Another agent takes `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`.
The server gives the agent its token itself. Its tools for a project in Go are
`wails_project_templates`, which lists the templates, `wails_project_init`, which makes a
project from one, and `wails_project_shot`, which is `wails3 shot` with the picture returned.
The rest are in [Work with an AI agent](/experimental/constructor/agents/).

## Use the running application

To use the running application as well, an agent needs a loopback address to reach it on:

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
In PowerShell:

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```sh
wails3 shot                  # draw the first window to shot.png
wails3 shot --dark           # the same in dark mode
wails3 shot --width 800 --height 900 --out tall.png
```

@image{light="/assets/fluidui/wails3-shot-light.webp" dark="/assets/fluidui/wails3-shot-dark.webp" alt="What wails3 shot draws of the starter application, with no window on screen" expand}

`wails3 shot` builds and runs the project with no visible window and needs no GPU, draws the
first window, and stops, so it works in a terminal and in a virtual machine. It uses the CPU
renderer when Cairo is installed. Without Cairo, a real window off screen takes the picture
at display scale. A build error comes back as text. It shows the first frame: properties
hold what `main` gave them, and no button has been pressed. Set a property before
`app.Run` to see a state.

## Connect an agent

`wails3 mcp` is an MCP server the agent starts itself, for working on projects: it creates
them from a template, draws them, and edits views and data files. Add it in the folder the
agent will work in, because it works only inside that folder:

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

Another agent takes `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`.
The server gives the agent its token itself. Its tools for a project in Go are
`wails_project_templates`, which lists the templates, `wails_project_init`, which makes a
project from one, and `wails_project_shot`, which is `wails3 shot` with the picture returned.
The rest are in [Work with an AI agent](/experimental/constructor/agents/).

## Use the running application

To use the running application as well, an agent needs a loopback address to reach it on:

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

That serves [MCP](https://modelcontextprotocol.io) at `http://127.0.0.1:8765/mcp`, once
the window is open, and the log says so. Add it to the agent:

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp   # Claude Code
codex mcp add app --url http://127.0.0.1:8765/mcp               # Codex
```

| Tool | Does |
| --- | --- |
| `inspect` | Every widget: the ID you gave it, its kind, text, where it is on screen, and whether it is focused, hidden or disabled. A scroll area also gives `scroll_x`, `scroll_y` and `scrolling`, and `settled` says whether any smooth scrolling is still moving |
| `input` | Clicks, scrolls, keys and text, in order, as a person does them. The reply is small; see below |
| `screenshot` | What the window is showing, drawn by the GPU |
| `view_trace` | What happened as a result: the event, the action and each property that changed |
| `show_input` | Draws the agent's pointer, its clicks and the keys it typed into the window, so screenshots and recordings show them, as in the picture above |
| `logs` | What the application logged, as a browser console shows it. See below |
| `frame_timing` | How smoothly the window drew. See below |
| `start_video`, `stop_video` | A recording of the window |
| `list_properties`, `get_property`, `set_property` | The named properties, read and changed. See below |
| `windows`, `select_window`, `raise_window` | The open windows, which one the other tools act on, and asking for it to come forward. See below |
| `close_window` | Asks the window to close, as its close button does |
| `add_components`, `replace_components` | Change the widgets in memory only, for an experiment, so a restart loses them |

`input` replies with `ok`, `focused` (the ID of the focused widget), `viewport` and `settled`,
not the whole tree, which was about 58 KB for each click. Set `"inspect": "changed"` to also
get the widgets whose state or bounds differ from the last `inspect` or `changed`/`full`
reply, with the IDs that went away as `removed`, or `"inspect": "full"` for every widget.
`add_components` and `replace_components` take the same option and default to `changed`.
Smooth scrolling is animated over several frames. An `input` batch that scrolls waits, for
up to 3 seconds, until it stops before it replies, so `bounds` are where the widgets
are, and `settled` says whether it did.

A window that is covered or minimised may stop drawing, because a Wayland compositor, GNOME's
among them, sends a hidden window no frames, and a window is only updated when it draws.
After about 2 seconds without a frame, `inspect`, `list_properties`, `get_property` and
`frame_timing` answer from the last frame drawn, with `"stale": true` and
`last_frame_age_ms`. The tools that need a frame, such as `input` and `screenshot`, fail at
once with "the window isn't drawing" rather than waiting 30 seconds. Uncover the window and
they work again. `raise_window` only asks the window system to raise and focus the window,
and a compositor may refuse. GNOME on Wayland ignores a program's request for focus, though
the tool replies that it asked. If it does not come forward, bring it forward yourself.

If another run still holds the address, the log says so at once and the window waits up to
30 seconds for it to exit, as `wails3 dev` needs when it starts the new build before the
old one stops.

Under `WAILS_FLUIDUI_MCP` each window's clipboard is private to the agent's session, so
that a test touches nothing of yours. Copy and paste inside the application work, but
pasting text copied in another program does nothing. Set
`WAILS_FLUIDUI_MCP_CLIPBOARD=system` to use the system clipboard instead.

Each save under `wails3 dev` restarts the application on the same address, and brings back
its properties and what was typed.

`list_properties` lists the application's named properties, each with its Go type and
value, and `get_property` reads one. These are the names a rebuild keeps, such as
`name.value` for a property bound to the field `name`. See
[Keep state across a rebuild](/experimental/fluidui/rebuild-state/). `set_property` changes
one while the application runs, as a control would, so what is bound to it follows. The
value is JSON of the property's type, such as `"Ada"` or `5`, and a value of the wrong type
is refused. A `fluidui.Nav` takes a place, such as `"settings"`, or a whole history,
`{"entries": ["home", "settings"], "at": 1}`. A secret is listed with no value, and cannot
be read or changed. `view_trace` shows each change as `set from outside`.

`logs` returns what the application wrote with Go's `log` package since its first window
opened, including slog's default logger and the toolkit's own messages, as a browser's
console would show them. Pass the `next` of the last reply as `since` to read only what is
new. It does not see what is written straight to stderr, or a logger with a handler of its
own, such as the Wails application logger. To have those read too, log through
`slog.Default()`. The last 2000 lines are kept.

`frame_timing` measures how smoothly the window draws. Call it with `"reset": true`, do the
thing to measure (scroll a long list, open a page), then call it again. For each frame
that changed the picture it reports the time since the frame before and the CPU time it
took, as p50, p95, p99 and the slowest, in milliseconds, and the share of those frames
slower than a refresh at 60, 120 and 144 Hz. While an agent is connected the window also
draws frames that change nothing, at a steady rate no faster than the display. Those count
towards frames per second but not towards the times. The agent's own input is handled at the
next of those frames, so the first change after a click waits for one: measure scrolling
and animation, which draw frame after frame, rather than single clicks. The GPU's own time
is not measured.

A plain `wails3 dev` leaves this off, because anything on your computer could reach the
address, and a built application cannot serve it at all.

Next: [Tutorial: build with an AI agent](/experimental/fluidui/agent-tutorial/).
