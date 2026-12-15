# Guarded parent walks (#97)

Eleven hot ancestor reads now use the existing guarded `parentOf` helper across eight files. The unchanged full-gallery ABBA measured **7.24% less process CPU for forty resizes** and 1.92% less for 120 scrolls. New-size cadence improved by a modest 2.52% in the sample means; the smooth-resize target remains open.

## Reusing the existing cache

The profile identified remaining string-map parent reads in drag clipping, layout transitions, accessibility visibility/editing state, splitter/carousel hit checks, combobox ownership, retained scroll offsets and theme inheritance. These callers already know the current Widget, so the existing exact-Parent/registry-generation/UI-owner guard can supply its parent without repeating the ID hash lookup.

The change preserves loop bounds, cycle handling, portal breaks, callbacks and registry/staging assignments. No index, cache or public API was added. `drawnScrollTotal` retains its initial raw read: the differential oracle caught that replacing it would change nil-input behaviour. Only its subsequent ancestor steps use the helper.

A concise permanent regression changes an ancestor's public Parent inside a clip callback, warms the resulting missing lookup, then adds that ancestor through `UI.Add`. The next clip must use the updated registry. The larger frozen-body differential oracle remains in cache; it compares all nine methods across normal/container cases, empty/missing parents, self-cycles, registry changes, detached copies, clones, UI owner changes and callback mutations.

## Original full-gallery ABBA

The measured release uses the complete gallery on NVIDIA RTX 4070 SUPER/OpenGL in the same private KWin/Xwayland session. Original ownership/readiness checks, warmup, 480 EIS moves over eight seconds, observation and final wait remain intact. Fixed phases retain forty resizes, 120 precise scrolls, twenty posted updates and three deadlines. All eight native phases passed; all **606** border requests matched new geometry, swap and acknowledgement.

| Run | New-size Hz | Host busy % | Resize process CPU ms | Scroll process CPU ms | Resize allocation MiB |
| --- | ---: | ---: | ---: | ---: | ---: |
| A1 baseline | 18.930 | 24.85 | 1861.477 | 3545.060 | 379.636 |
| B1 guarded | 18.791 | 24.26 | 1716.174 | 3493.570 | 386.134 |
| B2 guarded | 19.653 | 24.74 | 1741.581 | 3481.624 | 380.640 |
| A2 baseline | 18.571 | 25.57 | 1866.024 | 3566.906 | 384.252 |

Mean resize CPU was 1863.751 → 1728.878 ms (7.24% lower); scroll CPU was 3555.983 → 3487.597 ms (1.92% lower). Both candidate resize CPU samples were below both controls. Mean cadence was 18.750 → 19.222 Hz, with one candidate run slightly below its adjacent baseline. Resize allocation was 381.944 → 383.387 MiB, so this change does not establish an allocation reduction.

Task-owned builds, GPU jobs and benchmarks were quiet; unrelated shared-host activity remained. These are two runs per variant, with similar aggregate host utilisation, rather than an exclusive-machine guarantee. Timing excludes profiler/trace/readback work. Hz counts new-size swaps, excluding cached frames; it is not physical presentation or a 60 Hz result. This report keeps the [earlier inline-cache heap saving](resize-parent-cache-97.md) and its inconclusive cadence experiment separate.

## Source acceptance

- Normal root tests and race tests each pass **1434 top-level tests**, with 16 skips and zero failures, including the permanent callback regression.
- On verified Linux llvmpipe, the original and final full-gallery fixtures match **32/32 frames byte for byte**, and submission/primitive/upload counts match. The retained/full verifier passes with its existing tolerance unchanged.
- Actual Metal / Apple M2 Pro and Windows test-only D3D11 WARP / Microsoft Basic Render Driver each pass 18 selected semantic groups (30 nodes), including the callback regression, plus all 32 gallery frames across two themes and two densities.
- All 818 Go input hashes stayed frozen through native builds/runs; remote binary identities match. Owned processes were cleaned up, and the Windows Limited Interactive task was removed. These checks do not exercise physical dragging or establish remote performance.

The final release app rebuilt **byte-identically to the timed candidate** (`e7b8766a…`). Production changes are the reviewed eleven substitutions and one small regression; frozen original methods and raw-frame diagnostics remain cache-only. Static contract checks report an unchanged method signature; quality findings are historical churn and a Go test entry point reported as unused, not new runtime structure.

The [bounded manifest](../artifacts/resize-parent-walks-97/manifest.json) records source, release/native binary, ABBA, differential, Linux pixel and native receipt hashes. Large raw frames and logs remain in the referenced local cache. [Earlier investigation](resize-investigation-97.md), [batching](resize-batching-97.md), [polygon preparation](resize-polygon-97.md) and [inline allocation](resize-parent-cache-97.md) retain their own measurement boundaries.
