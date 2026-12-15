# Start prompt: FluidUI early access

Build the first private early-access release of **FluidUI** so trusted third
parties can try it and give feedback. Read
[the proposal](wails-views-proposal.md) and applicable `AGENTS.md` files first.

> **Document status (2026-11-04).** Checked against the pickup branch at `b27a8a05b`.
> The canonical copies live in `v3/internal/fluidui/docs/` in `wails-gpu`.
>
> **Repository:** `wailsapp/wails-gpu` exists and is private. `taliesin-ai` has maintain
> access, not admin, so repository settings need an organization owner.

## Scope

1. A new private repository, **`wailsapp/wails-gpu`**: upstream Wails plus the
   FluidUI work, including Constructor. Browser work stays out.
2. A new template that creates and runs a simple native demo.
3. **Constructor as a project CLI.** Run it in the project directory to edit that
   demo's views and manage their Go code. It is not part of the application: there
   is no in-app button or edit mode, and application binaries do not link the editor.
4. An experimental flag, on by default in `wails-gpu`.

Later, the work moves to public `wailsapp/wails` by PR, with the flag off by
default. That PR is not part of this work.

**`wails-gpu` is private. Never make it public, and never change its visibility.**
GitHub visibility is per repository, so a private branch on public `wailsapp/wails`
is not possible.

Keep the FluidUI name. Do not run the `fluidui` to `gpui` rename here.

`fluidui` moves to **`v3/internal/fluidui`** and joins the `github.com/wailsapp/wails/v3`
module, so its import path is `github.com/wailsapp/wails/v3/internal/fluidui`. The later
PR needs no import rewrite. Go only allows code inside the `v3` module to import it, so
applications use the public `pkg/` packages and never FluidUI directly.

## Retrieve the work

| Role | Location |
| --- | --- |
| Destination | `wailsapp/wails-gpu` (created; **private only**) |
| Wails base | `wailsapp/wails`, branch `master`, observed at `b64935046b44` on 2026-11-04 |
| FluidUI source | `taliesin-ai/fluidui`, branch `handoff/wails-views-native-ui` at `b27a8a05b`, baseline `e56ce55c09ea54390a34a5522662002df943d3a8` |

Upstream has no `main` branch. "Upstream main" means `master`, which holds both
`v2/` and `v3/`.

Use `gh` for GitHub work:

```sh
gh repo clone taliesin-ai/fluidui fluidui-wails-views -- \
  --branch handoff/wails-views-native-ui --single-branch
```

Use `taliesin-ai` for all commits and all GitHub work, with a repository-local Git
identity because the global one is not `taliesin-ai`. If `taliesin-ai` lacks a
permission, stop and report it; never switch accounts. Every push needs explicit user
confirmation. Confirm `visibility` is `PRIVATE` before every push.

Track work in `wailsapp/wails-gpu` issues once the repository exists, using the
numbered worktree workflow from `AGENTS.md`. Design history stays in FluidUI #120.
Do not start a broad audit.

## Assemble the repository first

