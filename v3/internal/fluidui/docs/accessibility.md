# Accessibility

FluidUI provides a typed, platform-neutral semantic snapshot and action
interface. Opt-in adapters publish it through [macOS NSAccessibility](accessibility-macos.md),
[Windows UI Automation](accessibility-windows.md) and [Linux AT-SPI](accessibility-linux.md).
See the [host matrix](host-capabilities.md) for attachment requirements and tested
platforms. Native runtime probes run on Linux, Windows and macOS. Representative
spoken workflows were separately verified with VoiceOver, Narrator and Orca in
`agui-who`; these checks do not establish every reader, custom host or application.
The final macOS check includes matched native tree nesting cues, virtualised
navigation and read-only attribute permissions; evidence is retained in
`outputs/voiceover-outline-content/` at the repository root.

```go
label := "Play track"
button := &fluidui.Widget{
    ID: "play", Kind: fluidui.ButtonKind,
    Icons: fluidui.IconSlots{Leading: lucide.Play},
    Accessibility: &fluidui.AccessibilityOptions{Label: &label},
}
```

With elements, `Element.AccessibleName` sets that label: use it on a button that
shows only an icon, such as a dropdown menu's chevron. `Element.Label` is a `Field`'s
visible label and names nothing else.

`Widget.Accessibility` can override the role, label and description. A nil label
uses visible text; a pointer to an empty string deliberately clears the literal
name. Existing `LabelledBy` references take precedence over these defaults. Tooltip
text is not used as the accessible name. Editable text is never inferred as a
name, including when an application supplies an explicit role. Editable values and rune-based selections are published separately in `Text`.
Password snapshots redact value, length, ranges and geometry. Applications must not put secrets in labels.

