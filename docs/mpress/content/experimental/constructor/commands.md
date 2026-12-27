---
title: "Constructor commands"
description: "The wails3 commands for Constructor and the JSON views it edits."
slug: "experimental/constructor/commands"
sourcePath: "experimental/constructor/commands.md"
---

These are the commands for Constructor and the views it edits. The ones every FluidUI project
uses, such as `wails3 dev` and `wails3 build`, are in [Command reference](/experimental/fluidui/reference/).

## Open Constructor

| Command | What it does |
| --- | --- |
| `wails3 constructor [path] [--start]` | Open the project here, or the Start screen to create one. With `--start`, the path is where New Project begins |
| `wails3 init -n <name> -t fluid-views` | Create a project. Add `--look australis` for the other look, or `--no-git` to leave out the repository |
| `wails3 edit` | Open Constructor. Add `--view <file>` to choose a view |

## Add views and properties

| Command | What it does |
| --- | --- |
| `wails3 edit sync` | Regenerate bindings after changing Go, which `wails3 dev` does for you |
| `wails3 edit new view\|component\|theme <name>` | Add a starting file |
| `wails3 edit add property <model>.<Name> <type>` | Add a property to a view's Go, and sync. `<type>` is `string`, `bool`, `float64`, `[]string`, or a struct as `Note` or `[]Note`, which is written with an `ID` and a `Title` if there is none |
| `wails3 edit add action [--trigger <text>] [--takes <Struct>] <model>.<Name>` | Add a `func() error` method, and sync. `--trigger` finishes its comment. `--takes Note` makes it `func(row Note) error`, which a list's row calls with that row |

## Read and change Go code

| Command | What it does |
| --- | --- |
| `wails3 edit code get <model>.<Name>` | Print an action's Go as JSON, with the hash that `set` needs |
| `wails3 edit code set --hash <hash> <model>.<Name>` | Replace an action's Go from stdin. Refused if the file changed since `get` |
| `wails3 edit code get-file <file.go\|model\|model.Name>` | Print a whole Go file as JSON, even one that does not parse |
| `wails3 edit code set-file --hash <hash> <file.go\|model\|model.Name>` | Replace a whole Go file from stdin. Text that does not parse is written, and the result says what is wrong |
| `wails3 edit code where <model>.<Name>` | Print where a property or action is declared |
| `wails3 edit code uses <name.view.json>` | Print whether each member of a view's model could be removed, and why not |
| `wails3 edit remove property [--type <type>] <model>.<Name>` | Remove a property nothing in the project uses, and sync. Refused, with the reason, if a view or any Go uses it or it has a comment |
| `wails3 edit remove action <model>.<Name>` | Remove an action that is still the stub `add action` wrote, and sync. One with code in it stays |

## Work with data objects

