# Linux AT-SPI adapter

`accessibility/atspi` publishes FluidUI's detached semantic tree on the Linux
accessibility D-Bus. It registers an application with the AT-SPI registry and
exposes one frame containing the UI's accessible widgets. It uses the public
AT-SPI protocol and `godbus/dbus`; GTK is not required.

Supported Wails sessions attach the adapter automatically when a UI provider is
available. Custom hosts explicitly supply geometry, attach the adapter, handle
publication errors and close it before destroying the native window. Importing
FluidUI alone does not register an accessible application.

## Attach to the standalone host

After creating an `stage.Stage`, attach an adapter:

```go
adapter, err := atspi.New(atspi.Options{
    Name: "My FluidUI application",
    Geometry: atspi.Geometry{
        Width: 800, Height: 600, Scale: 1,
    },
})
if err != nil {
    return err
}
defer adapter.Close()
game.Accessibility = adapter
```

Imports for this fragment are `github.com/wailsapp/wails/v3/internal/fluidui/accessibility/atspi`
and the host's existing `stage` setup. `Game.Update` drains pending actions
before input, settles reactive bindings and layout, and publishes the resulting
snapshot. Publication errors propagate out of `Update`. The adapter never calls
widget code from a D-Bus callback.

For another host, call `DrainActions(provider)` on its UI update goroutine,
complete any resulting layout changes, then call
`Publish(provider.AccessibilityTree())`. Register `SetWake(func())` when the host
sleeps while idle, because assistive technology can enqueue an action without ordinary
mouse or keyboard input. The callback runs after queueing and outside adapter locks. Actions return whether they were accepted into the bounded
queue; actual execution is revalidated against the latest snapshot and by the
UI provider during the next drain.

`New` requires an accessible session bus, `org.a11y.Bus`, and the AT-SPI registry.
Connection or registration failures are errors, not a silently disabled bridge.
On other operating systems `New` returns `ErrUnsupported`.

## Geometry and lifecycle

`Geometry.Width` and `Height` are the logical content dimensions, while `Scale`
converts UI coordinates to accessibility pixels. `X` and `Y` are the content
origin in screen pixels. Update them with `SetGeometry` after moves, resizes, or
display-scale changes. Zero `Scale` defaults to one; negative or nonfinite
geometry is rejected.

Set `ScreenCoordinates: true` only when the host has a reliable global content
origin. Window decorations must not be included in that origin. An X11 host can
obtain global positioning from its native window integration; many Wayland
compositors intentionally do not expose it. When the origin is unavailable,
screen-coordinate queries return `NotSupported`; window-relative and
parent-relative queries continue to work. The adapter does not invent global
coordinates. This limits magnifier positioning on such hosts.

Node paths derive from `AccessibilityID`, which identifies a retained widget
incarnation. State and layout updates preserve those paths. Temporary absence
from the semantic tree (hiding, collapsing content, or modal filtering) unexports
the object; the same retained widget can reappear at the same path. A presence
generation prevents requests queued before an absence from executing after
reappearance. Calls while absent fail. Replacement widgets receive a fresh
semantic ID and path, even if their application string ID is reused, so old
references cannot reach replacements. The application root is
`/org/a11y/atspi/accessible/root`; `BusName()` gives the adapter's unique bus name
for external inspection.

Snapshots must be parent-before-child and have valid roles, IDs, bounds, and
ranges. Validation finishes before publication. Snapshot ranges are copied, so
the UI can reuse its data after `Publish` returns. Publication, geometry
and activation updates are serialised; D-Bus readers only access detached snapshots under a
read lock. `Close` rejects further calls and disconnects the private connection;
the registry removes the application when it sees the disconnection. Closing is
idempotent.

Call `SetActive` on native window activation and visibility changes, even while
rendering sleeps. The GTK4 host does this directly from window notifications.
The adapter publishes ACTIVE in GetState/cache and window activation events,
then restores the valid retained focus cue without changing semantic identities.

## Exposed semantics

The implementation provides AT-SPI `Accessible`, `Application`, `Component`,
`Action`, and `Cache` interfaces, plus `Value` for nodes with a numeric range.
`GetInterfaces` and introspection report the interfaces applicable to each node.

