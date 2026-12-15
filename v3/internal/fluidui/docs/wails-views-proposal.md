# FluidUI: serialized native layouts

> Constructor's role has changed since this was written: see
> [constructor-onboarding.md](constructor-onboarding.md).

Proposal for [FluidUI issue #120](https://github.com/wailsapp/wails/issues/120),
2026-11-04. This records an investigation and a delivery plan for a private early
access release. The proposed format extensions and Wails public API are not
implemented by this document.

> **Document status (2026-11-04).** Checked against the pickup branch at `b27a8a05b`.
> The canonical copies live in `v3/internal/fluidui/docs/` in `wails-gpu`.
>
> **Repository:** `wailsapp/wails-gpu` exists and is private. `taliesin-ai` has maintain
> access, not admin, so repository settings need an organization owner.

## Goal and delivery target

The aim is to give trusted third parties early access for feedback. The work goes
into a new repository, **`wailsapp/wails-gpu`**: upstream Wails plus the FluidUI work,
including Constructor. Not all FluidUI work lands there. Browser work stays separate.

**The repository is private and stays private.** GitHub visibility is per repository,
so private branches on public `wailsapp/wails` are not possible.

The deliverable has one shape: a new template creates and runs a simple native demo,
and **Constructor, run as a CLI in the project directory**, edits that demo's views
and manages their Go code. Constructor is not part of the application. There is no
in-app button or edit mode.

- FluidUI remains the name.
- `fluidui` moves to **`v3/internal/fluidui`** and joins the `github.com/wailsapp/wails/v3`
  module, so its import path is `github.com/wailsapp/wails/v3/internal/fluidui`. The later
  PR needs no import rewrite. Go only allows code inside the `v3` module to import it, so
  applications use the public `pkg/` packages and never FluidUI directly.
- All commits use `taliesin-ai`.
- The work eventually moves to public `wailsapp/wails` by PR, behind an
  [experimental flag](#experimental-flag) that is on by default in `wails-gpu`.
- Start prompt: [FluidUI agent handoff](wails-views-handoff.md).

### Sources

| Role | Location |
| --- | --- |
| Destination | `wailsapp/wails-gpu` (created; **private only**) |
| Wails base | `wailsapp/wails` `master`, observed at `b64935046b44` on 2026-11-04 |
| FluidUI source | `taliesin-ai/fluidui` branch `handoff/wails-views-native-ui` at `b27a8a05b`, baseline `e56ce55c09ea54390a34a5522662002df943d3a8` |

Upstream's default branch is `master`; it has no `main` branch. It holds `v2/` and
`v3/`, so `pkg/application` work targets `master`.

FluidUI's own `main` (separately observed at
`4159349558f633876da5121be8cbda83082cb1c8`) has diverged and moved `fluidui/` to
`gpui/`, with module `github.com/wailsapp/wails/gpui`. That reconciliation is no
longer on this path: `wails-gpu` takes the pickup branch's `fluidui/` layout. Do not
force-push over FluidUI `main` or merge the two histories.

### Repository assembly

Assembly replaces mainline reconciliation as the prerequisite. Resolve it before
treating the feature estimate as committed.

1. Start `wails-gpu` from a snapshot of upstream `master`, without `.github/workflows/`
   and without upstream history, and record the upstream commit in the first commit
   message. Workflow files need a token with the `workflow` scope and are not needed here;
   leaving them out also means no CI runs. Later upstream syncs and the public PR use
   diffs against the recorded commit. Do not use a GitHub fork: a fork of a public
   repository cannot be private. The repository exists, and `taliesin-ai` has maintain
   access. Use `master` as the branch. Its default branch setting currently says `main`,
   which an owner may need to change. Every push needs explicit user confirmation.
   Confirm `visibility` is `PRIVATE` before each push.
2. Import `fluidui/` from the pickup branch into `v3/internal/fluidui/` as snapshot commits,
   minus the exclusions below. **Do not push FluidUI history or branches.** Excluded work
   would remain reachable by third parties even after deletion from the tree. Merge
   `fluidui/go.mod` and `wailsui/go.mod` into `v3/go.mod` (7 new requirements, 2 version
   bumps) and rewrite import paths as one mechanical commit. Also leave out `outputs/`,
   `IMPLEMENTATION.md`, FluidUI's `.claude/` and `.beads/`, and `fluidui/artifacts/` (544
   tracked files).
