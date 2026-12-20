---
title: "Tutorial: build with an AI agent"
description: "Connect a coding agent to Wails, have it create an application, add components to it, and press what it built."
slug: "experimental/fluidui/agent-tutorial"
sourcePath: "experimental/fluidui/agent-tutorial.md"
---

In this tutorial a coding agent does the work and you watch. It creates an application,
looks at what it drew, adds a component and uses it three times, and then presses the
buttons in the running application. In the second half it adds a component to a project
made of views, first as a file and then in Constructor while you watch.

@image{light="/assets/fluidui/agent-tutorial-light.webp" dark="/assets/fluidui/agent-tutorial-dark.webp" alt="The application the agent builds in this tutorial: a greeting form over three tiles, made from one component" expand}

It takes about 20 minutes. You need:

- `wails3` installed with FluidUI turned on, as [Turn it on](/experimental/fluidui/#turn-it-on)
  describes. `wails3 doctor` should pass.
- An agent that speaks [MCP](https://modelcontextprotocol.io). The commands here are for
  [Claude Code](https://claude.com/claude-code), with the equivalent for Codex and for any
  agent that reads the usual JSON configuration.

## Three servers

An agent reaches Wails through three MCP servers. You will meet all of them:

| Server | Start it with | What the agent does with it |
| --- | --- | --- |
| `wails3 mcp` | The agent starts it | Creates projects, draws them, edits views, components and data files, builds |
| The running application | `WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev` | Sees the widgets, clicks and types, takes screenshots, reads what happened |
| Constructor | **New component**, then **Ask an agent to build it** | Builds a component in the Component Editor while you watch, one step of Undo at a time |

The agent also reads `AGENTS.md`, which every new project has. It is the guide to that kind
of project: how to run it, how widgets, state and components work, and what each tool is
for. A `CLAUDE.md` beside it points Claude Code to it.

These are not the [LLM Control (MCP)](/guides/mcp-service/) server, which is for web
applications built with the `mcp` tag.

## 1. Connect `wails3 mcp`

Make a folder for the agent to work in, and add the server there:

@tabs{sync-key="platform"}
[macOS]
```sh
mkdir agent-apps
cd agent-apps
claude mcp add wails -- wails3 mcp
```

For Codex, `codex mcp add wails -- wails3 mcp`. Any other agent takes this configuration:

```json
{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }
```

Check that it connects:

```sh
claude mcp list
```

```text
wails: wails3 mcp - ✔ Connected
```

The agent starts the server in the folder it is working in, and the server works only
inside that folder. The server's instructions, which an agent reads when it connects, carry
a token. The agent sends it as `token` with each tool that changes something or starts a
process; tools that only read or draw need none. You do not need to copy it.

`claude mcp add` keeps the server for this folder only. With `--scope project` it writes
`.mcp.json` instead, for everyone who opens the folder, and Claude Code then lists it as
"Pending approval" until you start `claude` there and approve it.

## 2. Have it create an application

Start the agent in `agent-apps` and ask:

```text
Use the wails MCP server to make a native Wails application called pulse. It has a
greeting form, and under it two tiles: Visits 1,204 and Sign-ups 87. Show me a picture.
```

Watch what it calls:

1. `wails_project_templates` lists the templates. Those marked `native` are drawn on the
   GPU with no web frontend. `fluid-starter` is a blank one, and the six layouts, such as
   `fluid-sidebar` and `fluid-tray`, start with a shape of application already laid out.
2. `wails_project_init` with `name: pulse` and `template: fluid-starter` makes
   `agent-apps/pulse`, and returns what is in it.
3. It reads `pulse/AGENTS.md` and `main.go`, and changes `main.go` with its own file tools.
   The whole interface is in that one file.
4. `wails_project_shot` builds the application and draws its first window, with no window
   on screen, and returns the picture. If the build fails, the compiler's messages come back
   instead, each with a file and line, and the agent fixes the code and tries again.

The starter's window is 420 by 220, and a shot shows only what fits in it. Expect the agent
to see the tiles cut off or squeezed in its first picture, and to raise `Width` and `Height`
in `FluidWindowOptions`, as `AGENTS.md` tells it to. 560 by 300 fits the form and a row of
tiles. A picture is at twice the window's size, so 1120 by 600.

If it makes a web application instead, it chose the default template. Ask for
`fluid-starter` by name.

## 3. Add a component

Ask for a change that needs the same piece of interface more than once:

```text
Make the tile a component, and add a third one: Revenue £3,420.
```

In Go, a component is a function that returns an `Element`. The agent writes one like this,
because `AGENTS.md` shows how:

```go
// statTile is a caption over a large number.
func statTile(id, caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(id,
		fluidui.Text(id+"-caption", caption).FontSize(12).Muted(),
		fluidui.Text(id+"-value", "").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

```go
visits, signups, revenue := fluidui.NewProperty("1,204"), fluidui.NewProperty("87"), fluidui.NewProperty("£3,420")
fluidui.FlexRow("tiles",
	statTile("visits", "Visits", visits),
	statTile("signups", "Sign-ups", signups),
	statTile("revenue", "Revenue", revenue),
).Gap(12)
```

Two things make it reusable. Every ID inside starts with the one it was given, because IDs
are unique in a window, so the second tile's number is `signups-value`. And it takes its
value as a `fluidui.Ref`, so a property drives it. Set `revenue` from an action, and the tile
follows. `Grow(1).Basis(fluidui.Px(0))` gives the three tiles equal shares of the row.

`wails_project_shot` shows the result, the picture at the top of this page, in a window
560 wide. In a narrower one "£3,420" wraps, and the agent widens the window again.

## 4. Let it use the running application

A shot is the first frame. To press buttons, the agent needs the application running, with
a loopback address to reach it on. In a terminal of your own, in `agent-apps/pulse`:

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
mkdir agent-apps
cd agent-apps
claude mcp add wails -- wails3 mcp
```

For Codex, `codex mcp add wails -- wails3 mcp`. Any other agent takes this configuration:

```json
{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }
```

Check that it connects:

```sh
claude mcp list
```

```text
wails: wails3 mcp - ✔ Connected
```

The agent starts the server in the folder it is working in, and the server works only
inside that folder. The server's instructions, which an agent reads when it connects, carry
a token. The agent sends it as `token` with each tool that changes something or starts a
process; tools that only read or draw need none. You do not need to copy it.

`claude mcp add` keeps the server for this folder only. With `--scope project` it writes
`.mcp.json` instead, for everyone who opens the folder, and Claude Code then lists it as
"Pending approval" until you start `claude` there and approve it.

## 2. Have it create an application

Start the agent in `agent-apps` and ask:

```text
Use the wails MCP server to make a native Wails application called pulse. It has a
greeting form, and under it two tiles: Visits 1,204 and Sign-ups 87. Show me a picture.
```

Watch what it calls:

1. `wails_project_templates` lists the templates. Those marked `native` are drawn on the
   GPU with no web frontend. `fluid-starter` is a blank one, and the six layouts, such as
   `fluid-sidebar` and `fluid-tray`, start with a shape of application already laid out.
2. `wails_project_init` with `name: pulse` and `template: fluid-starter` makes
   `agent-apps/pulse`, and returns what is in it.
3. It reads `pulse/AGENTS.md` and `main.go`, and changes `main.go` with its own file tools.
   The whole interface is in that one file.
4. `wails_project_shot` builds the application and draws its first window, with no window
   on screen, and returns the picture. If the build fails, the compiler's messages come back
   instead, each with a file and line, and the agent fixes the code and tries again.

The starter's window is 420 by 220, and a shot shows only what fits in it. Expect the agent
to see the tiles cut off or squeezed in its first picture, and to raise `Width` and `Height`
in `FluidWindowOptions`, as `AGENTS.md` tells it to. 560 by 300 fits the form and a row of
tiles. A picture is at twice the window's size, so 1120 by 600.

If it makes a web application instead, it chose the default template. Ask for
`fluid-starter` by name.

## 3. Add a component

Ask for a change that needs the same piece of interface more than once:

```text
Make the tile a component, and add a third one: Revenue £3,420.
```

In Go, a component is a function that returns an `Element`. The agent writes one like this,
because `AGENTS.md` shows how:

```go
// statTile is a caption over a large number.
func statTile(id, caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(id,
		fluidui.Text(id+"-caption", caption).FontSize(12).Muted(),
		fluidui.Text(id+"-value", "").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

```go
visits, signups, revenue := fluidui.NewProperty("1,204"), fluidui.NewProperty("87"), fluidui.NewProperty("£3,420")
fluidui.FlexRow("tiles",
	statTile("visits", "Visits", visits),
	statTile("signups", "Sign-ups", signups),
	statTile("revenue", "Revenue", revenue),
).Gap(12)
```

Two things make it reusable. Every ID inside starts with the one it was given, because IDs
are unique in a window, so the second tile's number is `signups-value`. And it takes its
value as a `fluidui.Ref`, so a property drives it: set `revenue` from an action, and the tile
follows. `Grow(1).Basis(fluidui.Px(0))` gives the three tiles equal shares of the row.

`wails_project_shot` shows the result, the picture at the top of this page, in a window
560 wide. In a narrower one "£3,420" wraps, and the agent widens the window again.

## 4. Let it use the running application

A shot is the first frame. To press buttons, the agent needs the application running, with
a loopback address to reach it on. In a terminal of your own, in `agent-apps/pulse`:

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

Once the window is open, the log says `View automation: http://127.0.0.1:8765/mcp`. Add
that server to the agent, from `agent-apps`:

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp
```

For Codex, `codex mcp add app --url http://127.0.0.1:8765/mcp`. Restart the agent so it
sees the new server, and ask:

```text
In the running app, type Ada in the name field, press Greet, and show me the window.
```

It calls `inspect` for every widget's ID and position, then `input` to click the field,
type and click **Greet**, as a person does. `view_trace` shows what that caused: the
field's change, the action `greet`, and the greeting going from "Who are you?" to
"Hello, Ada". `screenshot` returns the window as it is on screen.

Each save of `main.go` rebuilds and restarts the application on the same address, and
brings back what was typed. If a tool fails during the restart, the agent tries again. To
see what the agent does, ask it to call `show_input` first: screenshots then show its
pointer, its clicks and what it typed.

Nothing listens unless you set `WAILS_FLUIDUI_MCP`, and a built application cannot serve it.

## 5. Components in a views project

A project made of views describes its interface in JSON files, which Constructor edits and
a running application redraws as they change. There, a component is a file in
`views/components/`, and it is listed in Constructor's Library. Ask:

```text
Make a views project called stats with a component stat-tile, a caption over a number.
Use it twice on the home view, for Visits 1,204 and Sign-ups 87, and show me.
```

The agent calls `wails_project_init` with `template: views-blank`, reads the new
`AGENTS.md`, which describes component files, and writes
`views/components/stat-tile.component.json` with `wails_view_write`:

```json
{
  "version": 1,
  "description": "A number with a caption",
  "category": "display",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 2 } }
    ]
  }
}
```

The file's name is the new type, so the view uses it as `"type": "stat-tile"`. The agent
adds a row of two to the page's `children` in `views/home.view.json`, which are at
`windows[0].root.children`, and `flex-grow` with
a zero `flex-basis` shares the row equally:

```json
{
  "id": "tiles",
  "type": "row",
  "style": { "gap": "12px" },
  "children": [
    { "id": "visits", "type": "stat-tile", "props": { "caption": "Visits", "value": "1,204" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } },
    { "id": "signups", "type": "stat-tile", "props": { "caption": "Sign-ups", "value": "87" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } }
  ]
}
```

`wails_view_catalog` lists every type a view can use, the new one among them. Each write returns `ok` and any
`problems`, naming the file, node and property at fault, and the agent fixes what they say.
`wails_view_shot` draws one view, showing a bound property's name. `wails_project_shot`
draws the whole application with its real values. Nothing needs a rebuild. A running
application has the component as soon as the file is written.

## 6. Build a component in Constructor while you watch

When you want to see each change as it happens, and undo the ones you do not like, have the
agent work in Constructor:

1. Open the project: `wails3 constructor stats`.
2. In the Library, choose **New component...**, then **Ask an agent to build it**, and
   **Next**.
3. Give it a name, such as `trend-badge`, and say what it is for: "A change in a number, up
   or down, as a small badge". Choose **Next**.

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="New component's last step when an agent builds it: the command that adds Constructor to Claude Code, the MCP server for another agent, and what to ask" expand}

The last step has three things to copy:

- **The command** that adds Constructor to Claude Code, in the shell your system opens. It
  has this shape:

  ```sh
  cd <project> && claude mcp add --transport http constructor http://127.0.0.1:8766/mcp --header "Authorization: Bearer <token>"
  ```

  The token is kept on this computer, so you add the server once.
- **The MCP server** as JSON, for any other agent.
- **What to ask**: the component's name, the project and what it is for, in words that name
  the tools.

Run the command, start the agent in the project, and paste what to ask. The dot under it
turns green and says **Connected** when the agent arrives. You can choose **Open editor**
now, or let the agent's first change open it.

The agent builds with these tools. Each change is one step of Undo for you, and nothing
reaches the project until `component_save`:

| Tool | Does |
| --- | --- |
| `component_get` | The open component: its properties, events, tree, and any problems |
| `component_create`, `component_open` | Start a new one, or open one the project has |
| `component_catalog` | What a component can be built from, and with `type`, that one's properties |
| `component_set_tree`, `component_set_node` | Replace the whole tree, or change one node |
| `component_set_props` | Its label, description, Library section, properties and events |
| `component_expose` | Lets each use set a property of a node inside, or raises an event of its own |
| `component_preview` | A picture of the canvas and of every state, in light and dark |
| `component_save`, `component_delete` | Write `views/components/<name>.component.json`, or delete one |

For the badge, it puts a `badge` and a muted `text` in a row, and exposes the badge's text
as `change`, its variant as `tone`, and the text as `period`. Each use can then say
`{ "change": "-3%", "tone": "danger" }`.

Constructor listens only on this computer, and only while the wizard or the component is
open. It offers the component tools and nothing else. The agent does not get your mouse, your
keyboard or your close button.

## If something goes wrong

- **The server says "Pending approval".** It was added with `--scope project`. Start
  `claude` in that folder and approve it, or add it again without `--scope`.
- **"is outside the allowed MCP root".** `wails3 mcp` works only inside the folder the
  agent started in. Start the agent in the folder that holds the projects.
- **The application's tools stop answering.** Each save restarts the application. Wait for
  `View automation` in the log, and try again.
- **No picture in a virtual machine.** `wails3 shot` needs no GPU. For `wails3 dev`, set
  `WAILS_FLUIDUI_SOFTWARE=1`.
- **Constructor's command has a port other than 8766.** Something else had 8766, so
  Constructor took a free one. Run the command it shows, which has the right port.

Every tool of the first two servers is listed in
[Screenshots and AI agents](/experimental/fluidui/agents/), and the view tools in
[Work with an AI agent](/experimental/constructor/agents/).

Next: [Build and package](/experimental/fluidui/build/).
