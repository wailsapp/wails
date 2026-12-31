# Native docking workspaces

`workspaces.New` puts a `fluidui.DockWorkspace` in an application that thinks in side
columns and stages. The dock is the toolkit's: tabs, headers, the panel menu, drags,
floats and motion are described in [FluidUI workspaces](../docs/fluidui-workspaces.md).
What is here is a `State` an application can write its arrangements in, and panels
it can withdraw for now.

Attach application widgets to `workspace.ContentID(panelID)`. Those hosts never
change their ID and are never removed by layout operations. Inactive and hidden
content stays mounted. Route `UI.OnKey` to `workspace.HandleKey`, so that Escape
steps out of a zoom after the UI has handled open menus and active drags.

A closed panel is under Tabs in any panel's menu, or `SetVisible(panel, true)`.
`SetAutoHide(panel, true)`, or Auto-hide in that menu, reduces the panel's tab group to
a strip that comes out on hover or focus; `ContentBounds` stays the size it comes out
at, so content has nothing to lay out when it does.

`Dock(panel, targetPanel, Center)` merges a tab. `Left`, `Right`, `Top`, and
`Bottom` split the target group; an empty target splits the whole docked tree.
`Activate`, `Reorder`, `Float`, `FloatGroup`, `SetVisible`, `Zoom`, `ZoomGroup`,
and `Unzoom` provide the same operations to application commands. The legacy
`Move(panel, Left/Right)` API preserves side-column layouts and leaves unrelated
custom groups intact once the layout has been customised.

A panel registered with `Side: Bottom` starts under the centre panel, so the side
columns keep their height. `SetAvailable(panel, false)` withdraws a panel that does
not apply for now from the layout and the tray; it is not saved, unlike `SetVisible`.

Persist `Snapshot()` from `OnChange`. `State.Root` is a recursive `LayoutNode` tree:
a leaf has `Tabs` and `Active`; a split has `Children`, `Sizes`, and `Vertical`, and
any number of children, which the dock holds as nested pairs with the same shares.
Columns named `left-stack` and `right-stack` keep their `Widths` in pixels as the
window changes. `FloatingGroup.Root` is a tab group; a nested split saved there by an
older version loads as one group of its tabs. Every panel appears exactly once, including
hidden panels. `Restore` validates the full tree before changing widgets and
rejects cycles, duplicates, invalid sizes, and malformed floating geometry.
Old snapshots with only `Panels`, `Widths`, and `Shares` migrate automatically.

`Layout` uses the application's existing viewport and accepts a smaller workspace
rectangle. Preferred widths and floating bounds survive temporary small windows.
All methods and callbacks run on the UI update goroutine.

Committed docking and zooming animate as the dock does. Set `workspace.Transition`
to customise or disable that timing;
`UI.ReducedMotion` overrides it. Pointer resizing and viewport changes remain
immediate. Use `ContentBounds(panelID)` when reflowing application children:
it returns target geometry, while `UI.Bounds` returns the currently displayed
animated rectangle for hit-testing and drawing.
