# Native performance measurements

Current resize work is documented in [current layout origins](resize-layout-origins-97.md), [measurement-scope reuse](resize-measurement-scope-97.md), [resolved flex-style reuse](resize-style-97.md), [CPU and allocation reductions](resize-cpu-97.md), [mixed glyph/shape batching](resize-batching-97.md), [clipped polygon preparation](resize-polygon-97.md), [inline parent-cache allocation](resize-parent-cache-97.md), [guarded parent walks](resize-parent-walks-97.md), the [allocation investigation](resize-allocation-97.md), and [native hardware measurements](resize-native-hardware-97.md). The reports distinguish full-gallery observations, isolated preparation costs and native rendering acceptance. The resize target remains open. Earlier measurements below retain their original workload and timing boundaries.

The `wailsui/cmd/nativeperf` probe opens the same FluidUI workspace in a real Wails-owned native window on Linux, Windows and macOS. It measures two seconds idle, 120 acknowledged window resizes, then two seconds post-resize idle. Each resize requests `960+(i*17)%340` by `640+(i*11)%220` logical pixels and waits for `View.Host(uihost.Key{}).FrameObserver` to acknowledge a repaint at the intended native and content dimensions. The acknowledgement follows CPU frame submission; it is not GPU completion or compositor presentation. Process CPU comes from the OS; allocation totals come from Go runtime counters.

The version 1 resize latency below means **native size request to application layout callback**, excluding time waiting to enter the UI thread. Version 2 starts timing before UI dispatch and includes queue wait, ending at the application layout callback. Version 3 keeps that start boundary but ends after the resized frame is repainted and submitted; it also records resize Draw submission times and repaint counts. **Resize latencies from versions 1, 2 and 3 are not interchangeable.** Moving a layout callback earlier must not masquerade as faster rendering. None measures input-to-photon latency or GPU execution time. These are single before/after samples on each host, not a comparison of hardware performance. macOS was locked during the baseline and unlocked during the later run; its allocation reduction is directly observable, while interactive timing is not controlled for that condition.


Version 4 keeps the version 3 timing boundary and also requires the intended native window size and corresponding content size before accepting a repaint. Earlier versions checked repaint dimensions against the received layout, without binding that layout to the requested geometry. The probe preserves measured window chrome; Windows also normalizes the outer DIP conversion and rounds client pixels using the window DPI. Its resize workload keeps the display and window style fixed, so it does not validate cross-monitor DPI changes.

Version 4 receipt validation passed twelve gallery resizes plus posted/deadline wakes on Linux (RTX 4070 SUPER/OpenGL), Windows (AMD Radeon/D3D11), and macOS (Apple M2 Pro/Metal), with retained/full verification enabled. Unit tests reject old and intermediate layouts, cached repaints, and native geometry changing before submission. These are correctness runs, not new performance comparisons; the historical resize timeout remains open. Reports and logs are in `../../outputs/resize-receipt/`.

## 2026-11-01 resource retention change

Previously, every resize recreated the renderer, reparsed fonts and compiled shaders. Same-density resizes now retain the renderer and resize its target. A density change still creates the correctly scaled renderer. Native accessibility/browser wrappers also preserve the direct physical-pixel presentation interface.

Fractional-density presentation clips the retained texture to the committed logical viewport before applying the final transform. For example, a 321-point viewport at 1.25× needs a 402-pixel allocation, but only 401.25 source pixels belong to the viewport. A floating-point textured quad preserves the valid partial pixel and excludes allocation padding under scaling, rotation, shear and reflection. Integral allocations and the legacy scale-inferred path retain `DrawImage`; the fractional path uses the requested geometry rather than `DrawImage`'s internal subpixel corner snapping. The existing filter-selection policy is unchanged.

The unchanged fractional-crop regression fails on the old implementation and passes on Linux llvmpipe, Windows software D3D11 and macOS hardware Metal. Each platform also passes 60 exact-pixel cases covering transformed coverage, nonzero source origins and nearest/linear sampling, plus existing Retina and density-replacement checks. Arbitrary-affine coverage uses constant-color padded textures; patterned sampling uses rational affine ratios away from raster ties. Derivative-based pixelated filtering is covered for geometry and filter selection, without claiming byte-identical sampling between differently sized triangles. [Evidence and source hashes](../artifacts/fractional-presentation/manifest.json) preserve the baseline failure and the early sampling-reference limitation. This is a rendering-correctness correction, with no performance claim.


| Host / actual renderer | Resize allocations before → after | Process CPU before → after | Layout acknowledgement p95 before → after |
| --- | ---: | ---: | ---: |
| Linux / RTX 4070 SUPER OpenGL | 5308.7 → 212.2 MiB | 12215.8 → 2632.5 ms | 84.3 → 26.0 ms |
| Windows / AMD Radeon D3D11 | 5291.6 → 198.6 MiB | 15890.6 → 1468.8 ms | 42.7 → 26.1 ms |
| macOS / Apple M2 Pro Metal | 5610.4 → 348.7 MiB | 6606.4 → 1301.8 ms | 32.6 → 10.8 ms |

The resource-retention checkpoint still updated continuously during idle. Retaining GPU content alone does not imply the host event loop sleeps; the later scheduling change is measured separately below.

## Running the probe

From `fluidui/wailsui`, build `go build -o nativeperf ./cmd/nativeperf`, then run `./nativeperf -output result.json`. Use `-cpu resize.cpu` for a resize profile or `-profile-idle -cpu idle.cpu` for post-resize idle. Add `-allocs resize.allocs` to write a cumulative allocation profile immediately after resizing; it includes startup and warmup, and profile collection occurs outside measured phases. Set `FLUIDUI_VERIFY_PARTIAL=1` in a separate correctness run to compare retained frames against full frames; do not include this doubled rendering work in timing results.

On Windows, launch from the signed-in interactive desktop (an interactive scheduled task is suitable). An SSH service desktop cannot provide representative GUI input or presentation. Native platform logs identify the selected graphics device; software rendering must be reported explicitly.

## Demand scheduling and interaction workload

`-demand` lets the native host sleep when the UI has no pending work. An application that supplies `View.Update` must declare its deadline through `View.NextUpdate` to enable this; an unknown polling callback remains continuous. `View.Invalidate` wakes queued work. Native input, toolkit animations, accessibility actions and system-preference polling also wake the host. See [native scheduling](native-scheduling.md).

`-workloads` adds a 10,000-row virtual list and the original structural-morph sample to the existing workspace. Each operation is posted to `View.Update`, changes the real retained UI, and waits for `View.Host(uihost.Key{}).FrameObserver` to acknowledge a submitted frame. The workload executes:

- 120 precise scroll deltas, reversing every 15 events; every event must change the scroll offset.
- 120 Unicode insert/undo/redo operations; the final draft must match exactly.
- 60 dock, float, dock back, hide, reopen and select operations; the editor pointer and text must survive.
- 60 alternating combine/split operations with a 320 ms morph, submitted again after each frame; the title editor and undo history must survive.

These are toolkit input and docking operations in real native windows. They are not simulated physical keyboard latency or OS window-drag timing. The float step uses the workspace's in-window floating container. Separate native host tests cover cross-window drag/drop and input delivery after sleep.

Interaction `P50MS`/`P95MS` measure **enqueue to CPU draw submission**. `DrawP50MS`/`DrawP95MS` isolate CPU rendering submission, including retained-frame preparation. They exclude GPU completion and compositor presentation. `Repaints` records how many acknowledged frames actually repainted. The profiler, process CPU and allocation counters include the whole phase; render correctness is checked in a separate run with `FLUIDUI_VERIFY_PARTIAL=1`.

```sh
# Same scenario and resize count for each mode, serially on each host.
./nativeperf -workloads -resizes 40 -output continuous.json
./nativeperf -demand -workloads -resizes 40 -output demand.json

# Correctness, not a timing sample.
FLUIDUI_VERIFY_PARTIAL=1 ./nativeperf -demand -workloads -resizes 40 -output verified.json

# Full gallery instead of the workspace; with -workloads this exercises gallery scrolling.
./nativeperf -gallery -demand -resizes 120 -output gallery.json -cpu gallery.cpu
```

The initial idle phase follows 750 ms warmup and lasts two seconds. `post_resize_idle` also lasts two seconds, but can include remaining resize/animation work; it does not claim the UI was already settled. Version 1 reports called that phase `settled_idle`. The demand run additionally checks twenty posted updates and three 200 ms application deadlines before the interaction phases.

### Recorded paired run: 2026-11-01

Each host ran the same 40-resize workload once in continuous mode and once in demand mode, using frozen binaries. These are observations from a shared development environment, not a controlled laboratory comparison or a ranking of different hardware. The two modes use the same display settings within a host; the hosts themselves have different GPUs and display densities. These reports predate version 2; the interaction and idle measurements have the definitions above, while their resize percentiles use the earlier dispatch boundary.