3. Port the `v3/` integration with three-way merges. FluidUI and upstream share commit
   `dff193f2a`; a tree copy would revert 486 later upstream commits under `v3/`. The real
   delta is 162 files:

   | Files | Treatment |
   | --- | --- |
   | `pkg/fluidui/window/`, `pkg/australis/` (25) | Carried, with imports rewritten; `pkg/australis` later removed |
   | `native_content*`, `embedded_webview*` (14) | Carried |
   | `application.go`, `webview_window*.go`, `linux_cgo*`, `templates.go`, `init.go`, `dev.go`, `build-assets.go`, `go.mod` | Three-way merged, without GPUView changes |
   | Linux files changing only `!gpuview` build tags (about 40) | Not carried |
   | GPUView files and `application_server.go` (15) | Not carried; browser work |
   | `fluidui`, `australis`, `fluidui` templates and tests (37) | Held back; they import FluidUI directly, which cannot compile from outside the `v3` module |

4. Before the first push, confirm that excluded paths appear in no commit, and that
   `go list -deps` on the template and Constructor finds no `asmr` package.

### Tester access

Testers get read access to the private repository, clone it, run the preparation
script, and build `wails3` from that checkout. `wails3 init` then writes the `replace`
lines into the new project's `go.mod`. Merging FluidUI into the `v3` module leaves three:

```text
replace github.com/wailsapp/wails/v3 => <checkout>/v3
```

Go only applies `replace` in the main module, so every line must be in the tester's
project. A `replace` to the remote private repository is not an alternative here: the
prepared `native/` forks are generated and git-ignored, so a fetched module would not
contain them. Written setup instructions are part of acceptance.

### Browser work excluded

| Excluded | Where it is wired in |
| --- | --- |
| `asmr/` | `replace` lines in `v3/go.mod` and the `fluidui` and `fluidui` template `go.mod.tmpl` files; a path map in `v3/internal/templates/gpu_ui_template_test.go` |
| `v3/internal/gpuview/` | Imported by `v3/pkg/application/gpuview.go` and `application_gpuview_linux.go`, with `gpuview_disabled.go`, `application_headless.go` and `gpuview` build tags alongside |
| `fluidui/integrations/asmr/` | Optional integration including its browser command; all other `asmr` imports in `fluidui` sit here |
| `borealis/`, `htmlview/`, `node/` | Exist on FluidUI `main`, not expected on the pickup branch |
| `experiments/constructor-web/` | Reference-only; not imported by the runtime |
| Issue #119 EditContext prototype | Uncommitted; never included |

On the pickup branch, `fluidui` has no `asmr` import outside the integration, no `asmr`
entry in its `go.mod`, and no `audiocodec` use, so separation is clean. (FluidUI `main`
does use `asmr/audiocodec` in `gpui`, which matters for any future port from there.)
FluidUI's own WASM target stays in the repository; browser
acceptance remains out of scope.

## Recommendation

Call the feature **FluidUI**, using `*.view.json` files. Reuse Constructor's
versioned JSON tree and add JSON Schema, named property bindings, action references
and semantic theme resources. Extend the native Constructor editor. Keep logic in
Go and FluidUI behind the public Wails API.

This is the shortest credible route to an editable, serialized native interface.
JSON is less pleasant to hand-author than XML, but it avoids a new parser and
designer conversion layer. A concise XML authoring syntax can be considered later
against the same document model; two editable serializations are outside this
deadline. The JSON encoding is standard; the Wails component vocabulary is ours.

Constructor runs as its own process against files in the project, reusing the
existing native editor. Applications do not link it.

Serialize authored intent: component type, stable ID, properties, layout, resources
and binding/action names. Never serialize live widgets, closures, GPU resources,
native handles or renderer caches. User workspace arrangement and preferences stay
separate from the authored layout, using existing workspace snapshots where useful.

## Existing foundations

These are source findings, not fresh desktop acceptance:

| Existing source | What can be reused | Remaining work |
| --- | --- | --- |
| [`constructor/model.go`](../constructor/model.go) | Version-1 project/window/node JSON, stable IDs, props/style/children, unknown-field preservation | Schema and executable binding/action extensions |
| [`constructor/persistence.go`](../constructor/persistence.go) | Bounded loading and atomic save; failed save preserves dirty state | Public layout-loading boundary |
| [`constructor/document.go`](../constructor/document.go) | Validated, undoable insertion, movement, reordering and edits | Preserve new metadata through every operation |
| [`constructor/editor_canvas.go`](../constructor/editor_canvas.go) | Palette/canvas drops, nesting and selection overlays | Binding/action inspector fields |
| [`constructor/catalog.go`](../constructor/catalog.go) | Component/property/default/containment metadata | Public component registry shared with loader and schema |
| [`constructor/render.go`](../constructor/render.go) | Real native preview, design-mode input isolation, stable widget IDs | Shared construction path with public Wails controls |
| [`constructor/logic.go`](../constructor/logic.go) | Services, events, rule/action metadata and reference diagnostics | State-property binding contract |
| [`constructor/style.go`](../constructor/style.go), [`settings.go`](../constructor/settings.go) | Theme color tokens, style conversion, accent/radius settings | Typed resources, aliases, theme resolution and live invalidation |
| [`reactive/scope.go`](../reactive/scope.go) | Signals, dependency effects, batching, disposal and posted work | Public Wails property adapters; binding lifecycle |

The native entry point is [`cmd/constructor`](../cmd/constructor/main.go). It already
has `-project`, read-only `-analyse <wails project>` and
`-mcp` for automated virtual input, which makes it the starting point for the CLI.
[`constructor.md`](constructor.md) describes existing live editor tests, including
drag/drop, properties, preview, save/reload and dark mode. Those tests were not
rerun during this investigation.

The reference web editor is
`experiments/constructor-web` in FluidUI.
Its richer application model and generation logic are useful references. Repository
instructions make it reference-only, so reviving it as the product editor would
create another porting task. Reuse native Constructor first.

## Compatibility with the current FluidUI work

The serialized loader must use the existing engine rather than introduce a second
widget implementation. In particular:

| Current capability on the pickup branch | Consequence for FluidUI |
| --- | --- |
| [Borealis](../fluidui/AGENTS.md), [Australis](../../../pkg/fluidui/AGENTS.md) and the shared retained tree | Family selects styling. Use existing constructors and behaviour; do not create markup-only widgets. |
| [Catalogue and inspector](start-here.md), [`catalogue_registry.go`](../gallery/catalogue_registry.go) | Check both the application and Constructor catalogues when defining the registry. Not every composed demo entry is a serializable primitive. |
| [Live property, transition and A/B editor](../transitioneditor/README.md) | Reuse validated editing, picking and transition models. Adapt edits into Constructor undo transactions; raw inspector snapshots are not layouts. |
| [`structural_morph.go`](../../../pkg/fluidui/structural_morph.go), [animations](animations.md) | Preserve stable identities and the animation/reduced-motion gate. Allow future authored transition/state references; do not build another animation engine or serialize arbitrary runtime morph state. |
| [Component state transfer](component-state.md), [workspace docking](fluidui-workspaces.md) | Retain controller values, selection and ownership through existing transfers. `ComponentState` is explicitly not a file serialization format; hidden-window session state is not restart persistence. |
| [Retained rendering](../AGENTS.md), [native scheduling](native-scheduling.md) | Bindings invalidate the existing renderer on changes. Idle bindings must not add frame polling. Existing callbacks and unknown pending work retain conservative scheduling. |
| [Native host/accessibility](host-capabilities.md), [`v3/pkg/fluidui/window`](../../../pkg/fluidui/window/README.md) | Wrap the existing Wails-owned host; retain keyboard, IME, accessibility, scaling, teardown and drag/drop. The proposed public `NativeWindow`/UI boundary is still new work. |
| [Browser/WASM](browser.md) | Keep document and binding semantics independent of native handles, so browser work can adopt them later. FluidUI's WASM target stays in `wails-gpu`; `asmr`-based browser work does not. Browser acceptance and packaging are out of scope. |

The scheduler conservatively keeps a game with `Reactive != nil` pending in
[`stage/frame_schedule.go`](../stage/frame_schedule.go). Reusing the reactive
graph does **not** itself guarantee idle sleep. Wire posted work and wakes
explicitly, or document continuous polling until verified. Do not remove the
conservative guard without testing pending effects and deadlines.

Finished resize optimizations remain in the pickup baseline, but full-gallery
Linux resize cadence is still about 20 new-size swaps/s in the measured workload;
see [frame-pacing evidence](resize-frame-pacing-97.md). FluidUI is not a resize
fix. Uncommitted issue #97 scheduling and issue #119 browser EditContext prototypes
are excluded from this checkpoint; neither is a prerequisite for this slice.

