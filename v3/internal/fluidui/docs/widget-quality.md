# Widget quality

FluidUI develops two existing visual families on one control engine. New controls belong in that engine wherever their behaviour is reusable; a family supplies its appearance and metrics.

| Family | Purpose | Current API |
| --- | --- | --- |
| Australis | Preserve the familiar Australis appearance and composition | Root `ui` constructors remain supported. The `australis` facade currently covers workspaces, sidebar and showcase composition; it is not yet a complete replacement. |
| Borealis | An original visual system for professional desktop applications | The default skin (`skins.Borealis` in `pkg/fluidui/skins`), on package `ui`'s widgets, including its specialised desktop widgets. The Wails workbench uses this family. |

Borealis is a skin and its themes, not another set of widgets: every widget is package `ui`'s. Install it with `UI.SetSkin` (a GPU window does this for you) for complete styling of generated children, menus and overlays. Constructors alone style leaf controls; composite popup styling belongs to the UI skin.

The root package is named `australis` and imported as `ui` in examples.

## Design conventions

Borealis's direction is a working desktop application: connected panes, compact toolbars, selectable rows and persistent inspectors. Use graphite surfaces in dark mode and porcelain surfaces in light mode, with iris reserved for primary actions, selection and focus. Hierarchy comes from alignment, typography and surface levels. Standard controls are 32 logical pixels high, with 6px corners, 13px labels and an 8px spacing rhythm. Group headings use 16px semibold. Embedded panels and floating surfaces use 8px corners, menu rows use 4px. Only floating surfaces and tactile actions cast shadows; embedded panels share a flat plane. All modes of the application command use Inter; hosts may choose their own font through the shared renderer.

Use secondary or ghost controls for repeated toolbar actions and one primary action per local workflow. Keep descriptive content near the control it explains. Use dividers to structure application panes; reserve elevation for controls and floating content. Avoid turning every group into a rounded dashboard card, filling navigation with unrelated accent colours, or enlarging headings at the expense of working space.

The Australis family retains its current appearance. Borealis's identity belongs in shared theme values, metrics and painters, so an application can adopt it without recreating a private theme. NSGo/NSH establish a quality reference, not a source for Borealis code or a visual specification to reproduce. Broader catalogue refinement remains tracked in beads; the application preview demonstrates the direction without claiming every specialised widget has been redesigned.

The full gallery uses a compact application toolbar, searchable navigation and flat catalogue groups. Its toolbar exposes the existing theme and animation preferences; the animation switch stays synchronised with the Dynamic Controls study. Navigation uses Borealis row selection and focus treatment in both themes. Profile cards remain component examples rather than fictional account controls in the application chrome. Dashboard cards are still intentional examples, while ordinary catalogue sections share one background plane.

Use each family's theme and metrics for surfaces, typography, control sizes, spacing and radii. Keep primary actions, secondary actions, selection, validation and keyboard focus distinguishable. An application accent is a theme customisation, not a new widget library.

Use the shared icon/label layout for action content. Leading and trailing icons must reserve space before text is fitted; icon-only actions must remain visible, centred and accessibly named. Long labels must stay within their control. A custom painter must preserve the caller's content, including supplied icons, rather than silently dropping it.

Disabled controls keep their value and selected or invalid appearance, but suppress hover, pressed and keyboard-focus feedback. Disabling an ancestor has the same visual and behavioural effect as disabling the control itself. The engine supplies this effective state to both custom painters and skins; painters must not read input state independently.

Keyboard navigation, text editing, focus, accessibility and popup dismissal belong to the shared engine. Avoid duplicating them in a skin. Motion must communicate a state change and remain interruptible; keyboard actions must respond immediately, and reduced-motion settings must remain effective.

## Motion conventions

Control feedback comes from the skin: `UI.UseSkinMotion` applies `Skin.Motion`, and window hosts call it by default. Set `UI.ReducedMotion` to stop decorative movement, including transitions already running. The demo exposes this as one **Animations** switch and initialises it from the system preference. Each control changes its value, input eligibility and accessibility state immediately; only presentation interpolates. A disabled control cannot receive input while it fades.