This is a prerequisite, not part of the feature timebox. See the proposal's
[assembly section](wails-views-proposal.md#repository-assembly).

- Start from a snapshot of upstream `master`, without `.github/workflows/` and without
  upstream history, and record the upstream commit in the first commit message. Do not
  use a GitHub fork: a fork of a public repository cannot be private.
- Import a selected snapshot from the pickup branch. **Never push FluidUI history or
  branches**, because excluded browser work would stay reachable to third parties.
- Use `master` as the branch. The repository's default branch setting says `main`; an
  owner may need to change it.
- Leave out `outputs/`, `IMPLEMENTATION.md`, FluidUI's `.claude/` and `.beads/`, and
  `fluidui/artifacts/` (544 tracked files).
- Move `fluidui/` to `v3/internal/fluidui/`, merge its `go.mod` and `wailsui/go.mod` into
  `v3/go.mod`, and rewrite import paths as one mechanical commit.
- Port the `v3/` integration with three-way merges from shared commit `dff193f2a`.
  Do not copy FluidUI's `v3/` tree over it: that tree is older and would revert
  upstream work.
- Hold back the `fluidui`, `australis` and `fluidui` templates. They import FluidUI
  directly, which cannot compile from outside the `v3` module.
- Before the first push, confirm that excluded paths appear in no commit, and that
  `go list -deps` on the template and Constructor finds no `asmr` package.

On the pickup branch, `fluidui` has no `asmr` import outside
`fluidui/integrations/asmr/`, no `asmr` entry in its `go.mod`, and no `audiocodec` use,
so separation is clean.
Stop and report if that turns out not to hold.

## Build and reuse

Use the module's required Go toolchain and tracked preparation script. No files
from the original machine's cache are required:

```sh
cd v3
CGO_ENABLED=0 go test ./internal/fluidui/constructor -count=1
CGO_ENABLED=0 go run ./internal/fluidui/cmd/constructor
```

The editor needs a graphics-capable desktop. Native Wails acceptance needs the
host's normal cgo/platform prerequisites. Keep generated `native/` dependencies
ignored; change preparation sources, not generated copies.

Entry points: `constructor.Load(path)`, `Document.Save(path)`,
`BuildWidgetsWithOptions(window, parent, options)` and `NewEditor(doc, theme)`.
`model.go` preserves unknown JSON; `document.go` owns undo transactions;
`editor_canvas.go` already handles drag/drop. `render.go` is the existing preview
compiler. Avoid a second runtime renderer.

`cmd/constructor` is the starting point for the project CLI. It has `-project`, read-only `-analyse <wails project>` and `-mcp` for automated virtual
input. `AnalyseProject` already parses Go projects but writes nothing, so managing Go
source is new work. Extend these instead of writing another editor.

## Required result

1. **Template.** Add a template, proposed name `fluid-views`, using only public `pkg/`
   packages, because applications cannot import FluidUI. `wails3 init` produces a simple Preferences
   demo: an input, a checkbox and a Save button loaded from an embedded
   `*.view.json`, bound to Go state, in a Wails-owned native window, following the
   project convention below. Register it as a local-checkout template, so `wails3
   init` writes the `replace` lines testers need, without any `asmr` lines.
2. **Constructor CLI.** Run in a project directory, Constructor finds the project's
   views, opens them in the native editor, and saves back to the source files.
   Commands: `wails3 edit`, and `wails3 edit sync` for a headless regenerate. Both forward to a separate binary so `wails3` still does not
   link the renderer. No running application is needed.
3. **Convention and managed code.** Constructor discovers bindable
   properties and actions by analysing Go source, then manages that code: it writes
   a standard embedded `views.manifest.json` and generated registrations, and edits
   handwritten Go additively. See the proposal's
   [project convention](wails-views-proposal.md#project-convention). Preview uses
   sample values stored in the view file, with stub actions.
4. **Public API.** Settle the minimal Wails-native API first. New contracts belong
   to `pkg/fluidui` and `pkg/application`. They must not expose FluidUI, Ebitengine or
   Constructor types through aliases or signatures. Carry `v3/pkg/fluidui/window` over at its
   existing path. Its aliases are accepted while the repository is private and must be
   resolved before the public PR. Keep the public API as the only way applications
   reach the toolkit.
5. **View loading.** Add schema-backed `*.view.json` loading on Constructor's
   versioned tree. Preserve existing projects and unknown data. Validate IDs,
   containment, properties, required features and references, with node/property
   diagnostics.
6. **Bindings.** Bind registered typed string/bool properties with explicit one/two-
   way modes and named Go click actions. Reuse `reactive/`, dispose subscriptions,
   and preserve editing/IME ownership. Business logic stays in Go; no expression
   language.
7. **Editing.** Retain drag/drop, properties, undo, save and reopen, and add native
   binding/action selectors.
8. **Theming.** Use existing Borealis and Australis families and light/dark/system
   preferences. Reuse current picking, property, transition, morphing, state-transfer
   and rendering behaviour. Runtime snapshots are not authored layouts; see the
   proposal's compatibility table. The bounded DTCG adapter is the first item to cut
   if time runs short; use existing themes instead.
9. **Experimental flag.** One default, defined in one place, gating the template,
   the Constructor CLI and the new native API. `wails-gpu` sets it on. See the proposal's
   [flag section](wails-views-proposal.md#experimental-flag).

Keep work event-driven. `FramePending` currently returns true for an attached
reactive scope: do not promise idle sleep or remove that guard without wake and
deadline tests. Preserve accessibility and the animation/reduced-motion gate. Test
editing, binding echo/disposal, invalid references, unknown-field round-trip and
theme changes.

## Acceptance

From a clean clone of `wails-gpu`, following only its written instructions:

1. Prepare dependencies, build `wails3`, and create a project from the template.
2. Run the app. Edit the input, toggle the checkbox, invoke Save, and switch
   light/dark without losing values. Quit.
3. In the project, run Constructor. Drag in a control, create or select a binding
   and an action, preview with sample data, save, close, and reopen.
4. Confirm new Go fields and stubs landed in the handwritten file with existing code
   and comments untouched, then rerun the app and confirm the edit works with the
   bound Go state.
5. Confirm undo/reorder preserve bindings, and invalid references name the node and
   property.
6. Confirm with `go list -deps` that the app does not link the editor and that
   neither the app nor Constructor links `asmr`.

## Time and reporting

Follow the proposal's plan. The feature cap is 16 hours, with repository assembly
outside it. Day one ends with the template running its demo. Day two ends with
Constructor save/reopen and acceptance. If construction/loading is not working by
midday on day one, reduce component coverage and report the blocker. Use remaining
time for correctness, not new syntax, another editor or renderer tuning.

Acceptance runs on **`macbook-node1`** for now; all other hosts are untested and must
be reported that way. The native window has Metal, GTK4 and Direct3D hosts on the pickup
branch, so early access is not limited to macOS by code, but only macOS will have been
tested. Resize
remains unresolved (#97); uncommitted #97/#119 prototypes are not included and are
not dependencies.

Finish with exact commits, launch commands, a runnable sample and acceptance results
for available desktop hosts. State untested platforms explicitly. A screenshot or
compile-only run does not prove binding, editing or platform interaction.

## Assembly status

Built on `macbook-node1` from the assembled repository:

- `go build ./...` passes on macOS, apart from upstream's iOS-only asset package.
  `pkg/application`, `pkg/fluidui/window`, `wailsui` and `wails3` compile for Windows.
  Linux is not compiled here.
- `cmd/constructor` renders pixel-identically to the pickup branch. The Wails-hosted
  editor builds but has not been run.
- No excluded path appears in any commit. Nothing links `asmr`, and `wails3` links no
  FluidUI package.

Known issues, none caused by assembly unless stated:

- `workspaces`: `TestPointerDropPreviewChoosesTargetEdge` and
  `TestFloatingPointerMoveResizeAndCancel` fail, and the second panics, hiding any later
  tests in that package. Both fail identically on the pickup branch.
- Constructor's panels share the project's skin, because a UI has one skin.
- 40 catalogue specimens exist only in Borealis; they are step 3's work list, and step 3
  is not done.
- The `internal/fluidui/australis` sub-package shares its name with the root package
  until step 3 moves its widgets across.
- Native GPU content on Linux needs a GTK4 host: the cgo one, or the `purego` one, which
  a build with the `purego` tag uses and which needs no C compiler. Both put a
  webview inside a GPU window; the `purego` host registers the widget classes for that
  with GTK at run time, and refuses, for that feature only, a GTK whose class layout is
  not the one it knows. It has run on arm64 under X11 with software OpenGL only. GTK3 builds compile and fail at run time
  with a clear error.
- Media has no Windows player.
- `pkg/fluidui/window` is still public, but it only hosts windows; its types expose `internal`
  packages, so applications cannot use it directly.
- `cmd/fluidui-demo` opens at 1440×960, which macOS shrinks on shorter screens just after the
  first frame, so its content visibly drops. It is a development tool, not the template.
- The Constructor toolbar's Build app, Run app and Stop app buttons have no handlers yet.
  Phase 2 of [Constructor onboarding](constructor-onboarding.md) connects them.
- The Constructor toolbar overlaps the panel title bars in `-output` captures. The
  pickup branch renders the same.
- Some evidence documents name internal test hosts such as `mac-node1`.

## Implementation status

The `fluid-views` template works on `macbook-node1`. These are implemented:

- `v3/pkg/fluidui`: `Property`, `Bindings`, `LoadView` and `NewWindow`. It exposes no FluidUI
  types, so no alias facade was needed: the template's interface comes from the view
  file. A test fails if a FluidUI type reaches the exported API.
- `wails3 edit` opens a project's view in Constructor by `go run` through the project's
  `replace` lines, so no `v3/cmd/wails3-edit` binary exists. `wails3 edit sync` generates
  `views_gen.go` and `views.manifest.json` from the Go source, using `internal/viewgen`.
- `WAILS_EXP_FLUIDUI` in `internal/features` gates the template, `wails3 edit` and
  `view.NewWindow`. Its default is on here.

Deviations from the plan above:

- Windows are created with `view.NewWindow`, not `app.Window.NewNative`, because
  `pkg/application` cannot import the toolkit.
- Read-only properties use `view.BindReadOnly`, not `fluidui.Computed`. Generated registrations
  are all two-way capable for now.
- Any exported `func() error` method becomes an action, including `Preferences.Open`.

Verified: typing, clicks, Save writing to disk, restoring in a new process, and dark mode
ran in the real Metal window through the toolkit's input dispatcher. A normal window
idles at about 1% CPU. `FrameLimit` forces continuous frames, so captures do not exercise
idling: a repaint after waking from idle is established from the scheduler code, not
observed.

Added for early access, on 2026-11-04:

- Live reload: `wails3 dev` sets `WAILS_FLUIDUI_DIR`, and `pkg/fluidui/live.go` swaps the view in
  place, keeping Go state. A bad save keeps the last good view and shows a banner. Builds
  tagged `production` ignore it.
- `views/themes/*.theme.json` and `views/components/*.component.json`, which need no
  compile. Theme files accept plain values and the `$value` form with aliases; they are a
  bounded subset of DTCG, and they change colours, sizes and timings, not how a control
  is drawn.
- `Bindings.RegisterComponent` makes a serialised component first class in any build. A
  component's events fire with no Go connected: `View.OnComponentEvent` and the Wails
  event `wails:view:component` receive them. New bindable state still needs Go.
- Every catalogue type runs except `dropzone` and `database-form`, which are refused and
  hidden from the Library. All the shadcn components the importer tracks have an equivalent,
  and `wails3 package` works on all three platforms. `constructor.BindingTargets` and `EventTargets` are the one table.
- `wails3 edit check|list|shot|new|import`, view tools in `wails3 mcp`, and
  `WAILS_FLUIDUI_MCP` for `inspect`, `screenshot` and `input` in a development run, in
  views and in windows built in Go, which share `automation.Windows`.
- Constructor edits bindings and events, follows files changed by other tools, and refuses
  to overwrite them silently.

Verified from a clean setup, with a real window, on 2026-11-04: macOS on Metal, Linux
amd64 with GTK 4 on a virgl GPU, and Windows Server 2022 on the WARP software renderer. On
each: install, create, draw, live reload, a component added at runtime, its event, a
production build, and Constructor staying open. Linux and Windows ran from an archive with
no `.git`. The whole README ran on macOS only. Linux on Wayland, Windows on a real GPU,
Linux arm64 and Windows arm64 are not verified.

Not implemented:

- Renaming a field or action from Constructor. Adding one works: naming a new property or
  action writes it into the handwritten Go, as one undo step with the design.
- The VS Code schema association. Lists have sample rows on the canvas.
- A public API for custom-painted controls. `CustomElement` exists but is internal.

Not verified: OS-level keyboard, mouse and IME input (automation goes through the
toolkit's dispatcher), and a person using Constructor by hand.

Applications do not link the editor: `pkg/fluidui/view` imports `viewdoc`, and only tests and
`cmd/constructor` import the `constructor` package.

## Settled decisions (2026-11-04)

- The editor is Constructor; there is no separate "Composer".
- Repository assembly sits outside the 16-hour feature cap.
- `v3/pkg/fluidui/window` is carried over at its existing path while private.
- `fluidui` lives at `v3/internal/fluidui`, inside the `v3` module. Testers use `replace`
  lines that `wails3 init` generates, pointing at their checkout.
- FluidUI's WASM target stays in the repository. Browser acceptance stays out of scope.
- Acceptance host is `macbook-node1`.
- `wails-gpu` stays private. GitHub has no private branches.
- The project convention and Go rewriting are approved. The command is `wails3 edit`.
- `fluidui/artifacts/` stays out.
- There is one widget set with one API; a skin supplies only paint, theme, metrics and
  motion timing. No family-only widgets, thin wrappers or platform-only widget code.
  Platform integration (accessibility, clipboard, system preferences, media, window
  backends) stays per-OS behind one interface, held to equal coverage.
- `pkg/fluidui` is the only public package for testers. `pkg/australis` is removed; `pkg/fluidui/window`
  remains as the window host until its re-exports go.
- NanoUI and Nova stay out of this work and retire later.
- Order: (1) one host and skin-owned motion, done; (2) remove wrappers and the public
  re-export layer, done; (3) move family-only widgets as testers ask; (4) rename the
  root package to `australis`, done. Only upstream attribution still says shadcn.
- Unsized controls keep their natural size in flex parents in every skin, and sliders
  take a row's free width.

## Open decisions

1. Should the `fluidui`, `australis` and `fluidui` templates return? They need public
   facades, or a rewrite against `pkg/fluidui`.
