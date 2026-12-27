# Windows UI Automation adapter

`accessibility/windows` supplies an opt-in Windows UI Automation provider for
an explicitly supplied HWND. It is an original implementation using FluidUI's
semantic snapshot contract and Microsoft's published COM interfaces. It does
not contain or adapt NSGo implementation code.

The native implementation currently targets **Windows 10 1607 or later, amd64**.
Other operating systems and architectures return `ErrUnsupported` from `New`.
It uses Windows system DLLs and does not require cgo or a C compiler.

## Host integration

The host creates and owns the HWND, its message loop, COM initialisation, and
the UI. Call `New(hwnd)` on that HWND's owning OS thread. The HWND must belong
to this process and must not already have this adapter attached. Use a dedicated
GPU surface HWND with no competing UIA provider for its client area.

```go
import windowsax "github.com/wailsapp/wails/v3/internal/fluidui/accessibility/windows"

// In the host's HWND-owner-thread dispatch, after creating its GPU surface:
bridge, err := windowsax.New(hwnd)
if err != nil {
    return err
}

// On the UI update goroutine, before input processing:
bridge.DrainActions(ui)

// After UI/layout changes, and after window movement, resizing or DPI changes:
if err := bridge.Publish(fluidui.AccessibilityTree()); err != nil {
    return err
}

// Stop UI publication, then dispatch to the HWND owner thread before DestroyWindow:
if err := bridge.Close(); err != nil {
    return err
}
```

`stage.Stage.Accessibility` accepts this bridge and performs the drain/publish
steps around its updates. The application must still obtain the HWND from its
actual native host, construct the adapter on the HWND thread, and close it there.
Supported Wails hosts attach the adapter to their GPU surface automatically.
Custom hosts must supply the HWND explicitly. `SetWake(func())` lets an idle host
schedule an update after a native action is queued; it runs outside adapter locks.

The host must use DPI awareness and express semantic bounds in DIPs. Publication
uses `ClientToScreen` and `GetDpiForWindow` to convert client bounds to physical
screen coordinates. Layout must already be current when publishing. Native
callbacks use this saved geometry. Call `RefreshGeometry()` after movement and DPI
changes when semantics are unchanged; it updates the cached coordinates and posts
a layout event without rebuilding the semantic tree.

Attachment installs a `SetWindowSubclass` handler for `WM_GETOBJECT` with
`UiaRootObjectId`. Other messages continue through `DefSubclassProc`. Explicit
close removes only this subclass, clears queued actions, disconnects providers,
and clears UIA's HWND references. `WM_NCDESTROY` also performs cleanup. Calling
`Close` from another thread returns `ErrWindowThread` and leaves the attachment
intact so the host can dispatch removal correctly.

## Implemented semantics

Each widget exposes `IRawElementProviderSimple` and
`IRawElementProviderFragment`. A synthetic pane rooted at the HWND also exposes
`IRawElementProviderFragmentRoot`. The native HWND provider supplies window
properties. Child runtime IDs include the entire 64-bit `AccessibilityID`.

| Feature | Current implementation |
| --- | --- |
| Tree | Parent, sibling and child navigation; fragment root; reading order |
| Identity | COM identity retained while a semantic ID survives publication |
| Geometry | Physical screen rectangles, clipped hit testing, offscreen state |
| Common properties | Name, description, widget ID, role, enabled/focusable/focused state, invalid/busy state |
| Button | Invoke when supported by the current semantic action mask |
| Checkbox, switch, pressed button | Toggle and current checked/pressed state |
| Disclosure button | ExpandCollapse; repeated Expand/Collapse requests are idempotent |
| Slider/range | Writable RangeValue when supported, minimum, maximum, current value |
| Heading, status | Text with `HeadingLevel`; StatusBar with `LiveSetting` (alerts are assertive, statuses polite) |
| Menu bar, list box | MenuBar of MenuItems with ExpandCollapse; List of ListItems with Selection |
| Notifications | Structure invalidation, layout, focus, and changed supported properties |

Callbacks read a detached snapshot protected by a mutex. They do not retain
widgets or invoke application code. Action methods queue a request for the UI
goroutine, which revalidates the current widget before acting. A successful COM
action return means the request was queued; the widget may disappear or become
disabled before the UI processes it. The bounded queue reports failure when
full. Removed providers report `UIA_E_ELEMENTNOTAVAILABLE`; a client retaining
an old provider cannot activate a replacement widget.

COM objects remain pinned until the last external reference is released. No
snapshot mutex is held while UIA receives events or disconnects a provider,
because those native calls may synchronously query the provider again.

RangeValue setters queue validated scalar requests. Progress/read-only ranges
continue to deny writes. LargeChange and SmallChange return quiet NaN because
the shared range does not include step sizes.

Single-line editors expose Value; readable editors expose Text with document,
selection and visible ranges, Unicode text, movement and range geometry.
Password values are redacted and do not expose Text. Text edits and selection
changes raise native events. Selection/SelectionItem and Grid/GridItem describe
composite controls; virtual collections use bounded published ranges and their
page controls. Notifications use `UiaRaiseNotificationEvent`.
Hit testing approximates clipping with rectangles; it cannot reproduce rounded
or arbitrary shader masks. `TextRange.FindAttribute` searches supported font,
size, weight, colour, italic, underline, strike and read-only attributes in either
direction, including unformatted gaps. Scroll and ScrollItem expose offset and
viewport percentages, relative scrolling and targeted reveal. ScrollArea and
multiline editors publish their real retained scroll state. UTF-16 range queries
keep grapheme boundaries intact; custom style intervals retain rune offsets.
Formatting changes raise text notifications.

