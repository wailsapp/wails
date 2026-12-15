# Accessibility demo

A GPU-rendered playground for keyboard interaction and native semantic actions.
The retained model in `examples/accessibility` uses the shared Go API; the runnable
host is currently macOS-only, in `wailsui/cmd/accessibility`.

## Run

From the repository root:

```sh
python3 scripts/prepare-wails.py
cd wailsui
CGO_ENABLED=1 go run ./cmd/accessibility
# Dark theme:
CGO_ENABLED=1 go run ./cmd/accessibility -dark
```

Wails requires macOS developer tools and its existing cgo runtime. No new C bridge
is introduced. Default rendering follows the display's backing scale. The window
has a minimum size of 960 × 700 logical points.

## Build an app bundle

After the bootstrap above, close any running copy and run from the repository root:

```sh
python3 scripts/build-accessibility-demo.py
open "artifacts/FluidUI Accessibility.app"
# After closing the light-theme window:
open "artifacts/FluidUI Accessibility.app" --args -dark
```

The script builds the same Go launcher with `CGO_ENABLED=1`, adds an executable
entry, stable bundle identifier `dev.fluidui.accessibility-demo` and
`NSHighResolutionCapable=true`. It works from any working directory; `--output`
can select another `.app` path. A failed Go build leaves an existing bundle
untouched. The script neither bootstraps dependencies nor launches the app.
Use the native Go toolchain for this machine, without cross-compilation overrides.

This is a local development bundle, with no distribution signing or notarization
step. The macOS-only host and existing Wails cgo requirements still apply.
Application code continues to use the same `Session.Accessibility` interface.

Run bounded checks directly through the generated bundle to retain console output:

```sh
"artifacts/FluidUI Accessibility.app/Contents/MacOS/accessibility-demo" \
  -selftest -scale 2 -output /tmp/accessibility-bundle.png
```

## Try it

- Tab and Shift+Tab move focus; Space activates the focused control.
- The labelled Preview settings group is scrollable and takes the first Tab stop.
  Continue through its controls to Test scroll reveal, which starts below the
  viewport. Focusing it scrolls it into view; Shift+Tab back to Play preview
  reveals the first control again. The same reveal path handles native
  accessibility focus requests, without creating a new widget identity.
- The icon-only play button has an explicit accessible name. It toggles the
  interaction preview; it does not play audio.
- Toggle the switch and checkbox, or use the slider's arrow keys to change volume
  in steps of five. Visible labels and help text use `LabelledBy` and `DescribedBy`.
- Disable preview to test action rejection. Remove and restore it to test retirement
  of native elements and creation of a fresh semantic identity.
- Continue past Test scroll reveal to Advanced settings. Space expands or collapses
  the group; its chevron follows the state. Tab enters Normalize preview audio
  only while expanded. Its checked value survives collapse and reopening. This
  setting demonstrates retained state; the demo does not process audio.
- Rename the volume label to see its accessible name update.
- The semantic inspector shows current names, roles, values, focus and the latest
  event. Inspector widgets are hidden from the accessibility tree to avoid
  duplicating the controls' reader output.

`Session{Game: game, Accessibility: appUI, Close: cleanup}` opts a Wails session into
native accessibility publication. See [the adapter guide](accessibility-macos.md)
for the threading contract and supported semantics. The host copies snapshots
on each successful update; no incremental publication performance claim is made.

## Repeatable verification

From `wailsui`:

```sh
CGO_ENABLED=1 go run ./cmd/accessibility -selftest -scale 2 -output /tmp/accessibility-light.png
CGO_ENABLED=1 go run ./cmd/accessibility -selftest -dark -scale 2 -output /tmp/accessibility-dark.png
```

The bounded smoke check finds live AppKit elements by name and role, invokes press
on the button/switch/checkbox and increment on the slider, verifies shared state,
captures the GPU frame if requested, and verifies orderly renderer shutdown.
It prints `ACCESSIBILITY_DEMO_PASS` only after those checks. `-frames 30` provides
a bounded capture without action checks; `-frames 0` leaves the demo interactive.
Capture readback occurs only when an output path is supplied in a bounded run.
The selftest also requests native focus on the initially offscreen reveal button,
then verifies its fully visible semantic bounds, native focus and screen-position
hit test after scrolling. It then expands Advanced settings through AppKit,
checks and focuses its nested checkbox, collapses it, verifies child removal and
focus restoration to the disclosure, then reopens it and verifies the retained
value. Selftests run for at least 48 frames; their capture shows the expanded,
scrolled settings with the checkbox selected.

Shared tests cover keyboard use, label changes, disabled actions, removed targets
and restored identities. Host tests cover action/update/publication ordering,
error propagation, opt-out and forwarding the Retina final-screen interface.

