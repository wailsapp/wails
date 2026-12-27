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

## Tools an agent can use

The agent uses the same tools you can:

```sh
wails3 edit list --json       # every component, property and theme token
wails3 edit check --json      # problems, naming the node and property at fault
wails3 edit fix --fix set-alt --node photo --value "A dog asleep"  # apply a fix check offers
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

It has 52 tools. Fifteen are for
views: `wails_view_catalog`, `wails_view_files`, `wails_view_read`, `wails_view_write`,
`wails_view_check`, `wails_view_apply_fix`, `wails_view_shot`, `wails_view_add_property`, `wails_view_add_action`,
`wails_view_method_read`, `wails_view_method_write`, `wails_view_file_read`,
`wails_view_file_write`, `wails_view_remove_property` and `wails_view_remove_action`.
Twenty-five are for data objects, and none of them builds the application: `wails_data_list`,
`wails_data_read`, `wails_data_new`, `wails_data_add_field`, `wails_data_rename_field`,
`wails_data_remove_field`, `wails_data_set_field`, `wails_data_set_object`, `wails_data_set_computed`,
`wails_data_rename_computed`, `wails_data_remove_computed`, `wails_data_set_samples`, `wails_data_suggest_samples`, `wails_data_set_rule`,
`wails_data_remove_rule`, `wails_data_set_schedule`, `wails_data_remove_schedule`, `wails_data_add_link`,
`wails_data_preview`, `wails_data_simulate`, `wails_data_suggest`, `wails_data_export_csv`,
`wails_data_import_csv`, `wails_data_scaffold` and `wails_data_add_hook`. Twelve make and run projects: `wails_project_templates`,
`wails_project_init`, `wails_project_inspect`, `wails_project_shot`, `wails_project_doctor`, `wails_project_task_list`,
`wails_project_task_run`, `wails_project_build`, `wails_project_dev_start`,
`wails_project_generate_bindings`, `wails_job_status` and `wails_job_stop`.
`wails_project_shot` draws the whole application with its real values, where
`wails_view_shot` draws one view and shows a bound property's name.

The data tools change what Constructor's Data tab changes, and write the same file.
`wails_data_set_field` also sets what a field's values may be: `choices`, `default`,
`onUpdate`, `unique`, `min`, `max`, `exclusiveMin`, `exclusiveMax` and `maxLength`, and
`clear` takes any of them away. Its `type` takes `money`, kept to its currency's smallest
unit and shown with its symbol, and `timeOfDay`, written `HH:MM`, and `currency` gives a
money field its ISO code, such as `EUR`. An object's `locale` is set with
`wails_data_set_object` (`set-object --locale`).
`references` (`--references`) makes a field point at a record
of another object, by its data file's name, and `display` (`--display`) names the field of
that object that shows for the record. The field takes the type of that object's key. An
object with no data file is refused, with the objects there are.
`wails_data_set_computed` and `wails_data_set_rule` check the change with the code the
application runs before they write it. If the check fails, nothing is written and the error
says why, for example the fields an expression may use. A rule's actions are
`notification.send`, `log`, `record.set`, `record.create` and `record.refuse`, as
[Add a rule](/experimental/constructor/notes-app/#add-a-rule) shows. A rule's text and values
can read `${now}`, `${now.date}`, `${now.time}` and
[the rest](/experimental/constructor/notes-app/#add-a-rule) that **What a rule can read** lists, and a `${event…}`
reference that reads nothing is refused with what it most likely meant. A write and the
records its rules create land together or not at all, and the rules before a write run
inside its transaction, so two writes at the same moment take turns: of two bookings made at
once into a class with one place, the second is refused in its rule's words. A `record.create` that leaves out a
field its object requires is a `data.rule-create-leaves-out` warning from
`wails_view_check`. A field that a computed value reads, or a rule or schedule uses, can't
be removed, and a removal anything else names is refused with every place that names it.
`wails_data_rename_field` and `wails_data_rename_computed` keep the ID and change every one
of those places.

A field with `references`, naming another object by its file, holds that object's key, and
`display` names the field that shows for it. `wails_data_set_field` sets both, as above, and
`wails_view_check` reports a reference to an object with no data file
and a type that is not its target's key type. A computed value then reads through it, as
`customer.tier`, and totals the records that refer to its object, as `count(lines)` or
`sum(lines.amount where qty > 1)`, and `wails_data_preview` shows what they come to on the
samples. A form's select binds `<source>.options.<field>` for the records it can point at.
Taking a reference away, with `clear`, is refused while a computed value or a rule reads
through it, naming it. A required reference must name a record: a save that leaves it empty
is refused in the field's words, "Customer is required", by Preview and the app alike.
`wails_view_check` refuses a select of a reference's records bound to a decimal field.

A data-source with `follows`, the name of another data-source of its window, holds only the
records whose reference points at the record chosen there, such as an order's lines beside
a table of orders; `followsBy` names the field when two reference it. A table bound to rows,
grouped or not, chooses a record by binding `selected` to `<source>.current`, with a `rowKey`. Until one is
chosen, `<source>.waiting` reads "Choose an order", and the following source's tables, stats
and charts say so. `wails3 edit sync` refuses a `follows` that names no other data-source,
two that follow each other, and an object with no field that references the other's.

A rule reads its record as a computed value does: `${event.<field>}` and a computed value by
its ID, and through a reference the record it points at, such as `${event.customer.tier}` or
`${event.class.booked}`, which a `record.set` expr reads as `customer.tier`. It reads the
records as the write leaves them, the one being saved counted once, and the records a save's
rules create are read by the rules that follow in the same save. So a check over a total is a
computed value, `over` = `booked > places` on the class, and a rule on the booking whose
condition is `truthy` `${event.class.over}` and whose action is `record.refuse`. A reference
in what a rule says to the person shows its record's name; what it sets keeps the key. To
keep a value of the record a reference points at, as it is when a record is added, give the
object a rule on `create` that sets it, `{"field": "price", "expr": "item.price"}`.

`wails_data_preview` returns each sample with its computed values worked out, as the canvas
shows them. Give it a `name` and an `expr` to try a value without writing it.
`wails_data_simulate` (or `wails3 edit data simulate`) tries one write on the samples,
`create`, `update`, `save` or `delete`, and says what it would do: the record as it would be
stored, with its computed values, what the rules set, the notices they would show, the
records they would create, or the field and message of a refusal. An update names the key
and only what changes. A write is judged as the application's is, `unique` included. Give
`now` (`--now`), such as `2027-01-15 09:30`, to try it on another day: its defaults, stamps,
rules and computed values read that time as now. Nothing is written. These checks run in the
project, so the first one takes about a minute to compile.

`wails_data_suggest` (or `wails3 edit data suggest`) gives the fields a new object of a name
usually has, as the Data tab offers them: a `member` has a name, an email and when they
joined, and `bookings` beside members and classes holds a member and a class, with a status.
Give its `line` to `wails_data_new`, then each field's `settings` to `wails_data_set_field`,
and a field's `holds` to its `references`. For an object there is, it also gives the computed
values that its fields and the records that refer to it suggest, such as `count(bookings)`
on a class. Nothing is written.

`wails_data_set_schedule` (or `wails3 edit data schedule`) adds a schedule: what happens at
a time each day, week or month while the application is open, in Constructor's Preview, in
`wails3 dev` and in the built application alike. `at` is a 24-hour time, `"08:00"`, or a
list of them; `every` is `day`, `week` or `month`; `on` is a weekly schedule's weekday or a
monthly one's day of the month, 1 to 31 or `"last"`. A launch after its time runs it that
day, once. A weekly schedule with `catchUp` `"week"` runs a missed time on the next launch
that week, and a monthly one always catches up within its month. With a `where`, it runs
only when that finds records, and its actions read `${event.counted}` and `${event.list}`,
each record listed as `show` says; with `each`, they run once for each record found, and
every record's creations are kept or none. Its actions are `notification.send`, `log` and
`record.create`. `wails_data_remove_schedule` takes one out by its ID.

`wails_data_set_object` (or `wails3 edit data set-object --locale de-DE`) sets the locale an
object's numbers and money are written in, as the Data tab does; an empty one takes it away.

`wails_data_export_csv` (or `wails3 edit data export-csv`) gives an object's records as CSV
text, as an Export CSV button writes them, and `wails_data_import_csv` (or `wails3 edit data
import-csv <object> <file.csv>`) imports one as an Import CSV button does. Each row is saved as
a new record, through the defaults, rules and checks; the answer says how many were imported
and gives each skipped row's number and why, and a unique value that clashes refuses the whole
file. Both work on the development database that `wails3 dev` runs on, or on the samples while
there is none (`from` and `into` say which; `samples` chooses them), and an import into the
samples writes them to the data file.

`wails_data_add_link` (or `wails3 edit data link`) makes a link object between two objects,
for many-to-many: a data file with a reference to each, as an `enrolment` with a student
and a course links students and courses. A data-source of students then registers
`students.picks.enrolment`, the courses the record being edited picks, as keys joined by
commas, and `students.picks.enrolment.options`, the courses there are. A `toggle-group`
with `"multiple": true` binds them, `value` two-way and `items` one-way, inside the form
that saves the student. Saving the student keeps one enrolment for each course picked and
deletes the rest, in the save's transaction, through the enrolment's checks and rules: one
they refuse keeps the student out too, and says which course. Preview does the same. A
link object is an ordinary data object, so a field such as a grade is added to it as to
any other. When two objects are linked more than one way, each link is named by its
object and the field it picks, such as `friendship.course`. `wails_data_scaffold` writes a
form that edits each field with the control for its type, a select for each reference and
a toggle-group for each link.

In Constructor, Preview runs a view's data the same way: its forms, buttons and row buttons
save and delete records through the checks and rules, starting from the samples, and
nothing reaches a data file or the database. Its schedules run on its clock. The one file
Preview writes is a CSV export: `<source>.exportCSV` writes a new file in Downloads. Undo and Redo step through what was done in Preview while it runs,
as **Undo in Preview** and **Redo in Preview**. `editor_preview_log` says what each write
and each schedule's run did and the rows each data-source holds.
`editor_preview_clock` stands Preview's clock at another time, such as `2027-01-15`, so a
`where`, a highlight, a computed value or a schedule that reads `now` shows that day, and a
form's draft takes its defaults again; an empty `now` puts it back to the time of day.
`editor_list_commands` and `editor_run_command` list and run what the command palette
offers, as a person sees it. Among them, `heading-fill:<id>` heads a bound table or list
with what it keeps, such as "This week's travel expenses", `where-flag:<field>:yes` or `:no`
keeps its rows by a yes or no field, and `highlight-flag:<field>` tints a table's rows where
that field is ticked.

In the application, a button runs `<source>.exportCSV` or `<source>.importCSV`, as
[Names the data source gives](/experimental/constructor/notes-app/#names-the-data-source-gives) says.
`wails_data_suggest_samples` (or `wails3 edit data samples --suggest 5 <object>`) adds sample
records made to fit an object, none of which its checks or rules would refuse.

Each write lands in `views/`, so the running application redraws and the work is already
saved. `wails_view_write` writes a file that does not validate, as an agent often passes
through one, and returns `ok` and `problems`, the same as `wails_view_check`. Writes need
the session token, which `wails3 mcp` gives the agent in its instructions. Set
`WAILS_MCP_TOKEN` to choose your own.

`wails_view_check` also checks each view's design: a control, picture or link a screen
reader has no name for, headings that skip a level, and text without enough contrast to
read. Each such problem has an `id`, a `code`, a `severity` (`error`, `warning` or `info`)
and the `fixes` that would resolve it. `wails_view_apply_fix` applies one and writes the
view: a fix with a `value`, such as `set-alt`, needs the words, and one marked `all` can fix
every problem of its kind at once. From a terminal, `wails3 edit fix --fix set-alt --node
photo --value "A dog asleep"` does the same.

## Let an agent use the running app

To let an agent see and use the running application as well, start it with a loopback
address:

@tabs{sync-key="platform"}
[macOS]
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
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

The agent can then connect to `http://127.0.0.1:8765/mcp` for `inspect`, `screenshot`
and `input`, press what it just built, and watch the component event arrive. This works
for a window from Go too, as
[Screenshots and AI agents](/experimental/fluidui/agents/) shows.

### When the port is on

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

### Tools the agent gets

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
