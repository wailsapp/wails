# Native custom elements

Use `CustomElement` when a widget pack needs a new native leaf widget. For a
restyled button or editor, use `Skin`, `PaintControl`, or `PaintFrame` so the
existing control keeps its behaviour. For a composite, return an `Element` tree
built from native containers and controls.

This API takes phase separation from [GPUI's Element trait](https://github.com/zed-industries/gpui/blob/main/crates/gpui/src/element.rs).
FluidUI keeps the implementation and widget identity across frames. It does not
introduce GPUI entities, a rebuilt frame tree, a DOM, or a second event loop.
ASMR and the HTML/browser renderer do not participate in this API.

## Contract

```go
import "github.com/wailsapp/wails/v3/pkg/fluidui"

type CustomElement interface {
    Measure(fluidui.ElementConstraints) fluidui.ElementSize
    Layout(fluidui.ElementSize)
    Paint(*fluidui.Renderer, fluidui.CustomPaintContext)
}

// Your pack's public constructor returns a regular native element.
func NewMeter(id string, props MeterProps) fluidui.Element {
    meter := &Meter{value: props.Value}
    label := props.Label
    return fluidui.NewCustomElement(meter, fluidui.CustomElementOptions{
        Focusable: true,
        Accessibility: &fluidui.AccessibilityOptions{
            Role: fluidui.AccessibilitySlider, Label: &label,
        },
    }).ID(id)
}
```

`Meter` and `MeterProps` above are pack-owned types. See the complete, buildable
implementation in [`examples/custom-element/meter.go`](../examples/custom-element/meter.go).
It uses only exported APIs and implements pointer capture, keyboard adjustment,
updates, cleanup and accessibility actions.

| Phase | Responsibilities |
| --- | --- |
| Construction | Allocate retained state. One implementation per registered widget. |
| `Measure` | Pure intrinsic sizing from proposed available space. May run multiple times, including registration validation. |
| `Layout` | Cache local geometry for the allocated width/height. Runs after native layout; may run repeatedly. No tree mutation or focus changes. |
| `HandleEvent` / `Update` | Change retained state on the UI update goroutine. |
| `Paint` | Read state and draw with the supplied renderer/theme. No mutation, goroutines, or retained renderer pointers. |
| `Removed` | Release resources after detachment; reset transient state. |

There is no mount hook. Defer work that needs a live context until `Update` or
input. The application disposes resources if registration fails. Register with
`UI.AddTree`, check the error, and call `Layout` before `DrawPrepared`. Copying an
`Element` shares its widget; copying a definition does not clone the implementation.
Create a fresh implementation for simultaneous instances or replacement.

## Layout and paint coordinates

- Sizes are logical pixels. `Measure` receives proposals, not hard maxima;
  positive infinity is permitted. Invalid measured dimensions become zero.
- `WithBounds` supplies parent-relative preferred geometry. `WithFlex` controls
  native item sizing, grow/shrink and min/max limits. Explicit Flex dimensions
  win over intrinsic size. Native flex containers allocate children; the custom
  `Layout` callback receives that allocation without repositioning siblings.
- `Layout` geometry starts at `(0,0)`. `Paint` receives world bounds, including
  scrolling. Add `Bounds.X/Y` to local coordinates exactly once. Native
  composition applies transforms, opacity and ancestor clipping. Custom paint
  is clipped to its own bounds inside that composition.
- `CustomPaintContext.State` supplies hover, pressed, disabled and focus-ring
  state. Paint the focus indicator inside the bounds; its appearance is owned
  by the implementation. Read colours and metrics from the active theme or the
  pack's shared tokens.
- Keep the constructor's `Kind`, `PaintControl` and internal hooks intact.
  It is a leaf, so `Element.Children` cannot turn it into a custom container. Compose
  native `Flex`, `ScrollArea`, etc. around it instead.

## Optional behaviour

Implement only the interfaces needed:

| Interface | Contract |
| --- | --- |
| `CustomElementInput` | `HandleEvent(CustomElementContext, CustomElementEvent) bool` |
| `CustomElementUpdater` | `Update(CustomElementContext, time.Duration) bool` |
| `CustomElementLifecycle` | `Removed()` |
| `CustomElementAccessibility` | `Accessibility() CustomAccessibility` and `PerformAccessibilityAction(CustomElementContext, AccessibilityAction) bool` |

Pointer input uses native hit testing, inverse transforms and capture. `Pointer`
contains local coordinates and local bounds; coordinates can be outside while
captured. Primary press owns the gesture until release/cancel. The boolean
result is ignored for pointer/focus/text notifications. Use `HandleEvent` for
custom pointer input rather than assigning `Widget.OnPointer`. A cancel or leave
can arrive during removal, with an already inactive context. Clear transient
state before invoking callbacks that may remove the widget.

Uncaptured pointer motion is delivered when the widget is hit. Enter/leave are
reconciled during `UI.Update`, so an obscured or hidden control loses hover even
when another control consumes the input. Capture loss, disable/hide and removal
cancel a custom press. Primary pointer modifiers are supplied on press. Secondary
buttons, click counts and IME preedit are not part of this interface.

`Focusable` opts into native Tab traversal and explicit `Focus`/`FocusWidget`.
Return true for handled key-down/key-up events and false to allow native routing
(including Tab/Escape). The engine does not synthesize Enter/Space activation for
a custom element: implement the keys your control needs. Committed text is
available, but use native Input/Textarea for editable text, selection and IME.
Return false from wheel input to allow ancestor scrolling. Wheel positions and
deltas are local; `Precise` identifies direct touchpad/reduced-motion input.

Every context method is restricted to the UI update goroutine. `Invalidate`
requests layout and paint on the next `UI.Update`; `Focus` requests native focus.
`Visible`, `Enabled`, and `ReducedMotion` let updaters decide whether to animate.
The context checks the original widget incarnation, so an old context cannot
change a replacement with the same ID. `Update` receives total monotonic elapsed
time, runs even while hidden, and returns true when state changed. It must not
block. Native `stage.Stage` honours this invalidation automatically; a custom
host must honour `UI.Update`'s return value. External programmatic mutations still
need context or host invalidation.

`Remove`, `RemoveTree`, and `Replace` invoke `Removed` after detachment. Dispose
registered roots explicitly when closing an application. Atomic registration
validation does not invoke custom input/layout/removal callbacks; pure measurement
can participate. The API installs no worker goroutines or global resources.

## Accessibility

Set role, label and description with ordinary `AccessibilityOptions`. Role/name
metadata alone cannot implement behaviour. The optional semantic interface adds
current checked/pressed/expanded state, a copied numeric range, value text and
advertised actions. `Accessibility` must be pure.

Focus, identity, bounds, visibility, disabled state and modal filtering remain
native-owned. Focus is performed by the UI. Other advertised actions call the
implementation only after native validation; unknown action bits are filtered,
and malformed slider ranges cannot advertise increment/decrement. Removed
incarnation IDs cannot activate replacements. This supplies native semantic
snapshots, not an OS screen-reader bridge.

## Example

From `fluidui`:

```sh
CGO_ENABLED=0 go build -o /tmp/fluidui-custom-element-demo ./examples/custom-element
CGO_ENABLED=0 go run ./examples/custom-element
```

The demo includes an adjustable level, a disabled level, keyboard navigation,
accessibility increment/decrement handlers, resizing and an animation toggle.
`--frames=N` supports a bounded run; `--test-only-software` requires a positive
frame limit. Build success establishes external API usability; runtime interaction,
visual behaviour, and platform accessibility require their own validation.