| Interaction | Treatment |
| --- | --- |
| Hover, press colour and enabled/disabled appearance | 120ms ease-out; icons, labels and input text follow the same state transition |
| Checkbox, mixed mark, radio dot, switch thumb, toggle and tab selection | 160ms ease-out; marks fade in place, thumbs travel within their track |
| Keyboard focus and validation | Immediate, readable feedback |
| Joined selection and linked surfaces | Existing damped transitions; fixed row positions and uninterrupted native editing |
| Explicit spatial changes | Short existing transitions: 180ms docking, 200ms inline detail, 220ms card stack; all obey the same gate |
| Dragging, resizing, sliders, text entry and dense menu/tree/table navigation | Follow input immediately; avoid trailing highlights, moving text or delayed manipulation |
| Operations, hold-to-confirm and async data | Keep their real timing; reduced motion removes decorative movement without inventing completion |

Ordinary layouts and widget entrances stay still by default. Avoid staggered lists, bouncing controls, animated focus rings, continuous glow or decorative idle loops. Rapid reversals start from the displayed state, and initial checked/disabled values appear settled. Selection belongs to one painter: a global Borealis skin suppresses the built-in moving tab indicator so controls never show two competing highlights.

The motion sweep covers standard controls, captions and icon actions, native editor content, date/time and OTP fields, workspace controls, disclosures, card stacks, docking, flow edges, maps, carousels and activity indicators. The shared gate freezes flow dashes, settles map flights and docking, finishes active exits, and stops reduced-motion activity clocks. Idle hold controls and settled carousels no longer request continuous frames. Asynchronous map loading retains its polling; tooltip dwell and hold durations remain semantic timers. Charts and numeric data continue to reflect current values directly.

## Verification

Borealis breadcrumbs expose one keyboard stop and individual semantic links.
Left/Right and Home/End move the keyboard cursor; Enter/Space invoke the current
step through the application's existing callback. Focus reveals clipped steps,
while a narrow trail clips its paint to its allocation. Empty and read-only
trails stay outside sequential keyboard traversal. Live model changes cannot
reuse stale painted identities or hit rectangles. Public paint and input wrappers
remain supported, including the ASMR inspector's divider wrapper. Each completed
pointer or keyboard command records one semantic child invocation.

The shared `Element.WithTabStop` predicate refines the existing component's
sequential focus policy without replacing its input hooks. `UI.PartBounds` maps
local painted-part rectangles through the same scrolling and transforms as
retained widgets, so custom semantic parts use the engine's geometry. Native
light/dark checks at 1x/2x cover breadcrumbs on Linux, Mac and Windows; these
verify rendered frames and core semantic actions, not new spoken-reader sessions.

