# Scrolling

Scroll areas use shared Go physics on every platform. Ebitengine renders their
contents and clips on the GPU. No native scroll view or new C bridge is involved.

```go
area := &australis.Widget{
    ID: "feed", Kind: australis.ScrollAreaKind,
    Bounds: australis.Rect{W: 320, H: 480},
    ScrollArea: &australis.ScrollAreaOptions{
        PullToRefresh: true,
        RefreshThreshold: 64, // visible, resisted logical pixels
        RefreshHold: 48,
    },
    OnEvent: func(e australis.Event) {
        switch e.Type {
        case australis.Pull:
            state := e.Value.(australis.PullState)
            // Update your indicator from Progress, Armed and Refreshing.
            _ = state
        case australis.Refresh:
            // Start loading. Deliver its result back to your update loop.
        }
    },
}
if err := fluidui.Add(area); err != nil { /* handle error */ }
// Add children with Parent: "feed"; their bounds determine the content extent.
// On the application's update goroutine, after applying the loaded data:
if err := fluidui.FinishRefresh("feed"); err != nil { /* handle error */ }
```

The main `cmd/gallery` example includes a **Smooth scrolling and refresh** card.
Pull its list down past the threshold and release. It holds for one second,
updates the first item, calls `FinishRefresh`, and springs back. The gallery
simulates completion in its paint callback; applications should drain background
results in their update loop. All UI calls and callbacks belong on that goroutine.

## Behaviour and state

- Nil `ScrollArea` options select smooth wheel/key movement and automatic
  elasticity. Precise gestures follow the finger without additional easing.
- `ScrollTo(id, x, y)` is immediate and bounded. `ScrollToSmooth` animates to a
  bounded target. Both interrupt that area's gesture and refresh hold.
- `ScrollX` and `ScrollY` always remain within the content bounds. Temporary
  overscroll is separate. `ScrollState(id)` reports the logical offset, visual
  overscroll, easing velocity, pull state and whether an interaction is active.
  Negative `Overscroll.Y` moves children down at the top edge.
- Rendering and hit testing use the same visual offset. Resize/reflow clamps
  offsets and targets without cancelling an animation or refresh hold.
- Nested areas receive input first and pass a new gesture to an ancestor at a
  boundary. An explicit gesture keeps its original target through release and
  momentum. A refreshable child owns downward pulls at its top edge.
- A gesture over an area that overflows both ways keeps to one axis, the larger
  of the first few points it travels, a tie being vertical, until it ends. Momentum
  is part of the gesture, and a wheel burst ends when it idles, or changes axis
  with a turn wholly along the other one, which is Shift. `FreeAxes: true`
  lets a gesture move diagonally, as a drawing canvas wants. Controls that take the
  wheel themselves, such as PanZoom, Flow and maps, get it as it comes, and a custom
  element whose axes mean different things can ask for this with `KeepWheelAxis`.
- A scrollbar's thumb shrinks while its area is stretched past an end, as
  NSScroller's knob does: it stands for `(visible - overhang) / total` of the track,
  keeps at the end it reached, and is never shorter than 18 points.
- `RequireChildScrollFocus: true` on an outer scroll area reserves wheel input
  for that area until an embedded control or nested scroll area contains focus.
  Click or Tab into a child to scroll, zoom or adjust it. Composite controls may
  keep focus on their root. Open popup lists retain their own input. The option
  defaults to false, which preserves ordinary hover scrolling in standalone apps.
- `Pull` reports progress, arming and hold changes. `Refresh` fires once when an
  armed gesture ends. Reversing below the threshold disarms it. Cancellation and
  explicitly marked momentum never trigger refresh. `FinishRefresh` releases the
  hold on success or failure and is safe to call repeatedly.
- `Behavior: ScrollInstant` removes easing and return animations. Per-axis
  `ScrollElasticNone` disables bounce; `ScrollElasticAllowed` permits it even for
  short content. Automatic mode enables overflowing axes and a vertical pull on
  short lists with no horizontal overflow. Pull-to-refresh requires vertical
  elasticity. Accessibility preferences are explicit application settings.

## Hosts and platforms

`stage.Stage` advances `StepScroll(elapsedSeconds)` automatically. Custom hosts
must call it even after input stops and repaint when it returns true. A settled
area or stable refresh hold returns false; animate any loading indicator using
your application's clock. The easing and return spring use elapsed time and an
analytical critically damped solution, rather than frame-dependent interpolation.

`Wheel(x, y, dx, dy)` accepts discrete logical pixel deltas, positive right/down.
For richer input, use `HandleScroll(ScrollInput{...})` with `Precise`, `Momentum`
and `Phase`: `ScrollBegin`, `ScrollUpdate`, `ScrollEnd`, or `ScrollCancel`.
Zero-delta boundaries matter. `ScrollDelta` denotes an unphased stream, whose end
is inferred after 140 ms of inactivity. `CancelScroll` interrupts scrolling;
`CancelPointer` also cancels touches and other pointer captures without a click.

A stationary-pointer wheel burst keeps its initial target even when content
moves beneath it. At a scroll boundary it may pass to an ancestor, but it does
not jump to a newly arrived child or overlapping sibling. Pointer movement,
deliberate activation or the idle interval starts a new target selection.

| Input source | Adapter behaviour |
| --- | --- |
| macOS trackpad | Preserves logical point deltas, finger phases and OS momentum through the existing pure-Go Cocoa event path. It consumes native momentum once, without adding a second fling. |
| Windows/Linux wheel | Converts ticks to 40 logical pixels, then uses shared easing, elasticity and idle release. Shift converts vertical input to horizontal. |
| Browser wheel | Preserves pixel deltas; converts line and page units explicitly. Browsers do not expose native momentum phases, so release uses the idle heuristic. |
| Touch | Uses shared `TouchDown`, `TouchMove`, `TouchUp`. Drags become precise scrolling after six logical pixels and suppress the original tap; sliders, editors, carousels and existing drags keep capture. Two fingers on a `Map`, `Flow` or `PanZoom` zoom and move it (not yet in a browser); other multiple/interrupted touches cancel. Touch release springs overscroll home; it currently adds no synthetic fling. |

Unphased streams cannot reliably distinguish a finger release from a platform's
momentum tail. Hosts with native phase information should provide it. This is a
Mac-like interaction model, not a reproduction of Apple's private spring constants.

GPU builds are independent of the optional Cairo/Skia reference libraries. Those
reference backends explicitly report unavailability on unsupported systems. An
empty font path to `gpudraw.New` uses embedded Inter, including in WebAssembly.
The input and presentation changes are in `gpu`.

## Keeping content visible during resize

Set `ScrollAreaOptions.AnchorOnResize` to preserve the first visible descendant's vertical position when the application viewport changes size. The gallery enables this for responsive reflow. The default retains absolute scroll offsets.

Anchoring uses layout coordinates and stops at nested scroll viewports. It preserves active gestures, velocity and their shifted destinations; it does not reveal whichever control has keyboard focus. Explicit scrolling from a layout callback takes priority. At content boundaries the offset still clamps, and a page already at the top remains there. Ordinary layout passes at the same viewport size retain their existing behaviour.
