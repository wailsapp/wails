# Writing a component-set skin

A **skin** is a component set's appearance. State, layout, input, focus, editing, popups, typeahead, docking, drag and drop, and accessibility stay in the root `UI`. A skin only paints and reports sizes, so a new set is a few hundred lines of painting rather than a fork of the widgets.

```go
type mySkin struct{ fluidui.DefaultSkin } // DefaultSkin paints nothing: every method falls back to the built-in Australis look

func (mySkin) PaintControl(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
    switch w.Kind {
    case fluidui.ButtonKind: paintButton(r, w, s); return true
    }
    return false // not mine: use the built-in painter
}
func (mySkin) Metrics() fluidui.Metrics { return fluidui.Metrics{ButtonHeight: 40, ControlHeight: 36} }

view := fluidui.NewUI()
view.SetSkin(mySkin{})
renderer.SetTheme(myTheme) // colours and radius still come from fluidui.Theme
```

Plain `fluidui.NewButton`, `fluidui.NewDialog`, `fluidui.DockWorkspace` and the other plain widgets now look and size like your set. Ship `New*` constructors only for widgets that exist in your set and not in the engine.

## Resolution order

For a leaf control: if the widget has its own `PaintControl`, that is the only custom painter consulted (its `false` falls to the built-in painter, not to the skin); otherwise the skin's `PaintControl`, then the built-in painter. `PaintFrame` resolves the same way. A painter returns `true` when it fully drew the thing and `false` to fall through, so a skin can restyle only some kinds, or only some states.

Do not return `true` from `PaintControl` for editable kinds (`InputKind`, `TextareaKind`), because that suppresses the native editor (text, caret, selection, composition). Return `false` after painting a well, or paint the frame in `PaintFrame`. Paint callbacks receive a display copy in world coordinates; they must not mutate the UI or keep the copy.

## What a skin controls

| Skin method | Covers |
| --- | --- |
| `PaintControl` | Buttons, toggles, checkboxes, switches, radios, sliders, selects, tab triggers, badges, cards, progress, alerts, avatars, kbd, separators, inputs/textarea wells, calendar/command/chart/date-picker/OTP/accordion as whole widgets (dispatch on `w.Kind`; `ControlState.Vertical` marks vertical tabs) |
| `PaintFrame` | Input, textarea and input-group frames. Native text, selection, composition and caret remain engine-drawn |
| `PaintMenuSurface`, `PaintMenuItem` | Select, dropdown and context menu panels and rows (`MenuItemPaint`) |
| `PaintSurface` (`SurfacePaint`) | Scrim, dialog, popover (and combobox popup), modal panels (sheet/alert dialog), hover card, tooltip bubble and arrow, tab strip, card, toast, sidebar, drawer. `Ink` is an output for text colour on tooltips |
| `PaintPart` (`PartPaint`) | Finer pieces of composite widgets: calendar surface/nav/day, command surface/row, chart frame, carousel buttons, accordion content, OTP slots, scroll thumbs, resize handles, drawer grip, tree rows, table rows, drop-target highlight |
| `DockChrome` | Workspace frame, tab bar, tabs and group controls for `DockWorkspace` mounted without explicit `DockMountOptions.Chrome` |
| `Metrics` | Natural sizes: control/button/toggle/tab/badge/textarea/slider/progress heights, checkbox/radio/switch sizes, menu and editor font sizes. `ControlRadius` and `Gap` are for the set's own painters and constructors (the engine takes corners from `Theme.Radius`). Explicit `FlexStyle` sizes always win |

Parts that need the engine's text, icons or caret keep drawing them (for example `PartCommandItem` paints the row backing and sets `Ink`; the engine draws icon, label and shortcut). The calendar day part is the exception that hands the label to the skin because the label is the cell.

Calendar parts receive `Direction` for chevrons and range joins; `Column` remains the logical weekday column. `RangeComplete` distinguishes a connected range from a pending first endpoint. When `CustomContent` is true, omit the label and keep the day backing: the engine invokes `CalendarOptions.PaintDay` afterwards within the cell clip. `ContentOpacity` starts at 1 and lets the skin match that custom content to its disabled treatment. Calendar navigation already receives the engine's disabled opacity; its skin should suppress active feedback without dimming it a second time.

## Notes and limits

- `DockChrome` is read when a workspace is mounted; call `SetSkin` before `Mount`.
- Set the skin before the first layout so metrics apply to natural sizes.
- `PartChartFrame` is a backdrop only; series are drawn by the engine from `Theme.Chart`.
- Not routed through the skin: text selection and caret colours, the loading shimmer, and the drag preview ghost. They follow `Theme` (`Ring`, `Foreground`, ...).
- Shared helpers live in `skinkit` (`Mix`, `WithAlpha`, `FitText`). Surface painting (`fluidui.surface`, `nova.paintPanel`) is deliberately per-set, because the two looks differ and cannot share code without changing one.
- A set's extra widgets (Nova's pill button, nav item and progress ring; FluidUI's number field and data grid) keep their own sizes; `Metrics` covers the standard controls.
- Equivalence tests (`fluidui/skin_equivalence_test.go`, `nova/skin_equivalence_test.go`) render plain `ui.*` widgets under `Skin()` and compare pixels with the `New*` constructors; copy them for a new set.

`borealis.Skin()` and `nova.Skin()` are the reference implementations.