## VoiceOver walkthrough (manual acceptance)

Use the generated bundle with an interactive window, without `-selftest`.
Record the commit, macOS version, display scale, theme, and VoiceOver modifier,
Quick Nav and cursor-tracking settings with each result. These steps describe
checks to perform, not previously verified VoiceOver behavior.

Enable VoiceOver using Command-F5 (function-key behavior can require Fn).
`VO` below means your configured VoiceOver modifier, normally Control-Option or
Caps Lock. Move through items with VO-Right/Left Arrow; enter a group with
VO-Shift-Down Arrow and leave with VO-Shift-Up Arrow. VO-Space invokes the current
item's default action. See Apple's [getting-started guide](https://support.apple.com/guide/voiceover/get-started-with-voiceover-vo4be8816d70/mac)
and [interaction commands](https://support.apple.com/guide/voiceover/interaction-commands-cpvokys07/mac).

| Check | Expected application behavior; record what VoiceOver actually speaks |
| --- | --- |
| Find the demo window and navigate its content | Play preview, Reduce background audio, Remember this setting, Output volume and the three action buttons are discoverable. The semantic inspector is excluded. |
| Activate Play preview with VO-Space | Preview state toggles. The accessible button name remains Play preview; the status text changes. There is no audio playback or live-region announcement guarantee. |
| Activate the switch and checkbox | Checked state changes and can be read again. The macOS adapter currently exposes the switch as a checkbox role. |
| Interact with Output volume | Read its current value, adjust up and down, and verify five-point changes and the 0–100 limits. Record the keys/actions used, spoken value and help availability. |
| Navigate the Preview settings group to Test scroll reveal | The last button is in logical reading order while offscreen. Requesting keyboard focus should reveal it; record how VoiceOver cursor tracking behaves separately. Its action appears in Latest event. |
| Expand Advanced settings, check Normalize preview audio, then collapse and reopen | Expanded/collapsed state follows the trigger. The nested checkbox disappears while collapsed and retains its checked value on reopening. Record the spoken disclosure role/state and keyboard-focus restoration separately. |
| Activate Rename label, then revisit the slider | Its accessible name follows the visible label. |
| Activate Disable preview, then revisit Play preview | It remains discoverable as disabled; activation does not change playback state. Enable it again. |
| Remove preview, then restore it | The removed control disappears from navigation; the restored control is discoverable and actionable. Old references must not activate it. |
| Move/resize the window; close and reopen | Navigation and focus still identify current controls, without stale elements. Repeat in the other theme and at available display scales. |

Test ordinary keyboard focus separately: Tab/Shift+Tab moves the visible focus
ring, Space toggles controls and slider arrow keys adjust the value. Record
VoiceOver cursor tracking separately from keyboard focus; a VoiceOver cursor
movement is not itself proof of an application focus change. Use your configured
VoiceOver commands to pass keys through if Quick Nav intercepts them.

For each row, report pass/fail/not tested, exact spoken output and reproduction
steps in [#54](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/54). Attach a screenshot
or caption/audio evidence when available. A passing inspector value, external AX
query or `ACCESSIBILITY_DEMO_PASS` marker alone does not pass a VoiceOver row.
Leave untested scenarios explicitly untested. Restore your previous VoiceOver
state after the walkthrough.

## Remaining acceptance work

The smoke check calls in-process AppKit APIs, including host focused-element
forwarding and hit-testing the preview button at its screen center. Separately, external CUA AX-client checks on macOS 26.4.1 discovered
the demo's controls, pressed the preview button, incremented the slider, and
verified that Tab identifies the button/switch as focused and Space toggles the
switch. The bundle command above makes the same app identity and Retina metadata
used by those external checks reproducible.

These checks do **not** prove completed VoiceOver support.
VoiceOver reading order, focus announcements, resize/move behavior through an
external client, VoiceOver-driven scroll reveal, and an explicit reduced-motion demonstration
remain to be validated or added. Windows UIA and Linux AT-SPI host adapters are implemented; their
runtime and spoken acceptance are described in the platform guides. This demo must not be presented as complete screen-reader support.
Focus reveal reserves four local logical pixels around controls for built-in
focus indicators, including transformed controls. It clamps to content limits
and prefers the control body if the viewport is too small for its ring. Repeating
`FocusWidget` (including an accessibility focus request) reveals a target again
after manual scrolling, without another Focus event. It does not add artificial
content padding; applications should provide layout space at content edges.
Custom reveal margins remain a possible follow-up to [#56](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/56).

Track the demo in [#54](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/54) and native
adapter coverage in [#48](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/48).

### Formatted volume value

The example sets `AccessibilityOptions.FormatValue` on its volume slider. Both the
semantic inspector and the native AppKit value description show `50 percent`
initially, `55 percent` after one increment, and `Muted` at zero. The range remains
numeric (0–100 in steps of five). The formatter reads the actual value at snapshot
time, so no separate change handler keeps descriptions in sync. Add these states
to the manual VoiceOver walkthrough above; the native selftest checks publication,
not what VoiceOver speaks.

The built-in keyboard rings now use full theme color at settled focus. The light
palette ring was darkened so it is clearly visible as well. Scroll-reveal margins
are unchanged; use the focused Test scroll reveal button to check all four
light/dark and 1×/2× combinations. See the [focus contrast measurements](accessibility.md#keyboard-focus-contrast)
for test coverage and custom-theme limitations.

### Composing a disclosure

The example uses an ordinary `ButtonKind` whose `Trigger` names a `CollapsibleKind`
container. A `CollapsibleContentKind` child holds the checkbox and its label.
No custom accessibility role or expanded flag is needed: shared snapshots infer
`AccessibilityNode.Expanded`; the macOS adapter publishes an `AXDisclosureTriangle`.
The existing Go `SetCollapsibleOpen` API also restores focus to the trigger when
closing content that contains keyboard focus. The demo's shared and native checks
exercise that restoration by activating the trigger while its child has focus.
These are API checks, not evidence of what VoiceOver speaks.

## Portable native reader fixture

Run `go run ./cmd/screenreadercheck -timeout 0` from `fluidui/wailsui` to open a
standard native FluidUI window with editing, protected text, toggles, a numeric
range, select, disclosure, tabs, modal confirmation and live announcements.
`-dark` selects its dark palette. Event logging excludes protected values;
application logs establish action delivery, not reader speech. The top-level
scroll area resolves its percentage dimensions against the native window viewport;
no wrapper container is required.

On 2026-11-01, actual Narrator on Windows11 spoke field names, protected-text role,
checkbox states, numeric values, tab position, the confirmation dialog title and
both save/confirmation announcements. Independent UIA queries verified editing
and control changes. Actual Orca50.3 spoke controls and announcements, and resumed
retained focus after native hide/restore. Modal subtree publication now emits its initial focus after all ancestry and
cache entries are installed; Orca spoke the dialog title and button, then the
opener again after Escape (`agui-al6`).

VoiceOver speech acceptance remains open in `agui-who`: native AX runtime probes
pass, but the test host's reader AX/window and AppleEvent phrase requests could
not produce a reliable transcript. These are distinct evidence levels.

For clipboard-based Narrator phrase capture, first save every supported native
format to a private durable backup; abort without modifying the clipboard if any
format cannot be round-tripped. Restore in a guaranteed cleanup block **before**
stopping the reader, then delete the backup only after restoration succeeds.
Reader settings and processes must return to their initial state. Isolate Orca
capture on its own session/accessibility bus and runtime directory so unrelated
desktop notification text is not collected.

## Composite and virtual collection fixture

From `fluidui/wailsui`, run `go run ./cmd/screenreadercollections -timeout 0`.
The separate window contains a checkbox/submenu menu, a 10,000-record virtual
list, an expandable tree and a 300-row editable paginated table. It uses the
normal public component APIs. Toggle short list changes the list to five rows;
Toggle list availability disables its actions. Synthetic action logs exclude
edited cell values and do not establish spoken output.

Actual Orca50.3 on 2026-11-01 announced “List with 10000 items”, then “List with
5 items” after shortening. End revealed Record10000 with only11 semantic children
exposed, and a retained offscreen reference could no longer act. The reader spoke
tree expansion/collapse and hierarchy levels, table cell contents and column
headers, and “Document, row2” on entering the editor. Paging exposed Document026.
Rows keep stable semantic IDs but leave their accessible name empty so readers
can describe their labelled cells without substituting internal row IDs.

Logical collection size is separate from the bounded visible child set.
AT-SPI emits attribute changes when size/position/level changes; UIA emits the
corresponding property changes. Native tests verify updates and unchanged-event
suppression. Broader reader acceptance remains tracked in `agui-who.1` and
`agui-who`; this fixture does not establish VoiceOver speech acceptance.

Actual Narrator on Windows 11 read list positions (“1 of 10000”, then “5 of 5”),
tree levels and expanded state, menu checkbox changes and submenu names, table
row/column coordinates, edited document text and the next page. Evidence came
from Narrator's own Speech Recap TextPattern and a capture of that window;
no clipboard access was used. Only synthetic fixture utterances were retained.
Orca additionally verified checkbox state announcements after menu checkbox and
radio items received distinct native roles (`agui-95g`). Both readers were stopped
after the checks; VoiceOver remains unverified.