| Shared semantics | AT-SPI behaviour |
| --- | --- |
| Button, checkbox, radio, slider, progress, text, group | Push button, check box, radio button, slider, progress bar, label, panel roles |
| Switch | Check box role with checked state |
| Heading, menu bar, menu bar item, list box, option, status | Heading (with a `level` attribute), menu bar, menu, list box, list item and status bar roles |
| Name, description, application widget ID | Accessible properties |
| Parent and reading order | Parent references, indexed children, bulk cache |
| Disabled, focused, offscreen, busy, invalid | Enabled/sensitive, focused, showing, busy, invalid-entry states |
| Checked, pressed, expanded | Checked/checkable, pressed, expandable/expanded/collapsed states |
| Popup (a dropdown menu's button) | Has-popup state |
| Activate, increment, decrement | Queued `Action` operations |
| Focus | Queued `Component.GrabFocus` |
| Bounds and visible bounds | Pixel extents and clipped hit testing |
| Numeric range and value text | Minimum, maximum, current value, and text properties |

Hierarchy changes emit cache and children notifications. Name, description,
role, numeric value, parent, bounds, and supported state changes emit AT-SPI
object events. Bounds events require reliable screen coordinates. Unchanged
snapshots do not emit those events.

## Current limits

This bridge exposes the shared semantic vocabulary. It does not add semantics
that the UI provider does not supply:

- Text/EditableText expose values, selections, styles and geometry. Protected
  text is redacted. Selection/Table/TableCell expose composite relationships.
  Clipboard commands and legacy text-boundary methods use the shared text request
  contract, including read-only and protected-value checks.
- Writing `Value.CurrentValue` queues a scalar request when supported;
  `MinimumIncrement` remains zero because the snapshot does not supply step size.
- Component movement/resizing, `ScrollTo`, `ScrollToPoint` and alpha queries
  return `NotSupported`. Nodes that advertise the shared reveal action expose
  an Action named `scroll into view`; this is distinct from arbitrary component
  positioning or text-range scrolling.
- Role/action names use English. Application labels and descriptions retain the
  application's supplied text; `Locale` defaults to the process locale.
- A disconnected or restarted accessibility bus is not automatically reattached.
  The host must close the old adapter and construct a new one.

Actual Orca 50.3 on 2026-11-01 spoke field names/values, protected-text roles,
checkbox states, slider descriptions, tab/button roles and live announcements.
Native hide/restore cleared ACTIVE and recovered spoken retained focus. New modal subtree publication also produced the dialog title/button and
restored opener cue after Escape. Representative menu checkbox/submenu,
10,000-item virtual-list End/count-shrink, tree expansion/levels and table
cell/editor navigation and paging also passed (`agui-who.1`). These are actual reader
observations, separate from the D-Bus/libatspi protocol checks for Unicode text,
selection and announcement delivery. Magnifier behaviour and arbitrary custom
applications were not part of this acceptance.

## Verification

Run the protocol, snapshot, geometry, and action tests:

```sh
go test -race ./accessibility/atspi
```

In a Linux desktop session with `gdbus` installed, run the native probe:

```sh
FLUIDUI_ATSPI_NATIVE=1 go test -race -count=1 -v ./accessibility/atspi
```

The native probe discovers the registered application through an independent
accessibility-bus connection, reads its cache and geometry, checks an external
`gdbus` property query, queues and drains an action, receives focus/check/name
notifications, rejects stale objects, and verifies registry cleanup. When the
Python GI `Atspi` binding is installed, a second probe uses GNOME's libatspi
client to traverse the application and cached hierarchy, query checked state,
geometry, and numeric range, and request focus and activation. That optional
probe explicitly skips when the binding is unavailable. Both native probes
passed on 2026-10-28 with a session accessibility bus. A further native regression
uses the actual UI snapshot provider across hidden/inert ancestors, semantic
hiding, collapsed content, modal opening/closing, and replacement. It checks
identity preservation, stale queued requests, and successful actions after
reappearance. These checks do not establish
screen-reader acceptance.

Protocol references: GNOME's [AT-SPI interface XML](https://github.com/GNOME/at-spi2-core/tree/main/xml)
and [wire enum definitions](https://github.com/GNOME/at-spi2-core/blob/main/atspi/atspi-constants.h).
The adapter is original FluidUI code implementing those public interfaces.

Legacy Text methods `GetTextAtOffset`, `GetTextBeforeOffset` and
`GetTextAfterOffset` support character, word-start/end, sentence-start/end and
line-start/end boundaries, including published soft-wrap geometry. EditableText
copy, cut and paste marshal range commands to the normal UI clipboard path;
CopyText has the protocol's void response, while cut/paste report queue acceptance.
Rich editors retain rich clipboard formats, normal undo and failed-cut protection.
Protected values refuse clipboard requests. Formatting changes emit
`TextAttributesChanged`.

The real accessibility-bus and libatspi suites passed on 2026-11-01, including
Unicode legacy ranges, clipboard wire signatures, stale actions and native
registration cleanup. Representative actual Orca speech acceptance is recorded
separately in `agui-who` and `agui-who.1`, as described above.

Live announcements acknowledge source/sequence pairs rather than one global
sequence. The actual private-bus subscriber regression observed source 101/9,
source 202/1, and source 101/10 exactly once; repeated older records were suppressed.
A sender-ordered barrier bounds the no-duplicate assertion. This is native event
delivery evidence, separate from the earlier Orca speech acceptance.
