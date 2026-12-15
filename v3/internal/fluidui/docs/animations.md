# Animations

The guide for applications is `docs/mpress/content/experimental/fluidui/motion`, with code a test builds.
This file is how the implementation is put together.

## Local integration provenance

Imported for [FluidUI #415](https://github.com/wailsapp/wails/issues/415)
from the completed DSH chat “Best motion APIs in Go kitchen sink”. Source commits
`c8b211e89`, `a5fd5d79e`, `e537b36ea`, and `b1a492bde` were cherry-picked
individually, without the source branch's unrelated Constructor and Flow work.
The demo's direct `Renderer.Stroke` dependency was included separately, and the
existing nil-UI error behavior of `AddTree` was retained.

The motion demo, standard FluidUI app, and optional native CSS demo build locally
on macOS. The motion demo was launched locally. DSH's Linux test reports are
source evidence; the full test suite was not rerun as part of this import.
No ASMR engine, browser renderer source, or native CSS demo source was changed.

## Overview

FluidUI's animation package ports the ideas of the widely used JavaScript and CSS
motion libraries into Go values owned by the shared renderer. It is not a browser
runtime or a JavaScript bridge: animation state, timing, spring physics,
keyframes, staggering and text splitting are ordinary Go code, and the GPU
backend applies the result.

The implementation has two layers:

- [`pkg/fluidui/animations/`](../../../pkg/fluidui/animations) is renderer-neutral. It has no FluidUI dependency and can
  be sampled by tests, a native host, or another renderer. It owns easing,
  springs, property interpolation, keyframes, timelines, variants, orchestration,
  scroll mapping, FLIP and text splitting.
- The root FluidUI package applies those values to widgets. `Widget.Motion` opts a
  widget into declarative animations. The shared `Renderer`/`Composition` path owns
  wipes and per-glyph text styles, so the optional ASMR HTML host and native
  FluidUI widgets use the same code.

Nil values preserve the existing instant behavior. Motion changes presentation
only; layout, hit testing and accessible bounds are unchanged until the host
retargets them through the existing layout animation APIs.

## Feature map

| Capability | Go implementation |
| --- | --- |
| Easing: cubic-bezier, steps, linear, power, sine, expo, circ, back, elastic, bounce, smoothstep | `animations.CubicBezier`, `Steps`, `Linear`, `PowerIn/Out/InOut`, `Quad*`, `Cubic*`, `Quart*`, `Quint*`, `Back*`, `Elastic*`, `Bounce*`, `SmoothStep` |
| Springs | `animations.Spring`, `SpringSolver`, `SpringDefault/Gentle/Wobbly/Stiff/Slow/Snappy` |
| Tweens and keyframes | `animations.Tween`, `To`, `From`, `KeyframeAnimation`, `Runner` |
| Low-level scheduling | `animations.Sequence`: tracks at absolute times, labels, hooks, `Seek`, `Advance` |
| Position-aware timelines | `animations.Timeline`: `To/From/FromTo`, position parameters, labels, callbacks, stagger, text; see [Timelines](#timelines) |
| Stagger | `animations.Stagger`, `StaggerTimes`, `StaggerFractions`, `StaggerSpec`, `Timeline.Stagger` |
| Variants and orchestration | `animations.Variants`, `Orchestration`, `VariantSpec` |
| In-view and scroll-linked values | `MotionSpec.WhileInView`, `UI.InView`, `animations.ScrollLink`, `ScrollTrigger`, `ScrollVelocityTracker` |
| Layout (FLIP) transitions | `animations.Flip`, `FlipView` |
| Motion values | `animations.Value`, `OnChange`, `Derive`, `SpringValue` |
| Drag gestures | `MotionSpec.Drag`, `WhileDrag`, `DragConstraints`, momentum and snap-back |
| Filters and animated color | `fluidui.Filter` on `Composition`, `animations.Props` filters, foreground colors through `Renderer.WithTextTint` |
| Text splitting and reveals | `animations.Split`, `TextMotion` on a widget, per-glyph `TextEffect`, `Typewriter` |
| Clip-path wipes | `animations.Wipe` and the shared GPU composition shader |
| Paths | `animations.MotionPath` (position along a polyline), `DrawPath` (partial stroke) |
| Exit animations | `Widget.Motion.Exit` + `UI.RemoveAnimated` |
| Named presets (97) | `animations.LookupPreset`, `fluidui.AnimationPreset`; see [Presets](#presets) |
| Reduced motion | `UI.ReducedMotion` and `stage.SystemReducedMotion` |
| Control and selection transitions | `fluidui.DefaultMotion()`; see [Interface transitions](#interface-transitions) |

The package does not claim bit-identical browser timing or rendering. Browser
scroll timelines, 3D perspective and arbitrary CSS `backdrop-filter` are not
implemented; the supported subset is documented below. Animation-asset formats
(for example Lottie or Rive files) are not ported.

## Pure Go timing and choreography

```go
import "github.com/wailsapp/wails/v3/pkg/fluidui/animations"

ease := animations.CubicBezier(.2, .8, .2, 1)
spring := animations.SpringSnappy()

// A two-stop animation, sampled at absolute seconds.
anim := animations.Tween(
    animations.NewProps().WithOpacity(0).WithY(24),
    animations.NewProps().WithOpacity(1),
    animations.TweenTransition(.35, ease),
)
runner := animations.NewRunner(0, animations.NewProps(), anim)
value, done := runner.Step(.15)
_ = value
_ = done

// Interrupt it without jumping: the new run starts at the displayed value.
runner.Retarget(.2, animations.NewProps().WithOpacity(.8))

// Multi-stop keyframes inherit omitted properties from the previous stop.
wiggle := animations.KeyframeAnimation(
    animations.TweenTransition(.6, animations.EaseInOut),
    animations.Keyframe{At: 0, Props: animations.NewProps().WithX(0)},
    animations.Keyframe{At: .3, Props: animations.NewProps().WithX(8)},
    animations.Keyframe{At: .6, Props: animations.NewProps().WithX(0)},
)

// A sequence is a playhead over independent tracks.
sequence := animations.NewSequence().
    Add(0, anim, func(p animations.Props) { /* apply */ }).
    Label("wipe", .2).
    AddAt("wipe", wiggle, func(p animations.Props) { /* apply */ })
sequence.Advance(1.0 / 60)
```

`animations.Props` is intentionally explicit: a field set with a `With*` method is
animated, and a missing field samples at its visual identity (scale 1, opacity 1,
origin 50%). That is why `New().WithOpacity(0).WithY(24)` animates cleanly to
`New().WithOpacity(1)` without leaving `Y` at 24.

### Variants and orchestration

```go
spec := animations.VariantSpec{
    Variants: animations.Variants{
        "hidden": animations.NewProps().WithOpacity(0).WithY(16),
        "shown":  animations.NewProps().WithOpacity(1),
        "hover":  animations.NewProps().WithScale(1.04),
    },
    Initial: "hidden",
    Animate: "shown",
    WhileHover: "hover",
    Orchestration: animations.Orchestration{
        DelayChildren: .05, StaggerChildren: .04,
    },
}
name := spec.Target(true, false, false, false) // "hover"
props := spec.Resolve("shown", name)
```

`Target` implements the usual gesture priority: tap, then hover, focus, in-view,
then the persistent state. `Orchestration.ChildDelay` computes the delay for a
child at an index; `ChildSpan` gives the last child's offset for scheduling a
parent's own follow-up.

## Interface transitions

`fluidui.Motion = fluidui.DefaultMotion()` animates the toolkit's own controls with this
package. Hover, focus and press ease over 140 ms; selection (the checked state of
a switch, checkbox or radio, and the highlight that slides between tabs and
toggle-group items) follows a critically damped `animations.Spring`, so an
interrupted change keeps its velocity instead of restarting. Layout and
presence changes use the theme's `Layout` and `Presence` timings.

```go
view := fluidui.NewUI()
view.Motion = fluidui.DefaultMotion()
view.ReducedMotion, _ = stage.SystemReducedMotion() // honour the OS setting

theme := fluidui.DefaultMotion()
spring := animations.SpringGentle()
theme.Selection = fluidui.Transition{Spring: &spring} // a softer switch and tab highlight
```

`fluidui.Transition` is either timed (`Duration`, `Easing`) or a `Spring`; a widget's
own `Transition` overrides the theme. `ReducedMotion` makes every transition
immediate. The engine stops requesting frames once values settle.

Controls with their own painter (`Widget.PaintControl`, such as the australis
workspace tabs) receive the animated amounts in `ControlState.Progress` and
should blend with them; the engine's shared highlight is only drawn for the
built-in tab and toggle-group looks. `UI.InteractionProgress(id)` and
`UI.SelectionIndicator(id)` expose the live values to hosts and tests.

### Dropdown entrances

Dropdown menus, selects and context menus enter and leave with a selectable
`fluidui.PopupAnimation`, built from `animations.Interpolate` over the panel's
presence amount:

| Style | Entrance |
| --- | --- |
| `PopupSlideFade` (default) | fade, an 8 px slide away from the trigger and a slight grow |
| `PopupFade` | opacity only |
| `PopupSlideDown` | fade with an 18 px slide away from the trigger |
| `PopupScale` | grows from the edge nearest the trigger |
| `PopupReveal` | unrolls from the trigger's edge with a soft wipe |
| `PopupNone` | instant |

```go
// One menu.
menu := fluidui.NewDropdownMenu("menu", "Open", fluidui.DropdownMenuProps{
    PopupAnimation: fluidui.PopupSlideDown, Options: options,
})

// Every popup in the UI (a widget's own style still wins).
view.Motion = fluidui.DefaultMotion()
view.Motion.Popup = fluidui.PopupScale
```

Slides run toward the trigger whichever side the panel opens on (above, below,
or beside it for submenus). Exits replay in reverse, and `ReducedMotion` makes
every style immediate. `UI.PopupPresence(id)` reports the live open amount.
`fluidui.PopupAnimations()` lists the styles, for building a picker.

## Native FluidUI integration

```go
card := fluidui.NewCard("stats", fluidui.CardProps{Title: "Statistics"},
    fluidui.NewText("copy", "FluidUI keeps its native geometry.", fluidui.TextProps{Truncate: true}),
).WithMotion(&fluidui.MotionSpec{
    Initial:    animations.NewProps().WithOpacity(0).WithY(24).WithScale(.96),
    Animate:    animations.NewProps().WithOpacity(1),
    Transition: animations.SpringTransition(animations.SpringGentle()),
})
```

Mount the element normally. `UI.StepEffects` drives the entrance and stops
requesting frames when it settles. The Ebitengine host does this automatically;
custom hosts advance `UI.AnimationTime` and call `UI.StepEffects` after input.

### Gestures

```go
button := fluidui.NewButton("save", "Save", fluidui.ButtonProps{OnClick: save}).
    WithMotion(&fluidui.MotionSpec{
        Animate:    animations.NewProps().WithScale(1),
        WhileHover: animations.NewProps().WithScale(1.04),
        WhileTap:   animations.NewProps().WithScale(.96),
        Transition: animations.TweenTransition(.12, animations.EaseOut),
    })
```

`WhileHover`, `WhileTap`, `WhileFocus`, `WhileInView` and `WhileDrag` are property
overlays on `Animate`. They follow the widget's enabled, focused, hovered,
pressed, visible and dragging state, and an interrupted gesture starts from the
currently displayed value.

### Drag

```go
card := fluidui.NewFlex("card", fluidui.FlexStyle{Height: fluidui.Px(80)}, content...).
    WithMotion(&fluidui.MotionSpec{
        Animate:   animations.NewProps(),
        WhileDrag: animations.NewProps().WithScale(1.04),
        Drag: &fluidui.DragMotion{
            Elastic: .3, SnapBack: true, Momentum: true,
            Constraints: &fluidui.DragConstraints{Left: -80, Right: 80, Top: -30, Bottom: 30},
            Transition:  animations.SpringTransition(animations.SpringGentle()),
        },
    })
```

A widget with `Drag` becomes pointer-hit-testable even when its kind is
normally decorative. The pointer is captured on press, constraints are relative
to the base position, `Elastic` allows a bounded overshoot, and release can seed
a spring with the recent pointer velocity. `Elastic`, `SnapBack` and `Momentum`
are explicit; zero leaves the position where it was dropped and restores the
non-position `WhileDrag` properties.

### Percentage translation

`animations.Props` carries `XPercent`/`YPercent` for CSS-compatible percentages.
The root renderer resolves them against the widget's own width and height, so
preset slide/fade entrances move by the actual box rather than a guessed
pixel distance.

### Named variants

A `MotionSpec` can resolve named states directly, so switching a variant does not
rebuild the widget or its animation:

```go
card := fluidui.NewCard("card", fluidui.CardProps{Title: "Card"},
    fluidui.NewText("copy", "Named states, one retained widget.", fluidui.TextProps{Truncate: true}),
).WithMotion(&fluidui.MotionSpec{
    Variants: animations.Variants{
        "hidden": animations.NewProps().WithOpacity(0).WithY(16),
        "shown":  animations.NewProps().WithOpacity(1),
        "lifted": animations.NewProps().WithOpacity(1).WithY(-4),
    },
    InitialVariant: "hidden",
    AnimateVariant: "shown",
    Transition:     animations.TweenTransition(.22, animations.EaseOut),
})

// On the UI goroutine; StepEffects retargets from the displayed value.
_ = host.SetMotionVariant("card", "lifted")
```

`UI.SetMotionVariant(id, "")` returns to `AnimateVariant`/`Animate`.
`UI.StaggerMotionVariants(ids, variant, orchestration)` applies the same variant
to a set of widgets with `DelayChildren`, `StaggerChildren` and
`StaggerDirection`. `animations.Orchestration.ChildDelay` remains public for custom
layouts that need to compute their own schedule. A delayed retarget is one-shot:
the delay applies to the next target change, not to every following frame.

### Filters and colors

```go
card.WithMotion(&fluidui.MotionSpec{
    Initial:    animations.NewProps().WithBlur(0).WithSaturation(1),
    Animate:    animations.NewProps().WithBlur(8).WithSaturation(0).WithSepia(1),
    Transition: animations.Transition{Type: animations.TweenType, Duration: 1.4, Repeat: -1, RepeatType: animations.RepeatReverse},
})
```

The shared composition shader applies blur, brightness, saturation, contrast,
grayscale and sepia to the whole captured group. `fluidui.Filter` can also be used
directly with `Composition`. Filters compose with opacity, transforms and wipes
in one GPU pass. A brightness or saturation of exactly zero is valid; the zero
`Filter` value is neutral.

`animations.Props.Color` animates text foreground through
`Renderer.WithTextTint`; it covers native text and custom `Paint` callbacks that
call `Renderer.Text`. Background color on themed controls is not retinted
automatically: the control's surface token still owns it.

### Text flying in

```go
title := fluidui.NewText("title", "Motion, natively.", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).
    WithMotion(&fluidui.MotionSpec{
        Animate: animations.NewProps(),
        Text: &fluidui.TextMotion{
            Split:      animations.SplitGraphemes, // words and lines are available too
            From:       animations.NewProps().WithOpacity(0).WithY(18).WithRotate(-4),
            To:         animations.NewProps(),
            Transition: animations.TweenTransition(.4, animations.EaseOut),
            Stagger:    .018,
        },
    })
```

The GPU backend shapes the label and moves its cached glyph quads. No
string-sized bitmap is produced and no CPU frame upload is involved. Combining
marks, flags and joined emoji stay together because the effect addresses shaped
clusters. Splitting by word or line is available when per-character motion would
be too busy. A custom `Paint` callback that calls `Renderer.Text` inherits the
effect; a callback that draws glyphs directly through the backend does not.

### Wipes

```go
wipe := &fluidui.MotionSpec{
    Initial:    animations.NewProps().WithWipe(animations.Wipe{Shape: animations.WipeRect, Progress: 0}),
    Animate:    animations.NewProps().WithWipe(animations.Wipe{Shape: animations.WipeRect, Progress: 1}),
    Transition: animations.TweenTransition(.45, animations.EaseInOut),
}
screen := fluidui.NewFlex("screen", fluidui.FlexStyle{Direction: fluidui.Column}, content...).WithMotion(wipe)
```

`WipeRect` moves a straight edge in `Angle` degrees, `WipeCircle` grows from a
normalized origin and `WipeClock` sweeps an angular edge. `Softness` feathers the
edge. The mask is applied in the shared GPU composition pass, so a widget group,
a bitmap, or an HTML surface receives the same wipe.

### In view and scrolling

`MotionSpec.WhileInView` activates when the widget is visible in its nearest
scroll area, or in the UI viewport when it has no scroll ancestor.
`InViewThreshold` defaults to 1%. `UI.InView(id)` exposes the same test for
hosts and tests. For scroll-linked values that are not a state change, use the
renderer-neutral `animations.ScrollLink` and `animations.ScrollProgress` from a scroll
callback. The kitchen-sink demo maps a scroll area to a progress bar and to
per-card `WhileInView` states.

### Keyframes and replay

`MotionSpec.Keyframes` replaces the two-stop entrance with any number of stops:

```go
shake := &fluidui.MotionSpec{
    Animate: animations.NewProps(),
    Keyframes: []animations.Keyframe{
        {At: 0, Props: animations.NewProps().WithX(0)},
        {At: .4, Props: animations.NewProps().WithX(6)},
        {At: .7, Props: animations.NewProps().WithX(-4)},
        {At: 1, Props: animations.NewProps().WithX(0)},
    },
    Transition: animations.TweenTransition(.5, animations.EaseInOut),
}
```

`UI.ReplayMotion(id)` restarts the entrance from `Initial`/the first
keyframe. It belongs on the UI goroutine like any other mutation.

### Exit and presence

```go
toast := fluidui.NewNotification("saved", fluidui.NotificationProps{...}).
    WithMotion(&fluidui.MotionSpec{
        Initial: animations.NewProps().WithOpacity(0).WithY(-8),
        Animate: animations.NewProps().WithOpacity(1),
        Exit:    animations.NewProps().WithOpacity(0).WithY(-8),
        Transition: animations.TweenTransition(.18, animations.EaseOut),
    })

// Later: paint the exit, mark the subtree inert, then detach it.
if err := host.RemoveAnimated("saved"); err != nil { /* ... */ }
```

`Remove` remains immediate. `RemoveAnimated` marks the subtree inert (pointer,
focus, scrolling and menu input stop at once), keeps painting the exit, and calls
`Remove` after the animation settles or immediately with reduced animations. This is
the native equivalent of `AnimatePresence`; it does not retain an overlay or a
duplicate widget tree. `UI.AddChildTree(parent, element)` mounts a generated
subtree under a live container, so the same list can add rows and animate their
exits.

### Reduced motion

`UI.ReducedMotion` snaps declarative motion to its target, disables text effects,
and makes `RemoveAnimated` remove immediately. Infinite widget and text loops
retain their timeline without requesting animation frames while reduced motion
is enabled. Re-enabling motion resumes at the current timeline position; finite
widget transitions remain settled instead of replaying their entrance.
The existing host preference helpers still apply:

```go
if reduced, err := stage.SystemReducedMotion(); err == nil {
    fluidui.ReducedMotion = reduced
}
```

### Shared renderer API

Wipes and text effects are also available without a `MotionSpec`:

```go
err := renderer.WithComposition(bounds, fluidui.Composition{
    Opacity: 1,
    Wipe:    &animations.Wipe{Shape: animations.WipeCircle, Progress: .6},
}, draw)

renderer.WithTextEffect(effect, func() {
    renderer.Text(bounds, "Wave", 40, 700, ink, false)
})
```

`TextEffect` is a small interface; a backend that implements `GPUTextEffect`
applies it per shaped cluster. Backends that do not implement it paint ordinary
text, so the callback keeps working without GPU-specific code.

A `CompositionBackend` applies the wipe in one bounded GPU target. Legacy
reference backends preserve opacity but omit transforms, fades and wipes, as
before.

## HTML/ASMR surfaces

The optional HTML host adds no second motion engine. `View.Element()` is an
ordinary FluidUI element:

```go
view := asmrui.New("document", asmrui.Props{HTML: page})
view.Element().WithMotion(&fluidui.MotionSpec{
    Initial:    animations.NewProps().WithWipe(animations.Wipe{Shape: animations.WipeRect, Angle: 90, Progress: 0}),
    Animate:    animations.NewProps().WithWipe(animations.Wipe{Shape: animations.WipeRect, Angle: 90, Progress: 1}),
    Transition: animations.TweenTransition(.35, animations.EaseInOut),
})
```

The shared composition wraps the document's GPU texture, so this may animate the
whole page without changing ASMR's CSS animation or layout engine. Per-document
CSS transitions and `@keyframes` remain ASMR's responsibility. The integration
test `TestViewUsesSharedMotionSpec` verifies the element seam, and GPU tests cover
the composition wipe itself.

## Limits

- Presentation transforms do not move layout or accessibility bounds. Use the
  existing `Transform`, `LayoutTransition` and workspace APIs when layout must
  follow. FLIP is available as a value/animation primitive, not yet as an
  automatic widget-layout observer.
- The native renderer applies translate, scale, rotate, opacity, composition
  filters and wipes. Skew values are carried by `animations.Props` but the root
  `Transform` type does not skew. Foreground color animates text; background
  color on themed controls is not retinted and remains a surface-token decision.
- Text effects use the label of each `Renderer.Text` call as their unit source.
  A painter that emits a sentence in several calls restarts staggering per call.
- A spring does not loop. `Repeat`/`RepeatReverse` apply to tween animation;
  spring animations settle to their deadline.
- Wipe, filters and text effects require the shared GPU backend. CPU/Skia
  reference paths keep ordinary text and opacity behavior.
- Browser scroll timelines, SVG mask/path animation, 3D perspective and
  `backdrop-filter` interpolation are not implemented. `MotionSpec.Drag` uses
  pointer capture, not a browser pointer-event model.
- `MotionSpec` exposes declarative state and drag; transport for an individual
  declarative widget is intentionally small. Use `animations.Timeline` for
  play/pause/reverse/seek choreography.

## Motion values

For custom painting and derived UI, `animations.Value` provides an observable scalar
without requiring a full widget tree rebuild:

```go
source := animations.NewValue(25)
inverse := source.Derive(func(v float64) float64 { return 100 - v })
smooth := animations.NewSpringValue(25, animations.SpringGentle())

source.Set(70)
smooth.Set(70, fluidui.AnimationTime)

// In the host update loop:
smooth.Step(fluidui.AnimationTime) // updates smooth.Value()
```

`OnChange` returns an unsubscribe function; `Derive` keeps a mapped value live;
`SpringValue.Step` reports whether it changed. The kitchen-sink Motion values
section drives a custom painter from source, derived and spring values.

## Run the native tour

```sh
cd fluidui
CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-motion
```

The kitchen-sink tour uses only FluidUI widgets and exercises all of the APIs
above: easing curves, **all 97 named presets**, a live spring playground,
motion values, timelines/stagger/plugins, keyframes, timeline transport,
variants/orchestration, hover/tap/focus/drag, per-glyph text, wipes, animated
presence, scroll/in-view, compositor filters, animated color and FLIP.
Its bounded capture is deterministic and can capture any page offset:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-motion \
  -frames 120 -capture /tmp/fluidui-animations.png
CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-motion \
  -frames 120 -scroll 1800 -capture /tmp/fluidui-motion-bottom.png
```

## Verification

```sh
cd fluidui
CGO_ENABLED=0 go test -buildvcs=false ./animations ./...
CGO_ENABLED=0 go vet -buildvcs=false ./...

# All 97 upstream preset keyframes and the timeline builder.
CGO_ENABLED=0 go test -buildvcs=false ./animations

# Software GPU checks for wipes, filters and per-glyph text animations.
CGO_ENABLED=0 go test -buildvcs=false -tags gpu_pixels ./gpudraw \
  -run 'TestCompositionWipeMasks|TestCompositionFilters|TestTextMotionMovesGlyphsOnGPU' -count=1

# HTML host seam (after python3 prepare.py --asmr ...).
cd integrations/asmr
CGO_ENABLED=0 go test -buildvcs=false . -run 'TestViewUsesSharedMotionSpec' -count=1
```

The ordinary tests cover CSS cubic-bezier/steps endpoints, under/critical/over
damped springs, keyframe sampling, interruption, repeat/yoyo, timeline seeking,
variant priority and orchestration, observable values, text splitting and the
widget lifecycle (entrance, gestures, drag, in-view, text stagger, wipe/filter
composition, animated removal and reduced motion). The preset tests read the
vendored stylesheet and assert every upstream keyframe name, sample every preset,
and check representative timings/origins/percent translations. The timeline builder tests
cover position parameters, labels, callbacks, stagger, ScrollTrigger, MotionPath,
DrawSVG and text. `TestKitchenSinkLabs` also drives the timeline, spring, values,
FLIP, presence, scroll, preset and timeline builder sections of the demo.

## Timelines

`animations.Timeline` is the position-aware builder: `To`, `From` and `FromTo`
tweens placed with absolute times, relative offsets or labels, lifecycle
callbacks, a playhead you advance from the host loop, stagger, typewriter text,
and scroll-scrubbed playback. `animations.Sequence` is the lower-level clock it
is built on (tracks at absolute times); `Timeline.Clock()` exposes it.


```go
import "github.com/wailsapp/wails/v3/pkg/fluidui/animations"

tl := animations.NewTimeline()
tl.FromTo(0, applyA, from, to, animations.TweenVars{
    Duration: .5, Ease: animations.CubicOut,
    Hooks: animations.SequenceHooks{
        Start:    func() { status = "started" },
        Complete: func() { status = "finished" },
    },
})
tl.FromTo("<", applyB, from, to, animations.TweenVars{Duration: .4, Ease: animations.SineOut})
tl.Label("cards")
tl.FromTo(">=-0.1", applyC, from, to, animations.TweenVars{Duration: .3})
tl.Stagger("cards", 6, applyIndexed, from, to,
    animations.TweenVars{Duration: .35, Ease: animations.BackOut(animations.BackOvershoot)},
    animations.StaggerSpec{Each: .07, From: animations.StaggerCenter})

tl.Play()
tl.Advance(dt) // host update loop; negative rate plays backwards
```

`To` starts unset values at the visual identity. Use `FromTo` when the current
starting value is known; this is the same explicit-value policy as `animations.Props`.

### Position parameters

- `0`, `float64`, `int` — absolute seconds.
- `nil` — end of the previous track.
- `"<"` / `">"` — start/end of the previous track; append an offset (`"<0.2"`).
- `"+=0.5"` / `"-=0.5"` — relative to the current sequence end.
- `"label"` / `"label+=0.2"` — a named position.
- Unsupported position types panic deliberately; a typo should not silently
  schedule at zero.

### Stagger

`StaggerOrigin` supports start, end, center, edges and deterministic random. `Each`
wins over `Amount`. `Grid` and `Axis` are carried for callers that want to compute
a grid distance themselves; the built-in order is linear.

## Plugins

```go
// ScrollTrigger scrub: host supplies the scroll offset.
trigger := animations.ScrollTrigger{Start: 100, End: 600, Clamp: true}
trigger.Seek(tl, scrollY)

// MotionPath: a 2D polyline with optional auto-rotate.
path := animations.MotionPath{Points: []animations.Point{{X: 20, Y: 100}, {X: 300, Y: 20}}, AutoRotate: true}
props := path.PropsAt(.5)   // x/y/rotation
frames := path.Keyframes(40)

// DrawSVG: partial polyline for a manual stroke renderer.
segment := (animations.DrawPath{Points: points}).Segment(.6)

// TextPlugin: visible prefix of a typewriter reveal.
visible := animations.Typewriter("Hello, native text.", .4)
```

Motion paths are straight polyline sampling (no curviness or browser path
alignment). Draw paths expose the partial polyline; the renderer chooses the
stroke. Text reveals prefix by rune; use `animations.Split` for grapheme-aware
per-cluster effects. ScrollTrigger is a scrub mapping, not a DOM observer; pinning
and ScrollSmoother are not implemented.

## Presets

The 97 named animation presets of the Animate.css 4.1.1 keyframe library are part
of this package (`pkg/fluidui/animations/presets.go`). Each preset is an `animations.Animation`
of keyframes, easing, duration and transform origin, ready for `MotionSpec`.

The generated table contains all **97** upstream `@keyframes` names. Categories
follow the stylesheet: attention seekers, back entrances/exits, bouncing, fading,
flipping, lightspeed, rotating, specials, zooming and sliding.

## Use

```go
spec, ok := fluidui.AnimationPreset("bounce") // "animate__bounce" also works
if ok {
    card.WithMotion(spec)
}
```

Timing can be overridden:

```go
spec, _ := fluidui.AnimationPresetWith("fadeOut", fluidui.AnimationPresetOptions{
    Duration: .25,
    Delay:    .1,
    Infinite: false,
})
```

The renderer-neutral package is also available directly:

```go
import "github.com/wailsapp/wails/v3/pkg/fluidui/animations"

preset, _ := animations.LookupPreset("heartBeat")
anim := preset.AnimationWith(animations.PresetOptions{Duration: 2})
frames := preset.Keyframes
names := animations.PresetNames()
attention := animations.PresetsByCategory("attention")
```

`fluidui.AnimationPresetNames()` and `fluidui.AnimationPresetCategories()` expose the catalog.

## Fidelity

- Durations are preserved. `heartBeat` is 1.3 s, `bounceIn`/`bounceOut` and
  `flipOutX`/`flipOutY` are .75 s, and `hinge` is 2 s.
- Per-keyframe cubic-bezier/steps timing functions are parsed and attached to
  the segment that starts at that keyframe.
- Transform origins are preserved (`center bottom`, `top center`, `top left`,
  etc.).
- `translate` percentages are preserved as percentage translation properties.
  The renderer resolves them against the widget's own box, so
  `slideInLeft` moves by the actual widget width rather than a fixed guess.
- CSS `perspective` and `rotate3d` around X/Y are approximated by scaling the
  corresponding 2D axis. the shared `Transform` is 2D; flip presets retain
  their collapse/expand timing and opacity but are not three-dimensional.
- The upstream utility classes for infinite looping and speed map to
  `MotionSpec` timing options rather than separate CSS classes.

## Reproduction

`pkg/fluidui/animations/testdata/animate-4.1.1.css` is the vendored upstream stylesheet; its
Hippocratic License 2.1 is in `pkg/fluidui/animations/testdata/ANIMATE_CSS_LICENSE`. Regenerate the Go table with:

```sh
python3 ../../pkg/fluidui/animations/generate_presets.py
```

The test suite reads the vendored CSS and asserts that every upstream keyframe
name is present, then samples every preset at 0/25/50/75/100% to verify finite
values and timing.

## Coordinated component layout

Use `WithLayoutGroup` on a retained container to give its descendants a common
layout transition. Update widths, flex order or other layout properties, then
call `UI.Layout` once. The engine keeps target layout separate from displayed
bounds; rendering, clipping and pointer hits follow the displayed controls.
Text is redrawn at its normal size rather than scaled as a screenshot.

```go
pane := fluidui.NewFlex("workspace", fluidui.FlexStyle{Grow: 1}, sidebar, document).
    WithLayoutGroup(fluidui.Transition{Duration: .22, Easing: fluidui.EaseOut})
```

The nearest group wins; an individual `LayoutTransition` overrides it. A zero
transition opts out, and overlay portals do not inherit from their anchors.
Groups work without a global `UI.Motion`. Existing widget identities, editing
state and focus survive movement. Zero-width panes may animate closed while
retaining children; mark a closing pane `Inert` and relocate its focus so hidden
controls cannot receive keyboard input. Adding/removing widgets is separate
from layout interpolation; use the presence/exit APIs for that lifecycle.

Retargeting continues from the displayed value. Live changes to duration,
easing or spring settings also preserve position, and spring changes preserve
velocity. `UI.ReducedMotion` settles all groups immediately. Viewport resizing
snaps to the new layout; use `UI.SnapLayout()` for continuous direct manipulation.

Run the native Borealis demonstration with:

```sh
go run ./cmd/fluidui-demo --study=transitions
```

It demonstrates expanding icon navigation, coordinated sidebar/list collapse,
and collection reordering around an editable document. The Motion inspector
edits each group's duration, easing or spring, replays the change and exports
its Go configuration. Appearance switches light/dark; Animations gates motion.
The inspector can be hidden, and narrow windows temporarily collapse navigation
panes without changing the user's open/closed preferences. The document is a
session-only draft; this scene is a transition demonstration, not a notes app.

## Component appearance transitions

`ConfigureComponentTransition` attaches a reusable appearance transition to any
retained widget subtree. It is independent of layout timing and existing
`MotionSpec` values. Fade, slide, scale, blur, directional wipe, iris, dissolve,
pixelation and ripple are available; custom GPU functions extend the set.

```go
err := app.ConfigureComponentTransition("details", fluidui.ComponentTransitionSpec{
    Effect: fluidui.TransitionFade,
    Timing: fluidui.Transition{Duration: .25, Easing: fluidui.EaseOut},
})
if err != nil { return err }
err = app.ReplayComponentTransition("details")
```

`SetComponentVisible(id, false)` animates out and immediately removes the subtree
from pointer, keyboard and accessibility interaction. It retains layout space,
widget identities, text edits and undo. Showing it reverses from its displayed
progress. It does not restore displaced keyboard focus automatically.
`ClearComponentTransition` removes this appearance configuration and restores a
subtree made inert by hiding. `TransitionNone` makes visibility immediate.

Timing uses the shared easing/spring implementation and animations-off gate.
Slide distance is in logical pixels, angle in degrees; scale is the starting
factor. Blur is bounded to 64 pixels. Zero amounts choose the documented defaults
in `ComponentTransitionSpec`; softness controls mask edges. Text stays at native
size for layout motion; scaling and pixelation intentionally transform pixels.

## Morph retained component states

`CaptureComponentMorph(rootID)` captures independent copies of a subtree's flex
layout, surfaces and opacity. `MorphComponent` interpolates geometry, corner
radius, solid/gradient colors, borders, shadows and opacity together. Interruption
starts from the current presentation. All controls, callbacks, focus and editing
history remain live. Existing per-widget layout timings resume afterward. Captures
store configured target styles, even during an unfinished morph. Apply after the
UI has been laid out with a valid viewport.

```go
compact, err := app.CaptureComponentMorph("details")
if err != nil { return err }
// Change the retained layout/surfaces to the expanded design, then capture it.
expanded, err := app.CaptureComponentMorph("details")
if err != nil { return err }
if err = app.MorphComponent("details", compact, fluidui.Transition{}); err != nil {
    return err
}
err = app.MorphComponent("details", expanded,
    fluidui.Transition{Duration: .3, Easing: fluidui.EaseInOut})
```

Snapshots must describe the same subtree IDs and kinds. Validation runs before
mutation; missing, duplicated or incompatible parts are errors. Morphs describe
retained component states, not replacement trees. Add/remove lifecycle and
visibility remain explicit operations. Surface styles decorate the component;
a custom painter must allow that surface to remain visible. A gradient's kind
and a shadow's inset/outset mode switch to their target mode; numeric fields
and colors interpolate. Reduced motion and viewport resizing settle geometry
and surfaces immediately.

## Custom GPU transition shaders

The native Ebitengine host installs `UI.TransitionShaderValidator` from the
renderer. A custom host should install `renderer.ValidateTransitionShader` there.
Configuration compiles source before changing a live effect; compiler errors leave
the previous configuration intact. Programs are cached by source, bounded to 32
per shared renderer, and disposed with it. Parameters can change without compiling.

```go
shader := &fluidui.TransitionShader{
    Name: "Soft wave",
    Source: `func Transition(uv vec2, progress float, params vec4, color vec4) vec4 {
        edge := uv.x + sin(uv.y*12.0)*params.x
        return color * (1.0-smoothstep(progress-0.08, progress+0.08, edge))
    }`,
    Parameters: [4]float32{.06},
}
err := app.ConfigureComponentTransition("details", fluidui.ComponentTransitionSpec{
    Effect: fluidui.TransitionCustom,
    Timing: fluidui.Transition{Duration: .4},
    Shader: shader,
})
```

Source uses Ebitengine's Kage language and defines the shown `Transition`
function. UV is normalized to the component capture, progress is in [0,1], and
color input/output are premultiplied. Return valid premultiplied color. The host
supplies four numeric parameters. Effects settle to the unmodified component at
progress 1 and hide at 0. Shaders affect pixels; semantic hit geometry follows
layout and transforms, rather than arbitrary shader displacement. The source
limit is 64 KiB. Custom shader compilation is unavailable on non-GPU renderers.

## Attach the editor to your layout

The editor is now public: `github.com/wailsapp/wails/v3/internal/fluidui/transitioneditor`.
It discovers ordinary retained widgets from any application, excludes its own
controls, and requires no studio-specific IDs or replay callbacks.

```go
editor := transitioneditor.New("motion-inspector", transitioneditor.Options{})
if err := editor.Attach(app, "your-layout-root"); err != nil { return err }
// Mount editor.Element() inside a scroll area in your inspector layout.
```

Appearance and layout have independent settings. Appearance exposes effect,
amounts, timing, Show/Hide, Replay, shader source and parameters, and Go export.
Layout exposes timing plus Capture A/B and To A/B for user-defined states.
`MorphStates` returns independent copies; `MorphJSON` and Copy states export both
endpoints and timing for application-owned storage.
Call `Refresh` after structural or external configuration changes; `Detach`
releases the binding while leaving applied settings in the application. See the
[public editor guide](../transitioneditor/README.md) for lifecycle and examples.

The Borealis transition study includes an editable component card, shape morph
and custom shader demonstration. Its native tests exercise every effect,
interruption, the animations gate, shader compilation errors and retained-frame
correctness in light and dark modes. Pixel-intensive effects run in GPU shaders;
CPU-side widget ownership and validation remain ordinary Go.

## Controls that combine

Run `go run ./cmd/fluidui-demo --study=morphs` (add `--dark` for dark mode). The
example also appears in the transition studio and Dynamic controls gallery.
The morph study includes the live element editor: choose **Pick element**,
click a control, and choose **Properties** for size, spacing, colours and radius,
or **Transitions** for motion. **Parent** selects its containing group. Escape
cancels picking without changing selection. Property edits preserve input values;
Reset properties restores the selected element's starting style. Save A, edit the
second state, then Save B. Preview alternates between them; To A / To B choose a
direction, and Morph · ms controls the duration. Both captures include local
colour/radius palettes as well as geometry and surfaces. Copy states exports the
pair as JSON; captures stay in the editor session until exported.
Select Sky and Portrait: their rows converge into membership chips inside a
new selection group. The group has a working opacity slider and lock switch.
Deselecting a chip releases that layer; fewer than two members restores
individual editors. Split into controls clears the whole group. Selection
itself preserves mixed values; moving the shared slider explicitly replaces
the selected values. Locked members disable the shared slider until unlocked.

This is a composition of retained native widgets, implemented in
`internal/fluiduidemo/control_morph.go`. Each row's checkbox and label become
the group member chip. Individual sliders remain retained while an inert
subtree removes them from interaction and accessibility; the group exposes
its own native slider and switch over the same underlying values. Focus moves
only when its presentation stops being interactive. No callbacks or controls
are recreated during the transition.

`CaptureComponentMorph` / `MorphComponent` coordinate the row-to-chip geometry
and surfaces. Named motion variants fade outgoing editors before the rows
converge, then reveal incoming shared editors with a one-shot delay. Both use
the engine clock, support interruption, and settle under the Animations gate.
The composition keeps stable IDs and kinds; it demonstrates a change in
control structure and responsibility without changing a widget's type in place.

Native tests click displayed controls, edit values, lock/unlock, release members,
reverse a merge, toggle animations and resize. Intermediate retained frames
are checked against full rendering in both themes at 1× and 2× density.