| Host | Initial idle updates, continuous → demand | Process CPU over 2 s, continuous → demand |
| --- | ---: | ---: |
| Linux / RTX 4070 SUPER OpenGL | 120 → 2 | 968.7 → 24.3 ms |
| Windows / AMD Radeon D3D11 | 118 → 2 | 265.6 ms → below the counter's resolution |
| macOS / M2 Pro Metal | 114 → 2 | 664.1 → 20.1 ms |

| Interaction enqueue → submission p95 | Linux continuous → demand | Windows continuous → demand | macOS continuous → demand |
| --- | ---: | ---: | ---: |
| Precise scrolling | 35.75 → 34.88 ms | 17.71 → 17.90 ms | 11.05 → 11.07 ms |
| Editing / undo / redo | 36.47 → 19.65 ms | 17.78 → 18.16 ms | 10.55 → 10.76 ms |
| Dock / float / hide / reopen | 36.22 → 32.63 ms | 20.65 → 21.47 ms | 10.54 → 10.77 ms |
| Interrupted structural morph | 35.47 → 35.52 ms | 22.41 → 22.20 ms | 9.01 → 9.31 ms |

Every operation completed and its state assertions passed on all three hosts. The large idle CPU reduction accompanies broadly comparable interaction percentiles in these single paired samples; small differences do not establish a statistically significant speed change. The reports are retained locally under the repository-root `outputs/native-host-audit/performance/*-workloads-{continuous,demand}.json`.

The native stress run also exposed a real scrolling defect: collection and overlay layout called the programmatic scroll API each frame, cancelling the active gesture. These layout paths now use the existing bounds-clamping operation instead. Regression cases cover repeated discrete, precise and phased input across lists, grids, trees, drawers, mobile sidebars and navigation popups.

Separate retained/full correctness runs passed the 40-resize/360-interaction workload on all three hosts. The final Linux version 2 run also passed twenty posted updates and three deadlines. One earlier Linux run stopped at scroll event 84 without a pixel mismatch; two subsequent runs passed. Its cause remains unproven and is tracked as `agui-8z9`. Set `FLUIDUI_TRACE_PROBE=1` to include native focus transitions when investigating; assertions are not retried or relaxed.


## Hosted gallery layout ordering (2026-11-01)

A diagnostic overlay counted three complete `UI.Layout` passes per native
resize: shared resize preparation, the view callback's direct layout, then
another shared preparation after Tick invalidation. Twelve requests produced
36 layouts, but only 12 updates, repaints and presentations. The host now invokes
application geometry through `viewGame.Layout` before shared preparation. The
same diagnostic produced 12 layouts for 12 requests, with unchanged repaint and
presentation counts. Callback errors still reach Update, unchanged sizes do not
repeat callbacks, and ordinary application updates still invalidate layout.

Two frozen binaries differed only in this host ordering. Both used the same
version 3 probe and completed 120 gallery resizes followed by 120 scroll inputs
on the Linux RTX 4070 SUPER host. The repeat reversed binary order. Values below
are before → after; Draw is CPU submission, and repaint counts were 120 in every
resize run.

| Measurement | Baseline then candidate | Candidate then baseline |
| --- | --- | --- |
| Resize process CPU | 8.760 → 7.519 s | 9.562 → 7.187 s |
| Resize allocation | 1392.5 → 1129.1 MiB | 1392.4 → 1129.8 MiB |
| Resize request-to-submission median | 77.52 → 66.62 ms | 83.57 → 67.13 ms |
| Resize request-to-submission p95 | 91.66 → 77.07 ms | 100.89 → 76.48 ms |
| Resize Draw submission median | 16.41 → 17.46 ms | 17.28 → 16.10 ms |
| Scroll request-to-submission median | 50.98 → 50.71 ms | 50.83 → 50.40 ms |

The reduction comes from layout and allocation, with no demonstrated raster
speedup. Whole-process CPU includes accessibility publication, collection and
native library execution. In the first candidate CPU profile, layout accounts
for 1.02 s, accessibility-tree construction 0.84 s and background collection
0.78 s out of 7.45 s sampled. Recursive paint stacks can reach the profiler's
64-frame limit, so the small inclusive `Game.Draw` entry alone understates paint
cost; the directly measured Draw interval is the useful frame boundary.

The serialized probe still takes roughly 67 ms from a resize request to CPU
submission. This is neither a presentation-rate measurement nor compositor
presentation time or input-to-photon latency.
Raw paired reports/profiles and the frozen-source manifest are in
`../artifacts/resize-layout/`; exact diagnostic counts are in
`../../outputs/resize-layout-audit/`. The wider gallery performance issue remains
open under `agui-egy.10`.

Hosted layout regressions pass on Linux, Windows and macOS. Separate actual
Linux OpenGL/RTX, Windows D3D11/AMD and macOS Metal/Apple M2 Pro runs each
completed 32 gallery resizes and 120 scroll operations with retained/full frame
verification enabled and no differing-frame logs. These correctness runs close
`agui-egy.10.8`; the measured full-gallery performance work remains open.

## Full-gallery idle polling (2026-11-01)

The gallery remained active even when its offscreen controls had settled. A
single diagnostic enumerated nine definite timer blockers: five completed
motion variants, Markdown, rich text, Terminal, and the PDF viewer. It recorded
application predicates without invoking them again. A separate two-second idle
profile sampled 1.36 CPU seconds, principally in native updates and `StepEffects`,
with no significant drawing work.

Known components now report their actual pending work. Markdown keeps polling
while an image is loading or its completion is unconsumed; rich text uses its
existing layout-invalidity check; Terminal polls blink clocks only onscreen.
Completed motion runners stop requesting frames, while delayed, repeating,
exiting and text tracks remain scheduled. PDF tracks pending rendering and fit
workers, including stale results. Unknown application/component update hooks
remain conservative.

Two frozen Linux RTX 4070 SUPER/OpenGL pairs differed only in these polling
checks and the PDF pending-work hook. Both used version 3 of `nativeperf`, forty
resizes, twenty posted updates and three application deadlines. The second
pair reversed execution order. CPU and allocation figures describe each
two-second phase; the post-resize phase can include settling work.

| Measurement, before → after | Baseline first | Candidate first |
| --- | --- | --- |
| Initial idle updates | 113 → 2 | 120 → 2 |
| Initial idle process CPU | 1349 → 34 ms | 1393 → 37 ms |
| Initial idle allocations | 25.73 → 0.58 MiB | 27.33 → 0.58 MiB |
| Post-resize idle updates | 85 → 4 | 81 → 4 |
| Post-resize process CPU | 1266 → 101 ms | 1163 → 110 ms |
| Resize submission median | 69.21 → 66.32 ms | 67.07 → 67.40 ms |
| Resize submission p95 | 98.05 → 147.82 ms | 85.68 → 79.84 ms |

Initial idle CPU fell by about 97.4–97.5%. Active resize tails varied, including a
regression in the first pair, so these samples do not establish faster resizing.
All resize acknowledgements and posted/deadline wake assertions passed in both
accepted pairs. An earlier focus-sensitive scroll run failed after native focus
was lost; another earlier run timed out awaiting a resize while preparation
compilation overlapped. Both failures are preserved. The latter remains
unclassified under `agui-4dj`; successful retries do not resolve it.

Separate isolated Linux llvmpipe runs enabled exact retained/full-frame checking:
12 gallery resizes plus 120 scroll inputs, and 12 workspace resizes plus 360
scroll/edit/dock/morph operations passed. Their private D-Bus session lacked an
accessibility bus, so they verify rendering/input rather than AT-SPI delivery.
A native gallery regression also verifies initial idle, revealing PDF controls,
zooming both ways and returning to idle, with 24 exact frames per host across
light/dark and 1x/2x density. It passed on Linux llvmpipe, macOS Metal on Apple
M2 Pro, and interactive Windows D3D11 on Microsoft Basic Render Driver. These
pixel checks do not constitute hardware scroll timing.
Frozen source manifests, paired reports/profiles, failure logs and pixel results
are retained locally in `../../outputs/gallery-idle/`. General resize performance
remains open under `agui-egy.10`.

## 2026-11-01 external border-drag validation

The current full gallery was also exercised through a real window-manager border
resize. The frozen baseline restores the host layout ordering before
`9c2afa639a`; the current variant keeps its earlier application-layout callback.
All other application source and the 480-position, eight-second pointer trajectory
are identical. This isolates that change rather than comparing different gallery
contents or hosts.

The test uses a private KWin virtual output at 60 Hz with Xwayland. Both the
compositor's EGL renderer and FluidUI's OpenGL renderer reported NVIDIA RTX 4070
SUPER hardware. A private AT-SPI bus and registry preserve accessibility work.
A libei pointer presses the actual decoration border; a diagnostic run confirmed
that FluidUI never receives the initiating application pointer press. Earlier
inside-client attempts did deliver that press, forced extra repainting and were
rejected as border-resize evidence.

