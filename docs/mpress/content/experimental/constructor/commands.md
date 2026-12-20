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
| `wails3 edit data new [--fields <fields>] <object>` | Make a data object and its generated struct. Fields are `title!,body:text,done:bool`, where `!` makes one required, and types are `string`, `text`, `bool`, `int`, `float64`, `time` and `[]string`. Results are JSON |
| `wails3 edit data list\|show` | List the objects, or print one data file |
| `wails3 edit data add-field [--required] <object> <name[:type]>` | Add a field, or bring back one that was removed |
| `wails3 edit data rename-field <object> <field> <name>` | Rename a field and keep its ID and values, and change the views that use it |
| `wails3 edit data remove-field [--force] <object> <field>` | Remove a field. Refused if a view uses it or records hold a value. Its column stays |
| `wails3 edit data scaffold [--view <name>] [--replace] <object>` | Write a view with a list, a form, New, Save and Delete |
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
