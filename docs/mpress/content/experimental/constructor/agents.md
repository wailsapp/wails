---
title: "Work with an AI agent"
description: "Let an AI agent edit, check and look at views, and press what it built."
slug: "experimental/constructor/agents"
sourcePath: "experimental/constructor/agents.md"
---

Views, components, themes and data are plain files, so an agent can do everything in this guide too, and each project includes
an `AGENTS.md` that explains how. Keep the application running so you can watch, and try
asking for a change, such as "add a notifications section using a new component".
[Tutorial: build with an AI agent](/experimental/fluidui/agent-tutorial/) goes through it
step by step, including a component built in Constructor while you watch.

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="New component's last step when an agent builds it: the command that adds Constructor to Claude Code, the MCP server for another agent, and what to ask" expand}

The agent uses the same tools you can:

@tabs{sync-key="platform"}
[macOS]
```sh
wails3 edit list --json       # every component, property and theme token
wails3 edit check --json      # problems, naming the node and property at fault
wails3 edit shot --out a.png  # a picture of the view; add --height 900 for a long one
```

Agents that speak MCP can do this directly with `wails3 mcp`. The agent starts it, and it
works only inside the folder it was started in, so add it there:

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

Another agent takes `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`.
Run by hand in a terminal, `wails3 mcp` serves Streamable HTTP on a free port instead, and
prints the address and token. `--stdio` and `--http` choose, `--port` sets the port, and
`--root` the folder it may work in.

It has 34 tools. Fourteen are for
views: `wails_view_catalog`, `wails_view_files`, `wails_view_read`, `wails_view_write`,
`wails_view_check`, `wails_view_shot`, `wails_view_add_property`, `wails_view_add_action`,
`wails_view_method_read`, `wails_view_method_write`, `wails_view_file_read`,
`wails_view_file_write`, `wails_view_remove_property` and `wails_view_remove_action`. Eight
are for data objects, and compile nothing: `wails_data_list`, `wails_data_read`,
`wails_data_new`, `wails_data_add_field`, `wails_data_rename_field`,
`wails_data_remove_field`, `wails_data_scaffold` and `wails_data_add_hook`. Twelve make and
run projects: `wails_project_templates`, `wails_project_init`, `wails_project_inspect`,
`wails_project_shot`, `wails_project_doctor`, `wails_project_task_list`,
`wails_project_task_run`, `wails_project_build`, `wails_project_dev_start`,
`wails_project_generate_bindings`, `wails_job_status` and `wails_job_stop`.
`wails_project_shot` draws the whole application with its real values, where
`wails_view_shot` draws one view and shows a bound property's name.

Each write lands in `views/`, so the running application redraws and the work is already
saved. `wails_view_write` writes a file that does not validate, as an agent often passes
through one, and returns `ok` and `problems`, the same as `wails_view_check`. Writes need
the session token, which `wails3 mcp` gives the agent in its instructions. Set
`WAILS_MCP_TOKEN` to choose your own.

To let an agent see and use the running application as well, start it with a loopback
address:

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
wails3 edit list --json       # every component, property and theme token
wails3 edit check --json      # problems, naming the node and property at fault
wails3 edit shot --out a.png  # a picture of the view; add --height 900 for a long one
```

Agents that speak MCP can do this directly with `wails3 mcp`. The agent starts it, and it
works only inside the folder it was started in, so add it there:

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

Another agent takes `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`.
Run by hand in a terminal, `wails3 mcp` serves Streamable HTTP on a free port instead, and
prints the address and token. `--stdio` and `--http` choose, `--port` sets the port, and
`--root` the folder it may work in.

It has 34 tools. Fourteen are for
views: `wails_view_catalog`, `wails_view_files`, `wails_view_read`, `wails_view_write`,
`wails_view_check`, `wails_view_shot`, `wails_view_add_property`, `wails_view_add_action`,
`wails_view_method_read`, `wails_view_method_write`, `wails_view_file_read`,
`wails_view_file_write`, `wails_view_remove_property` and `wails_view_remove_action`. Eight
are for data objects, and compile nothing: `wails_data_list`, `wails_data_read`,
`wails_data_new`, `wails_data_add_field`, `wails_data_rename_field`,
`wails_data_remove_field`, `wails_data_scaffold` and `wails_data_add_hook`. Twelve make and
run projects: `wails_project_templates`, `wails_project_init`, `wails_project_inspect`,
`wails_project_shot`, `wails_project_doctor`, `wails_project_task_list`,
`wails_project_task_run`, `wails_project_build`, `wails_project_dev_start`,
`wails_project_generate_bindings`, `wails_job_status` and `wails_job_stop`.
`wails_project_shot` draws the whole application with its real values, where
`wails_view_shot` draws one view and shows a bound property's name.

Each write lands in `views/`, so the running application redraws and the work is already
saved. `wails_view_write` writes a file that does not validate, as an agent often passes
through one, and returns `ok` and `problems`, the same as `wails_view_check`. Writes need
the session token, which `wails3 mcp` gives the agent in its instructions. Set
`WAILS_MCP_TOKEN` to choose your own.

To let an agent see and use the running application as well, start it with a loopback
address:

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

The agent can then connect to `http://127.0.0.1:8765/mcp` for `inspect`, `screenshot`
and `input`, press what it just built, and watch the component event arrive. This works
for a window from Go too, as
[Screenshots and AI agents](/experimental/fluidui/agents/) shows.

A plain `wails3 dev` leaves this off unless you set that address, because anything on
your computer could reach it. Run in Constructor turns it on for that run, because
Preview and inspection use it: it listens on a free port on `127.0.0.1` only, and the
Console prints the address. A built application never has it.

## A component built while you watch

An agent can write a component file with `wails_view_write`, as it writes a view. To watch
it build one instead, and undo what you do not like, choose **New component…** in the
Library, then **Ask an agent to build it**. The last step gives the command that adds
Constructor to Claude Code, the same server as JSON for another agent, and what to ask it.
**Ask an agent…** in the Component Editor brings that step back for a component that is
open.

Constructor then listens on `http://127.0.0.1:8766/mcp`, or a free port if that is taken,
on this computer only, while the wizard or the component is open. It needs the token the
command carries, which is kept, so the command is needed once. The agent gets these tools,
and not your mouse, your keyboard or your close button:

| Tool | Does |
| --- | --- |
| `component_get` | The open component: its name, file, whether it is saved, properties, events, tree, `ok` and `problems` |
| `component_create`, `component_open` | Start a new one, with `clone` to start from a type, or open one of the project's |
| `component_catalog` | What a component can be built from, and with `type`, that one's properties, options and events |
| `component_set_tree`, `component_set_node` | Replace the whole tree, or change one node's `props`, `style` or `children` |
| `component_set_props` | Its label, description, Library section, properties and events |
| `component_expose` | Lets each use set a node's property under a name of its own, or turns a node's event into one of the component's |
| `component_preview` | A picture of the canvas and of every state, in light and dark |
| `component_save` | Writes `views/components/<name>.component.json`, refusing what would not load |
| `component_delete` | Deletes one, refused while anything uses it unless `inline_uses` is true |

Each change is one step of Undo, and nothing reaches the project until `component_save`.

Next: [Backgrounds, shadcn import, motion, windows and builds](/experimental/constructor/more/).
