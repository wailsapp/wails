# Moving component state between windows

Native docking recreates each panel's controls against the destination UI, then
automatically restores the panel's `ComponentState`. A panel factory builds the
same component tree and supplies its application data, callbacks and services;
it does not need to copy individual widget values.

The shared mechanism preserves text, checked/mixed values, choices, numeric
values, disabled/invalid/hidden state and scroll offsets. Built-in state includes
text selection and undo/redo, nested tab selection, calendar dates, time values,
carousel position, split sizes, command/combobox queries, map camera and flow
graph/viewport. Trees, virtual lists/grids, rich text and Borealis data grids
register their controller state through the same provider interface. A data
grid also recreates an active cell editor before its draft/history is restored.

This is a state transfer API, not a serialization format or a clone of a live
widget. GPU resources, native handles, callbacks, animation clocks, pointer
capture, focus and popup lifetimes belong to the new window. Application-owned
data sources and services remain the factory's responsibility. Scroll offsets
use logical pixels and are constrained by the destination's layout.

## Compound and custom controls

If a component owns state outside its retained widgets, implement
`ComponentStateProvider` and assign the controller to `Widget.StateProvider`.
A `CustomElement` can implement the interface directly:

```go
type ComponentStateProvider interface {
    CaptureComponentState() (any, error)
    RestoreComponentState(any) error
}
```

Capture returns an independent value snapshot. Restore validates its type and
copies mutable slices/maps before using them; it must update only the new
component and must not invoke application action callbacks. Do not put the old
UI, renderer, widget pointers or native resources in the snapshot. The framework
cannot infer private controller state; a custom control must supply its provider
or reconstruct that state from its application model.

Keep descendant widget IDs stable across factories. The recreated root can have
a different ID; descendants named with `rootID + "::"` follow that rename. Other
IDs must match. Missing descendants, changed kinds, incompatible providers and
provider errors reject the docking transfer. The incomplete destination is
disposed and the original source stays mounted.

## Using snapshots outside docking

`UI.CaptureComponentState(rootID)` captures the whole subtree, including hidden
content. `UI.RestoreComponentState(rootID, snapshot)` restores it into a freshly
mounted equivalent subtree. Call both on the UI goroutine. Restore does not
select or focus the component and does not emit action events. An error may
leave the destination partially initialized; discard that destination. Docking
already handles that rollback.

Snapshots can be restored repeatedly. Editing one restored component must not
alter the source or another restoration. Text input captures committed text;
an in-progress IME composition stays with its original host session.

## Detached window presentation

The native `window.WorkspaceWindows` host supports `WindowWorkspace` (tabs and
workspace controls), `WindowCompact` (one component and a slim title header), and
an explicit `WindowContentOnly` opt-in. These presentations retain the same
component instances; changing presentation does not transfer or rebuild them.

Set `WorkspaceWindowOptions.DefaultMode` to choose the result of dragging outside
all windows. The default is `WindowWorkspace` for existing applications. The
Workbench selects `WindowCompact`. `CompactWindow` optionally supplies different
initial dimensions and size limits; switching modes preserves the current size
subject to the selected limits. `OnModeChange` lets an application hide its
surrounding toolbars and restore them when workspace mode returns.

The workspace Tab list offers **Detach tab**, then the component, then **Detach as Compact
Window** or **Detach as Workspace**. Detached windows additionally offer mode choices
and **Return to workspace**. `Detach(view, panel, mode)` and `SetMode(view, mode)`
expose the same operations to application commands. Compact mode requires one
visible component; dropping or reopening a second component restores workspace
mode. Closed tabs remain recoverable. Closing a detached window hides it without
moving its tabs or disposing its components. **Tabs**, then **Hidden windows**, then the window
restores the same window, layout, presentation and live state. This list is
available from every workspace and places recently hidden windows first.
`Hide(view)` and `Focus(view)` expose hiding and restoring to application commands.
**Return to workspace** remains the explicit docking action. Closing the primary
window shuts down all detached windows, including hidden ones. Hidden windows
are retained for the current application session; this is not restart persistence.

Linux GTK4 compact windows use a Borealis title header without an additional
native title bar. Drag the title to move the window, use its edges to resize, or
drag the header's docking grip into another workspace, or use the header menu
to return it to the main workspace. Native workspace tabs remain
draggable between windows. Compact windows accept incoming drops as well.

Content-only mode is intentionally absent from the default menu. Applications
must set `AllowContentOnly` and provide `OnModeChange`, supplying their own close,
move and docking affordances. The callback may update `View.WindowChrome.Drag`
for application-defined move regions. Native resize edges remain available.
These native window operations currently require the Linux GTK4 host.
