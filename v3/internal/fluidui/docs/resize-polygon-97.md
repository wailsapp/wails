# Clipped polygon preparation (#97)

The full-gallery resize target remains unfinished. This change removes polygon
tessellation and geometry generation when an ordinary GPU clip proves that the
entire polygon is outside the visible area. It does not omit widget painters,
application callbacks, recorded polygon arguments or accessibility work.

It follows the accepted [mixed batching change](resize-batching-97.md).
[The full resize investigation](resize-investigation-97.md) records the larger
layout, drawing and semantic costs that remain.

## Drawing and retained reveal

Previously, `Backend.Polygon` always triangulated each finite path and generated
its antialiasing fringe, even when it was completely outside a scroll clip.
The new path first checks a conservative physical bounding box. Transformed,
projected and outside clips retain the existing shader path when rejection
cannot be proved.

A rejected polygon still records its original points and colour. Its raw ink
uses the same float32 fringe positions and one-pixel expansion as normal drawing,
so retained scrolling can reveal the recorded shape. Valid concave, sharp and
knob paths preserve this box exactly.

A finite invalid path can conservatively retain a box without being tessellated.
When retained movement first makes that polygon visible, the existing
triangulator validates it. An invalid result restores empty raw and clipped ink,
preserving the existing `ReuseCheck` comparison with a fresh drawing. Validation
is deferred until reveal; it is not added to every resize. Short or nonfinite
arguments retain their original empty drawing.

## Isolated measurement

The fixture prepares a recorded 130-vertex annular polygon using the actual GPU
backend's dry recording path, including raw ink. It measures CPU preparation,
without GPU rendering, native resizing or presentation.

ABBA order, `GOMAXPROCS=1`, six 300 ms samples per case in each process, gives
twelve samples per case and variant:

| Visibility | Original median µs | Candidate median µs | Bytes/op, original → candidate | Allocations/op |
| --- | ---: | ---: | ---: | ---: |
| No clip | 126.3 | 125.8 | approximately 2134 → 2134 | 2 → 2 |
| Visible inside an ordinary clip | 126.2 | 124.7 | approximately 2134 → 2134 | 2 → 2 |
| Completely outside an ordinary clip | 124.7 | 8.1 | approximately 2134 → 0 | 2 → 0 |

The excluded path is about 15.4 times faster in this fixture. These samples show
no visible-clip penalty; their small visible-path timing differences are not
claimed as improvements. The initial two-case benchmark omitted the visible
inside-clip control, so it was extended and rerun. Both sets of receipts remain.

The preceding mixed-batching baseline rebuilt byte-for-byte identically before
the polygon comparison. Source and binary identities are retained in the
[bounded manifest](../artifacts/resize-polygon-97/manifest.json).

## Verification

Focused checks cover exact raw ink and recorded arguments, concave and annular
paths, sharp fringes, large float32 coordinates, transformed/projected/outside
clips, portal callbacks, malformed geometry and invalid retained reveal.

The invalid-reveal regression passes the original code and complete candidate.
Combining new polygon rejection with the original reveal code deliberately fails
that regression; the reveal validation is necessary.

On verified Linux llvmpipe, all 24 retained-reveal versus fresh-frame cases match
RGBA bytes exactly, covering both themes, 1×/2× density, valid and invalid paths.
The complete native gallery's resize/scroll retained-frame test also passes:
all 32 captured frames match the accepted mixed-batching reference byte-for-byte.
Those checks use the final production code; later fixture edits only add the
visible-clip benchmark control and malformed-input assertions.

Final-source native acceptance also passes on real macOS Metal / Apple M2 Pro
and Windows D3D11 WARP / Microsoft Basic Render Driver: eleven selected groups,
128 test nodes per host, zero failures or skips. These cover mixed batching,
polygon clipping, invalid reveal and exact-pixel fixtures. Owned processes and
the Windows Limited Interactive task were cleaned up. This is rendering
acceptance, not Windows hardware-GPU performance or physical border dragging.

Ordinary GPU-backend tests pass 115 top-level tests (588 passing nodes), with
four skipped tests. A further verified Linux llvmpipe retained/reuse selection
passes eight groups and 101 test nodes, with zero skips.

## Full-workload boundary and rejected follow-up

The first full-gallery polygon ABBA results are noisy and inconclusive. The
isolated tessellation improvement is not evidence that the whole application
now resizes at 60 Hz. Issue #97 remains open; the original callbacks, geometry,
acknowledgement checks and complete gallery remain the end-to-end gate.

The final combined ABBA compares the original pre-batching renderer with mixed
batching plus polygon rejection, using the unchanged full gallery and original
border/fixed workloads. All eight native invocations pass; all 487 resize
requests match the intended geometry, new-size swap and acknowledgement.

| Run | New-size Hz | Submission p50 ms | Fixed-resize CPU ms | Border host busy |
| --- | ---: | ---: | ---: | ---: |
| Original A1 | 16.109 | 11.901 | 2092.875 | 15.5% |
| Combined B1 | 16.530 | 11.106 | 1905.901 | 32.6% |
| Combined B2 | 16.481 | 10.700 | 2206.657 | 24.8% |
| Original A2 | 11.762 | 15.374 | 2396.177 | 55.4% |

Mean cadence is 13.936 → 16.506 Hz (+18.44%); the mean of submission medians is
13.637 → 10.903 ms (−20.05%). Fixed-resize process CPU is 2244.526 → 2056.279 ms
(−8.39%), with allocations 386.84 → 380.40 MiB. Scrolling CPU does not improve:
3716.6 → 3760.9 ms over 120 precise scrolls.

These are bounded shared-host observations, not source-only guarantees. The
loaded final baseline affects the means; all four rows remain in the report.
Submission duration is elapsed wall time, acknowledgement ends at counter
enqueue, and neither establishes GPU completion or physical presentation. This
comparison measures the two changes together and does not turn the earlier
polygon-only ABBA into a demonstrated cadence improvement. Approximately 16.5 Hz
still does not satisfy the original usable/60 Hz resize target.

A cache-only follow-up packed the shader's uniform inputs to reduce submission
overhead. It passed its focused pixel feasibility checks, but the full-gallery
ABBA did not demonstrate a benefit: mean new-size cadence was 17.20 Hz for the
culled baseline and 14.36 Hz for the packed candidate; mean fixed-resize CPU was
1908 versus 1993 ms. Shared-host busy ranged from 20.2% to 62.8%, so these are not
source-only slowdown measurements. All eight native invocations passed and all
504 resize requests matched their geometry, swap and acknowledgement. The packed
prototype remains outside production. Its original run summaries and binary
identities are referenced by the manifest.

Static review retains the reported `copyRange` complexity increase (54 → 58)
for its local invalid-reveal guard. The manifest links that decision and the
name-based test-gate limitations; no clean static-gate result is claimed.