Native tracing matches each `_NET_WM_SYNC_REQUEST` value to the window's primary
sync counter, separately from GTK's extended frame counter. Application frame
sizes must agree with native configuration events. EGL swap completions are
classified as new-size, same-size repaint or cached; cached swaps never count as
additional resize updates. All 494 requests in the six valid comparison runs
matched new-size swaps and native/content geometry.

| Baseline → current | First pair | Reverse-order pair | Lower-load pair |
| --- | ---: | ---: | ---: |
| New-size swaps | 78 → 85 | 70 → 73 | 86 → 102 |
| New-size swaps per second | 9.68 → 10.56 | 8.74 → 9.12 | 10.82 → 12.82 |
| Request receipt → counter enqueue median | 72.67 → 54.89 ms | 73.78 → 75.11 ms | 63.16 → 50.68 ms |
| Request receipt → counter enqueue p95 | 92.97 → 93.03 ms | 117.88 → 110.33 ms | 80.95 → 63.14 ms |
| App process CPU during eight-second drag | 8.15 → 7.82 s | 7.91 → 7.72 s | 8.01 → 7.97 s |
| Whole-host CPU busy | 37.8% → 50.2% | 49.9% → 67.9% | 19.9% → 20.6% |

Unrelated builds ran on the same machine. The first two pairs have unequal load
and mixed latency results; the final pair has similar, lower background load.
That pair completed more resized frames at essentially the same CPU cost. Its
152 → 177 cached swaps are excluded from the resize counts. New-size Draw
submission medians were 16.77 → 17.09 ms, so this is not a faster GPU-paint claim.
These are observations on the isolated compositor, not physical-display FPS,
input-to-photon latency or a universal speed guarantee. No numeric FPS target
has been added to the original requirement.

A separate corrected-driver CPU profile sampled 8.16 CPU seconds over eighteen
seconds including the drag: accessibility-tree construction accounted for
1.46 s, layout 0.86 s, widget projection 1.05 s, paint traversal about 1.65 s and
background GC 0.68 s. These inclusive values overlap, and deep painter stacks can
hit the profiler's stack limit. They identify remaining application work; they
do not justify reviving previously rejected optimizations without a new measured
experiment. A separate hardware run with `FLUIDUI_VERIFY_PARTIAL=1` completed
83 resized frames with no retained/full mismatch.

`nativeperf -external-drag 18s` now records layout and frame events while an
external driver owns resizing; it replaces automatic workloads and supports
`-cpu` profiling. Its event timestamps align with the independent native trace;
Draw durations retain their monotonic clock. Unit tests preserve the distinction
between repainted and cached frames. Reports, rejected attempts, native traces,
driver sources and the frozen-source manifest are in the repository-root
`outputs/external-border/` directory. The wider resize task and the separately tracked
historical timeout/scroll-cancellation issues remain open.

## 2026-11-01 absent-transform traversal

The corrected border-drag profile led to a shared traversal change, rather than
another snapshot cache. Counters found no presentation-transform source on
7.52 million of 7.60 million ancestor visits (99.0%); none of those visits had a
shared-morph transform. A further 19.62 million of 19.94 million projection-cull
visits had never initialized transform animation slots.

`widgetProjection` now bypasses transform construction when the live widget has
no public transform, initialized transform/motion, component transition or portal
presence. It skips absent shared-morph composition only while the accumulated
matrix is untouched identity. After any transform it preserves the existing
arithmetic, including directly assigned non-finite values. `projectionHidden`
skips the projection slots only when their transform tween has never initialized.
These are per-call field checks, not cached geometry: public parent/property
changes, live bounds callbacks, active exits and settled transforms remain visible.

Two frozen pairs used the same corrected private-KWin hardware setup and
480-position border gesture described above. Only `widget_transform.go` differs:

| Baseline → candidate | Forward order | Reverse order |
| --- | ---: | ---: |
| New-size swaps | 101 → 117 | 102 → 113 |
| New-size swaps per second | 12.69 → 14.62 | 12.81 → 14.14 |
| WM receipt → counter enqueue median | 51.98 → 47.91 ms | 51.52 → 48.76 ms |
| WM receipt → counter enqueue p95 | 68.04 → 59.50 ms | 63.25 → 63.23 ms |
| App process CPU during gesture | 7.90 → 7.85 s | 8.21 → 8.03 s |
| Whole-host CPU busy | 21.7% → 19.0% | 20.5% → 19.6% |

All 433 requests matched newly resized swaps and native/content geometry; cached
swaps were excluded. A preparation test overlapped the first pair's initial setup,
so the reverse pair supplies confirmation without that known competing job.
Unrelated whole-host load remains. The result is more completed resize work at
similar CPU cost on this compositor, not physical-display FPS or a general GPU
paint speedup. Full-gallery resizing still needs improvement.

Separate forward/reverse pairs each acknowledged 120 precise gallery scroll
inputs after 40 programmatic resizes. Scroll CPU fell 4.86/4.91 → 4.32/4.38 s;
median acknowledgement 35.42/35.53 → 30.67/31.07 ms; p95 39.67/41.06 →
34.22/37.30 ms. Programmatic resize and posted-update tails varied considerably:
the forward candidate was worse, while the reverse candidate was better. Those
phases do not establish a stable tail-latency improvement. The real-gallery
snapshot benchmark fell from 8.0–8.8 to 5.6–7.1 ms with unchanged allocations;
shallow and transformed microbenchmarks also check the branch-cost tradeoff.

Source/binary manifests, reports, counters and test logs are retained locally in `../../outputs/projection-identity/`; raw border
traces are in `../../outputs/external-border/identity-*`.

The frozen candidate passed 1,280 exact retained/full frames on each of Linux
llvmpipe, Windows Microsoft Basic Render Driver D3D11 and macOS Apple M2 Pro
Metal, covering projected controls/collections, shared and structural morphs,
and gallery resize in both themes at 1x/2x. Separate NVIDIA hardware verification
passed 81 external-border acknowledgements, 40 gallery resizes plus 120 scroll
samples, and 40 workspace resizes plus 360 scroll/edit/dock/morph samples. The
verification runs were correctness-only. Full core/gallery tests and `go vet`
passed. CodeRabbit was attempted but quota-limited; independent peer review found
no issue. The scoped quality report flags existing-file churn, one extra guard
in an already complex culling function, and benchmark/test registration; these
are not reported as a clean whole-tree quality gate.

## 2026-11-01 paint-order comparison cost

The next corrected-driver profile, after absent-transform traversal was committed,
sampled 6.92 CPU seconds. `orderPaintChildren` accounted for 0.34 s (4.9%),
including 0.24 s in comparisons that resolved complete flex styles merely to
read their order. The comparator now reads ordinary public `Flex.Order` directly
and uses typed stable sorting. Input-group addons retain full style resolution,
because their alignment supplies an implicit order. Equal-order insertion
stability and resizable-handle ordering are unchanged. Nothing is cached.

A 32-sibling benchmark measured already-ordered input at 3.8 → 0.24 microseconds
and shuffled input at 16.5 → 1.1 microseconds; sorting allocation fell from
56 bytes/two allocations to zero. Full-workload measurements used frozen source
and the same hardware/private-compositor procedure above:

| Baseline → candidate | Forward order | Reverse order |
| --- | ---: | ---: |
| Border new-size swaps | 107 → 122 | 113 → 115 |
| Border new-size swaps per second | 13.35 → 15.24 | 14.13 → 14.37 |
| WM receipt → counter enqueue median | 51.27 → 46.05 ms | 48.53 → 46.74 ms |
| WM receipt → counter enqueue p95 | 66.53 → 59.12 ms | 61.65 → 55.53 ms |
| New-size Draw submission median | 18.58 → 16.58 ms | 17.57 → 16.73 ms |
| Whole-host CPU busy | 30.5% → 21.9% | 23.0% → 20.1% |
| 120-scroll process CPU | 4.74 → 4.58 s | 4.63 → 4.23 s |
| Scroll acknowledgement median | 33.49 → 31.79 ms | 32.67 → 30.01 ms |
| Scroll acknowledgement p95 | 45.74 → 44.51 ms | 37.93 → 36.41 ms |

Background load favored the first candidate substantially. The reverse border
pair's cadence gain was small; repeated lower drawing/acknowledgement costs and
scroll improvements support this bounded simplification, not the first pair's
cadence percentage as a general claim. All 457 border requests matched new-size
swaps and native geometry. Programmatic resize CPU and p95 also improved in both
scroll runs; posted-update/deadline results varied slightly. Cached swaps remain
excluded, and these observations are not physical-display FPS.

Reports, frozen source hashes and verification logs are retained locally in
`../../outputs/paint-order/`; border traces are `../../outputs/external-border/order-*`.

