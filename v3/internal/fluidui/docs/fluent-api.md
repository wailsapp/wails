# Fluent element API

Build UI by chaining modifiers on a constructor instead of filling option structs (#440).

```go
FlexColumn("form",
    Field("name", Input("name").Placeholder("Your name").Fluid()).Label("Name").Required(),
    FlexRow("actions",
        Button("cancel", "Cancel").Variant(Outline),
        Button("save", "Save").OnClick(save),
    ).Gap(8).Justify(JustifyEnd),
).Gap(16).Padding(24).Fluid()
```

- Layout: `FlexRow`, `FlexColumn`; modifiers `Gap`, `Align`, `Justify`, `Wrap`, `Padding`, `Margin`, `Grow`, `NoShrink`, `Fluid` (width 100%), `Fill`, `Width`, `Height`, `Size`, min/max sizes, `Basis`, `Order`, `Absolute`. They work on any element.
- Controls: `Button`, `Text`, `Input`, `Textarea`, `Checkbox`, `Switch`, `Toggle`, `Slider`, `Select`, `Card`, `ScrollArea`, `Image`, `Avatar`, `Alert`, `Empty`, `Item`.
- Styling: `Background`, `Border`, `Shadow`, `Radius`, `ClipContent`, `Opacity` (group opacity for the element and its rendered descendants; separately drawn overlays such as an open popover are not in the group, and native system web views are only shown while fully opaque).
- Compound: `Dialog`, `Sheet`, `AlertDialog`, `Popover`, `HoverCard`, `Tabs(...).Tab(...)`, `Accordion(...).Section(...)`, `Field`. These are built when registered with `AddTree`/`AddChildTree`; code that must inspect the result earlier can use the internal `built()`.
- The `NewX(id, XProps{})` constructors and `FlexStyle` remain for compatibility and for the skinned `fluidui`/`nova` packages.

## State and actions

A `Ref` is a value a control shows and, where it edits, writes back. `Property` is the
usual one, and holds any type.

```go
title, status := NewProperty(""), NewProperty("")

FlexColumn("note",
    Input("title").BindValue(title),
    Text("status", "").BindText(status),
    Button("save", "Save").DoWith(With(title, func(title string) error {
        status.Set("Saved " + title)
        return store.Save(title) // off the UI thread; an error shows as a toast
    })),
)
```

- Bindings: `BindValue`, `BindChecked`, `BindNumber`, `BindOpen` go both ways. `BindText`, `BindItems`, `BindOptions`, `BindEnabled`, `BindVisible` go one way, except that a tag input edits its items. `BindItems` gives a menu plain entries; `BindOptions` gives it `SelectOption`s, with their icons, kinds and checks. An element that cannot bind a target fails `AddTree`, and leaves the UI as it was.
- `BindValue` holds a string: the text of a field, the choice of a select, radio group, toggle group, tabs, combobox, command or input OTP, the page of a pagination, the place in a breadcrumb or sidebar, the selection of a tree view, the open sections of an accordion, a date as YYYY-MM-DD and a time as HH:MM:SS. A dropdown or context menu writes each pick and shows none. `BindNumber` is for a slider, carousel or progress bar. `BindOpen` on an accordion opens its first section, or closes them all.
- A colour picker is not an element, so it binds with `ColorPicker.BindValue`, once its `Widgets` are registered.
- `Set` is safe from any goroutine: the change reaches the control on the UI thread. A focused text field keeps what the user is typing, and takes the latest value on blur. A binding ends with its widget, or when the UI closes.
- `Mapped` presents a `Ref` as another type, such as a `type Mode string` as a `Ref[string]`.
- `AccessibleName` names an element for assistive technology, such as a button that shows only an icon. `Label` is a `Field`'s label, and names nothing else.
- `Bind` and `Target` connect a control of your own, or a widget added with `AddWidgets`.

`Do` runs a `func() error` on the window's queue: one at a time, in order, off the UI thread.
It fires on a button's click, Enter in a text field, a slider let go, and a change on anything
else holding a value. The function reads whatever is there when it runs. `DoWith` takes a
`Snapshot` from `With`, which the queue captures on the UI thread when the control is used and
runs on its goroutine, so two quick clicks each save what they saw. A `Snapshot` is not a
function, so it cannot be called by accident on the wrong thread. `UI.Enqueue` queues an
`Action` directly, with `Action.With` for a `Snapshot`.

An action's error, or its panic, shows as a toast unless `UI.OnActionError` handles it. A
stuck action holds the queue and not the UI: later actions wait, `ErrActionStalled` is
reported once after ten seconds, and past 256 waiting a new action is refused with
`ErrActionQueueFull`. Go cannot stop a goroutine, so nothing cancels the stuck one.

Work that must touch widgets from another goroutine goes through `UI.Post`.

## Preparing responsive layouts

Use `WithBeforeLayout` on a retained container when a breakpoint changes more
than ordinary flex wrapping. The callback sees the new logical `UI.Viewport`
while widget bounds still describe the previous pass. It runs after existing
component preparation, before the shared layout, on every visible layout pass.
Multiple callbacks run in attachment order, including on deferred compound
builders. Hidden and removed elements do not receive callbacks.

```go
root := FlexRow("workspace", navigation, content).
    WithBeforeLayout(func(app *UI, _ *Widget) {
        navigation.Widget.Hidden = app.Viewport.W < 640
        compactPicker.Widget.Hidden = app.Viewport.W >= 640
    })
```

Keep mutations on the UI goroutine and assign valid layout properties. Do not
recursively call `Layout` or add/remove tree nodes from this callback. Retaining
widgets through a breakpoint preserves their values, selection and history;
move focus to a visible control when hiding the currently focused navigation.

The Borealis gallery uses this hook on every host. Below 640 logical pixels it
replaces the rail with a searchable section picker, reduces chrome and padding,
and stacks the shared/structural morph examples. The desktop layout returns
when widened. `scripts/browser-gallery-responsive.mjs` checks real browser
editing, section selection and retained values at 320, 412, 680 and 1280 pixels.