Built-in defaults include inputs, menus, tabs, dialogs, calendars, virtual lists,
trees, grids and the FluidUI data table, as well as buttons, checkboxes, switches,
toggles, text/labels, sliders and containers. Toggles expose button role and pressed state; checkboxes and
switches expose checked state. An empty boolean state means unsupported, distinct
from false. Roles borrow the shared vocabulary of [WAI-ARIA](https://www.w3.org/TR/wai-aria-1.2/);
this is not a complete ARIA implementation or accessible-name algorithm.

Shared breadcrumb and pagination leaves expose link roles and selected state for
the current location/page. A current breadcrumb remains readable but has no
actions; changing `Checked` revalidates queued actions immediately. Other links
support activation and selection through their ordinary navigation callbacks.
Toggle-group leaves expose buttons with pressed state, including unpressed and
disabled options. Native activation preserves focus; ordinary arrow/Home/End
navigation and the group's single sequential Tab stop remain unchanged.

An adapter uses the small `AccessibilityProvider` interface:

```go
var provider fluidui.AccessibilityProvider = app
nodes := provider.AccessibilityTree()
// Marshal this request onto the application's update goroutine:
accepted := provider.PerformAccessibilityAction(node.ID, fluidui.AccessibilityActivate)
```

Both calls belong on the UI update goroutine. Returned nodes contain copied
values (including a separately owned optional numeric range) and no live widget pointers or callbacks, so a native adapter may publish
the finished snapshot to its own threads. The snapshot API performs no platform
registration. Opting into `Game.Accessibility` drains native actions and publishes
after settled input, bindings and layout; custom hosts can drive the same adapter
interface explicitly, following its thread and native-window requirements.

Reading order is depth-first, preserving sibling insertion order. Disabled
controls remain discoverable but cannot act. Hidden/inert subtrees, collapsed
resizable panels and content outside the active modal are excluded. An explicit
accessibility `Hidden` excludes the subtree; `AccessibilityPresentation` flattens
only that node. Transparent widgets retain semantics, matching their retained
input behaviour. Custom painted controls can supply text or semantic children through
`AccessibilityTextSource` and `AccessibilityChildrenSource`.

IDs identify widget incarnations, remain stable across layout/state changes and
unrelated tree edits, and change on replacement or reinsertion. Dispatch rejects
stale IDs, IDs from another UI, newly hidden/disabled targets, unsupported actions
and combined action masks. Activation reuses normal Click/Change behaviour and
does not move keyboard focus. Focus uses `FocusWidget`, including scroll reveal.

Bounds are logical screen-aligned rectangles including scrolling and transforms;
adapters still need OS window positioning and display-scale conversion.
`VisibleBounds` intersects the viewport and clipping ancestors using rectangular
approximations. It is not precise rotated/rounded hit testing. Fully offscreen
nodes stay in reading order so focus can reveal them. Call after layout; snapshot
generation neither reflows nor reads back GPU pixels.

Completed commands are separate from snapshot changes. `UI` implements the
optional `AccessibilityInvocationSource` journal (the latest 128 completions,
with monotonic sequence numbers and a stable, nonzero source identity). Read it
on the UI goroutine. Custom sources must keep their identity unique among
streams attached to the same adapter. Built-in Click
and controller activation record completion after callbacks return. For custom
ordinary input, wrap the actual command in `CustomElementContext.Invoke` or
`UI.InvokeAccessibilityChild`; return false for a rejected command. Nested
accessibility and ordinary routes avoid duplicate records, while distinct
reentrant commands preserve completion order. Hosts use `AccessibilityInvocationPublication.Begin` before input/actions and
`Publish` afterwards, before retiring a replacement native tree. This flushes the
entry producer even when a callback replaces the UI. Hosts with distinct UI and
native actors use `PrepareBegin` and `PreparePublish` on the UI actor, then run
the returned operations synchronously through their native dispatcher. Source
identities and command batches are detached before dispatch; native binding,
publication, acknowledgement and retries never read UI-owned journals. Adapters
without the optional completion sink do not capture the stream. Newly attached or returned
streams start at their current tail, so historical commands are not replayed;
commands on a replacement UI before its first native publication are not
observable. `PublishAccessibilityInvocations` is the lower-level flush helper.
Windows consumes this contract for Invoke events; the other adapters currently
do not consume command completions. The journal contains only IDs and sequence
numbers, never application values. Producer objects must remain bound to their
journal while the host retains them. A wrapper that changes its internal delegate
must retain/drain that delegate's pending journal itself. Retaining a wrapper
object does not freeze its mutable fields. This applies to both completion and
announcement journals.

A role override alone does not add control behaviour. Native adapters continue to
receive detached snapshots; changes produce native property, text, selection and
structure events. Universal automatic attachment outside supported Wails hosts
and fully incremental snapshot generation are not provided.

The compiled example is `ExampleUI_AccessibilityTree`. Run shared checks with
`CGO_ENABLED=0 go test . -run Accessibility`; native GPU checks with
`FLUIDUI_NATIVE_TESTS=1 CGO_ENABLED=0 go test ./stage -run AccessibilityNative`.
Native checks compare unchanged snapshot pixels and activated control pixels in
light/dark mode at 1×/2×. They do not count as OS screen-reader acceptance.
Measure explicit snapshot cost with `go test . -run '^$' -bench AccessibilityTree -benchmem`.

## Text and composite controls

`PerformAccessibilityRequest` accepts text replacement, rune-based selection,
scalar values, selection, disclosure and scroll requests. Hosts dispatch these
on the UI goroutine; native callbacks only read copied state and enqueue work.
Built-in edits use ordinary validation, undo history and change events. Custom
editors implement `AccessibilityTextSource`, including optional per-character
window geometry and formatting runs. Adapters validate offsets before publishing.
Windows exposes Value/Text providers and retained text ranges; macOS converts
rune offsets to AppKit UTF-16 ranges; Linux exposes AT-SPI Text/EditableText.

Painted composites publish semantic children without creating visual widgets.
Child keys are scoped to the owning widget incarnation. Removed children reject
queued work, including after a hidden subtree reappears. Virtual lists, trees
and grids publish a viewport-sized range with previous/next navigation controls;
this keeps both native object count and snapshot work bounded. Applications
supply `AccessibleLabel` callbacks for custom painted list and grid items.
The data table publishes headers, rows and cells for its current page and uses
its existing page controls to expose the remaining rows.

Command palettes retain their real search editor first in reading order, followed
by a bounded result list with group headings and previous/next range controls.
The generated search editor has an explicit localised name, "Search commands"
(`command-search-label` catalogue key). Its placeholder remains a separate hint.
Locale changes preserve caller input labels, references and other metadata.
Results expose selection, disabled state, shortcut descriptions and painted
bounds clipped to the result viewport. Result Focus selects/reveals the item and
focuses the search editor; it does not create a second keyboard-focused node.
Select changes the active result, ScrollIntoView reveals without selecting, and
Activate uses the ordinary command callback while preserving keyboard focus.
Pointer, Enter and native activation share one completion identity per published
logical item. Filtering a result out or replacing its owner invalidates queued
actions. An explicit caller `Children` provider replaces these built-in parts
and retains the usual provider-before-retained-widget ordering.

`UI.Announce("Saved")` publishes polite speech without changing focus.
`AnnounceAccessibility(message, true)` requests an assertive announcement.
Each announcement carries a stable `SourceID` and a producer-local `Sequence`.
Native adapters acknowledge each source independently, so a new source starting
at sequence 1 is audible after an earlier source reached sequence 9, and returning
to that earlier source does not repeat its history. They retain only scalar
source/sequence pairs for the adapter lifetime. Source 0 remains compatible with
legacy single-source producers. Custom providers can expose
`AccessibilityAnnouncementSourceID()`; hosts stamp that identity onto their
detached announcements. IDs must stay unique among sources attached to an adapter.

First attachment preserves retained announcements. When an explicitly replaced
provider has a published native tree, hosts flush its final notices before
retiring that snapshot, then publish the new producer after its snapshot. A failed
delivery preserves the old source for retry. Wails captures announcements on the
UI goroutine before native-thread publication.
Custom hosts can call `PublishAccessibilityAnnouncements` with the same threading
rules as their snapshot publication.

## Sliders

Sliders expose `AccessibilitySlider` and a detached `Range` containing `Min`,
`Max` and `Value`. A nil range means numeric semantics are unavailable. Snapshot
range pointers never alias widgets or another snapshot. Values come directly
from the retained slider; role overrides do not manufacture numeric semantics.

`AccessibilityIncrement` and `AccessibilityDecrement` reuse the existing keyboard
slider path: step rounding, clamping and Change/Commit events are identical to
Up/Down. These actions do not move focus. A boundary request is accepted and emits
Commit, just like the keyboard, even when the value cannot change. Activate is
not a slider action; combined and unknown action masks are rejected.

Malformed mutable ranges (non-finite values, nonpositive step, reversed limits or
an out-of-bounds value) expose no range or adjustment actions. The control can
still be focused. Disabled/hidden/modal/stale-target guards apply to adjustments.
The compiled `ExampleAccessibilityRange` demonstrates the API. These semantics
follow the [W3C slider pattern](https://www.w3.org/WAI/ARIA/apg/patterns/slider/).
Multi-thumb sliders remain future work. The macOS adapter publishes numeric
values and optional formatted descriptions. Native pixel tests exercise both adjustment directions at
1×/2× in light/dark mode; they are not OS screen-reader acceptance tests.

## Label and description references

Reuse text already in the UI instead of duplicating translated labels:

```go
Accessibility: &fluidui.AccessibilityOptions{
    LabelledBy:  []string{"volume-label"},
    DescribedBy: []string{"volume-help"},
}
```

Each slice contains widget IDs from the same UI, in reading order. Snapshots
resolve the current sources, deduplicate repeated IDs and normalise whitespace
between words. A source contributes its explicit `Label`, otherwise its `Text`;
editable field values never contribute. Explicitly referenced hidden/inert text
may contribute without adding its widget to the semantic tree. Referencing a
label does not give it click-to-activate behaviour.

If at least one referenced widget exists, the combined text takes precedence
over the control's literal `Label`/`Description`, even when it is empty. If all
IDs are missing, literal metadata and the usual visible-text fallback apply.
A source's own references are not followed: self references and cycles read only
literal source text. Descendant content is not concatenated. This is a bounded
subset of the [W3C naming guidance](https://www.w3.org/WAI/ARIA/apg/practices/names-and-descriptions/),
not the complete browser accessible-name algorithm.

Changes, removal and replacement of sources are reflected on the next snapshot;
older snapshots stay detached. Tree edits copy both reference slices. The
compiled `ExampleAccessibilityOptions` demonstrates a labelled/described slider.
Neither references nor snapshots install an operating-system accessibility tree.

## Formatted slider values

Use `AccessibilityOptions.FormatValue` when a raw number needs units or a meaningful
name. The formatter receives the current valid slider value; it is evaluated on
the UI goroutine during semantic snapshot/action queries, so pointer, keyboard,
native adjustment and direct value changes all use the same formatting. It must
be fast, side-effect-free and must not mutate the UI. Localise its returned text
in the application. Captured application state has the same UI-thread ownership.

```go
Accessibility: &fluidui.AccessibilityOptions{
    FormatValue: func(value float64) string {
        if value == 0 { return "Muted" }
        return fmt.Sprintf("%.0f percent", value)
    },
}
```

Snapshots expose the resulting string as `AccessibilityNode.ValueText`, alongside
the unchanged numeric `Range`. They retain no formatter callback. Nil formatters
and empty results request numeric fallback. Hidden widgets, invalid slider ranges
and non-slider kinds do not invoke the formatter; a role override cannot manufacture
numeric semantics. No editable or protected text is inferred or passed to it.

The macOS adapter maps nonempty value text to
[`accessibilityValueDescription`](https://developer.apple.com/documentation/appkit/nsaccessibility-c.protocol/accessibilityvaluedescription),
clears it when removed, and posts a value-change notification for text-only changes.
This follows the purpose of the W3C slider pattern's
[`aria-valuetext`](https://www.w3.org/WAI/ARIA/apg/patterns/slider/) without replacing
the numeric value or label. Windows/Linux adapters also publish formatted range
descriptions. Actual VoiceOver, Narrator and Orca checks verified range descriptions
and value changes; see the platform validation sections and
`ExampleAccessibilityOptions_FormatValue`.

## Disclosure buttons

A `ButtonKind` with `Trigger` naming a `CollapsibleKind` automatically exposes
`AccessibilityNode.Expanded` from that container's `Open` state. There is no
separate accessibility state to synchronise. `"false"` means collapsed, `"true"`
means expanded, and `""` means the control does not support disclosure semantics.
Ordinary buttons, missing targets and other target kinds expose no expanded state.

Activation uses the existing button behaviour. Collapsed content leaves the
semantic tree, reopening preserves the retained child IDs, and closing content
that contains focus restores focus to an available trigger. Disabled triggers
remain discoverable with their current expanded state but cannot activate.
Programmatic `SetCollapsibleOpen` changes are reflected in the next snapshot.
See the compiled `ExampleAccessibilityNode_Expanded` example.

The shared role remains `button`, following the
[W3C disclosure pattern](https://www.w3.org/WAI/ARIA/apg/patterns/disclosure/).
The macOS adapter publishes a disclosure-triangle role with expanded and numeric
boolean state, using the existing press action. This adds no native drawing or
new bridge. It does not yet describe disclosure target relationships, accordion
items or tree rows; those require their own semantics. Native AppKit checks are
distinct from actual VoiceOver observation, which also verified expanded/collapsed
cues, child activation and return to the disclosure trigger.

## Menu buttons

A dropdown menu's button opens a menu, so its node sets `AccessibilityNode.Popup`
to `AccessibilityMenu`, as `aria-haspopup="menu"` does, alongside the expanded state
of its menu. The role stays `button`. macOS publishes it as a menu button
(`AXMenuButton`, expanded while open, with no numeric value), Linux adds the
`has-popup` state, and Windows keeps a button with the expand/collapse pattern, which
is how UI Automation describes a menu button. A split button is a `NewButtonGroup` of
a button and a `NewDropdownMenu`: give the menu's half an `AccessibleName`.

## Headings, menu bars, list boxes and status

These roles are published by the widgets that are those things, and an
application can set them through `AccessibilityOptions.Role`:

| Role | Published by | Linux (AT-SPI2) | macOS | Windows (UI Automation) | iOS / Android |
| --- | --- | --- | --- | --- | --- |
| `heading` | typography headings, a view's `heading` | heading, `level` attribute | `AXHeading`, level as its value | Text, `HeadingLevel` | header trait / `setHeading` |
| `menu-bar` | the menu bar's root | menu bar | `AXMenuBar` | MenuBar | not read |
| `menu-bar-item` | each menu bar title | menu, has-popup | `AXMenuBarItem` | MenuItem, expand/collapse | button |
| `list-box` | a select's open list | list box | `AXMenu` | List | not read |
| `option` | each choice in that list | list item | `AXMenuItem` | ListItem | button |
| `status` | a polite toast | status bar | group, `AXApplicationStatus` | StatusBar, `LiveSetting` polite | static text |

A heading's level comes from its typography style, or from
`AccessibilityOptions.Level`, kept within 1 to 6. A nested select's list stays a
menu, because its rows open submenus: its choices are radio menu items, and the
committed choice is the one that is checked. A dropdown's list stays a menu.
A status is a polite live region, as an alert is an assertive one: Windows reads
both through `LiveSetting`, and macOS through WebKit's live-region subroles.
`fluidui.AccessibilityRoles()` lists every role, and each adapter's tests check that
it maps all of them: the desktop adapters refuse a snapshot with a role they do
not know.

## Keyboard focus contrast

Built-in focus outlines use the full `Theme.Ring` colour and caller-specified alpha
at settled keyboard focus, rather than silently halving it. Neutral light and
dark themes both use `#737373`; invalid/destructive outlines use the full
`Theme.Destructive` colour. Focus transitions still interpolate opacity, disabled
controls suppress the ring, and slider hover uses half strength. This deliberately
differs from the upstream CSS half-opacity ring for clearer native keyboard use.
Existing ring widths, rounded geometry and scroll-reveal margins are unchanged.

Applications can still set `theme.Ring` to any `color.NRGBA`, including a custom
alpha. They are responsible for its contrast against their actual surfaces;
there is no framebuffer sampling or automatic contrast adjustment. Transitions,
parent opacity, arbitrary images and glass backgrounds may have lower contrast.

Native Metal measurements for a neutral outline button on the base background:

| Theme | Previous ring / background | Previous contrast | Current ring / background | Current contrast |
|---|---|---:|---|---:|
| Light | `#d0d0d0` / `#ffffff` | 1.54:1 | `#737373` / `#ffffff` | 4.74:1 |
| Dark | `#3e3e3e` / `#0a0a0a` | 1.85:1 | `#737373` / `#0a0a0a` | 4.18:1 |

The native regression measures solid ring pixels separately from antialiased
fringes for buttons, checkboxes, switches and sliders at 1×/2×, on background,
card and translucent neutral panels. All 48 cases exceed 3:1 (minimum 3.56:1).
It also checks disabled suppression, custom alpha, intermediate focus progress,
and invalid/destructive indicators. This is a focused rendering check, not a
claim of toolkit-wide WCAG conformance or complete screen-reader support.

```sh
FLUIDUI_NATIVE_TESTS=1 CGO_ENABLED=0 go test ./stage -run '^TestNativeFocus' -v
```

Set `FLUIDUI_FOCUS_CAPTURE_DIR` to an absolute directory to save contact sheets.
Readback occurs only in these opt-in tests. The runnable accessibility demo
shows the same ring around its scroll-revealed control.

## Idle native publication

On-demand `stage.Stage` instances expose a semantic snapshot version for their
own `UI`. Native hosts reuse the published tree while that version is unchanged.
The version advances for invalidated updates and completed repaints, including
property changes made by a `Paint` callback. As with on-demand drawing,
programmatic accessibility-only property changes must call `Game.Invalidate`
(or the owning Wails `View.Invalidate`). Continuous games and custom semantic
providers retain per-update publication.

Snapshot reuse does not suppress native actions, announcements or host geometry.
Accepted actions invalidate the snapshot; failed publications retry. Announcements
have an independent subscriber cursor. Linux refreshes adapter geometry, Windows
refreshes cached native coordinates without rebuilding the tree, and macOS
semantic frames remain relative to their containing native view. First publication
and replacement adapters always receive the current snapshot.

Resizable panel groups expose generated handles as adjustable separators. Each
separator reports its cumulative position as a percentage of the available panel
space, with bounds computed through the existing panel constraints. Increment,
decrement and numeric requests use the ordinary resize path and Change/Commit
events; collapsible boundaries also expose activation and expand/collapse.
Changing visible panel membership/order retires the old boundary identities, so
queued actions cannot silently resize a different pair. Native resize requests
preserve valid keyboard focus; collapsing focused content uses the existing
separator focus recovery. They are rejected during an active pointer resize. The
explicit focus action moves keyboard focus to the separator. The default
handle name uses the `resize-panels` locale message; explicit labels remain owned
by the application.


## Command native verification

Command result probes use the real controller and native adapter interfaces:

```sh
# Linux: run inside an isolated AT-SPI bus/registry session.
FLUIDUI_ATSPI_NATIVE=1 go test ./accessibility/atspi -run '^TestNativeCommandResultsThroughDBus$' -count=1 -v
# macOS: the probe creates its own AppKit host on the initial OS thread.
FLUIDUI_COMMAND_PROBE_ONLY=1 go run -buildvcs=false ./accessibility/macos/internal/probe
# Windows: run in an interactive desktop session; the test creates its own HWND.
go test ./accessibility/windows -run '^TestNativeCommandResultsThroughUIA$' -count=1 -v
# GPU rendering and controller interactions on each platform.
FLUIDUI_NATIVE_TESTS=1 go test ./stage -run '^TestCommandAccessibilityNative$' -count=1 -v
```

The adapter probes verify the named search editor, native result selection,
deferred activation and rejection after filtering. Rendering checks cover both
themes, 1x/2x density and narrow/ordinary allocations. These establish native
protocol and renderer behaviour; spoken-reader and CJK workflows need their own
acceptance evidence. Bounded receipts are in
`artifacts/command-accessibility-104/manifest.json`.
