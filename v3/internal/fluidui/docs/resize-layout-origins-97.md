# Resize layout origins (#97)

The original border-drag profile attributes more sampled CPU to accessibility
publication (21.95%) than layout (11.76%). Fixed-loop profiles and layout-origin
counts support the investigation but do not establish the user-cadence bottleneck.
No further optimization is adopted; #97 remains open.

## Original border-drag profile

One run uses engine `c547536473`, accepted no-overlay hosted binary `c90d1f09…`
and original `isolated-ready.sh` with its existing `BORDER_CPU_PROFILE` switch. The driver retains readiness,
2.5-second warmup, 0.2-second press delay and 480 border moves over eight seconds.
The profiler encloses the **whole eighteen-second external observation**, including
warmup, drag and tail; this is not a drag-only profile or release timing comparison.
The original driver/assertions pass, and source/dependency/driver hashes match.

| Original-border sampled symbol | Flat seconds | Cumulative seconds | Share of total, cumulative |
| --- | ---: | ---: | ---: |
| `accessibleGame.publishAccessibility` | 0 | 1.53 | 21.95% |
| `UI.AccessibilityTree` | 0 | 1.17 | 16.79% |
| `UI.Layout` | 0 | 0.82 | 11.76% |
| `UI.parentOf` | 0.34 | 0.56 | 8.03% |
| `UI.StepEffects` | 0 | 0.33 | 4.73% |
| `Game.updatePointer` | 0 | 0.17 | 2.44% |

Total sampled CPU is 6.97 seconds. Accessibility publication includes tree
construction and about 0.35 seconds in AT-SPI publication; its cumulative values
must not be added together. `StepEffects` includes both Update and DrawPrepared.
`cgocall` has 1.55 seconds flat/4.78 cumulative, again not native-only CPU.
Accessibility publication is the larger owned execution target in this actual
border workload. The fixed-loop 29.50% layout share and 87/86 diagnostic counts
must not be treated as the border-drag distribution. No accessibility callback,
publication or pointer event is suppressed, and no additional optimization follows
from this profile.

Within publication, `accessibilityNode` accounts for 0.96 seconds cumulative:
editing state 0.38, action queries 0.23 and bounds/clipping 0.17/0.16 seconds.
Repeated ancestry/geometry is a measured source surface, not permission to cache
across public `PresentationBounds`, text/child/custom providers or predicates.
Detached snapshots and publication order remain intact.

## Current resize CPU profile

Three invocations of the unchanged forty-resize/120-scroll/20-posted/three-deadline
workload use engine `c547536473` and the correct hosted `wailsui/cmd/nativeperf`.
The no-overlay binary matches accepted measurement-scope candidate `c90d1f09…`.
All 1,588 dependency input hashes remain unchanged. The existing `-cpu` option
starts immediately before resize measurement/action and stops afterwards, excluding
the idle, scroll, posted-update and deadline phases. All workload assertions pass.

Linux NVIDIA/OpenGL in the original private KWin/Xwayland host yields 1.48, 1.56
and 1.57 seconds of sampled process CPU: 4.61 seconds combined. These short
statistical profiles select targets; they are not release latency comparisons.

`UI.Layout` accounts for 0.01 seconds flat/1.36 cumulative (29.50%),
`flexItems` 0.09/0.85 (18.44%), and `parentOf` 0.23/0.33 (7.16%).
`Renderer.MeasureWidget` accounts for 0.21 seconds cumulative and backend
`Flush` 0.07 seconds. These are the fixed-loop profile, not border-drag shares.

Cumulative values overlap, especially across recursive layout and Go callbacks
inside C. `runtime.cgocall` has 0.52 seconds flat and 3.02 cumulative; the latter
is not native-only CPU. Go profiling does not fully attribute native C stacks,
measure GPU completion, or establish physical presentation latency.

## Separate scope and origin observations

A cache-only scope counter observes **87 layout-owned measurement maps** during
its resize phase. Their high-water lengths range from 1,209 to 1,265 entries;
1,752 standalone query scopes comprise 1,665 singleton and 87 seven-entry maps.
The phase records 110,369 writes and 76,852 hits. No nested scope, clear or NaN
key is observed, so their general semantics are not established by this gallery.
The current CPU profile attributes only 0.05 seconds, about 1.08%, to the
`measuredFlex` → `runtime.mapassign` edge. Its 0.71-second cumulative cost mostly
contains recursive `intrinsicFlex`; it is not map overhead. The earlier 18.17 MB
allocation site does not establish a CPU benefit from map reuse.