The frozen candidate passed 1,280 exact retained/full frames per platform on
Linux llvmpipe, Windows software D3D11 and Apple M2 Pro Metal, both themes at
1x/2x. Separate NVIDIA hardware verification passed 79 external-border
acknowledgements, 40 gallery resizes/120 scroll samples and 40 workspace
resizes/360 scroll, edit, dock and interrupted-morph samples. Full core/gallery
tests, vet and the scoped quality-delta check passed; the latter reported only
registered Go test/benchmark entry points as unused. Independent peer review
found no issue. CodeRabbit completed after its quota reset with no paint-order
finding; its separate Mac disclosure-selector finding was fixed and verified by
the owning accessibility work.

## Resize-stage attribution and rejected frame publication experiment

The next diagnostic (`agui-egy.10.14`) instrumented the accepted build without
changing its frame policy. For 108 resized paints it recorded 267 Updates,
216 semantic snapshots and 215 AT-SPI publications. Linux GUI-thread CPU was
972 ms in layout, 610 ms in UI.Update, 1,148 ms constructing semantics, 569 ms
publishing them and 2,056 ms painting. Inclusive parent-stage timings overlap;
these figures must not be summed with their parents. All measured stages stayed
on the same GUI thread. The roughly 19 ms layout-to-Draw interval was mainly
application work, not frame-clock sleep. Raw stage events, thread identities and
frozen diagnostic overlays remain in `../../outputs/resize-stages/`.

`agui-egy.10.15` tested publishing once after a complete native frame, preserving
Draw mutation tracking, cached frames, native actions, announcement sequencing
and failure retries. Focused tests and a real Linux hosted-adapter fixture passed.
However, two immutable corrected-border pairs increased receipt-to-counter
median latency from 46.01 to 47.82 ms and 44.08 to 45.89 ms. Reverse-order p95
increased from 53.78 to 57.69 ms. Process CPU fell from 7.77 to 6.88 seconds and
7.88 to 7.04 seconds, mainly by removing maintenance work; each resized frame
still needed a final snapshot. Active scrolling was effectively unchanged in the
reverse pair (CPU 4.091 → 4.118 seconds; median 28.85 → 29.08 ms).

The candidate was **rejected and fully restored**: lower maintenance CPU did not
justify consistently slower acknowledgement of the user's resize operation.
No asynchronous-publication or dirty-flag shortcut was substituted. All four
border traces, active-workload reports, immutable binaries and rejected source
are retained under `../../outputs/accessibility-frame/`,
`../../outputs/external-border/frame-*`, `../../outputs/paint-order/frame-scroll-*`
and the local `accessibility-frame-pair` build cache. Shared-host load caveats
apply; these results establish neither a universal speedup nor display FPS.

## Guarded parent lookup in availability walks

`agui-egy.10.16` replaces four direct registry lookups with the existing guarded
`parentOf` helper: layout-group inheritance, hover-card ancestry, carousel
availability and collapsed-panel availability. The helper rereads public `Parent`
and guards registry identity/generation; loop bounds, overlay boundaries and
component-state reads are unchanged. No new cache or API was added. Focused tests
warm each path, reparent it to another/missing/original ancestor, then replace the
registry subtree. Existing callback and cache-lifetime regressions also pass.

A diagnostic four-walk benchmark measured shallow traversal at 56 → 21–28 ns and
eight levels at 420–444 → 151–227 ns, with no steady-state allocation. That
benchmark remains with the experiment artifacts rather than duplicating the
maintained ancestor fixture. Whole-workload measurements used immutable binaries
and the same corrected hardware/private-compositor driver:

| Baseline → candidate | Forward order | Reverse order |
| --- | ---: | ---: |
| Border new-size swaps | 122 → 129 | 120 → 118 |
| WM receipt → counter enqueue median | 44.89 → 42.93 ms | 45.83 → 46.30 ms |
| WM receipt → counter enqueue p95 | 53.46 → 55.12 ms | 58.39 → 55.71 ms |
| New-size Draw submission median | 16.06 → 15.41 ms | 16.57 → 16.16 ms |
| Border process CPU | 7.87 → 7.78 s | 7.86 → 7.64 s |
| 120-scroll process CPU | 4.260 → 3.937 s | 4.006 → 3.911 s |
| Scroll acknowledgement median | 30.06 → 28.35 ms | 28.36 → 27.39 ms |
| Scroll acknowledgement p95 | 34.54 → 32.24 ms | 31.42 → 32.47 ms |

Drawing and process CPU decreased in both border pairs, and scrolling CPU/median
improved in both valid active pairs. Border cadence and latency tails were mixed;
this is a bounded lookup-cost reduction, not evidence of a universal cadence
increase. Reverse-border candidate host load was 23.2%, versus 17.7% for its
baseline. Programmatic resize median/p95 improved in both active pairs; small
posted-update/deadline samples varied. Cached swaps remain excluded from new-size
counts, and physical-display FPS is not measured.

An initial reverse active candidate had no accessibility adapter because the
private registry raced bus startup. Its apparently large win was **excluded**,
with its failure log preserved. The owned harness now waits for both bus address
and registry ownership and rejects unavailable-adapter runs. Both variants were
rerun with unchanged binaries; the table uses that valid reverse pair. All other
accepted logs were checked for adapter availability.

Evidence and frozen-source metadata are in `../../outputs/ancestor-availability/`,
raw border traces in `../../outputs/external-border/ancestry-*`, and workload reports
in `../../outputs/paint-order/ancestry-*`. Native exact-frame checks passed 1,280
frames per platform in both themes at 1x/2x: Linux llvmpipe, Windows software
D3D11 and Apple M2 Pro Metal. Separate NVIDIA retained/full verification passed
97 external-border acknowledgements, 40 gallery resizes/120 scroll samples and
40 workspace resizes/360 scroll, edit, dock and interrupted-morph samples.
Full core/gallery tests and vet passed. Independent peer review found no issue;
the combined CodeRabbit attempt was quota-blocked.
The scoped quality scan flags pre-existing ancestor-loop shapes after the helper
substitution and their churn, plus Go test-registration false positives. The
loops have different return/early-exit semantics; introducing a generic visitor
would add machinery to the measured hot path without removing duplicated policy.

## Native accessibility comparison allocations

`agui-egy.10.17` profiled the committed gallery after the guarded ancestry change.
Of 7.87 seconds sampled CPU, AT-SPI publication used 0.71 seconds, including
0.15 seconds constructing interface-name slices for equality and 0.07 seconds
iterating unchanged state flags. These inclusive samples overlap. The profile
supports a bounded native comparison change; it did not identify pure frame
painter reuse as a major cost in this viewport.

`agui-egy.10.18` compares the exact interface capabilities and two state words
before constructing wire names or enumerating changed flags. Names still derive
from the same capability helper in their original order. State slices returned
over D-Bus remain detached. Snapshot construction, validation, geometry checks,
callback execution, frame publication and changed-event delivery are unchanged.
The complete gallery's unchanged native diff benchmark measured 9,430 → 0
allocations and 269,808 → 0 bytes per diff (1.28–1.42 → 0.35–0.37 ms locally).
This benchmark excludes UI layout and D-Bus transport.

Immutable binaries were compared with the corrected external-border driver and
active gallery workload on NVIDIA/private KWin. Every accepted run had its
accessibility adapter available and passed the geometry/receipt assertions.

| Baseline → candidate | Forward order | Reverse order |
| --- | ---: | ---: |
| Border new-size swaps | 111 → 134 | 120 → 126 |
| WM receipt → counter enqueue median | 45.69 → 40.88 ms | 45.58 → 42.78 ms |
| WM receipt → counter enqueue p95 | 75.08 → 50.06 ms | 57.67 → 53.87 ms |
| Border process CPU | 7.49 → 7.63 s | 7.39 → 7.65 s |
| 120-scroll allocations | 644.3 → 613.2 MiB | 643.7 → 613.3 MiB |
| Scroll acknowledgement median | 29.25 → 41.12 ms | 29.99 → 27.61 ms |
| Scroll acknowledgement p95 | 43.56 → 56.78 ms | 39.95 → 31.95 ms |
| Scroll process CPU | 4.182 → 5.012 s | 4.208 → 3.872 s |

The allocation reduction repeats, but active latency is mixed. The forward
scroll slowdown is retained, not excluded. Programmatic resize median likewise
changed 50.49 → 65.94 ms forward and 52.68 → 52.08 ms reverse. Border baseline
host load was 34.6%, versus 13.2% for its candidate; reverse loads were 20.4%
and 18.2%. The reverse active pair recorded 21.7% baseline and 30.2% candidate
whole-run host load, with unrelated compilation/browser activity observed.
The first active pair lacked that extra load accounting. These measurements
support an allocation reduction, not a dependable latency or display-FPS claim.
The full-gallery resize issue remains open.

Actual Linux D-Bus/libatspi tests cover changing interfaces, editable/read-only,
protected/disabled states, exact cache updates and state events, ordering,
visibility, native actions and window state. The sender barrier checks also
reject duplicate state events. Package tests, race detection and vet pass;
independent peer review and CodeRabbit found no new issue. Linux NVIDIA
retained/full checks separately pass 64 external-border acknowledgements,
40 gallery resizes/120 scroll samples and 40 workspace resizes/360 scroll, edit,
dock and interrupted-morph samples. Verification-run timings are not benchmark
results. Only the Linux AT-SPI adapter changed; these are not new Mac/Windows adapter
acceptance claims.

