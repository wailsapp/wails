# Resize CPU and allocation reductions (#97)

These changes reduce measured CPU and allocation costs while preserving callbacks, rendering and semantic publication. The continuous-resize target remains open: the matched Linux drag workload still produces about twenty new-size frames per second.

## Changes and contracts

- Document text measurement uses immutable text/font parameters when `UI.SetRendererMeasurer` installs the built-in renderer. Direct assignments and custom callbacks retain the fresh, retainable Widget argument. Recognition checks the private binding's complete reflected callback value, not its code address. This representation check is verified on Go 1.26.5; a mismatch takes the original path. A weak binding avoids retaining a replaced renderer; an unavailable binding also takes the original path. Font/direction scopes, live callback replacement, nil handling and the bounded per-pass cache retain their behavior.
- Drawing borrows transient display copies only for synchronous backends. `GPUSynchronousScopes` requires the exact queried backend instance to promise callback completion; wrappers do not inherit permission accidentally. Unknown or deferred backends retain fresh snapshots. Nested draws borrow separate objects, and release clears references even after panic. Custom measurement arguments are never pooled.
- Accessibility visibility combines inert/hidden ancestor queries without caching across providers. Visibility and resizable checks preserve their ordering, including malformed-state panic behavior.
- The macOS adapter caches process-lifetime Objective-C selector IDs. Cold registration happens outside the Go cache lock; concurrent duplicate interning is safe. Message signatures, generic dispatch, native setters, snapshots and notifications remain unchanged.

The phase-subtracted Linux allocation diagnostic sampled 400.96 MB during resizing plus its profile endpoint overhead. Markdown and rich-text document measurement account for approximately 26.7% of those sampled bytes. Startup cloning from the earlier cumulative profile is not attributed to resizing. On Mac, a separate resize-only CPU profile attributes 55.2% cumulatively to accessibility publication and 15.3% to selector registration; these overlap. Neither diagnostic runs during release timing.

## Matched release workloads

Both comparisons use A–B–B–A order, standard Go 1.26.5 builds and unchanged workload assertions. Linux tests the first three changes together on NVIDIA/OpenGL under private KWin/Xwayland. Mac tests selector caching alone on hardware Metal / Apple M2 Pro. Their percentages must not be added or treated as a final combined Mac measurement.

| Workload | Process CPU ms, A → B | Allocation MiB, A → B |
| --- | ---: | ---: |
| Linux, forty resizes | 1747.047 → 1654.615 (−5.29%) | 383.611 → 267.272 (−30.33%) |
| Linux, 120 precise scrolls | 3202.010 → 3081.751 (−3.76%) | 544.014 → 458.230 (−15.77%) |
| Mac, forty resizes | 2173.455 → 1811.991 (−16.63%) | 697.575 → 599.865 (−14.01%) |
| Mac, 120 precise scrolls | 5799.928 → 4706.562 (−18.85%) | 1669.270 → 1373.928 (−17.69%) |

Each candidate resize/scroll CPU sample is below both corresponding controls. Linux fixed runs retain forty acknowledged resizes, 120 scrolls, twenty posted updates and three deadlines. The separate external-border runs retain readiness, 2.5-second warmup, 480 pointer moves over eight seconds and the original observation/tail periods. Every resize request matches a correctly sized repaint/swap/acknowledgement. Mean new-size cadence changes only from 19.35 to 19.66 Hz; active process CPU falls from 7.37 to 6.99 seconds. Host busy averages 5.49% for controls and 5.14% for candidates; unrelated shared-host activity remains. This establishes lower CPU cost, not smooth resizing or physical presentation latency.

Mac runs retain the same forty/120 resize/scroll updates and repaints. Resize acknowledgement p50 averages 48.349 → 39.781 ms; drawing submission is essentially unchanged. Each run qualifies foreground ownership before the conservative first-resize boundary, with the initial idle prefix excluded. All four runs restore foreground/source/private state with five fresh checks and remove owned application/controller processes. No input, source switching or settings changes occur. The earlier [controller failures and recovery](resize-native-hardware-97.md) remain recorded separately.

## Validation and evidence

The combined portable changes pass 1,445 root tests and the same suite under race detection, with sixteen existing skips; all 284 widget-family tests pass. Thirty-two Linux gallery frames are byte-exact against the frozen baseline, with matching submissions/primitives/uploads and the unchanged retained/full verifier. The source materialized in the task worktree rebuilds to the exact measured Linux binary hash. Selector caching separately passes concurrent race tests and all thirty native macOS adapter tests, including text, outlines, focus, notification payloads and object identity.

Final combined source also passes twenty focused semantics tests, the stock backend capability check, all thirty AppKit adapter tests and 32 byte-exact prior/final frames on Mac Metal. Continuous foreground/source/private guards and five final checks pass, with no owned processes remaining.

Windows passes the same twenty semantics tests, stock capability check and 32 byte-exact prior/final frames on verified D3D11 WARP; drawing counts also match. This establishes native correctness, not final hardware performance. Its first launcher attempt stopped on a foreground guard failure whose exact historical cause is unproven. A separate no-window child control validates stream draining, exit handling and unchanged foreground/layout state; the corrected launcher then passes all tests and five final state checks. The original failure is retained, and no old foreground state is forced back. Both platforms remove owned processes/tasks.

The WASM browser gallery passes editing in both themes before and after an explicit viewport resize installs the typed measurer. Six WebGL loss/restoration cycles pass: four full-screenshot comparisons are exact, and the remaining cycle per theme checks focused selection and Undo/Redo. Eight focused binding/lifetime tests execute successfully in Go/WASM under Node. These browser-driver checks do not establish native OS IME acceptance. The first runner stopped after its successful build because Go's file metadata reader does not support WASM; the corrected runner reuses that exact bundle and retains the earlier failure receipt.

Static review retains three explicit quality findings: the exact-backend compatibility guard adds three branches to `drawControl`, and UI/accessibility changes flag recent churn. They are accepted for the callback lifetime guarantee and measured work; the quality tool is not reported as clean. Its broad, ambiguous call graph also reports untested downstream paths; actual test receipts define the acceptance scope.

The [bounded manifest](../artifacts/resize-cpu-97/manifest.json) records frozen source, overlays, diagnostic profiles, binaries, workload reports and validation receipts. The [comparison data](../artifacts/resize-cpu-97/measurements.json) retains per-run Linux results and the independent Mac selector comparison. The overall issue remains open.
