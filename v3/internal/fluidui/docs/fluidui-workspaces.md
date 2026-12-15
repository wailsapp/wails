# FluidUI workspaces

Run the native layout study from the repository root:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo -workspace
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo -workspace -dark=false
```

The study follows the supplied creative-tool layout: layers on the left,
documents in the middle, an inspector on the right, and a separately split bottom
row. Its vector composition, visibility toggles, swatches and inspector sliders
are real native controls. The image-editing application comes later.

Every dock has shaped tabs that join the panel surface, with the selected tab's
accent along its top edge. These are separate from `fluidui.NewTabs`, the compact
segmented control used for switching views. The shape belongs to the skin:
Borealis and Australis each draw their own on the same docking engine, and a dock
with no skin gets Australis's.

## Panel headers

A header holds its tabs and one quiet ⋯ menu. Tabs and empty header space are what
you drag: there are no handles. The menu holds what applies to the selected tab:
the panel's own actions, Float or Dock, Maximize or Restore, Auto-hide, Open in
window, Move to, Tabs (open and closed), Close and Close all tabs, and Pin to header. It opens
from the button, by Tab and Enter, from the secondary button on a header, and from
Shift+F10 on a tab. A panel that is `Unclosable` is not offered Close.

Any menu action can be pinned, which adds it to the header as a button. Pin to
header turns them on and off; `Pin(panel, action)` and `Unpin` do the same in code.
Pins are saved with the layout. Declare a panel's own actions on `DockPanel.Actions`
and its first pins on `DockPanel.Pins`, which may also name the `DockAction`
constants. `DockAction.Last` puts an action after the built-ins.

Tabs have no close button, since Close is in the menu. `SetTabClose(true)` adds one
to every closable tab.

## Arrange panels

- Drag a tab along its tab bar to reorder it. Beyond the bar the panel lifts away.
- Drop in a panel's center to add a tab, or in the outer quarter of a panel to
  split it. Drag empty header space to move the whole group.
- Hold Shift to float the panel where you release it, anywhere in the workspace.
- Dropping a panel where it already was changes nothing.
- Release outside the window to open the panel in a window of its own, if it has a
  `Recreate` and the application uses `WorkspaceWindows`. Otherwise, and on Escape
  or losing focus, the card flies back to where it came from.
- Drag a divider to resize. Focus a divider and use arrow keys for precise changes.
- Maximize from the menu, by double-clicking a header, or with Ctrl+Shift+Enter.
  Escape steps out of framing.
- If every panel is closed, a recovery button remains in the empty workspace.

## Floating panels

Float from the menu, with Shift while dragging, or with `Float(panel, fluidui.Rect{})`,
which places the float near where the panel was. `Float` with bounds and
`FloatGroup` work as before. A float stays inside the window, in front of the docked
panels, and comes to the front when pressed. It moves by its header and tabs, passing
over other panels, and resizes from any edge or corner. Alt and an arrow key move it,
and Alt, Shift and an arrow key resize it, with the focus in its header.

A float remembers where it came from. Redock from the menu, by double-clicking its
header, or with `Redock(panel)`, and it returns to that place with the split it had.
If the place has gone, it docks beside the layout. Dragging a float onto a tab bar, a
divider, the workspace's edge or the outer seventh of a panel docks it there instead.
Floats and their way home are saved with the layout, and content stays mounted
throughout, with its focus and scroll position.

Open in window uses the native window manager on Windows, macOS and Linux. Content
moves to another window's UI by being rebuilt, so the action needs `Recreate` and is
disabled without one. A float that stays in the window has no such requirement.

## Auto-hide

Auto-hide in a panel's menu, or `SetAutoHide(panel, true)`, gives a docked group's
space to its neighbours. It applies to the group, which is what a split holds and
what the ⋯ belongs to, so its tabs hide together. A tab dragged out of the group
leaves it behind, and a whole group keeps it wherever it is moved, through a float
and back, and through Close and Reopen. It is saved with the layout as
`DockNode.AutoHide`, and a layout without it loads as it did.

At rest the group is a strip 28 wide with its ⋯ on it, on the side away from the
neighbours: thin and upright beside them, thin and flat above or below them. Two
groups stacked in one column fold to one strip with both dots. A group with no
neighbours has nothing to give, so the option is disabled, and a float does not have
it. If every group in a workspace is hidden, the strips sit at the workspace's edges
and each still works.

Resting the pointer on a strip for 150ms brings the panel out from the strip's side
over its neighbours, at the size it had, without moving them. Passing over the strip
does nothing. It stays out while the pointer is in it, while a menu, select or popup
of its own is open, while a text field in it has focus or the keyboard is in it, and
while anything is dragged from it. Once none of that holds it goes after 350ms, so
that slipping off the edge and back moves nothing. Keep open in the menu holds it
out until it is turned off or Escape is pressed. It slides at `AnimationDuration`,
and at once under reduced motion. Dragging its inner edge resizes it, and that is
the size it keeps with Auto-hide turned off.

The panel stays in the tree and keeps its size at rest, with a clip over it: Tab
reaches it, as do screen readers and `UI.Focus`, and focus arriving brings it out.
Escape puts it away and returns the focus to where it was. `Reveal(panel)` brings it
out for two seconds for an application with something to show there, as
`workspaces.Activate` does.

A tab dropped on a strip joins the group, and the panel comes out if the drag rests
there. A strip has no divider, and is not itself dragged: bring the panel out and
drag its header, undock it from its menu, or turn Auto-hide off.

## How a drag behaves

A panel lifts at full size, then eases to a compact card of at most 380 × 260 as it
leaves its slot, keeping the point you grabbed. The card is the panel painted into a
texture each frame, so what it shows stays live, and the content never lays out at
the card's size. A target has to settle for `DropSettle` (150 ms) before anything
moves, so that sweeping across panels disturbs nothing; release always takes the
target under the pointer. Then the real layout makes room: neighbors move apart and
leave the slot. Over a panel's center that panel dims and is outlined, with an Add as
tab label. On release the card lands in the slot and the panel takes over from it.

The saved layout changes only on release. Drop zones stay anchored to the layout from
before the drag, so moving panels cannot make a stationary pointer oscillate between
targets. A drop that cannot be made reports a `fluidui.DockError`.

## Rearrangement animation

Workspaces animate rearrangements over `fluidui.DockAnimationDuration`, 320 ms, on a curve
that starts at once and settles without overshoot. Tab reordering, docking,
maximize/restore and layout restoration use the UI's elapsed-time clock, so the
duration is independent of monitor refresh rate. A second operation starts from the
current displayed position. Panel contents remain real retained controls throughout;
hit testing follows their bounds.

Set `workspace.AnimationDuration` to customize the duration, set it to zero for
immediate updates, or set `workspace.ReducedMotion = true`. With reduced motion a
drag still settles before it moves anything, and then the layout and the card jump to
their places. Enabling reduced motion during a transition settles it on the next UI
update. Window resizing, interactive divider/floating resizing, and keyboard
workspace commands remain immediate. Animations stop requesting frames when they
reach their destination. Hosts must call `UI.Update(elapsed)`; the native adapter
already does this.

The per-frame cost of a drag is measured by `nativeperf -dock -demand`, with
`-dock-groups N` for a large layout. While a drag or transition runs the accessibility
tree is not republished: `UI.AccessibilitySettling` says so, and the next snapshot
carries the result.

## Compose a workspace in Go

```go
view := fluidui.NewUI()
workspace, err := fluidui.NewDockWorkspace([]fluidui.DockPanel{
    {ID: "layers", Title: "Layers",
        Content: fluidui.NewText("layers-content", "Your layer controls", fluidui.TextProps{Truncate: true})},
    {ID: "document", Title: "Document", Unclosable: true,
        Content: fluidui.NewTextarea("editor", fluidui.TextareaProps{Value: "Draft"})},
    {ID: "notes", Title: "Notes",
        Content: fluidui.NewTextarea("notes-editor", fluidui.TextareaProps{})},
}, fluidui.HorizontalSplit("columns", .25,
    fluidui.TabGroup("sidebar", "layers", "layers"),
    fluidui.TabGroup("documents", "document", "document", "notes"),
))
if err != nil { return err }
if err := workspace.Mount(view, fluidui.DockMountOptions{ID: "workspace"}); err != nil {
    return err
}
if err := view.Layout(fluidui.Rect{W: 1200, H: 800}); err != nil { return err }
```

Use the root package as `ui` (`github.com/wailsapp/wails/v3/pkg/fluidui`) and import
`github.com/wailsapp/wails/v3/pkg/fluidui`. `HorizontalSplit` and `VerticalSplit` compose
recursively; their ratio is the first child's share. IDs must be unique and each
registered panel must appear exactly once. Content is ordinary `fluidui.Element`
composition. Supply a parent and flex style in `WorkspaceProps` to put the
workspace inside an application shell or another panel. Content fills its
scrollable panel body when given 100% width and height.

Set `WorkspacePanel.Icon` for a leading tab icon and `Unclosable` for panels that
must remain available. `WorkspaceProps.OnNewTab` adds a + action to each group;
its callback receives the group ID. Call `workspace.AddPanel(panel,
fluidui.DockTarget{Node: group, Edge: fluidui.DockCenter, Index: -1})` to add a document there.
Use `workspace.PanelTabID(panelID)` to address its retained tab for focus or
automation. Closing a tab hides its content; `Reopen` restores just that tab
and the same controls. `CloseGroup(groupID)` closes every closable tab in one
transaction, leaving protected tabs open. `OpenTabList(anchorWidgetID)` opens
the shared tab list below any available widget in the same UI, allowing an
application to keep a persistent Tabs action in its toolbar.

The controller embeds the existing `fluidui.DockWorkspace`: `Select`, `Dock`,
`DockGroup`, `ResizeSplit`, `Float`, `FloatGroup`, `Redock`, `ToggleFloat`, `Pin`,
`Unpin`, `Close`, `CloseGroup`, `Reopen`, `Frame`, `StepOut`, and `ToggleMaximize`
provide programmatic operations. `OnEvent` reports committed changes;
interactive errors arrive through `UI.OnEvent` as `fluidui.DockError`. Calls belong
on the UI goroutine. Applications should invalidate an on-demand host after
programmatic changes outside normal input dispatch.

`SaveJSON` returns layout state; persist it using the application's own storage.
`RestoreJSON` validates topology, identities, finite dimensions, depth and
references before applying a change. It does not serialize application documents
or recreate controls. Restoring a layout retains edited text and control values.
Minimum sizes are respected when the available space permits; small windows
share space proportionally without changing stored ratios. Content can scroll.

The native docking implementation is ported from this repository's Windows
`master` at `34187ccc14d40189052dbd2b0d2aa156f6db7b57`, with FluidUI chrome,
clipping integration, and GPU texture previews added here. [Trellis UI](https://trellisui.com/)
informs the nested split/tab interaction model; no Trellis code or runtime is
included. Free-camera zoom, spring animation and separate OS floating windows
are outside this layout pass. Tracked in [#57](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/57).