Frozen source, reports and review logs are in `../../outputs/native-semantic-diff/`,
with raw `semantic-*` border traces in `../../outputs/external-border/` and active
reports in `../../outputs/paint-order/`. The scoped quality scan reports existing
function churn, a generic filter-loop collision with an unrelated animation
helper, and explicit native protocol-test complexity; no generic abstraction
was added to hide the distinct policies or the test's concrete event sequence.


## Avoiding realization of fully clipped outline glyphs

`agui-egy.10.19` reprofiled the committed gallery at `9ca19fdcdf`. Of 7.90
sampled CPU seconds, text drawing accounted for 0.72 seconds, including glyph
realization and atlas work. Inclusive samples overlap. A separate counts-only
external-border run found 877,800 of 1,002,522 ordinary glyph visits fully clipped;
877,778 of those still contributed a measured ink footprint. Omitting that
footprint would break retained drawing when text becomes visible again.

`agui-egy.10.20` obtains exact quarter-pixel positioned outline bounds before
creating an image. Fully clipped ordinary horizontal outline glyphs record their
original ink footprint and skip image/atlas work. Visible glyphs, hinted/italic
text, effects, bitmap/SVG/color glyphs and unsupported metadata retain the existing
realization path. Both bounds and realization use the same origin calculation.
No text-cache key normalization, public mutation contract or publication schedule
changes. The representative clipped-row resize benchmark decreased from
100–117 to 72–74 microseconds per operation; whole-workload results follow.

Immutable baseline and candidate binaries share the same frozen source, except
for the renderer guard and generated glyph helper. Actual compositor-owned border
drags used NVIDIA under private KWin; accepted logs verify native receipts,
new-size drawing and accessibility adapter availability. Cached swaps are excluded.

| Baseline → candidate | Forward order | Reverse order |
| --- | ---: | ---: |
| Border new-size swaps | 115 → 131 | 107 → 110 |
| New-size Draw submission median | 15.99 → 12.75 ms | 18.02 → 14.85 ms |
| WM receipt → counter enqueue median | 44.26 → 40.20 ms | 48.14 → 44.01 ms |
| WM receipt → counter enqueue p95 | 84.79 → 50.31 ms | 95.16 → 78.00 ms |
| Border process CPU | 7.63 → 7.40 s | 7.58 → 7.40 s |
| 40 programmatic resizes, CPU | 2.253 → 2.088 s | 2.205 → 2.115 s |
| Programmatic resize median | 50.18 → 47.09 ms | 49.96 → 47.99 ms |
| Programmatic resize p95 | 65.55 → 58.55 ms | 63.02 → 53.77 ms |
| 120-scroll CPU | 3.795 → 3.908 s | 3.899 → 3.875 s |
| Scroll acknowledgement median | 27.24 → 27.61 ms | 27.66 → 27.32 ms |
| Scroll acknowledgement p95 | 32.11 → 31.67 ms | 31.28 → 31.21 ms |

The reduction in resize drawing cost repeats; the small scrolling differences
reverse direction. Allocations during scrolling remain approximately 613 MiB.
Whole-host busy time was 33.9% → 16.4% in the forward border pair and
46.6% → 48.2% in reverse; active gallery pairs were 16.4% → 15.3% and
13.7% → 14.1%. These shared-host measurements establish a bounded drawing-cost
improvement, not a universal cadence or physical-display FPS claim. New-size
swap rates remained roughly 13–16 Hz, so the full-gallery resizing issue stays
open. A cleanup race after completed reverse-border application runs stopped
that script chain; both reports remain valid and active workloads were launched
separately. The owned harness now rechecks an already-unmounted portal and retains
its temporary runtime directories instead of forcing deletion.

Exact same-atlas reference tests passed 256 clipping/reveal states (512 draws)
per platform: Linux llvmpipe, Windows software D3D11 and Apple M2 Pro Metal.
They cover both themes, four scales, RTL/LTR, alignment, spans and italic fallback;
positioned metadata also matches realized bounds at fractional and negative origins.
Mac pixel-test startup now selects Metal instead of requesting unsupported software
rendering (`agui-vop`). Thirty-two whole-gallery baseline, repeated-baseline and
candidate PNGs were byte-identical. These strict comparisons are separate from the
existing retained/full verifier, whose one-channel-step tolerance is unchanged.
That verifier additionally passed 99 external-border repaints, 40 gallery resizes
and 120 scroll actions, and 40 workspace resizes with 360 scroll/edit/dock/morph
actions on NVIDIA. Verification timings are not benchmark results.

An existing text-opacity oracle fails by one channel step on the frozen baseline
under llvmpipe, and independent atlas placement can produce the same size difference
for italic text. `agui-vts` retains that unresolved investigation. No tolerance was
relaxed and the complete optional pixel suite is not claimed to pass. Full ordinary
`gpudraw` tests, vet and the WebAssembly compile check pass. Independent peer review and CodeRabbit found no new
issue. The scoped quality check flags `drawText` complexity 41 → 46 from the explicit
safe-form guard, plus matrix-test nesting; the guard remains adjacent to realization
so its fallback conditions remain visible rather than hidden in another abstraction.

Evidence, strict images, device logs and reviews are in
`../../outputs/glyph-clip-diagnostic/`; raw `outline-*` border and active reports are in
`../../outputs/external-border/` and `../../outputs/paint-order/`. Frozen source manifests
and binaries are under the local build cache's `resize-current-profile/` directory.


## Interaction-target derivation during effect updates

`agui-egy.10.21` profiled committed `144c6aedd3` with the same corrected border
driver. The 129 validated new-size acknowledgements took 7.99 seconds, with
42.34 ms median receipt latency and 13.86 ms median Draw submission. Host busy
time was 20.5%. Of 7.71 sampled CPU seconds, layout used 1.04 seconds,
accessibility construction 1.02 seconds and effect stepping 0.67 seconds.
These inclusive samples are not additive. Matching each native request to its
single layout/repaint/swap gives these median wall intervals:

| Interval | Median |
| --- | ---: |
| WM receipt to application layout callback | 6.89 ms |
| Layout callback to Draw start | 17.45 ms |
| Draw submission | 13.86 ms |
| Draw completion to native swap start | 2.36 ms |
| Native swap call | 0.62 ms |
| Swap completion to WM counter enqueue | 0.08 ms |

The application work before and during Draw dominates this trace; blocking in
the swap call does not. Interval medians must not be added to reconstruct a
median total. Raw timestamps and the matching script are preserved in
`../../outputs/resize-after-outline/stages.json` and `stages.py`.

`agui-egy.10.22` reduces repeated state derivation inside an effect step. It reads
enabled state once within the callback-free segment, evaluates visibility only
when a hover/focus/pressed target can be nonzero, and finds input-group focus
through the current focused input's ancestry instead of collecting unrelated
subtree paint state. Every tween still initializes, advances and settles. Hidden
controls fade toward zero; disabled transitions remain independent. No state is
cached across calls and no application callback is omitted.

The complete gallery's isolated effects benchmark decreased from 1.05–1.10 to
0.60–0.62 ms per pass, and 15 to 2 allocations. A two-widget group improved from
1.28–1.30 to 0.88 microseconds while idle and 1.42–1.48 to 1.19–1.27 microseconds
while focused. The complete native results are more modest and mixed:

| Baseline → candidate | Forward order | Reverse order |
| --- | ---: | ---: |
| Border new-size swaps | 131 → 129 | 123 → 123 |
| Border process CPU | 7.55 → 7.41 s | 7.36 → 7.36 s |
| New-size Draw submission median | 13.99 → 13.09 ms | 13.59 → 12.66 ms |
| WM receipt → counter enqueue median | 41.64 → 42.06 ms | 43.50 → 42.58 ms |
| WM receipt → counter enqueue p95 | 52.06 → 50.24 ms | 57.62 → 67.79 ms |
| 40 programmatic resizes, CPU | 2.101 → 2.091 s | 2.118 → 2.151 s |
| Programmatic resize median | 46.71 → 47.18 ms | 48.98 → 49.52 ms |
| 120-scroll CPU | 4.218 → 4.423 s | 3.895 → 3.866 s |
| Scroll acknowledgement median | 27.84 → 30.83 ms | 28.25 → 28.14 ms |
| Scroll acknowledgement p95 | 50.03 → 48.48 ms | 32.03 → 33.18 ms |

Border host busy time was 24.2% → 18.6% forward and 26.2% → 29.1% reverse;
active gallery pairs were 20.6% → 29.5% and 31.7% → 29.8%. Unrelated ASMR
compilation/tests remained on the shared host and were not interrupted. The
forward scrolling slowdown and reverse border tail regression are retained in
the record. Neither repeats in the other order. This supports lower isolated
state-derivation cost and modest resize drawing reduction, not a reliable
whole-application latency/cadence improvement. Full-gallery resizing remains open.

