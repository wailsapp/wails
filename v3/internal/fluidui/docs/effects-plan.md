# Component effects implementation

Scope: implement the eight effects proposed in the CSS investigation using shared
Go interaction/layout and GPU rendering, without a new C bridge.

The delivery checklist is complete. The final evidence is in
[effects-verification.md](effects-verification.md); earlier checkpoint notes below
record the work as it progressed and are superseded by the final audit.

## Delivery checklist

- [x] Typed surface styles: linear/radial gradients, gradient borders, layered
  outer/inset shadows and elevation presets.
- [x] Shared interruptible state transitions for controls, including hover,
  focus, checked and pressed states.
- [x] Widget transforms and popup presence: enter/exit, reversal, placement-aware
  origin, consistent clipping and hit testing, inactive closing content.
- [x] Animated tab/segmented selection indicators and disclosure chevrons.
- [x] Scroll-edge alpha fades that reflect available overflow.
- [x] Loading shimmer and content crossfade.
- [x] Accordion expansion and layout transitions with moving siblings.
- [x] Shared reduced-motion policy, adapter scheduling that becomes idle after
  settling, bounded reusable GPU composition targets.
- [x] Main gallery coverage and public API documentation.
- [x] Deterministic interaction tests, native GPU pixel tests, CSS reference
  comparison, GPU measurements and cross-platform build checks.

Keep existing zero-value behavior compatible. New optional backend capabilities
must not break implementations of `uihost.Backend`. No CPU frame readback or per-frame
bitmap uploads in production effects. Readback is permitted in visual tests.

Implementation order: surface primitives; composition and transforms; transition
clock/state; component integration and presence/layout; gallery and verification.
Do not mark the goal complete until every item above has concrete evidence.

## First implementation checkpoint

- Added surface shaders and bounded GPU composition with opacity, transforms and
  masks. Existing glass captures account for bounded composition origins.
- Added opt-in shared control transitions and a main-gallery effects card.
- All ordinary Go tests passed after gallery integration. Native Metal pixel
  checks cover gradients/hard stops/radial fills, borders, inset shadows, nested
  opacity, translated masks, clipping and existing glass behavior. Full native
  adapter suite passed before the gallery addition.
- Inspected the rendered gallery PNG: surfaces, indicator, shimmer, loading and
  reduced-motion controls fit their card. A warmed frame reported 326 backend
  submissions, 2044 primitives and zero texture uploads; these are submission
  counts, not GPU timings or a performance claim.
- Remaining: popup/menu presence and reversal, widget transform input mapping,
  press feedback, accordion/layout animation, reduced-motion scrolling/OS
  integration, CSS comparison, final profiling/build/quality checks. Do not
  treat low-level transform support as completed widget integration.
- Ripwire reports two existing/new-function clone matches (scale defaulting vs
  flex gap defaulting, transition validation vs carousel validation). These are
  unrelated domain checks with similar syntax; no blanket acknowledgement made.

- Final checkpoint checks: full ordinary tests and vet passed; Metal and OpenGL
  surface/composition/gallery pixel checks passed. Loading uses the existing
  inherited enabled-state traversal so its invisible children cannot receive
  input. Multi-select toggle groups retain independent checked backgrounds.

## Presence and layout checkpoint

- Added interruptible popup and menu enter/exit transitions. Closing content
  keeps painting without accepting input, and reopening reverses continuously.
- Added separate target/displayed layout bounds, animated expansion clips and
  accordion flow spacing. Hit testing follows displayed bounds; viewport changes
  snap layout to preserve popup anchoring.
- Full ordinary tests, vet and the native Metal adapter suite pass, including
  interaction tests for exit/reversal, moving hit bounds, collapse and resizing.
- Ripwire's flexItems contract check is unchanged. Its quality report retains
  the two syntactic clone matches above and flags the additional accordion flow
  condition in flexItems (complexity 13 to 16). This is an intentional layout
  branch; no unrelated refactor or blanket acknowledgement was added.
- Remaining: general widget transform input mapping, press feedback,
  reduced-motion scrolling/OS integration, idle adapter scheduling, broader
  gallery examples, CSS comparison and final profiling/build verification.

## Reduced motion and idle rendering checkpoint

- Reduced motion now covers scroll easing/rebound, spinners and OTP caret blink.
  Direct dragging and refresh holds remain usable. Existing in-flight motion
  snaps on the next update, with tests for wheel, programmatic scrolling,
  rebound and pull-to-refresh completion.
