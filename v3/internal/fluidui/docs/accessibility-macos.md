# Opt-in macOS accessibility adapter

`accessibility/macos` publishes the shared semantic snapshot as real
`NSAccessibilityElement` objects attached to a caller-supplied `NSView`. It uses
the existing purego/Objective-C runtime, adds no C bridge and does not change GPU
rendering. Supported Wails sessions attach their UI provider automatically; custom hosts
can supply `Session.Accessibility` or construct an adapter explicitly.

The adapter covers shared controls, text editors, menus, lists, trees, tabs and tables. Switches map to the macOS checkbox role. It publishes names,
descriptions, enabled/focused state, checked/pressed values and slider limits.
Unsupported roles and malformed snapshots are rejected before publication.

## Wails integration and demo

The macOS Wails host manages adapter attachment, publication, action draining and
cleanup when a session supplies its provider:

```go
return wailsui.Session{
    Game: game,
    Accessibility: appUI,
    Close: cleanup,
}, nil
```

The provider is read on the game's update goroutine after `Update`; AppKit
publication and cleanup use the host's main-thread dispatcher. The native view
forwards `accessibilityFocusedUIElement` to the focused semantic descendant, so
external clients can resolve keyboard focus beyond the window. Accepted native
actions invalidate games that implement `Invalidate()`, including `stage.Stage`
with `PaintOnDemand`. Fractional layout and final-screen drawing are forwarded so
opting in preserves the Retina presentation path. A nil provider leaves existing
sessions unchanged. Publication errors stop the session and reach `OnError`.

See the [runnable accessibility demo](accessibility-demo.md). Wails itself uses
its existing cgo runtime; the accessibility adapter adds no C bridge.

## Custom host integration

On the AppKit main thread, create the adapter using the live NSView pointer from
your native host:

```go
adapter, err := macos.New(contentView)
```

The view must have no existing accessibility children. The adapter has exclusive
ownership of that view's accessibility children until `Close`; it does not own
the rendering view or replace its native class. Never pass an arbitrary integer
as a native pointer. Keep the host alive until `Close` has returned.

On the UI update goroutine, drain requests and take a snapshot after layout. Then
marshal publication to the AppKit main thread using your host's synchronous
main-thread dispatcher:

```go
adapter.DrainActions(app)
nodes := app.AccessibilityTree()
onMainThread(func() {
    publishErr = adapter.Publish(nodes)
})
```

Do not hold a lock needed by the main thread while dispatching. Do not let the UI
and host threads synchronously wait on each other. Take care to propagate
`publishErr`; custom unsupported roles should not silently leave stale semantics.
Custom rendering views must also implement `accessibilityFocusedUIElement`.
When AppKit asks the view that owns keyboard focus, return the borrowed native
address from `adapter.FocusedElement()`; use the superclass behavior when it
returns zero. This method reads the last published snapshot, does not focus a
widget, and does not determine whether the application/window is active. It
returns `ErrMainThread` off the AppKit main thread and `ErrClosed` after close.
Do not retain its result in Go across publication or cleanup. Wails performs
this forwarding automatically for opted-in sessions.

Call `Close` on the AppKit main thread before destroying the host; repeated closes
are safe. Creating, publishing or closing from other threads returns an error.
Other operating systems return `ErrUnsupported` from `New`.

Native callbacks enqueue at most 128 pending requests. A successful native action
means the request was queued, not that a UI mutation already happened. Queue
saturation refuses further requests. `DrainActions` processes only requests
pending at entry and returns the number accepted by the current provider. The
provider revalidates removed, hidden, disabled and modal targets. Closing the
adapter or retiring a native node prevents further actions from that object.
Focus, activation, values, selections, editing and disclosure use typed queued
requests. `SetWake(func())` schedules host work after accepted requests without
calling the UI provider from the native callback.

External attribute write permissions follow those same queued operations.
AppKit can advertise an overridden setter as writable even when
`isAccessibilitySelectorAllowed:` rejects it. The adapter also implements the
public `accessibilityIsAttributeSettable:` callback for its supported value,
selection, disclosure and focus attributes, delegating to the existing selector
policy. Unknown attributes remain read-only; there is no legacy superclass
callback to forward them to. A read-only write can still return AX success while
doing nothing, so acceptance checks both the advertised permission and the
unchanged value or focus.

The external probe `scripts/macos-accessibility/attributes.swift` takes an owned
foreground fixture PID followed by `collections` or `controls`. Compile it with
`swiftc` and run it through the audit controller that already has Accessibility
permission. It checks the exact synthetic fixture title and role-qualified
control names before sending requests. The collection fixture verifies row focus
is read-only while container focus, row selection and expansion work. The control
fixture verifies value changes, text selection/replacement/restoration and numeric
editing. Native tests separately cover capability changes, closed adapters and
retired objects. Final external results are in
`outputs/voiceover-outline-focus/` at the repository root; the earlier probe that
mistook a text label for its input is preserved separately and excluded.

