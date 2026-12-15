# Measurement-scope reuse (#97)

Private measurement contexts reduce observed resize allocations by 12.77% and
resize CPU by 3.43%. New-size swap cadence remains about 19.79 Hz, and observed
resize tail latency is higher. This is a bounded allocation/CPU improvement;
the overall smooth-resize issue remains open.

## Measured target and lifetime boundary

A resize-phase allocation difference profile from `facf18b4f9` attributes
19.50 MB flat to `Renderer.MeasureWidget` and 14 MB to `withWidgetText`, including
its painting callers. The before/after GC endpoints exclude startup; 2177 kB of
profile-writing stacks are separately identified and excluded. This sampled
diagnostic selects a target; it is not a release timing result.

`MeasureWidget` now borrows a private context only when the existing
`GPUSynchronousScopes` promise accepts the exact backend instance, or the
renderer uses its private synchronous nil-GPU path. The context holds the
original Renderer/Widget, two results and callbacks bound once at construction.
Release clears source references and results. Nested active measurements borrow
distinct contexts. No Widget arguments are pooled and no custom UI measurer is
bypassed; there is no new public API.

Font family is resolved before entering its scope. Direction is resolved inside
that callback, so live mutations remain visible. Repeated, declined and panicking
scopes retain their order, result and restoration behaviour. Unknown/deferred
backends and accidentally inherited wrapper promises use the original helper
body; `withWidgetText` remains unchanged. Separating that fallback confines its
escaping named results/closures to the fallback branch.

## Original full-gallery A–B–B–A

Both binaries use the same `facf18b4f9` engine, including #111. The older `40ee…`
binary was not used as the control. The baseline has 1,587 nonstandard source
inputs; the graph comparison finds differences only in dispatch and the added
private pool. Module versions and build settings match.
Release timing used Linux NVIDIA/OpenGL, the original private KWin/Xwayland
driver and forty-resize/120-scroll workload, without profiling/readback or
task-owned builds/tests. All eight invocations passed their existing geometry,
acknowledgement, posted-update and deadline assertions. Unrelated shared-host activity remained.

| Run | Resize CPU ms | Resize allocation MiB | Resize p50 ms | Resize p95 ms | New-size Hz |
| --- | ---: | ---: | ---: | ---: | ---: |
| A1 | 1580.092 | 268.206 | 35.648 | 44.196 | 19.70 |
| B1 | 1572.377 | 234.811 | 36.630 | 58.612 | 19.71 |
| B2 | 1484.986 | 236.073 | 37.003 | 42.216 | 19.87 |
| A2 | 1585.770 | 271.628 | 36.424 | 42.916 | 19.88 |

Resize means change from 1582.931 to 1528.682 CPU ms and 269.917 to 235.442 MiB;
both candidates are below both controls. Scroll allocations fall 10.87%, while
scroll CPU changes only −0.35%. Border CPU changes +0.36% and new-size swap rate
19.7896 to 19.7911 Hz: no cadence improvement is established.

The mean of the two per-run resize p50s rises 2.17%. The mean of the two per-run
p95s rises from 43.556 to 50.414 ms (+15.75%); this is not a pooled p95. B1's
58.612 ms observation is retained alongside B2's 42.216 ms. There is no tail
latency or smoothness improvement claim and no demonstrated GC cause. These
private-compositor observations do not measure physical presentation or GPU
completion.

## Acceptance and evidence

Bounded counters remove approximately 96 bytes/three objects per synchronous
call after warmup; unknown-backend per-call allocations remain unchanged. The
added capability query's CPU cost was not isolated; one fixed 80-byte type-cache
allocation was observed in that counter. These checks do not substitute for the
full-workload results above.

Final no-overlay root/race suites each pass 1,450 tests with sixteen existing
skips and no failures. The cache-only frozen suite covers live lookup order,
repeated/declined scopes, delayed unknown/inherited/noncomparable callbacks, nested measurement, panic and
reset behaviour. Maintained tests use explicit expected traces and dimensions;
the reset test inspects only a reacquired owned pool lease.

Linux llvmpipe, actual Metal/M2 Pro and test-only D3D11 WARP each produce 32
byte-exact baseline/candidate gallery pairs across light/dark and 1×/2× cases,
with equal draw/primitive/upload counts and unchanged retained/full verification.
Native noactivation guards, five final state checks and owned-process cleanup
pass. Go/WASM focused semantics execute through the standard Node runner;
this is not a browser pixel claim. The materialized no-overlay hosted binary
matches measured candidate `c90d1f09…` byte for byte.

The [bounded manifest](../artifacts/resize-measurement-scope-97/manifest.json)
records source, binary, workload, compiler, native and maintained-test receipts.
Full frozen fixtures remain in cache. An early validation runner accidentally
retained the prototype overlay; its results are preserved as discarded evidence,
separate from final no-overlay acceptance.