The original subtree-state query remains the focus oracle in regressions covering
nested controls, hidden/disabled/loading ancestors, input versus textarea/button,
raw reparenting, projected backfaces, removal and replacement. Hidden-target
interruption and reduced-motion tests verify exact transition endpoints. Full core
and gallery tests and vet pass. The frozen candidate passed 740 retained/full
frames per platform in both themes at 1x/2x: Linux llvmpipe, Windows software D3D11
and Apple M2 Pro Metal. That suite combines the controls/morph interaction fixture,
gallery resizing and projected collections, retaining the existing verifier
tolerance. Independent peer review and the shared 56-file CodeRabbit review found
no issue in this change. Scoped quality flags recent function churn, one additional
branch, benchmark-fixture setup duplication and Go test-registration false positives;
no generic abstraction was added just to hide the concrete state rules.

Source and binary hashes, microbenchmarks, native logs and comparisons are in
`../../outputs/resize-after-outline/`. Raw `effects-*` border/active reports are in
`../../outputs/external-border/` and `../../outputs/paint-order/`; both immutable variants
use the same committed base and differ only in `transitions.go`.

### Detached snapshot capacity (2026-11-02)

The next diagnostic counted work around actual window-manager resize receipts.
Across 121 requests it observed 121 layouts/paints, 313 updates, 434 effects
passes and 241 semantic snapshots/publications. Maintenance work between resize
receipts explains why effects cost per request exceeds the isolated pass cost.
These instrumented counts do not justify skipping callbacks, paint-time mutations
or semantic publication. The earlier rejected frame-coalescing experiment remains
rejected.

A separate primitive diagnostic found 93% of rounded shapes and 98% of polygons
outside ordinary clips. However, only 44 clipped visits would flush pending
batches among 12,265 nonempty flushes, and polygon triangulation accounted for
about 0.14 seconds of the prior 7.71-second CPU profile. This was not a sufficiently
large explanation of the resize problem; no primitive behavior was changed.

Allocation profiles before and after the external resize observation, subtracting
startup, identified 1,206 MB of allocation. Snapshot construction allocated 75 MB
for initial node arrays and another 101 MB when composite children exceeded their
capacity. The implementation now remembers only the previous node count as an
allocation hint, capped at twice the current retained widget count. Each call
still constructs a fresh detached snapshot, reads current properties and invokes
providers. A shrinking or empty tree cannot inherit an unbounded old capacity.

The complete gallery snapshot benchmark decreased from 1.49 to 0.974 MB per call
(about 35%). Its baseline samples were 8.22 and 4.53 ms versus 4.12 and 4.14 ms;
the first baseline was noisy, so those times are not a stable speed estimate.
Matched native runs used frozen source differing only in the count field and
snapshot allocation. Fixed-count workload results, baseline → candidate:

| Workload | Forward order | Reverse order |
| --- | ---: | ---: |
| 40 resizes, allocation | 413 → 392 MiB | 409 → 392 MiB |
| 40 resizes, process CPU | 2.148 → 1.997 s | 2.109 → 2.033 s |
| Resize acknowledgement median | 46.83 → 45.36 ms | 47.47 → 44.90 ms |
| 120 scrolls, allocation | 614 → 554 MiB | 614 → 555 MiB |
| 120 scrolls, process CPU | 3.904 → 3.715 s | 3.947 → 3.879 s |
| Scroll acknowledgement median | 27.55 → 26.33 ms | 27.87 → 27.60 ms |

Actual external border drags produced 108 → 118 new-size swaps in forward order
and 136 → 146 in reverse. Receipt medians were 43.96 → 44.93 ms and
39.95 → 37.63 ms. The forward border run had 51% → 40% host busy time, while
reverse was 19.0% → 17.9%; unrelated host workloads remained untouched. Fixed-count
runs had about 17–18% host busy time. Tail improvements were not universal:
reverse resize p95 increased 59.33 → 62.49 ms, and posted-update p95 increased
31.07 → 42.85 ms and 41.27 → 44.82 ms. Deadline wakes still passed. The retained
claim is lower allocation and CPU work, not consistently improved frame cadence
or completion of the full-gallery resize goal.

Regressions cover provider invocation, detached reader storage, direct parent/name/
disabled/hidden mutations, and shrinking to one/zero widgets. Full core/gallery
tests pass. The frozen candidate passed 80 retained/full gallery and projected
collection frames per platform, both themes at 1x/2x: Linux llvmpipe, Windows
software D3D11 and Apple M2 Pro Metal, with the existing verification tolerance.
An initial Mac fixture run failed because its owned directory lacked the font;
that log is retained, and the same binary passed after the fixture was corrected.
Independent peer review found no issue. CodeRabbit was attempted but quota-blocked.
The quality scan found ambient production churn and Go test-registration false
positives; the local test lookup uses the existing slice-search idiom.

Profiles, counters, source/binary hashes, comparisons and validation logs are in
`../../outputs/primitive-diagnostic/`. Raw `capacity-*` reports remain in
`../../outputs/external-border/` and `../../outputs/paint-order/`. These results do not
change the earlier rejected geometry, ink-cache or frame-coalescing conclusions.

## Rejected document measurement opt-in (2026-11-01)

`agui-egy.10.28` tested an explicit value-only document measurer to remove
synthetic `Widget` allocations from Markdown and rich text. The prototype kept
legacy callbacks and their independently retainable arguments when unset, copied
its hook into trial layouts, and followed renderer replacement. It was removed:
less allocation did not improve the actual window-resize interaction.

The real renderer-backed gallery layout benchmark allocated 4.09 → 1.84 MB per
pass. A fixed forty-resize workload allocated 394.85 → 308.60 MiB and used
1915 → 1811 ms process CPU; 120 scroll operations were essentially unchanged.
Those proxy gains did not carry through to corrected external border drags:

| Legacy path → opt-in | Legacy first | Opt-in first |
| --- | --- | --- |
| Actual new-size swaps in eight seconds | 126 → 116 | 152 → 145 |
| WM receipt median | 39.65 → 42.90 ms | 35.51 → 36.72 ms |
| WM receipt p95 | 71.41 → 72.73 ms | 41.29 → 46.73 ms |
| Active process CPU | 7.31 → 7.28 s | 7.67 → 7.17 s |
| Whole-host CPU busy | 37.6 → 53.5% | 13.8 → 13.9% |

Both immutable binaries contained the prototype; only the explicit opt-in
differed. They used identical gallery sources and NVIDIA/OpenGL in a private
KWin compositor. Unrelated shared-host load remained present; the first
pair was particularly uneven. Cached swaps were excluded. The reverse pair
still failed to improve cadence at comparable host load, so the additional
public API and host wiring were not retained. `agui-egy.10` remains open.

The rejected prototype passed 360 exact text-width comparisons and 64
byte-identical legacy/value drawing comparisons per host, plus 240 rich-text
editing/IME/undo frames under the existing retained verifier. Linux llvmpipe,
Windows software D3D11 and macOS M2 Pro Metal all passed. Initial remote runs
also selected a CPU/Cairo lifetime fixture unavailable there; the corrected GPU
fixture passed. An initial external run exceeded the driver's ten-second tail
wait after its valid gesture; that failed trace is preserved. Fresh paired runs
used a bounded thirty-second tail wait for the eighteen-second observer, without
changing the measured gesture or acknowledgement checks.

[Results, frozen-source manifest, rejected patch and native logs](../../outputs/document-value-measure/)
retain the experiment; no assembly kernel was implicated by this allocation cost.


### Clipped text preparation: measured, no culling extension

The isolated `agui-egy.10.30` diagnostic classified text, label and select border boxes expanded by 16 logical pixels against ancestor scroll viewports, while executing every existing painter. In the fixed 120-resize workload, these outside-box visits accumulated 565.9 ms of 2,494.2 ms instrumented drawing time (22.7%); the shared control preamble accounted for only 52.8 ms (2.1%). Across 120 scroll frames, the corresponding totals were 166.2 ms of 1,430.2 ms (11.6%), with 34.2 ms in the preamble. These are wall-clock attribution upper bounds, not proof that the actual ink is clipped or that all of this work can be removed. The runs had disclosed compilation/background-load overlap and establish no speed comparison.

The resize report separately identifies Borealis `NewCaption` (275.1 ms), `textElement` (165.7 ms), `paintLabel` (5.7 ms), and select `paintControl` (20.3 ms) outside-box drawing. A skin is installed for every observed target, but an explicit `Widget.PaintControl` takes precedence and bypasses it. The named caption/text painters use `fitText` and `Renderer.Text`; their installed skin is not the obstacle. The existing `PureSkin` and `RegisterPurePainter` contracts permit retained replay from arguments without declaring bounded ink. A generic early return could suppress arbitrary paint, icon/content callbacks, text effects or overhang, and context-local or portal drawing. No safe generic population was established under the existing contracts, so no culling API, production change, or empty reusable group was introduced. [The diagnostic evidence](../artifacts/text-preparation/manifest.json) preserves exact painter identities, raw counters and isolated instrumentation. Full-gallery resize performance remains open.