`Invoke_Invoked` is emitted after a completed command, even when its semantic
state is unchanged. The UI's bounded completion journal covers normal Click
handling, built-in controller activation and accepted accessibility requests.
Wails and Ebitengine hosts publish completions before replacing the native
snapshot, retaining the original source through the native call. Toggle and
disclosure controls keep their own patterns; failed, disabled, cancelled and
stale actions do not produce invocation completion.

Custom primitives use `CustomElementContext.Invoke`; custom controller parts use
`UI.InvokeAccessibilityChild` for their ordinary input callback. An opaque
third-party provider must implement `AccessibilityInvocationSource` to report
ordinary input. Without that optional contract, the Windows adapter can only
report its accepted queued UIA requests. Custom hosts keep an `AccessibilityInvocationPublication`, call `Begin` before
actions/input and `Publish` before `adapter.Publish`, including frames that reuse
an unchanged snapshot. The source-scoped cursor survives UI replacement without
replaying history or losing the old UI's final completed command.

A self-removing source requires a cached, direct element subscription. Actual
Windows testing delivered its event with normal immediate provider retirement;
an ancestor subtree subscription no longer matched after removal. No retirement
delay or stale-action grace period is used. This follows Microsoft's
[disappearing-source guidance](https://learn.microsoft.com/en-us/windows/win32/winauto/uiauto-implementinginvoke).
The maintained `scripts/windows-accessibility/invocations.ps1` subscriber and
`wailsui/cmd/invocationcheck` fixture check actual pointer, Enter and UIA commands,
callback-before-event order, direct cached removal, cancellation, rejection and
exactly-once delivery. Evidence is retained in `outputs/uia-invocations/`; native
COM tests separately check source references, pattern eligibility and fallback
queueing.

## Validation and acceptance scope

Portable tests validate detached snapshot ownership, invalid input rejection,
fragment navigation, clipped hit testing, queue bounds, current-provider action
validation and disclosure idempotence. They run on Linux:

```sh
go test -race ./accessibility/windows
```

The package includes Windows native tests that create a real HWND, call the COM
vtables through the Windows ABI, check floating-point hit-test arguments, range
read-only behaviour, Unicode properties, identity, stale callbacks and window
destruction. Run those tests on Windows:

```sh
go test ./accessibility/windows
```

Cross-compilation checks the Go/assembly build but does **not** execute those
native tests:

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go test -c -o /tmp/windows-accessibility.test.exe ./accessibility/windows
```

The native suite was executed on `win-node1` on 2026-11-01. It also
verifies Value/Text COM ABI calls, Unicode selection and truncation, password
redaction, stale text ranges, selection/grid patterns and announcement calls.
An external UIA client and actual Narrator also exercised the native FluidUI
fixture: traversal, protected text, editing, toggles/range/disclosure/tab actions,
modal title/focus and live announcements. Narrator spoke both save/confirmation
messages. Representative menus, virtual-list navigation/count changes, tree
levels/disclosure and table editing/paging also passed (`agui-who.1`), using
Narrator Speech Recap TextPattern without clipboard access. NVDA, magnifier
behaviour and broader multi-DPI workflows were outside this acceptance; these
results do not imply every reader or application is verified.

## Platform references

- [Microsoft: server-side UI Automation providers](https://learn.microsoft.com/en-us/windows/win32/winauto/uiauto-serversideprovider)
- [Microsoft: fragment root interface](https://learn.microsoft.com/en-us/windows/win32/api/uiautomationcore/nn-uiautomationcore-irawelementproviderfragmentroot)
- [Microsoft: provider runtime IDs](https://learn.microsoft.com/en-us/windows/win32/api/uiautomationcore/nf-uiautomationcore-irawelementproviderfragment-getruntimeid)
- [Microsoft: HWND subclassing and thread restrictions](https://learn.microsoft.com/en-us/windows/win32/api/commctrl/nf-commctrl-setwindowsubclass)
- [Microsoft: returning and releasing HWND providers](https://learn.microsoft.com/en-us/windows/win32/api/uiautomationcoreapi/nf-uiautomationcoreapi-uiareturnrawelementprovider)

The extended real-HWND suite passed on `win-node1` on 2026-11-01, including
attribute search across default/formatted intervals, scroll setters through the
floating-point COM ABI, action wake callbacks without lock reentry, and geometry
refresh preserving snapshot identity. Representative actual reader coverage is recorded separately
in `agui-who`; the protocol suite alone does not establish spoken behaviour.

Announcement acknowledgements are scoped by producer identity, independently of
its local sequence. A dedicated publication lock serialises check/raise/ack;
native provider queries remain available during the call, and failed raises do
not advance the cursor. The real UIA5 subscriber regression uses a separate
process, verifies high-to-low sequence replacement and return without replay,
and queries the sender during twelve concurrent copies of one publication.
The shared host tests cover callback-time producer replacement and retry before
old snapshot retirement. Evidence is retained in `outputs/announcement-sources/`.

The Wails bridge prepares command publication on the UI actor and delivers its
detached records through native dispatch. Its phase regression rejects both
provider reads on the native actor and native binding/publication on the UI actor,
including failed delivery, callback-time UI replacement and returning to an old
stream. Existing same-actor standalone hosts retain the Begin/Publish convenience
API. Non-consuming adapters skip capture while a prior supported adapter's pending
completion still flushes before detachment.