- Added a one-shot system preference reader for macOS, Windows, browsers and
  Linux's settings portal, without cgo or a new dependency. Linux reports an
  unavailable setting/tool/portal as an error. Live OS subscriptions are not
  installed; applications can still explicitly change UI.ReducedMotion.
- Game.PaintOnDemand retains settled frames; Tick and Invalidate cover external
  state. Delayed hover cards wake it; offscreen spinners/shimmer stay idle.
  The main gallery uses this policy and keeps simulated refresh work ticking.
- Completed press feedback, slider focus/hover interpolation and input-group
  focus transitions. Opening collapsibles now clip hit testing as well as paint.
- Native Metal idle test verifies zero scene submissions and uploads over 120
  settled updates, then verifies explicit invalidation resubmits the gallery.
- Apple M4 Max, 20-iteration warmed Metal benchmark: continuous gallery updates
  took 2.100 ms CPU submission/update, 332 submissions, 4,577,035 B and 8,338
  allocations; on-demand updates took 0.062 ms, zero submissions and zero
  allocations. Both had zero warmed texture uploads. These are CPU-side
  measurements, not GPU execution times or display latency.
- Added an auto-sizing accordion to the effects card and a moving sibling to
  the collapsible example. Existing gallery sheets, dialogs, menus and hover
  cards use the shared presence theme. Native gallery output was inspected;
  the effects controls fit, and tests verify card growth and sibling movement.
- Verification: full Go tests, vet, native Metal suite, Windows/Linux/WebAssembly
  builds and a bounded native gallery launch pass. The Mac preference query and
  static reduced-motion spinner pixels also have native checks. Ripwire has no
  gating regressions; the new clock dispatcher remains a small explicit loop
  over spinner, shimmer and caret conditions, with matching tests.
- Remaining: general widget transform/input mapping, CSS reference comparisons,
  final performance and visual
  verification. The overall goal remains incomplete.


## Widget transform checkpoint

- Added optional widget transforms with interruptible timing, nested inverse
  input mapping, transformed screen bounds, scroll deltas and portal anchors.
  Layout dimensions stay unchanged. Modal scrims stay fixed to the viewport.
- GPU rounded clips accept affine transforms for root drag decorations. Capture
  bounds include transformed child shadow support, with pooled GPU targets.
- Regression tests cover nested rotated button clicks, transformed sliders and
  scroll clips, calendar selection, textarea resizing with a stable capture
  basis, splitter-owned panel clips, reversal and reduced motion. Native Metal
  pixel tests cover nested opacity/clipping, affine clips and modal scrims.
- Ripwire contract checks cover Bounds, resize, StepHoverCards and Clip.
  Its quality check flags the one-line Clip/Outside wrappers as clones of each
  other and the unrelated Wheel wrapper. These are intentional typed adapters
  to different shared implementations; no metric-driven refactor or blanket
  acknowledgement was added. Go test functions reported as dead code are
  executed by the test runner.
- Verification for this checkpoint: full Go tests, native Metal adapter tests,
  vet, and Windows/Linux/WebAssembly builds pass with CGO_ENABLED=0 for the
  native and build checks.
- This remains a checkpoint: transform gallery coverage, CSS comparisons and
  final GPU timing/visual verification are still pending. It does not complete
  the overall effects goal.


## Final audit

- Added the main gallery's tilted panel with an interactive button and slider;
  verified both input mapping and its native rendered appearance.
- Popup zoom now matches the pinned Australis reference's 95% entry/exit scale,
  around the collision-resolved anchor edge. Tests cover all four sides,
  explicit transforms, reversal, reduced motion and inactive closing content.
- Added independent Chromium CSS capture and native comparison: 18 cases ×
  two themes × three densities, passing on Metal and OpenGL. The comparison
  exposed and fixed small rounded shadow integration, inset padding geometry
  and spread corner correction. Limits and unadjusted errors are documented.
- Captured actual completed Metal command-buffer timestamps for animated and
  settled main-gallery workloads, alongside CPU callback samples and backend
  counts. The settled gallery makes zero new scene submissions after warmup.
  The timing probe is a reproducible Go build overlay, absent from production.
- All ordinary tests, native Metal tests, OpenGL effects comparisons, vet and
  no-cgo Windows/Linux/WebAssembly builds pass. Ripwire quality has zero gating
  regressions. Its new-test complexity findings are explicit fixture/IO checks;
  contract checks preserve existing renderer signatures.
- Every delivery item above is mapped to implementation, tests or measured
  evidence in the verification report. Full browser bit identity, continuous OS
  preference subscriptions and native runtime tests on other operating systems
  are not claimed; the supported behavior and validation scope are documented.