Use existing catalogues rather than building a separate demonstration for every visual change:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./cmd/australis-showcase
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo --gallery
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo --study=controls
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo --study=workspace
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo --study=dynamic
```

Inspect affected controls in light and dark themes, at ordinary and high density, and in a narrow layout. Include resting, hovered, pressed, keyboard-focused, selected, invalid and disabled states where applicable. Check icon-only controls and long labels as well as the simplest example. Capture actual GPU frames and identify the application, theme and scale; a CPU reference image or a design mockup is not a native rendering check.

Exercise keyboard and pointer behaviour through the shared input APIs. Regression tests should cover the behaviour or rendering defect that prompted a change. Keep custom-painter and skin results consistent, preserve retained-frame correctness, and record checks that were not run rather than implying platform coverage from a screenshot.

## Reference research

NSGo is a Go port of NSH's component architecture, with a separate gallery styling layer. Its [agent guide](https://github.com/oneo-me/nsgo/blob/e073908a42409e36f573d91d6b115bb369d5ee0d/AGENTS.md) keeps base controls unstyled, while its [theme architecture](https://github.com/oneo-me/nsgo/blob/e073908a42409e36f573d91d6b115bb369d5ee0d/docs/architecture/themes.md) explains the gallery's visual system.

NSH documents its [shared gallery UI](https://github.com/longbridge/nsh/blob/ba289971f23c7bd995bff72b646337c56c39397c/examples/nsh-gallery-ui/README.md) and [design guidance](https://nsh.dev/docs/design-guides/). These are process references: consistent design values, shared styled controls and actual rendering checks. Borealis implementations remain original; no NSGo or NSH code is copied or adapted.

### Matched comparison, October 2026

The Controls study recreates the reference's six groups and selected values at 1440 × 1000. The comparison uses captures of the public NSGo WASM gallery in its browser DOM backend and Borealis's actual native GPU frames. The Stocks comparison uses NSGo's published native macOS screenshot. These are visual references across different renderers, not pixel-parity or performance measurements.

NSGo's strongest qualities are readable hierarchy, aligned groups, compact controls and connected workspace panes. Its repeated inset panels, near-black dark fields, faint secondary details and inconsistent pill geometry are less suitable for this application's direction. Borealis uses one grouping plane, brighter graphite surfaces, stronger secondary text and consistent corners; colour distinguishes focus, selection and validation.

Three capture-and-review iterations corrected clipped groups, radio metadata alignment, off-switch treatment, numeric stepper clipping and ambiguous waiting progress. Mixed checkbox state belongs to the shared engine and accessibility tree; waiting progress uses an activity indicator. Final review also corrected inherited disabled captions, data-derived range bars and dialog action placement.

Acceptance covered light and dark controls and editors, open select/combobox/dialog surfaces, hover/pressed/focus/invalid/disabled states, a 680px viewport, a 2× render, and a connected stock workspace. Native captures on NVIDIA RTX 4070 SUPER / OpenGL reported no retained-versus-full rendering differences. Automated coverage includes shared behaviour, painter/skin consistency, mixed accessibility state, compact actions and resizing. Native macOS/Windows screen-reader acceptance remains separate from adapter tests and cross-compilation.

Tag chips use the shared `PartTagChip` skin hook for their backing, selection and focus. Borealis uses 4px corners inside the field, quiet hover/press feedback and the same selection and disabled transitions as other controls. Text, remove icons, editing and removal remain in the engine. Skins that decline the part retain the original Australis appearance. Native checks cover keyboard selection, the animation gate, disabled ancestors, wrapped resizing, removal and the empty field in both themes at 1x/2x on Linux, Windows and Mac. Windows used software Direct3D 11; Mac used Metal. Actual gallery and interaction-state captures are retained in `outputs/borealis-composites/` at the repository root.

Calendar interiors use the shared day/navigation parts. Day labels match the 13px body type and 4px item corners. A solid selection, quiet connected range, small today dot and keyboard-focus outline communicate distinct states. Range joins mirror in right-to-left layouts, a pending first endpoint has no trailing connector, and selected outside dates keep readable foregrounds. Custom day content retains the same backing and disabled opacity. Actual native checks cover 128 draw states on each of Linux, Windows and Mac across both themes, directions and 1x/2x scales; they include input, range boundaries, visible outside dates, narrow resizing and byte-identical backing with custom content. Default Australis calendar regression tests remain passing.

The card-stack example allocates room for its instructions. The gallery feature rail also clears horizontal flex bases when placing its panels in a vertical column; its three panel heights and gaps determine the rail height, keeping disclosure controls above the following section. Native Linux light/dark checks found no retained-versus-full rendering differences at ordinary and 2× density. Resting gallery checks also passed on Mac Metal and Windows software Direct3D 11; those captures do not establish complete interaction coverage. Evidence is retained in `outputs/gallery-overflow/` and `outputs/borealis-chrome/` at the repository root.

The catalogue is not uniformly finished: other composite geometry and the older dashboard composition still need review. Root `fluidui.NewTabs` also retains its existing dimensions; use the Borealis constructor for this family's compact metrics. Wider catalogue acceptance remains tracked under the widget-quality epic rather than inferred from this study.

The box-model inspector owns a Card backing inside its outer diagram, keeping
its semantic ring tints consistent across host surfaces. Labels use the established
dark ink when readable, white for the default dark margin ring, and black as a
fallback for custom midtone palettes. Margin values and the position caption share
the margin label's ink. The default dark margin improves from 3.17:1 to 4.77:1;
the inner rings retain dark text. Translucent custom Card colours remain supported
but cannot guarantee contrast over every unknown parent surface. Independent
painter tests cover all labels; native light/dark 1x/2x checks combine actual
text-paint colours with sampled GPU backing pixels on Linux, Mac and Windows.
The paired breadcrumb/inspector evidence is retained under
`fluidui/artifacts/widgets-98-100/`.