| Command | What it does |
| --- | --- |
| `wails3 edit data new [--fields <fields>] <object>` | Make a data object and its generated struct. Fields are `title!,body:text,done:bool`, where `!` makes one required, and types are `string`, `text`, `bool`, `int`, `float64`, `money`, `time`, `timeOfDay` and `[]string`. Results are JSON |
| `wails3 edit data link [--name <object>] <object> <other>` | Make a link object between two objects, for many-to-many: a data file with a required reference to each, named `<object>-<other>` unless `--name` says otherwise. A form then picks many through it, as **Pick many through a link** under [Say what a field may hold](/experimental/constructor/notes-app/#say-what-a-field-may-hold) shows |
| `wails3 edit data list` | List the objects |
| `wails3 edit data show <object>` | Print one data file |
| `wails3 edit data add-field [--required] <object> <name[:type]>` | Add a field, or bring back one that was removed |
| `wails3 edit data rename-field <object> <field> <name>` | Rename a field and keep its ID and values. Every view and rule that names it follows: bindings, `{row.…}` text, columns, sorting, filters, formats, highlights, row buttons, stats, charts, data-sources' `order` and `where`, and the names an expression reads |
| `wails3 edit data remove-field [--force] <object> <field>` | Remove a field. Refused while anything names it, with every place that does, or while records hold a value. `--force` passes what a view shows, which then shows nothing, and not a data-source's `order`, a computed value, a rule or a schedule. Its column stays |
| `wails3 edit data set-field [--label <text>\|--no-label] [--type <type>] [--currency <code>] [--key] [--required\|--optional] <object> <field>` | Change a field's label, type, key or required. Its ID, column and values stay. `--currency` sets a `money` field's currency, such as `EUR`; a field that becomes money without one takes the project's |
| `wails3 edit data set-field [--choices <a,b>] [--default <value>] [--on-update now] [--unique\|--not-unique] [--min <n>] [--max <n>] [--exclusive-min <n>] [--exclusive-max <n>] [--max-length <n>] [--clear <keys>] <object> <field>` | Say what a field's values may be, as [the data file's keys](/experimental/constructor/notes-app/#say-what-a-field-may-hold) do. `--clear default,min` takes settings away. A setting no record could meet is refused |
| `wails3 edit data set-field --references <object> [--display <field>] <object> <field>` | Make a field hold a record of another object, named by its data file, and say which of that object's fields shows for it. The field takes the type of that object's key. An object with no data file, or a display it has no field for, is refused with what there is. `--clear references` takes the reference away, refused while a computed value or a rule reads through it |
| `wails3 edit data set-object --locale <tag>\|--no-locale <object>` | Write an object's numbers and money in a locale, such as `de-DE`, or take its locale away |
| `wails3 edit data computed [--label <text>\|--no-label] <object> <name> <expression>` | Add a computed value, or change one's expression. The expression is checked by the code the app runs, with the project's other data objects, so it can read through a reference and total the records that refer to its object. Nothing is written if it fails |
| `wails3 edit data rename-computed <object> <name> <new name>` | Rename a computed value and keep its ID. The views that name it follow, as a field's rename does |
| `wails3 edit data remove-computed [--force] <object> <name>` | Take a computed value out. Refused while a view names it or a rule reads it, as a field is. `--force` does not pass a rule |
| `wails3 edit data samples [--seed\|--no-seed] <object> <json\|->` | Replace the samples with a JSON list of records, by field name or ID. `--seed` puts them in the app's table when the table is made |
| `wails3 edit data samples --suggest <count> <object>` | Add that many sample records made to fit the object, none of which its checks or rules would refuse |
| `wails3 edit data rule <object> <json\|->` | Add a rule, or replace the one with its `id`: `{"name": "…", "on": ["create"], "actions": [{"type": "notification.send", "params": {…}}]}`. The rule is checked as an expression is |
| `wails3 edit data remove-rule <object> <id>` | Take a rule out |
| `wails3 edit data schedule <object> <json\|->` | Add a schedule, or replace the one with its `id`: `{"id": "…", "at": "08:00", "every": "day", "actions": […]}`, as **Run something on a schedule** under [Add a rule](/experimental/constructor/notes-app/#add-a-rule) shows. Checked as a rule is |
| `wails3 edit data remove-schedule <object> <id>` | Take a schedule out |
| `wails3 edit data export-csv [--samples] [--out <file.csv>] <object>` | Give an object's records as CSV, as an Export CSV button writes them, from the development database or else the samples. `--out` writes a new file |
| `wails3 edit data import-csv [--samples] <object> <file.csv\|->` | Import a CSV file's rows as new records, each through the defaults, rules and checks a form's save runs, into the development database or else the samples. A unique clash refuses the whole file. The answer says how many were imported and each row skipped, with why |
| `wails3 edit data preview [--name <name> --expr <expression>] <object>` | Print the samples with their computed values worked out, as JSON. `--name` and `--expr` try a value without writing it |
| `wails3 edit data simulate [--write create\|update\|save\|delete] [--values <json>\|-] [--now <time>] <object>` | Print what one write would do on the samples, through the checks and rules the app runs, `unique` included, as JSON: the record as stored, what the rules set, their notices and the records they create, or the refusal. `--write` is `save` unless given, and an update names the key and only what changes. `--now 2027-01-15 09:30` runs it at that time, for its defaults, stamps, rules and computed values. Nothing is written |
| `wails3 edit data suggest <name>` | Print the fields an object of that name usually has, shaped by the project's other objects, as the Data tab offers them, as JSON. For an object there is, also the computed values its fields and related records suggest, such as places left from bookings. Nothing is written |
| `wails3 edit data scaffold [--view <name>] [--replace] <object>` | Write a view with a list, a form, New, Save and Delete. The form edits each field with the control for its type, a reference with a select of the records it can point at, and each link with a choice of many |
| `wails3 edit data hook <object> <BeforeSave\|BeforeDelete>` | Add a stub for a hook in handwritten Go |

## Check and preview a project

| Command | What it does |
| --- | --- |
| `wails3 edit toolkit` | Repair the project's link to FluidUI after you move the project |
| `wails3 edit eject [--view <file>]` | Write a view as Go in `views/<name>_view.go`, one way |
| `wails3 edit check --json` | Validate views, components and themes |
| `wails3 edit list --json` | List components, properties and theme tokens |
| `wails3 edit shot --out <file>` | Draw a view to a PNG. Bound text shows its property name. `--view`, `--dark`, `--width` and `--height` are optional |

## Import themes

| Command | What it does |
| --- | --- |
| `wails3 edit import theme <css> <name>` | Convert a shadcn stylesheet |
| `wails3 edit import shadcn <directory>` | Produce a conversion work list |
| `wails3 edit import constructor [--json] <directory>` | Convert a Constructor project, its `constructor.json` and `assets`, into views and data files of this project, and list what it could not carry across; `--json` prints the files written and what did not come across as JSON. A Database form's money, time of day, reference and pick-many fields get the controls a made form gives them, with money's currency in its placeholder. A table's date with no format shows as `short`, as Constructor showed it. Each object others refer to gets a note on what deleting one did in Constructor, and how to refuse the delete with a rule instead |
