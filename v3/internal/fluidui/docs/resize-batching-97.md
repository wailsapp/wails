# Mixed glyph/shape batching (#97)

This is the first retained full-workload improvement from the [resize investigation](resize-investigation-97.md). On the measured Linux gallery, ABBA means improved new-size frame cadence by **7.00%**, reduced draw-submission elapsed time by **7.86%**, and reduced CPU for forty fixed resizes by **2.78%**. The resize target remains open: approximately 18.46 new-size frames/s still falls short of smooth resizing.

## What changed

Adjacent shape and glyph draws can now share one ordered GPU batch when they use the same owned glyph page. Previously, every shape/texture alternation flushed the batch. Paint calls, primitive order, layout, input, accessibility and retained-frame semantics are unchanged.

Glyph pages use Ebitengine's `Unmanaged` allocation so their source origin stays zero. Managed atlas images can shift source coordinates, which also encode shape-local coordinates; arbitrary textures therefore remain isolated from mixed shape batches. Existing page count and dimensions stay bounded. Texture vertices carry an explicit negative mode flag; ordinary shape coverage and clipping retain their existing equations. Motion rendering keeps its existing shader.

## Full-gallery ABBA measurement

On 2026-11-02, the unchanged original workload ran on a private KWin/Xwayland session with verified NVIDIA RTX 4070 SUPER/OpenGL. Each border run retained ownership/readiness checks, a 2.5-second warmup, 480 EIS pointer moves over eight seconds, 18-second observation and final wait. Cached swaps do not count as new-size frames. The fixed workload retained forty resizes, 120 precise scrolls, twenty posted updates and three deadlines. All eight native invocations passed; all **571** border requests matched the new geometry, swap and acknowledgement.

| Run | New-size Hz | Submission p50 ms | Ack p50 ms | Border CPU s | Fixed resize CPU ms | Fixed resize wall ms | Host busy % |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| A1 baseline | 17.027 | 12.150 | 38.453 | 7.40 | 1935.743 | 1873.281 | 13.95 |
| B1 mixed | 18.501 | 11.011 | 35.131 | 7.22 | 1838.227 | 1722.278 | 11.67 |
| B2 mixed | 18.424 | 11.405 | 37.359 | 7.87 | 1899.097 | 1709.914 | 9.92 |
| A2 baseline | 17.481 | 12.179 | 38.519 | 7.44 | 1908.355 | 1670.957 | 16.31 |

Mean new-size cadence was 17.254 → 18.462 Hz; the mean of submission medians was 12.164 → 11.208 ms; fixed-resize CPU was 1922.049 → 1868.662 ms. Draw-submission spans are elapsed wall-clock time, not thread CPU time. Only fixed-resize CPU is process CPU; acknowledgement ends at counter enqueue. Neither establishes GPU completion or physical presentation.

Task-owned builds, tests and GPU jobs were idle throughout timing. Unrelated shared-host activity remained, and both candidate runs had lower host utilisation. These are bounded observations from two runs per variant, not an isolated-machine guarantee or a framework ranking. Fixed-resize wall time did not improve consistently; border process CPU increased on average from 7.420 to 7.545 seconds as throughput changed. Resize allocations were essentially unchanged (387.906 → 388.523 MiB), and scrolling does not establish a consistent latency improvement.

A separate full-gallery diagnostic counted **3764 → 3040 steady submissions (19.2% fewer)** across 32 frames. Including uploads, submissions were 5980 → 5088. Primitive and texture-upload counts matched exactly, so the reduction comes from batching rather than omitting work. Diagnostic readback was excluded from timed runs.

## Correctness and native acceptance

- The shader fixture compares **64 cases byte-for-byte against unchanged legacy shaders**, plus an exact fractional gallery-shape case. It covers shapes, texturing, clipping, origins, filtering, density and overlapping order.
- The retained integration fixture matched **72/72 baseline frames byte-for-byte** across six densities and both themes, including resize and partial updates.
- The full-gallery retained/full verifier passed **32/32 frames** with its existing tolerance unchanged.
- Real macOS **Metal / Apple M2 Pro** and Windows **D3D11 WARP / Microsoft Basic Render Driver** passed all five selected test groups: 81 test nodes per host, zero skips/failures. Windows used a Limited Interactive task in the user's session; owned processes and task were cleaned up. This accepts native shader/render-target behaviour, not physical border dragging, Windows hardware-GPU performance or remote performance.

Broader checks recorded 110 passes / four skips in ordinary tests and 154 passes / six skips in GPU pixel tests. Two browser-opacity test groups failed, reproducing exactly the frozen baseline’s 173 failing node IDs and RGBA messages, with zero added failures or changed messages. These pre-existing failures remain unresolved; this is not an all-green suite claim.

The full gallery is **not byte-identical to the baseline**: 18/32 frames matched exactly; the other fourteen differed at 1–13 antialiased pixels per frame, with maximum channel difference two. Repeating the baseline was 32/32 exact. Allocation-only and separate-batch controls were also 32/32 exact; the inline and helper shader variants produced identical results. All 26 sampled affected primitives had identical submitted vertex bits, clip uniforms, target, origin and multiplicity. These controls isolate the small difference to the mixed GPU program/batch rasterisation path, consistent with rounding, rather than changed geometry. No tolerance was raised and no exact-gallery claim is made.

## Evidence

The [artifact manifest](../artifacts/resize-batching-97/manifest.json) records source, fixture, binary and receipt hashes, including the fixture revision used for remote acceptance before its later test-only refactor. Raw timing, pixel and native logs remain in the local cache paths recorded there; generated binaries and large logs are not source artifacts. The earlier rejected parent-lookup and glyph-run-cache prototypes remain documented in the [historical investigation](resize-investigation-97.md).

The subsequent [clipped polygon report](resize-polygon-97.md) records work avoided
before tessellation, invalid retained-reveal controls and the combined native
acceptance. Its isolated benchmark is separate from full-gallery resize results.