### Explicit plain-text ink bounds: prototype rejected

The follow-up `agui-egy.10.31` tested an isolated opt-in bounds contract for the exact registered-pure `NewCaption` and `textElement` painters. It reused glyph shaping and placement to obtain raw, unclipped ink; unsupported effects, callbacks, composition or font cases retained ordinary drawing. Existing scroll-culling sentinels handled later reveal. Initial guards excluded ordinary control tween storage and the gallery's layout-only ancestor hook; reason counters identified those cases before the prototype reused the existing resolved-state and `drawsAsItsKind` checks. No skin contract or generic text-kind cull was added.

The final prototype passed 144 focused text and 24 complete-gallery candidate/reference frame comparisons on Linux llvmpipe, with byte-exact pixels and retained-frame verification across scrolling, reveal, resizing, both themes and multiple scales. It culled 51,414 visits during each complete 120-resize/120-scroll workload, but did not establish a repeatable performance benefit. Resize CPU changed by −0.8% and +1.4% in the two run orders; resize p95 increased in both. Scrolling allocation increased about 4.9% in both orders, leaving combined allocation essentially unchanged. Combined CPU changed by +0.5% and −4.7%, with substantial unequal background load (baseline/candidate busy percentages 38.0/29.6 and 57.1/44.1), so the reverse scrolling improvement is not a causal speed claim. The additional registration, bounds-query and guard machinery was rejected; no production API or implementation was retained. A border benchmark and further platform acceptance were therefore unnecessary. [Both run orders, eligibility diagnostics, exact-pixel proof and rejected overlay](../artifacts/text-bounds/manifest.json) remain available; the full-gallery resize objective stays open.

### Live tree-query contracts: two shortcuts rejected (2026-11-02)