## Formats considered

| Format | Useful precedent | Decision for two days |
| --- | --- | --- |
| [XAML](https://learn.microsoft.com/en-us/windows/apps/develop/platform/xaml/xaml-overview) | XML object trees, code-behind, resource dictionaries, binding syntax | Borrow the separation of layout, resources and Go handlers. Full XAML semantics and its control vocabulary would be a separate platform. |
| [Qt Designer `.ui`](https://doc.qt.io/qt-6/designer-ui-file-format.html) | Published XML schema, widgets, layout and signal/slot connections | An importer would still have to map Qt widgets, metrics and properties to ours. Qt Designer would not preview our actual controls. |
| [GtkBuilder](https://docs.gtk.org/gtk4/class.Builder.html) | XML objects/properties/signals and declarative bindings | Its GObject/GTK contracts do not directly describe our cross-platform GPU widgets. |
| [QML](https://doc.qt.io/qt-6/qtqml-syntax-propertybinding.html) / [Slint](https://docs.slint.dev/latest/docs/slint/reference/language/bindings/) | Reactive expressions and component composition | Adopting their language requires substantial runtime/compiler integration or an incomplete dialect. Poor deadline fit. |
| Constructor JSON + JSON Schema | Our editor, persistence and component catalog already use it | Recommended. Define one vocabulary and use it in the loader, inspector and diagnostics. |

Reusing an XML or JSON parser is straightforward. Reusing a foreign toolkit's
designer faithfully is harder: it must understand our component properties,
layout, themes and bindings. No reviewed option eliminates that adapter work.
This is an architectural assessment; no foreign-format import prototype was built.

[VS Code supports JSON Schema validation and completion](https://code.visualstudio.com/docs/languages/json#_json-schemas-and-settings).
Ship a local schema and file association with the starter; no new language server
or custom syntax extension is required for the first version. Schema validates
structure and property values; the loader must also validate IDs, references,
containment and binding types against the application's registrations.

## Proposed document and public API boundary

Keep the existing `version`, `name`, `windows` and node fields. The following
illustrates proposed additions; today's preservation of unknown fields does not
make `bindings`, `events` or the new theme settings executable:

```json
{
  "version": 1,
  "requires": ["wails.native-views/1"],
  "name": "Preferences",
  "theme": { "family": "borealis", "mode": "system" },
  "windows": [{
    "id": "main", "name": "Main", "title": "Preferences",
    "width": 640, "height": 480,
    "root": {
      "id": "content", "type": "page",
      "children": [
        {
          "id": "name", "type": "input",
          "props": { "placeholder": "Name" },
          "bindings": {
            "value": { "source": "profile.name", "mode": "twoWay" }
          }
        },
        {
          "id": "save", "type": "button",
          "props": { "label": "Save" },
          "events": { "click": "profile.save" }
        }
      ]
    }
  }]
}
```

Declare a required native-view feature/version when these additions are used;
legacy editor preservation is not a runtime compatibility guarantee. Keep the
existing Constructor version-1 loader and fixtures working. New runtime loaders
must reject unsupported required features with a useful diagnostic. Do not silently
rewrite existing files into a different shape.

Public entry points belong to Wails: `pkg/fluidui` owns document/component/property
contracts and `pkg/application` owns native windows. A public document loader
should accept an `fs.FS`, validate a view and instantiate it with registered
properties/actions. A selected view supplies content to the proposed
`app.Window.NewNative(...)`; loading data must not implicitly create windows.
Names and signatures remain a proposal until that public API is settled.

`internal/fluidui` owns execution and rendering. Public signatures must not expose
FluidUI, Constructor, FluidUI or Ebitengine types through aliases. The internal
adapter may initially call existing implementation modules; avoid moving the
entire renderer while introducing this slice. Keep renderer/widget construction
shared between code-authored UI, loaded views and Constructor preview. Runtime
apps must not import the editor, its generator or its project analyser. A separate
CLI keeps this true for development builds as well as production. `v3/pkg/fluidui/window` is
carried over at its existing path. Its aliases of FluidUI types conflict with this rule;
that is accepted while the repository is private and must be resolved before the
public PR. New contracts do not add to it. FluidUI sits under `v3/internal`, so the
compiler enforces that applications use public packages.
Nothing moves to `internal/fluidui`: only new adapter code goes there.

## Constructor CLI

Run Constructor in a project directory. It finds the project's views by convention,
opens them in the native editor, and saves back to the source files. No running
application is involved, so edits reach the application through its normal path:
rerun it, and the embedded view picks up the saved file. State-preserving hot reload
stays deferred.

The commands are `wails3 edit` and a headless `wails3 edit sync`, which regenerates
without a window and can run from the template's Taskfile before a build. Both run a
separate binary, `v3/cmd/wails3-edit`, through `go run` from the project, so the
project's `replace` lines resolve it to the tester's checkout. Today, `wails3`
links no `fluidui` code. Keeping that separation means ordinary CLI
users do not pay for the renderer, and a graphics failure cannot affect other commands.

## Project convention

Convention replaces configuration. Constructor analyses the
Go source to find what can be bound, and then manages that code.

```text
myapp/
  main.go
  views/
    preferences.view.json   authored by Constructor
    preferences.go          your code: state and actions
    views.manifest.json     generated, embedded
    views_gen.go            generated: embed and registrations
```

```go
package views

// A view file pairs with the type of the same name in package views.
type Preferences struct {
	Name       fluidui.Property[string] // bindable as preferences.name
	Subscribed fluidui.Property[bool]   // bindable as preferences.subscribed
}

// Exported func() error methods are actions: preferences.save.
func (p *Preferences) Save() error { /* your logic */ return nil }
```

Read-only properties use a separate type, such as `fluidui.Computed[T]`, and allow only
one-way bindings. Preview sample values are stored in the view file under `preview`,
edited in Constructor, so no Go code runs in the editor.

### What Constructor manages

| File | Ownership | Behaviour |
| --- | --- | --- |
| `*.view.json` | Constructor | Rewritten on save; unknown fields preserved |
| `views.manifest.json` | Constructor | Regenerated from analysis on every save or sync; embedded |
| `views_gen.go` | Constructor | Regenerated: `//go:embed` plus explicit registrations; marked as generated |
| `preferences.go` | You, with additive edits by Constructor | See below |

Handwritten Go changes in three ways:

- **Add.** Creating a binding adds a `fluidui.Property` field. Creating an action adds a
  method stub. Each is offered from the binding or action selector.
- **Rename.** Renaming a property or action updates the field or method, its Go
  references, and the view files. This is the first item to cut if time runs short.
- **Never delete.** Removing a binding leaves the Go code in place and reports it as
  unused. Constructor does not change existing function bodies, except for a rename.

Source safety:

- Go is edited with byte-range splices rather than reprinting the file, so comments
  and layout survive, then checked with `go/format`.
- Constructor refuses to write if a target file fails to parse, or changed on disk
  since analysis.
- Go changes happen on save, so in-editor undo stays document-only and Git covers
  source history. A failed save keeps the document dirty, as it does today.

Generated registrations keep the runtime explicit: there is no reflection at run time,
and registration calls are ordinary Go. The manifest gives the application a check at
mount: if the source changed without a sync, it reports a stale view with node and
property names, rather than failing silently.

`AnalyseProject` parses Go projects and finds services, methods and
events, but writes nothing. The generator owns only its own output. So discovery can
reuse existing analysis, while editing handwritten Go is new work and the largest risk
in the day-two plan.

## Bindings and logic

Use explicit registrations rather than embedding a programming language:

- Typed observable properties register under names such as `profile.name`, through
  explicit calls that [Constructor generates](#project-convention) from the source.
  Names are registry keys, not field paths reflected at run time.
  Start with string and boolean properties, one-way and explicit two-way modes.
- Resolve and type-check names once when mounting. Reuse the reactive engine for
  changed-property effects, batched invalidation and disposal when a view closes.
  Do not scan every control each frame or rebuild the whole tree for each edit.
- Two-way editing writes through a setter; equality checks prevent echoes. Define
  when text commits and preserve focus, selection and active IME composition on
  model updates. Read-only sources reject two-way registration.
- Actions register the same way, under names such as `profile.save`. The file connects an event
  to that action; Go owns business logic, validation, I/O and error handling.
  The first slice needs click actions and an enabled-state binding, not a general
  service-method expression evaluator.
- Computed properties and conversions are Go registrations. Async actions post
  results to the owning UI thread. Constructor preview uses sample values from the
  view file and stub actions; opening a design must not invoke application code.

Existing Constructor rules remain preserved and editable, but nothing runs them; do not
silently reinterpret those rules as the new property-binding system. An adapter can connect supported actions later.
Generated wiring goes into owned generated files. Constructor's edits to handwritten
files follow the [rules above](#what-constructor-manages): a generator must never
regenerate over user logic.

## Theming

Keep visual family separate from appearance: Borealis or Australis/Australis selects
the component styling; system/light/dark selects appearance. Both use the same
component behaviour. Layouts should usually reference roles such as surface,
foreground, accent, border, spacing and corner radius instead of literal colors.

Use the [DTCG 2025.10 token format](https://www.w3.org/community/reports/design-tokens/CG-FINAL-format-20251028/)
for theme resource files, as the first item to cut if time runs short: typed `$value` entries and aliases. This is a Community
Group specification, not a W3C Recommendation. Limit the first adapter to sRGB
color, pixel dimensions and aliases; diagnose unsupported types and alias cycles.
Do not claim full DTCG conformance. Use separate light/dark token sets selected by
Wails, rather than inventing a mode extension inside token values.

Resolution order is family defaults, application theme, named component style,
then explicit local override. Resolve resources in the layout adapter and pass
typed values into the renderer; do not introduce a CSS cascade or new CSS engine.
Theme switches invalidate dependent resources and controls without losing state.
Retain legacy Constructor tokens through an adapter. Respect existing reduced
motion and accessibility preferences, including high contrast; user styling must
not silently suppress those settings.

## Experimental flag

The work ships to third parties switched on, and reaches public Wails switched off.
Flipping the default must be the only difference needed between the two.

- One default, defined in one place, on in `wails-gpu`. Upstream already has this
  pattern: `internal/features` with `WAILS_EXP_USE_WAKE`. Add a matching feature,
  proposed `WAILS_EXP_FLUIDUI`, whose default is the only line that differs between
  the two repositories.
- It gates listing the new template, the `wails3 edit` command, and the new native API.
- The environment variable turns it on in public Wails.

The flag alone does not make the PR ready. Before the public PR, also resolve:

- **Dependencies.** Merging FluidUI into the `v3` module adds its requirements to
  `v3/go.mod`. Ordinary Wails applications must not link Ebitengine or FluidUI.
- **Module resolution.** `replace` lines do not apply to consumers of a published
  module, so the prepared `native/` forks need a publishing plan.
- **`v3/pkg/fluidui/window`.** Resolve its aliases of FluidUI types.
- **Platforms.** Decide what public users see where no native host exists.

## Early-access slice

This estimate assumes the prepared desktop build works and repository assembly is
done. It covers one experimental end-to-end slice, not completion of the broader
FluidUI/Wails migration. Use eight hours per day as a cap, 16 in total, with repository
assembly outside it. If the shared public construction boundary is not
working by midday on day one, reduce the component set before adding syntax or
another editor. Report the blocker instead of extending the timebox.

| Timebox | Deliverable and stop condition |
| --- | --- |
| Before day 1 | Assemble `wails-gpu`, confirm the exclusions, and rerun Constructor tests at the new base. Not counted in the feature timebox. |
| Day 1, hours 0-2 | Produce a compiling public surface for the window and the five controls, because applications cannot import FluidUI. Settle the minimal public document/property/action contracts, the schema, the project convention and the flag; select existing page/flex, text, button, input and checkbox controls. Preserve legacy fixtures. |
| Day 1, hours 2-5 | Shared validated mount path, registered string/bool bindings and click action; new template runs the Preferences demo from an embedded JSON file in a Wails-owned window. Registrations are handwritten at this stage. |
| Day 1, hours 5-8 | Light/dark switching, with the token adapter if time allows; test model-to-UI and UI-to-model changes without rebuilding the tree. Reach a runnable checkpoint. |
| Day 2, hours 0-3 | Constructor CLI opens the project's views by convention; analysis produces the manifest; binding/action selectors, sample-data preview and theme selection. Retain existing drag/drop, inspector, undo and save. |
| Day 2, hours 3-5 | Save writes the view, manifest and generated registrations, and adds fields and method stubs to handwritten Go; reopen, then rerun the application against the saved view; add schema association. Validate documents on load, with diagnostics rather than partial mounts. Rename is the first item to cut. |
| Day 2, hours 5-8 | Targeted regressions, manual walkthrough from a clean clone using the written instructions, then one smoke run on each available desktop platform. Record failures or unavailable hosts explicitly. |

Acceptance starts from a clean `wails-gpu` clone: create the project from the
template, run it, edit and save, and switch light/dark without losing values. Then
run Constructor in the project, drag in a control, create or select a binding and an
action, preview with sample data, save and reopen, confirm the Go edits left existing
code and comments untouched, and rerun the application to confirm the edit works. Undo/reorder must preserve bindings, and invalid references must name the
node and property. Test unknown-field preservation, invalid-document rejection,
binding disposal, repeat saves, theme aliases, keyboard focus and text composition.
Confirm with `go list -deps` that the application does not link the editor, and that
neither it nor Constructor links `asmr`.

Acceptance runs on **`macbook-node1`** for now; report every other host as untested.
On the pickup branch the native window has Metal, GTK4 and Direct3D hosts, so the code
does not limit early access to macOS, although `v3/internal/templates/fluidui/template.yaml`
still says macOS. GTK3 and headless builds return `ErrUnsupportedPlatform`. Tell testers
that only macOS has been accepted.

The first slice does not add an in-app editing mode, every catalogue component, full
XAML compatibility, an expression language, a new web editor, another theme family,
complete project generation/packaging, browser acceptance, or a resize rewrite. Existing
unsupported content remains preserved in Constructor; the strict runtime reports
unsupported components instead of silently substituting another control. Follow-on
component support uses the same registry and format, not a new document version for
each widget.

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
- 40 catalogue specimens exist only in Borealis; they are step 3's work list.
- The `internal/fluidui/australis` sub-package shares its name with the root package
  until step 3 moves its widgets across.
- Native GPU content on Linux needs a GTK4 host: the cgo one, or the `purego` one, which
  a build with the `purego` tag uses and which needs no C compiler. Both put a
  webview inside a GPU window; the `purego` host registers the widget classes for that
  with GTK at run time, and refuses, for that feature only, a GTK whose class layout is
  not the one it knows. It has run on arm64 under X11 with software OpenGL, and on x86_64
  under KDE Wayland with an NVIDIA GPU. WebKit starts only when a webview is made, so a
  window without one leaves the process's SIGUSR1 alone. GTK3 builds compile and fail at
  run time with a clear error.
- A native project built for Linux takes the `purego` host by default, on Linux and from
  macOS or Windows, so it needs no C compiler, development packages or container:
  `wails3 build -targets linux/arm64` on a Mac plans
  `toolchain=native; CGO_ENABLED=0; tags=production, purego`, and so do `wails3 build` and
  `wails3 dev` on Linux. Setting `CGO_ENABLED=1`, in the environment or the project, keeps
  the cgo host, and a project that imports a package written with cgo must set it. A webview
  project is unchanged.
- macOS needs no cgo: `CGO_ENABLED=0 -tags purego` builds the native window, and Constructor
  built that way passes its live suite.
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

Not implemented:

- Constructor binding and action selectors, and sample-data preview. Bindings survive
  editing but can only be changed in the JSON for now.
- Constructor edits to handwritten Go: adding fields, stubs and renames. `viewgen` only
  writes generated files.
- The bounded DTCG adapter.
- The VS Code schema association.

Not verified: OS-level keyboard, mouse and IME input (`cua-driver` is not installed), a
person using Constructor to edit and save through `wails3 edit`, window resizing, and
Linux or Windows at run time.

Known gap: `pkg/fluidui` imports the `constructor` package, so applications depend on the
package that contains the editor, breaking the plan's "does not link the editor" check.
The core files do not use the editor, so a package or build-tag split can fix this.

## Settled decisions (2026-11-04)

- The editor is Constructor; there is no separate "Composer".
- Repository assembly sits outside the 16-hour feature cap.
- `v3/pkg/fluidui/window` is carried over at its existing path while private.
- `fluidui` lives at `v3/internal/fluidui`, inside the `v3` module; testers use generated
  `replace` lines.
- FluidUI's WASM target stays in the repository.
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

## Investigation validation

At base `f8524b4553`, seven existing Constructor tests passed: unknown fields
through edits/history/save; add/move/reorder/undo; failed save dirty state; project
settings round-trip; logic metadata round-trip; logic conditions round-trip; and
missing logic reference/target diagnostics. The focused package run used
`CGO_ENABLED=0` and the existing pinned prepared dependency replacements.
No renderer source changed. This confirms model foundations only, not a working
new markup loader, general binding engine or current desktop editor acceptance.
