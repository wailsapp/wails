# GPU component effects

The shared GPU backend supports procedural surface decoration and bounded group
composition. These capabilities use Go and Ebitengine shaders on every GPU
platform, with no new native bridge or production pixel readback.

Implementation and verification evidence are tracked in
[the implementation checklist](effects-plan.md) and [verification report](effects-verification.md).

## Component motion

For declarative entrance/gesture/exit states, keyframes, springs, per-glyph text
motion and screen wipes, see [Animations](animations.md). The transition API below remains
the low-level control-state seam.

```go
ui := australis.NewUI()
fluidui.Motion = australis.DefaultMotion()
fluidui.ReducedMotion = false // Set from the application's accessibility preference.

button := &australis.Widget{
    ID: "save", Kind: australis.ButtonKind, Text: "Save",
    Bounds: australis.Rect{X: 20, Y: 20, W: 120, H: 36},
    Transition: &australis.Transition{Duration: .12, Easing: australis.EaseOut},
}
```

Nil `UI.Motion` and nil `Widget.Transition` keep existing instant behavior.
The default theme uses 140 ms for controls. Hover/focus colors, checkbox checks,
switch thumb movement, radio marks, press feedback and disclosure arrows interpolate. Tabs and
toggle groups sharing a parent and nonempty `Group` have a moving selection
indicator. Timings can be interrupted and reverse from the current value.

Popup widgets fade, translate and zoom from 95% on entry; exit reverses these
effects. The zoom origin follows the anchor-facing edge after placement. Dialogs
zoom around their center, sheets translate without zoom, and menus fade. Closing content
remains paintable until its exit finishes but immediately stops accepting input.
`Widget.Presence` overrides the theme's 180 ms presence transition.

`Widget.LayoutTransition` overrides the theme's 200 ms layout transition.
Layout retains target bounds separately from displayed bounds, and hit testing
uses the displayed position. Collapsible sections animate their clipping;
accordions reserve their existing content height and move flex siblings as they
expand. Viewport changes snap layout so anchored popups stay correctly placed.

`UI.ReducedMotion` snaps component transitions, automatic scroll easing and
rebound, disables shimmer, and freezes spinner rotation and OTP caret blinking.
Direct finger dragging and pull-to-refresh remain available. Changing the
preference during an animation completes it on the next update.

At startup, before `gpu.RunGame`, applications can seed that preference:

```go
if reduced, err := stage.SystemReducedMotion(); err == nil {
    fluidui.ReducedMotion = reduced
}
```

