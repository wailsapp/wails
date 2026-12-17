# Constructor onboarding

`wails3 constructor` is the one command that creates, edits, runs and builds a project into a full application.
Decided 2026-11-04. Phases 1 and 2 together are the first complete path to a built app.

## The rule

Constructor is a tool beside the application, started by `wails3 constructor`. It can
create, edit, run and build a project, and it is never part of the application binary.
This replaces "run Constructor in a project directory" and "generation and packaging are
out of scope" in the proposal. Separate process, and no in-app edit mode, both stand.

Constructor never reimplements a CLI feature: it calls `wails3`, through
`internal/fluidui/projecthost`, which only `cmd/constructor` may import. Children use the
`wails3` that started Constructor, passed by path, because another may be on `PATH`.

## `wails3 constructor`

| Situation | Result |
| --- | --- |
| `views/` and `go.mod` here or in a parent folder | Same as `wails3 edit` |
| `wails3 constructor <path>` | Opens that project folder or view file. Any other folder gets the Start screen, with New Project beginning there |
| Any other folder | Start screen, run from the toolkit checkout |
| A web Wails project, or a Go module with no views | Start screen with a note; never converts it |
| `views/` exists but the `replace` target is missing | Start screen with the problem named |
| `--start [path]` | Start screen even inside a project. New Project begins at the path, or beside it if the path is a project |

`wails3 edit` stays strict for scripts and agents. With no project it errors and adds "run
wails3 constructor". Its subcommands stay put.

Before any window exists, the CLI does the checks in the terminal, because a window cannot
report what stops it opening: the toolkit checkout (`debug.LocalModulePath`), Go on `PATH`,
the toolkit's engine in that checkout, and on macOS Apple's Command Line Tools, naming the
single fix for each. Then it runs `go run ./internal/fluidui/cmd/constructor` with
`cmd.Dir=<checkout>/v3` and `GOWORK=off`. The engine is part of the `v3` module, so there
are no `replace` lines to set up. It compiles with `CGO_ENABLED=1` on macOS, which Wails
needs there, and `CGO_ENABLED=0` elsewhere, with `-tags purego` on Linux so that GTK is
opened at run time and no C compiler or development packages are needed.

A project opens in the same process when its `replace` target is this checkout, syncing with
`viewgen` on open and close. Otherwise Constructor runs `wails3 constructor <project>` and
exits, so a project is always edited by its own toolkit.

## Templates

One system. A starter is a folder beside `fluid-views` with `native: true`, so
`wails3 init -t <name>` works for all of them, and Constructor creates projects by calling
`wails3 init`. Name checks in `templates.go` become `template.Native`. Shared files live in
`_views/`, which is not itself a template. `Template` gains `title` and `preview`, and
`wails3 init -l --json` lists them.

The Start screen is the existing Editor in Preview mode on a template's view, copied to a
cache folder, so skins and theme morphing need no new code. The cache copy never enters
recents. Bound nodes carry realistic sample text in `props`, because the canvas does not
evaluate bindings. No Go runs in a preview.

## New projects

New projects start with a Git repository and a first commit. `wails3 init` gains this for
native templates. The module name comes from the project name rather than `changeme`.

## Phases

Each of phases 1 to 6 has its parts in the code. Phase 7's `wails3 template save` does not exist yet.

1. `wails3 constructor`, terminal checks, Start screen, New Project dialog, `views-blank`
   and `fluid-views`, opening in place, relaunching on a different toolkit.
2. Run, Stop, Build and Package, a Console panel, and opening a project with a Go syntax
   error.
3. Recovery: environment checks, retry after a failed create, reconnecting a moved project.
4. Starter templates: Notes, Dashboard, Form wizard, and tests for each.
   Delivered as examples: `example: true` in a `template.yaml` lists a template under
   Examples on the Start screen, closed until someone opens it. `demo-notes`, `demo-tasks`,
   `demo-dashboard`, `demo-chat`, `demo-gallery` and `demo-settings` are the set.
5. Go edits: New property, New action, windows, new fields, new stubs, new files, the
   body of one action and a whole file, the last of which opens and saves with a syntax
   error. An outside change asks which version to keep.
   `wails3 edit add` and `wails3 edit code` are the only way in; the control's right-click
   menu and the Inspector call them through `Editor.Code`.
6. Project management: files panel, theme picker, component and theme editing, Problems list.
7. Handing over: build dialog, `wails3 template save`, saved templates.

## The tour

"Take the tour" takes a new person through the real editor to a working app of their own.
It starts from the Start screen and from Help in the ⋯ menu, and offers itself once, on the
Start screen of a first run with no recent projects.

It works on a practice project made by `wails3 init -t views-blank`, in a folder nothing
else has, and reads and fills in nothing while another project is open. What is remembered
is `tour.json` in the state folder, which `-state` moves as it does everything else.

Steps are the table in `constructor/editor_tour_steps.go`: words, a stage, a condition, and
an `aim` that says what to point at now. To add one, add a row, and a row in `tourPerson` in
`editor_tour_test.go`, which walks every step by doing it. A condition reads the editor, so
it holds however the thing came about. `fill` is what Skip step leaves for later steps.

The card and spotlight are `Guide` widgets, which stay above dialogs and in reach of a modal
one. `-tour step` or `-tour step:state` opens a step for a picture, and `tour_state` and
`tour_action` are the MCP tools. An agent does a step itself, with click and drag on the
targets `tour_state` gives.

`TestLiveTour` in `cmd/constructor` takes the whole tour in the real app that way, in light
and dark: the offer, a project from `wails3 init`, the drags, a real Run, the Go typed, saved
and rebuilt, and a real Package. It reads the card with `tour_state` and never skips a step.
`-offer-tour` makes the first run's offer under `-mcp`, which otherwise leaves it out.

A button named as a method the project already has, such as Greet, is offered that method
by the action list. The Connect and Code cards then say so, and do not promise new Go.

Applications do not link the editor: nothing under `pkg/fluidui` imports `constructor`.
