# Inline parent-cache allocation (#97)

FluidUI now stores guarded parent-lookup metadata inside each Widget, removing its separately allocated cache object. This is retained as a measured allocation/locality improvement. **The full-gallery ABBA did not demonstrate better resize cadence; the resize target remains open.**

## Scope and guards

The cache still requires the exact public `Parent` string, registry generation and numeric UI owner to match. Nil widgets, roots, missing parents, registry edits, detached copies, multiple UIs and reparenting during callbacks retain their existing behaviour. Root conversion, removal, replacement and both clone helpers clear the complete cache value, releasing its references. No ordered tree, renderer bypass, painter omission or accessibility change is involved.

The current-source resize CPU profile identified `parentOf` as the largest Go method by flat samples: 0.36/7.09 seconds (5.08%), or 0.51 seconds inclusive (7.19%). This selects the target; it does not predict an equivalent application speedup. The [earlier eight-link lookup experiment](resize-investigation-97.md#bbtree-tested-applicability) improved a distributed lookup workload by 17–29%, while combined geometry/visibility queries were roughly unchanged. Those isolated results remain scoped to that experiment.

## Live heap and allocation classes

The earlier 32-byte Widget size increase was not a net-memory measurement. On the measured Linux amd64 Go build, Widget grows from 1592 to 1624 field bytes, but **both allocate in the same 1792-byte class**. Direct `runtime.MemStats.BySize` counters show warmed pointer caches add one 48-byte-class allocation each; inlining removes those allocations without increasing Widget allocation size.

The heap study used actual Widget objects registered through `UI.Add`, ten lifecycle populations, 4096 and 16384 originals, and ABBA order: **80 independent test processes**. Each process took two GCs before and after construction, kept its complete UI/widget/copy population live, and measured retained HeapAlloc/HeapObjects separately from construction TotalAlloc/Mallocs. Both variants used `GOMAXPROCS=2`; registry and ID storage are included. These are representative lifecycle populations, not a survey of live-gallery composition.

| Population, 16384 originals | Baseline live MiB | Inline live MiB | Approximate objects removed |
| --- | ---: | ---: | ---: |
| Roots / cold children | 29.352 | 29.352 | 0 |
| Warm hits / warm missing-parent lookups | 30.102 | 29.352 | 16384 |
| 20% roots, 20% cold, 60% warm | 29.802 | 29.352 | 9830 |
| Warm originals plus shallow copies | 58.227 | 57.477 | 16384 |
| Warm originals plus cold clones | 58.227–58.230 | 57.477 | 16384 |
| Warm originals plus independently warmed clones | 58.981–58.983 | 57.481 | 32768 |

Both element and edit clone helpers were measured. Shallow copies share the baseline cache; clone helpers clear it, and warmed clones resolve in another UI. The clear slope is approximately **48 retained bytes and one object saved per warm lookup cache**: about 2.49% of the fully warmed original population's heap. Small GC/pool bookkeeping differences are not per-widget conclusions. This establishes neither GC-CPU savings nor identical allocator behaviour on every architecture/toolchain.

## Unchanged full-gallery ABBA

The original Linux RTX 4070 SUPER/OpenGL, private KWin/Xwayland workload retained readiness/ownership checks, warmup, 480 EIS moves over eight seconds, observation and final wait. Fixed phases retained forty resizes, 120 precise scrolls, twenty posted updates and three deadlines. All eight native invocations passed; all **569** border requests matched the intended new geometry, swap and acknowledgement. Task-owned jobs were quiet; unrelated shared-host work remained.

| Run | New-size Hz | Host busy % | Draw-submission p50 ms | Fixed resize CPU ms | Fixed resize allocation MiB |
| --- | ---: | ---: | ---: | ---: | ---: |
| A1 baseline | 18.239 | 27.82 | 10.997 | 1940.821 | 384.418 |
| B1 inline | 16.398 | 27.79 | 10.777 | 1908.377 | 380.009 |
| B2 inline | 18.459 | 28.87 | 10.274 | 1872.354 | 379.784 |
| A2 baseline | 18.192 | 28.51 | 10.571 | 1901.075 | 384.396 |

Mean resize allocation fell 384.407 → 379.896 MiB (1.17%); mean fixed-resize process CPU fell 1920.948 → 1890.365 ms (1.59%) in these samples. Cadence averaged 18.216 → 17.428 Hz, with one slower inline run despite similar aggregate host utilisation. **There is no demonstrated cadence improvement.** Two runs per variant do not establish a universal CPU benefit or explain that run's slowdown. Draw-submission spans are elapsed wall time, not thread CPU; no result measures physical presentation or ranks frameworks.

## Validation and evidence

Normal root tests and race tests each passed 1433 top-level tests with 16 skips and zero failures. Existing mutable-parent, registry, callback, copy and clone regressions pass; cache-clear assertions check the complete zero value. Contract analysis reports the method signature unchanged and no incompatible callers. The quality check reports only five historical churn findings against its zero baseline, with no new structural findings.

Actual macOS Metal / Apple M2 Pro and Windows test-only D3D11 WARP / Microsoft Basic Render Driver each pass all four parent semantic tests and the full-gallery fixture's 32 retained/full frames across two themes and two densities, including resize, scroll and reduced-motion changes. All 818 Go source hashes remained frozen across builds/runs; remote binary hashes matched. The Windows Limited Interactive task was removed and both hosts had zero owned processes afterward. These checks do not establish physical-input behaviour, remote performance or byte-identical output between different binaries.

The [bounded manifest](../artifacts/resize-parent-cache-97/manifest.json) records the profile, heap/allocator, ABBA, test and native receipt hashes and local cache paths. Large logs and binaries remain outside source control. The [historical investigation](resize-investigation-97.md) preserves earlier failed timing experiments; [batching](resize-batching-97.md) and [polygon preparation](resize-polygon-97.md) retain their separate evidence.