[Issue #96](https://github.com/taliesin-ai/aurora/issues/96) profiled the current
gallery at `8dd7ea0d0c` after the ordered-input changes. Its diagnostic run
completed 149 new-size swaps in 8.005 seconds (18.61 Hz), with 183 cached swaps
counted separately. Host busy time was 9.6%. Of 7.59 sampled CPU seconds,
`parentOf` accounted for 0.54 seconds inclusive and accessibility-node construction
for 0.84 seconds. These inclusive costs overlap; this is not a matched improvement
over earlier, busier runs or evidence for a numeric assembly kernel.

The first prototype reused an accessible node's screen bounds while constructing
its clipped visible bounds. Besides inconsistent timing results, this violates the
live `PresentationBounds` callback contract: the existing two queries can observe
different current values. The retained regression returns X=10 then X=20 and
requires both callback invocations. The prototype fails with one invocation and
both values X=10. No bounds cache or clipping helper was retained.

The second prototype combined visibility, enabled-state and splitter restrictions
inside focus eligibility. Its initial version also folded inert-state checking
into that walk. Projection may invoke application presentation callbacks, so inert
state must still be checked before projection. A regression verifies that inert
subtrees invoke no such callback, and that a callback changing inert state affects
the next query without retroactively changing the earlier check. The initial
prototype fails this regression. A corrected prototype preserved that boundary
and passed the full core/gallery tests, but its complete-workload result did not
justify the additional combined-walk logic:

| Unchanged baseline → corrected candidate | Result |
| --- | ---: |
| 40 resize operations, process CPU | 1831.93 → 1843.45 ms |
| Resize acknowledgement median / p95 | 39.73 / 49.79 → 38.62 / 45.53 ms |
| 120 scroll operations, process CPU | 3453.38 → 3401.25 ms |
| Scroll acknowledgement median / p95 | 24.45 / 27.71 → 23.85 / 27.69 ms |
| External border new-size swaps | 156 → 152 |
| External border new-size cadence | 19.58 → 18.99 Hz |
| Border host busy time | 5.71% → 5.16% |

The corrected candidate ran first in this final pair. Earlier bounds-only and
superseded focus runs are also preserved, including the initial bounds run that
overlapped an owned unit-test job; none is substituted for final acceptance.
The minor scrolling reduction is insufficient to retain a more complex query
when resize CPU and actual new-size cadence do not improve. Both production
prototypes were removed. The existing renderer and callback behavior are unchanged.

Four new semantic regressions pass on Linux and on the actual mac-node1 arm64
and win-node1 amd64 hosts. The remote binaries disable CGO and exercise core
semantics; they do not establish GPU-rendering acceptance. Two negative controls
fail at the intended callback assertions. The coverage also compares eligibility
against the independent restrictions across live hidden/disabled/loading/inert
ancestors, backfaces, labels, raw reparenting, cycles, replacement, splitter handles,
tabs and modal scope. No test tolerance or existing assertion was relaxed.

[The bounded evidence](../artifacts/tree-query-contracts/manifest.json) includes
all measured runs, rejected patches and test logs. Raw traces remain under
`outputs/external-border/` and `outputs/paint-order/` at the repository root.
[Issue #97](https://github.com/taliesin-ai/aurora/issues/97) retains the wider
resize task; neither these tests nor this investigation completes it.

## Rejected contiguous AT-SPI snapshot prototype (#97)

A fresh CPU profile from `c72a0c8590` still places substantial work in semantic
publication, layout and UI tree drawing. AT-SPI `Publish` alone accounts for
5.8% of sampled CPU in this run; full `publishAccessibility` accounts for 20.7%.
These inclusive values overlap. The profiled run had 53.5% shared-host CPU busy
and is diagnostic evidence, separate from the unprofiled acceptance runs.

The prototype placed each detached native snapshot's entries in one fresh
contiguous slice and indexed pointers instead of copying large map values.
It preserved validation, cloning, presence generations and protocol events.
Full-gallery snapshot allocations fell from 7058 to 5839 per call, about
889 KB to 790 KB. Three sequential samples also reduced snapshot and unchanged
diff microbench times, but they do not establish a complete-workload improvement.

The unchanged native driver ran the full gallery in ABBA order on a private
KWin/Xwayland display. Cached presentations are excluded from new-size cadence:

| Run | New-size swaps/s | Host busy | 40 resize CPU / allocations | 120 scroll CPU / allocations |
| --- | ---: | ---: | ---: | ---: |
| Baseline A1 | 16.73 | 19.9% | 1941 ms / 390.27 MiB | 3684 ms / 551.50 MiB |
| Candidate B1 | 17.15 | 28.6% | 2298 ms / 380.52 MiB | 3537 ms / 540.05 MiB |
| Candidate B2 | 16.65 | 13.2% | 1967 ms / 386.18 MiB | 3780 ms / 540.52 MiB |
| Baseline A2 | 17.98 | 17.8% | 1976 ms / 387.14 MiB | 3729 ms / 551.45 MiB |

All 549 received resize requests had one matching acknowledgement containing a
new-size swap at the expected application/native dimensions. Root paused its
other local builds; unrelated shared-host processes remained. This is a bounded
comparison of application CPU submission and private-compositor behavior, not
physical input-to-photon timing. The results do not establish a reliable resize
improvement, so the production prototype was removed. No callback, publication,
tolerance or workload was weakened. No assembly was appropriate for this
allocation and traversal experiment.

The native protocol race suite passed on the prototype and the final unchanged
production source, including independent gdbus/libatspi probes. A separate test
checks that successive snapshots share no entry/window, child-list, range or
text storage. Sparse table queries preserve their empty-result/error behavior.
The first private test setup failed to launch the registry explicitly; that
failure remains recorded alongside the corrected successful session. CodeRabbit
was attempted once and unavailable because of its review quota; an independent
read-only peer reviewed the prototype without finding a concrete defect.

The next discriminator is a per-resize wall-time trace joining configure receipt,
layout, update, full semantic publication, prepared drawing, swap and WM
acknowledgement. Baseline request-to-ack medians were 36.6–38.8 ms and draw
submission medians 12.0–12.3 ms. Independent medians cannot be subtracted to
attribute individual stages. Identify the serial work and repeated passes on
each actual new-size critical path before selecting another small hotspot.

[Bounded receipts and the rejected-source hash](../artifacts/resize-snapshot-97/manifest.json)
retain the full native-workload source/binary identities, every ABBA run and the diagnostic
baseline. [Issue #97](https://github.com/taliesin-ai/aurora/issues/97) remains open;
the original usable/60 Hz resize objective remains unfinished. This discarded
Linux-specific prototype was not run on macOS or Windows.

## Monotonic per-resize critical path (#97)

`nativeperf -runtime-trace PATH` (or `FLUIDUI_RUNTIME_TRACE=PATH`) now records Go
runtime regions only during the bounded measurement. Normal rendering has no
trace output. Linux `CLOCK_MONOTONIC` samples bracket the runtime's start/end log
events; the analyzer rejects incompatible clocks instead of converting wall
clocks. Native protocol records retain the original acceptance fields and add
monotonic timestamps, thread IDs and poll boundaries. Region names cover layout,
update, semantic snapshots and publication, text/effects/drawing, GPU submission,
and the hosted renderer's bind/frame/flush stages. Ebitengine changes live in the
owning preparation templates; measurements used generated overlays after exact
baseline-template correspondence checks. Prepared snapshots were not edited.

The original private-display full-gallery driver ran off/on/off with one frozen
Go binary. Off used the original native acceptance interposer; on added the
monotonic native observer and runtime tracing. New-size cadence was
15.86 / 15.88 / 16.67 Hz, process CPU 7.28 / 7.80 / 7.45 seconds, with host busy
30.6 / 16.4 / 22.5%. Different shared-host load prevents isolating observer cost.
These are diagnostic runs, not evidence of a performance improvement.

A second, finer trace plus CPU profile validated all 118 resize requests against
one matching new-size swap/acknowledgement each. Clock offset zero satisfied a
[-2369, 677] ns bracket; association checks account for that uncertainty. All
measured regions were on the same goroutine in this run. Exclusive mean wall
costs per request were:

| Stage | Mean wall time |
| --- | ---: |
| UI drawing tree / command generation | 11.69 ms |
| UI layout | 7.55 ms |
| Hosted `atlas.FlushCommands` | 7.42 ms |
| Detached semantic snapshot | 4.25 ms |
| Native semantic bridge publication | 1.88 ms |
| Effects (normally two calls) | 1.68 ms |
| Editor text preparation | 0.26 ms |

Every resized frame had one full layout, snapshot, publication and drawing pass.
The drawing/flush stages are larger targets than the rejected snapshot-storage
prototype. CPU samples independently place 0.84 of 7.50 seconds in command
flushing, including 0.59 seconds in `useProgram` and 0.46 in uniform updates.
Those inclusive CPU numbers overlap and must not be added. Numeric triangulation
was 2% of sampled CPU; assembly is not the indicated next step.

Request-to-counter-enqueue median was 46.53 ms. Observed poll-call median was
5.98 ms and swap-call median 0.56 ms. These independent medians cannot be added or
subtracted for attribution. Region durations include blocking/scheduling; the
analyzer reports coverage unions, cross-goroutine overlaps and unattributed gaps.
A swap call does not establish GPU completion or compositor presentation, and
poll duration does not reveal its wake reason. No input-to-photon claim follows.

Exact per-program uniform reuse was subsequently tested in the unchanged full
workload and rejected: it did not establish a repeatable resize improvement.
Only the opt-in observation-readiness instrumentation was retained.
[Uniform-cache results](../artifacts/resize-uniform-cache-97/manifest.json) record
the experiment. Tracing itself does not complete
[issue #97](https://github.com/taliesin-ai/aurora/issues/97) or the original
usable/60 Hz resize requirement.

[Trace usage and interpretation](../wailsui/cmd/nativeperf/resize_trace/README.md)
and [bounded receipts](../artifacts/resize-critical-path-97/manifest.json) retain
source/binary identities, all native runs, setup failures and validation results.

## Accessibility evaluation experiment (#97)

A later profile attributed 0.95 of 7.07 sampled CPU seconds to the semantic
snapshot. A prototype reused availability, bounds and transform calculations
within one node and one callback-free segment, with fresh evaluation after
provider, formatter, custom-element and tab-stop calls. It preserved providers,
publication, queued-action validation and the complete gallery workload.

Review exposed two indirect callback paths: projected modal visibility can query
an unrelated modal's live bounds, and an entering popup can query an external
anchor while computing its offset and scale origin. In both cases, the initial
prototype incorrectly advertised focus and activation after a bounds callback
made the control inert. Independent regressions passed the frozen baseline and
failed that prototype on both node state and callback order. The final prototype
conservatively bypassed reuse for overlay ancestry, global modal candidates and
live owner/ancestor rectangles; both regressions then passed.

The final release binaries used the same prepared dependencies and build flags;
the frozen baseline rebuilt byte-for-byte identically. An unprofiled ABBA run
used the original 18-second observation, 480 pointer moves over 8 seconds, and
40-resize / 120-scroll / 20-update / 3-deadline workloads:

| Run | New-size swaps/s | Host busy | Request-to-ack median | 40-resize wall time |
| --- | ---: | ---: | ---: | ---: |
| Baseline A1 | 16.86 | 28.3% | 39.38 ms | 1890 ms |
| Candidate B1 | 15.52 | 47.4% | 44.64 ms | 1946 ms |
| Candidate B2 | 16.35 | 31.8% | 41.67 ms | 1774 ms |
| Baseline A2 | 17.44 | 26.0% | 39.15 ms | 2506 ms |

All 529 resize requests had one matching acknowledgement with a new-size swap
at the expected dimensions; all eight native workload phases passed. Owned
builds and tests stopped during measurement, but unrelated shared-host work
continued. The varying load prevents attributing small timing differences to
the source change. The experiment did not demonstrate a resize benefit, so all
five production files were restored. No runtime cache remains. The two indirect
callback regressions are retained; the broader prototype-specific validation
fixtures remain with the uncommitted experiment receipts.

[Bounded evaluation receipts](../artifacts/resize-accessibility-eval-97/manifest.json)
record source/binary identities, negative controls and every measured run.
The retained regressions also pass as plain Go tests on actual macOS arm64 and
Windows amd64 hosts; this is not GUI or native-provider acceptance.
Issue #97 remains open. These private compositor observations establish neither
physical presentation timing nor the original usable/60 Hz resize objective.

## Editor resize preparation (#97)

Native editor preparation now measures rows directly when rendering is ready to
supply the real font metrics. It no longer first constructs provisional rows
that the same preparation immediately replaces. Input and accessibility reads
keep their provisional path, including editing between renderer replacement and
the next paint. For unchanged text/font, glyph-width map storage is reused;
every unique rune is still measured again, so this adds no persistent cache of
measurement values or renderer handles.

Twelve samples per case and variant, in ABBA order, used the real Cairo/Pango
renderer with Inter and alternating 180/360 widths. Direct preparation allocated:

| Editor text | Objects per resize, before → after | Bytes per resize, before → after |
| --- | ---: | ---: |
| Short | 4288 → 4160 | 86116 → 82209 |
| 32 paragraphs | 138304 → 133919 | 2772464 → 2662774 |

That is about 3% fewer objects and 4–4.5% fewer bytes in this preparation
workload. An input-before-paint control retains the original allocation counts,
because that path still needs provisional rows. Timing varied in both paths;
these samples do not establish a latency improvement or GPU performance result.

The unchanged full-gallery native ABBA workload passed all eight phases and all
517 request/acknowledgement/new-size matches. Baseline cadence was 18.77/16.27 Hz;
candidate cadence was 16.56/13.10 Hz. Host busy ranged 6.8–62.9%, with unrelated
work active despite pausing our builds/tests. These observations establish no
full-gallery resize win. Issue #97 remains open.

Fresh-layout, input, selection, composition and closed-renderer checks pass,
as do core/FluidUI/gallery race suites. Five native GPU test groups pass on
actual Linux, macOS and Windows, with 133/133 test nodes per host. Their
single-click timing prerequisites were separately corrected in
[issue #110](https://github.com/taliesin-ai/aurora/issues/110), retaining every
original selection and pixel assertion. A pre-existing combined line-number and
typography discrepancy was tracked separately in issue #111. Its later correction
recomputes the gutter after installing current typography and passes 24 focused
native transition cases on each of Linux, Mac and Windows; the historical resize
measurements above are unchanged. See the [typography fix receipts](../artifacts/editor-typography-111/manifest.json).

[Editor resize receipts](../artifacts/editor-resize-97/manifest.json) retain the
frozen source/binary identities, benchmark controls, native platform evidence
and original failed setup/fixture observations. No third-party implementation
was copied for this change.

## Full-gallery CPU and BBTree investigation (#97)

A later investigation tested actual Mygo live resizing, glyph-run caching,
inline parent-cache metadata, retained-rendering bypass and GDK frame pacing.
The full gallery costs about 39 ms of main-thread CPU per resize request versus
5 ms in a minimal view under the same native host. Neither cache candidate
demonstrated a repeatable full-gallery resize win at that checkpoint; both were removed. A later [live-heap study](resize-parent-cache-97.md) corrects the sizeof-only memory implication and retains parent-cache inlining for measured allocation savings, without claiming a cadence fix.
The original usable/60 Hz objective remains unfinished.

[Full investigation and limits](resize-investigation-97.md) distinguish actual
CPU clocks from wall traces, document the repeated post-paint semantic refresh,
and retain the Mygo stalls and failed controls. The native observer now emits
each JSON record with one append write to prevent inherited helpers from
interleaving stdio fragments. This trace repair is not a resize performance fix.