## Geometry, lifetime and changes

Snapshot bounds are top-left logical coordinates in the host view. AppKit parent
space uses bottom-left coordinates, including for flipped NSViews. Publication
converts nested bounds accordingly; window movement then updates screen bounds
through AppKit's parent chain. Republish after host resizing or UI layout changes.

Native semantic elements implement `accessibilityHitTest:` to traverse their
children, converting AppKit screen points through the live window and view.
Nested groups resolve to the deepest visible descendant; overlapping siblings
are checked from last to first in the published semantic child order. Disabled
controls remain discoverable. Offscreen nodes and points outside `VisibleBounds`
are excluded. Clip changes produce a layout notification even when full bounds
stay unchanged. Manually authored snapshots must supply finite, nonnegative
`VisibleBounds`; an empty visible rectangle cannot be hit.

Clipping remains a rectangular approximation. This does not establish exact
rounded/transformed contour hits, popup overflow or arbitrary stacking behavior
beyond the published hierarchy; those cases need further acceptance tests.
Use a host whose view coordinates correspond 1:1 to the UI's logical points;
backing pixels must not be multiplied into the snapshot a second time.

Native objects retain identity while their semantic ID survives. Range values are
copied. A nonempty `ValueText` accompanying a range is published as
`accessibilityValueDescription`; numeric value/min/max are preserved. Empty text
or removal of the range clears the native description. Text-only changes post
`AXValueChanged`, while identical snapshots remain quiet. Removed nodes are detached and their actions disabled before ownership is
released. Parents are weak AppKit relationships; child arrays own their elements.