This reads [NSWorkspace on macOS](https://developer.apple.com/documentation/appkit/nsworkspace/accessibilitydisplayshouldreducemotion),
[client-area animation settings on Windows](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-systemparametersinfow),
the browser's `prefers-reduced-motion` media query, or the
[Linux settings portal](https://flatpak.github.io/xdg-desktop-portal/docs/doc-org.freedesktop.portal.Settings.html).
Linux requires `gdbus` and a portal implementing `reduced-motion`; the query has
a 500 ms timeout. An unavailable preference returns an error. This is a one-shot
read, not an OS change subscription; applications retain control of the explicit
preference. The main gallery initializes from it and provides a manual override.

Custom hosts advance `UI.AnimationTime` in seconds, call `UI.StepEffects()` after
input, and repaint when it returns true. The Ebitengine adapter calls it
automatically. The method reports the final settling frame and then returns
false for stable effects. It does not control unrelated application animation.

## Repainting only when needed

Set `stage.Stage.PaintOnDemand = true` to retain settled GPU frames. Built-in
effects, visible spinners/shimmer, caret changes, delayed hover cards/tooltips,
input and resize invalidate automatically. Offscreen or fully clipped continuous
decorations do not keep the scene repainting. The default remains continuous
painting for existing applications with custom clock-driven painters.

Use `Game.Tick` to receive application data or advance custom animation once per
update; return true when the picture changes. `Game.Invalidate()` also requests a
frame. Call it and mutate UI state on the update goroutine. An asynchronous worker
can send data through a channel that `Tick` drains. `PaintOnDemand` takes priority
over `PaintOnUpdate`; presentation still displays the retained GPU target.

## Surfaces

```go
style := australis.SurfaceStyle{
    Radius: 12,
    Fill: australis.Paint{Gradient: &australis.Gradient{
        X1: 1, Y1: 1,
        Stops: []australis.ColorStop{
            {Offset: 0, Color: color.NRGBA{R: 250, G: 250, B: 250, A: 255}},
            {Offset: 1, Color: color.NRGBA{R: 225, G: 230, B: 240, A: 255}},
        },
    }},
    BorderWidth: 1,
    Border: australis.Paint{Color: color.NRGBA{R: 180, G: 185, B: 195, A: 255}},
    Shadows: australis.Elevation(2),
}
err := renderer.DrawSurface(bounds, style)
```

`Widget.Surface` decorates flex/collapsible/scroll containers and custom widgets.
Children remain separate and crisp; surfaces do not implicitly clip children.
`Glass` remains the dedicated backdrop material.

Gradients support two to eight ordered stops, including equal positions for hard
edges. Coordinates are normalized to the box. A radial gradient uses `(X0,Y0)`
as its center and positive `(X1,Y1)` as its horizontal/vertical radii. Colors
interpolate in premultiplied sRGB. Fills and borders accept independent paints.

`BoxShadow` has X/Y offset, blur, spread, color and `Inset`, in logical pixels.
Up to eight shadows can be layered, first listed on top. Outer shadows exclude
the box interior; inset shadows appear above the fill and below the border.
The shader integrates a Gaussian over the rounded shadow shape, using an
analytic rectangular middle and numerical corner integration. Inset shadows use
the padding edge, and spread adjusts corner radii using the
[CSS box-shadow geometry](https://www.w3.org/TR/css-backgrounds-3/#shadow-shape).
The [browser comparison](effects-verification.md) covers both themes and three
pixel densities; this is a measured approximation, not bit-identical browser
rasterization.

## Composition and content

`Renderer.WithComposition(bounds, options, draw)` captures a group in a reusable,
bounded GPU target and applies opacity, translation, scale, rotation and edge
fades in one compositing pass. Include all shadows and overflowing content in
capture bounds. `Composition.FadeBounds` can supply a separate mask rectangle.
Nested groups apply opacity once, preserving overlapping child alpha. The
`Transform` type provides `Point` and `InversePoint`. Zero scale means identity,
rotation is in radians, and composition origins are normalized relative to
capture bounds.

Clip scope determines edge compositing. A clip established outside a composition
masks the completed group once; a clip inside the capture masks each child.
For two overlapping opaque children at fractional clip coverage `k` and group
opacity `a`, the resulting alpha is `a*k` for the outer clip and
`a*(2*k-k*k)` for the inner clip, before render-target quantization. These scopes
agree at coverage zero or one, and can produce different antialiased edge colours.
`TestGroupOpacityKeepsClipCoverage` checks each scope against independent GPU
source-over operations and retains exact whole-frame equality at binary coverage.

`Widget.Transform` applies the same GPU composition to a widget and its children,
with origins relative to the widget's border box. It does not change flex layout.
For example:

```go
panel.Transform = &australis.Transform{
    ScaleX: 1.05, ScaleY: 1.05, Rotation: .05,
    OriginX: .5, OriginY: .5,
}
panel.TransformTransition = &australis.Transition{
    Duration: .2, Easing: australis.EaseOut,
}
```

Changes animate with `UI.Motion.Layout` or `Widget.TransformTransition`, reverse
from the current value, and snap with reduced motion. Removing the transform
animates back to identity. Pointer coordinates and scroll deltas map through
nested transforms; `UI.Bounds` returns the displayed axis-aligned screen bounds.
Popups escape ancestor transforms and generated popup placement follows the
transformed anchor. Modal backdrops remain fixed to the viewport.

The optional `TransformedClipBackend` supplies affine rounded clipping for
screen-space decorations such as drag highlights. The shared GPU backend
implements it; legacy backends approximate these clips with screen bounds.

`ScrollAreaOptions.FadeWidth` enables alpha fades only at edges with more content.
It does not fade the scrollbar. `Widget.Loading` supplies a skeleton while
`Active`, then fades the skeleton over loaded content. A loading skeleton shimmers
while visible unless reduced motion is enabled. `Renderer.Shimmer` also supports
immediate-mode drawing with a phase measured in cycles.

Optional `SurfaceBackend` and `CompositionBackend` interfaces preserve the
existing `uihost.Backend` contract. Legacy CPU/reference backends fall back to the
first gradient stop, outer shadows, and opacity; transforms, edge masks and inset
shadows require the shared GPU backend.

Run `CGO_ENABLED=0 go run ./cmd/gallery` and scroll to **Surfaces and motion**.
Use **Tilt the panel**, then try its button and slider while it moves.
Expand the accordion to see the card resize. **Collapsible details** includes a
sibling button that follows expansion; **Search and modal panels** demonstrates
sheet and dialog presence, and the composed controls include a delayed hover card.