Two further origin-observer runs each record **86 root `UI.Layout` calls** for
forty native resize requests. These are separate runs from the 87-map counter;
the counts must not be combined. Every resize-phase layout belongs to one
1,123-widget gallery UI, rooted at `app:flex`, `settings:dialog` and
`quake-console:flex`.

| Layout trigger in each origin run | Calls | Observed path |
| --- | ---: | --- |
| Native size change | 40 | `Game.layout` → `flushResize` → `prepareLayout` |
| Pointer-coordinate change | 33 | `Update.noteInput` → `Invalidate`, then `renderFrame.prepareLayout` |
| Widget effects | 13 | `UI.Update` → `StepEffects` → `stepWidgetEffects`, then `Update.prepareLayout` |

All actual prepare calls finish ready, with no revision change during layout.
No `Game.Paint` hook is installed. The effects report changes on
`gallery:scroll-area`; no custom `OnStep`, component-step or layout-effect
branch returns true in the resize-phase observer. This does not prove that
arbitrary callbacks never mutate state while returning false.

In the second origin run, all 33 pointer cases have `changed=false`, no button
or drag, and changed coordinates inside the content. Each new logical point
exactly matches the buffered GTK content-relative pointer event at scale 1.
For example, `(550,366)` becomes `(550,268)`, then `(550,240)`. The unchanged
workload injects no pointer movement. Screen cursor and native window origins
were not captured: compositor warping versus moving window/content origins
remains unattributed. These are observed GTK coordinate changes, not proof of
physical user motion or a downstream logical-transform bug.

## Why the layouts cannot simply be skipped

Pointer callbacks can change geometry. Paint purity and synchronous GPU scope
promises do not establish clock-independent measurement or unobservable layout
callbacks. The gallery root also attaches one explicit public
`WithBeforeLayout(d.prepareGalleryLayout)` callback; that alone requires a
conservative whole-UI fallback. Private component hooks can wrap custom layout/lifecycle callbacks; replaceable
measurers and skin metrics add further boundaries. The total live hook count
was not measured in the static-only review.

Any future layout-reuse contract must cover those callbacks and external
invalidation obligations, with unknown implementations retaining existing
behaviour. No such contract, callback suppression, map reuse or public API is
introduced here. Diagnostic overlays allocate and log stacks, so their timings
are not release performance results.

## Rejected snapshot availability cache

A cache-only prototype reused two availability results during each accessibility
capture. Callback suspension and epochs prevented reuse across presentation,
text, child, formatter, tab-stop and custom-provider calls. Nested captures owned
separate scopes. Detached output and publication order remained unchanged.

All 137 frozen cases matched, including 346 captures, 2,450 callback entries and
33 matching panic results. Removing the callback fences changed 89 cases and
failed the existing projected-modal freshness regression. Root and race suites
each passed 1,454 tests with sixteen existing skips. Thirty-two Linux llvmpipe
frames were byte-exact; that pixel fixture does not itself capture semantics.

The original full-gallery border/fixed workloads then ran once in A–B–B–A order,
without profiling, readback or diagnostic counters. All eight invocations passed;
641 border requests matched acknowledgements and new-size swaps.

| Run | Resize CPU ms | Resize allocation MiB | Resize p95 ms | New-size Hz |
| --- | ---: | ---: | ---: | ---: |
| A1 | 1509.899 | 232.334 | 44.435 | 20.126 |
| B1 | 1572.190 | 232.159 | 49.595 | 20.039 |
| B2 | 1570.493 | 232.862 | 42.644 | 19.964 |
| A2 | 1485.016 | 232.976 | 46.667 | 19.971 |

Mean fixed-resize CPU rose 4.93%; both candidates exceeded both controls.
Allocations changed only −0.06%. Border CPU rose 0.50%, while cadence changed
20.048→20.001 Hz (−0.24%). Mean per-run resize p50/p95 rose 0.31%/1.25%; these
are not pooled percentiles. Border host busy means were 5.136%/5.197%.
The compiler identifies added wrapper calls and a heap context, but their runtime
contribution is unproved. The full-workload result rejects adoption. The runtime
prototype remains in cache; no Mac/Windows acceptance or refinement followed.
The [rejection manifest](../artifacts/resize-availability-scope-97/manifest.json)
retains the source, correctness, negative-control and full per-run evidence.

The subsequent [frame-pacing measurement](resize-frame-pacing-97.md) separates
CPU work from elapsed time across actual request, swap and acknowledgement pairs.

The [bounded manifest](../artifacts/resize-layout-origins-97/manifest.json)
identifies source, binaries, profiles, scope counts, per-resize caller timelines,
static review and cleanup receipts. Raw profiles, overlays and bulky logs remain
in cache. All original phase assertions and owned-process cleanup pass.