Publication posts coalesced layout changes and per-element title, value and focus
notifications after the complete tree is installed. Layout notifications target
the exposed host ancestor and include Apple's `NSAccessibilityUIElementsKey`
payload naming changed branch roots rather than every descendant. A simultaneous
focus move identifies that live control, including after modal dismissal and
virtual-list navigation; opening a modal identifies the enclosing dialog first.
Removal without a surviving focused target and shutdown refer to the surviving
host ancestor, never retired controls. See Apple's
[layout-change notification contract](https://developer.apple.com/documentation/appkit/nsaccessibility-swift.struct/notification/layoutchanged).
Identical snapshots post no notifications. Hosts choose when to publish; the adapter installs no timer or
worker, and makes no incremental-update or performance claim. It currently
refreshes native properties and child arrays on each publication.

## Validation and remaining work

Run the real AppKit probe on macOS without cgo:

```sh
FLUIDUI_NATIVE_TESTS=1 CGO_ENABLED=0 go test ./accessibility/macos -run Native -v
```

The probe creates a native window on its initial OS thread and validates hierarchy,
labels/roles, numeric values, focus/press/increment, stable identity, disabled and
stale requests, screen bounds, window movement, flipped views, resize, invalid
publication and cleanup. Native hit-test checks cover nested children, clipping, disabled and
offscreen state, sibling overlap, window movement, flipped views and resizing.
Shared queue/validation/notification tests also run under
the race detector. The runnable probe is in `accessibility/macos/internal/probe`.

External CUA AX-client inspection of the Wails demo additionally verified control
discovery, button press, slider increment and Tab/Shift+Tab focus resolution.
Before the host forwarding fix, the visible control had focus but the external
client reported the window; afterwards it reported the button or checkbox.
Editable text, selections, attributed ranges, composites and announcements are
implemented and covered by native probes below. On 2026-11-01, actual VoiceOver
caption-only observation verified checkbox checked/unchecked states, text edits
and restored text, select-button state, and both save and confirmation
announcements. The earlier AppleEvents observation failure was avoided through
keyboard/AX actions and the user's granted capture permission; no AppleEvents
were sent to VoiceOver in these successful checks.

Actual dialog checks now announce “Confirm settings, group”; Escape returns to
“Open confirmation, button”. The exposed layout target and one changed-branch
payload provide the title without a demo-only announcement. Embedded dialogs use
the [Core-AAM application-dialog group mapping](https://www.w3.org/TR/core-aam-1.2/#role-map-dialog);
AppKit itself describes this role/subrole as “group”. This is distinct from a
native `NSAlert` sheet, which also reads its body immediately. Caption-only images,
synthetic action logs and the external observer payload are retained in
`outputs/voiceover-dialog-context/` at the repository root.

Virtual-list End navigation retains the correct selected row and announces
“Record 10000, row, (10,000 of 10,000)” while only the viewport's rows exist as
native objects. Shrinking the list also updates the announced position and size.
Representative VoiceOver checks also verified protected-input privacy, switch
state, slider increments, disclosure transitions, table editing/commit and page
navigation; see `outputs/voiceover-composite-acceptance/`. Menu checked-state
acceptance is described below. Tree navigation remains under acceptance in
`agui-vdi`; this is not yet a completed overall `agui-who` workflow. Standalone
custom hosts also need their own reader verification. Separate
[Windows UIA](accessibility-windows.md) and [Linux AT-SPI](accessibility-linux.md)
docs describe their observed coverage.

Checkable menu items expose the standard `AXMenuItemMarkChar` in addition to
`AXValue`. Checked checkbox/radio items return “✓”; unchecked and mixed items
return no mark, matching the [Core-AAM checked-state mapping](https://www.w3.org/TR/core-aam-1.2/#ariaChecked).
The public legacy attribute bridge forwards ordinary AppKit attributes and keeps
marks and logical group positions read-only. Native tests cover transitions,
retired objects and ordinary controls. Actual VoiceOver announced the tick when
reopening a checked checkbox or selected radio option, and omitted it after
unchecking; caption-only and external AX evidence is in
`outputs/voiceover-menu-marks/` at the repository root.

Apple references: [custom controls](https://developer.apple.com/documentation/appkit/custom-controls),
[accessibility parent](https://developer.apple.com/documentation/appkit/nsaccessibility-c.protocol/accessibilityparent),
[accessibility protocol](https://developer.apple.com/documentation/appkit/nsaccessibilityprotocol).

Focus reference: [Apple accessibilityFocusedUIElement](https://developer.apple.com/documentation/appkit/nsaccessibilitylayoutarea/accessibilityfocuseduielement).

Top-level semantic controls resolve their host through
[`NSAccessibilityUnignoredAncestor`](https://developer.apple.com/documentation/appkit/nsaccessibility-c.protocol/accessibilityparent).
An ignored host view is skipped in the accessibility parent chain. The adapter
converts each control's frame into that parent's coordinate space so screen
bounds stay correct. Real AppKit tests cover ignored offset views with a changed
bounds origin, exposed hosts and nested semantic controls; restoring the old
parent calculation fails the regression. VoiceOver dialog-context acceptance is
separate from this hierarchy and geometry check.

Semantic controls also publish their containing window and top-level element.
These associations are cleared when an element is retired. Native tests assert
both descendant associations and the absence of window context on retained,
retired objects. Dialog speech remains a separate acceptance check.

## Disclosure state

Shared buttons with a supported `Expanded` state map to `AXDisclosureTriangle`,
with boolean `accessibilityValue` and
[`accessibilityExpanded`](https://developer.apple.com/documentation/appkit/nsaccessibility-c.protocol/accessibilityexpanded).
Press requests continue through the bounded action queue. Expanded-state
writes enqueue idempotent requests; the UI's retained collapsible remains authoritative.
Ordinary buttons do not advertise the expanded getter. Removing disclosure
semantics restores the ordinary role and clears its former numeric state.

A button whose `Popup` is `AccessibilityMenu` (a dropdown menu's button) is an
`AXMenuButton` instead: it keeps `accessibilityExpanded` and the press action, and
publishes no value, so VoiceOver says "menu button" rather than "disclosure
triangle, 0". Collapsible and accordion triggers remain disclosure triangles.

Expansion changes post `AXValueChanged`; published child/role changes also cause
the existing coalesced layout notification. An unchanged snapshot stays quiet.
The native probe exercises expand/collapse, descendant removal, focus restoration,
disabled press and restoring an ordinary button. VoiceOver speech and cursor
navigation remain unverified for this new role.

## Editable text and composites

Text fields and areas expose committed values, UTF-16 selection ranges, selected
text, string/range and line queries. Setters enqueue shared text requests and
never mutate UI state from an AppKit callback. Secure fields clear value, length
and selection metadata. Removed native elements cannot revive pending requests
when a semantic ID later reappears. Lists, trees, tables and tabs expose native
roles, selection, rows, cell lookup and disclosure levels. Live messages use
`NSAccessibilityPostNotificationWithUserInfo` on the application element, with
AppKit's announcement keys. Posting on the content view can silently lose the
message; [AppKit's announcement contract](https://developer.apple.com/documentation/appkit/nsaccessibility-swift.struct/notification/announcementrequested)
uses the application as the notification target.

List items use native row elements. The list exposes its logical item count,
realized rows, selected rows and logical row indices through AppKit's list/table
protocol. A native regression checks 10,000 logical items with only three
realized rows. Logical item positions additionally use `AXARIAPosInSet` and
`AXARIASetSize`, documented by [Core-AAM](https://www.w3.org/TR/core-aam-1.2/).
AppKit has no formal properties for these, so the adapter supplies them through
the public legacy accessibility attribute interface, preserving normal AppKit
attributes. Values are read-only integers; absent or retired metadata is not
exposed. This keeps both native object storage and semantic publication bounded
by the realized viewport. Actual VoiceOver verified the logical ordinal on
`mac-node1`; caption-only evidence is in `outputs/voiceover-list-position/`.
Count changes post `AXRowCountChanged` on the container. Row selection changes
post one `AXSelectedRowsChanged` on each affected live container after installing
the complete hierarchy, including selected-row removal or reparenting.

Outline rows also expose disclosed state, immediate disclosed rows and the
disclosing parent row. These relationships follow semantic indentation within
the realized window; an unrealized ancestor is not invented. The native
disclosure setter queues the shared expand/collapse action. Tree row indices
refer to the flattened outline, while sibling positions remain separate. The
AppKit probe verifies nested relationships, collapse/expand, logical counts and
retired-row cleanup; removing the outline bridge makes that probe fail.

Outline keyboard focus stays on the focusable tree container while selected
rows change. The semantic row still carries the application's active position;
native `isAccessibilityFocused`, `FocusedElement` and focus notifications agree
on the container. Row changes post selection notifications without repeatedly
moving native keyboard focus. This follows a standard `NSOutlineView` reference
and prevents VoiceOver from reselecting its previous cursor row after an arrow
key. Ordinary controls and list/table focus retain their existing mapping.

Actual VoiceOver on `mac-node1` verified child selection, virtualized End/reveal,
Home, child-to-parent navigation, collapse and leaving/returning to the tree.
Native getters and the selected row were checked after every step. The native
AppKit probe also verifies container/row focus, selection, ordinary-button focus
and blur. Realized rows also have one read-only text cell, owned by the row,
and the outline's single text column references those same cells. The column
never becomes a second accessibility parent. Auxiliary objects keep their
identity while the row survives; removal, role changes and Close clear their
parent/window links and retained content. No offscreen rows are materialized.
Cell selection delegates to the existing semantic row action.

A matched native `NSOutlineView` comparison isolated this cell/column
relationship as the missing hierarchy cue. On the production bridge, actual
VoiceOver spoke “Project 01, level 1” and “Document, level 2”, while expansion,
collapse, virtualized End/reveal and focus return remained correct. The native
probe verifies object identity, visible/selected cell relationships, geometry,
role changes and stale cleanup; disabling this bridge fails the same probe.
Read-only text is checked through the external AX API: it is advertised as
non-writable and a write attempt leaves its real value unchanged. AppKit may
return success for a rejected no-op write, so the test checks the value too.

The native AppKit probe passed on `mac-node1` on 2026-11-01 with Unicode selection,
text replacement, password redaction, stale queued edits and announcement calls.
This verifies native objects and callbacks, not VoiceOver spoken output.

Actual VoiceOver caption capture on `mac-node1` also verified “Settings saved
successfully” and “Settings confirmed” on 2026-11-01 after correcting that
notification target. Both came from ordinary button activation. The polite
confirmation waited behind VoiceOver's longer usage hint; observation continued
until the announcement appeared before moving focus. Captures and the native
event log are in `outputs/voiceover-announcements/` at the repository root.
This establishes live announcement delivery; dialog-context speech is tested
separately.

Public NSAccessibility text queries now include attributed substrings (font,
size, weight, italic, underline, strike and colour), grapheme ranges by UTF-16
index, range frames and screen-point lookup. Geometry queries use the live host
view conversion on the AppKit main thread; secure text exposes none of these
contents. Formatting changes post value notifications. Opaque private AX text
marker protocols are not advertised.

The extended AppKit probe passed on `mac-node1` on 2026-11-01: attributed font and
underline retrieval, emoji surrogate and combining-character ranges, screen-point
round trips, and protected-text denial. This is native protocol evidence, not
VoiceOver speech acceptance.

Live announcement cursors are independent per producer. Actual VoiceOver on
mac-node1 spoke “First source ready”, “Second source ready”, and “First source
returned” for producer-local sequences9→1→10 in the maintained
`wailsui/cmd/announcementcheck` fixture. Caption-panel-only captures are retained
in `outputs/announcement-sources/`; reader state and preferences were restored,
and the user's original fixture remained open. Host regressions separately verify
explicit provider replacement, final old-source delivery and failed-publication
retry; mutable forwarding wrappers retain/drain their prior delegate themselves.
