# Resolved flex-style reuse (#97)

Reusing one freshly resolved child style reduces measured gallery resize CPU by
2.34% and scroll CPU by 2.38%. It does not improve new-size swap cadence.
The smooth-resize target remains open.

## Change and profile provenance

Three resize-only profiles from engine `c5a87ba339` contain 4.66 sampled CPU
seconds. `flexStyle` accounts for 300 ms cumulatively, including 120 ms flat.
The profiles remain under `post-cpu-fixes-97/`; these are diagnostics, separate
from release timing.

`flexItems` already resolves each child's style before calling `intrinsic`,
which previously resolved it again. No callback runs between those two reads.
The private `intrinsicStyle` helper accepts that existing snapshot. Other
intrinsic queries still resolve a fresh style. Measurements, callback order,
original Widget arguments and aspect-ratio arithmetic remain unchanged.
Callbacks can mutate styles: the current query keeps its captured dimensions,
while the next sibling and next query observe their newly resolved values.
There is no persistent style cache or measurement-argument pooling.

## Unchanged full-gallery comparison

An A–B–B–A sequence ran the original external-border driver and fixed native
workload for each binary: eight invocations, all original assertions passing.
Fixed phases retain forty acknowledged resizes, 120 toolkit scrolls, twenty
posted updates and three deadlines. Linux used NVIDIA/OpenGL through the
private KWin/Xwayland session. Task-owned builds/tests were quiet; unrelated
shared-host work remained. No profiler or pixel readback ran during timing.
These private-compositor observations do not measure physical presentation or
GPU completion.

| Run | Resize CPU ms | Scroll CPU ms | Resize allocation MiB | New-size Hz |
| --- | ---: | ---: | ---: | ---: |
| A1 | 1614.953 | 3199.678 | 271.644 | 19.83 |
| B1 | 1604.790 | 3153.529 | 272.580 | 19.07 |
| B2 | 1583.777 | 3118.433 | 272.685 | 19.84 |
| A2 | 1649.883 | 3225.151 | 267.195 | 19.95 |

Resize CPU means fall from 1632.418 to 1594.284 ms; scroll CPU from 3212.415 to
3135.981 ms. Both candidates are below both controls in those phases. External
border CPU means fall from 7.085 to 6.905 seconds, but new-size cadence changes
from 19.89 to 19.46 Hz. This is a bounded CPU improvement, not a smoothness fix.

Resize allocation means rise from 269.419 to 272.633 MiB (+1.19%). Compiler
analysis shows the style pointer does not escape, and the same 7,351 allocation
sites exist before and after the change. Separate warmed counters, with one P
and GC disabled, report identical bytes/objects per query in both rounds:
intrinsic 6504/31, flex items 5816/19, and synthetic Layout 2032/35. These checks
find no structural added style allocation. They do not establish why the full
gallery allocation total rose; a particular pool or GC effect is not proven.

## Acceptance and retained evidence

Candidate root/race suites each pass 1,447 top-level tests with sixteen existing
skips; those suites include cache-only differential tests. The frozen oracle
checks 7,776 float-bit/style/flow cases and six live-callback modes. The maintained
87-line regression uses explicit expected dimensions and callback traces for
self mutation, next-sibling changes, reparenting, nested reentry and retained
original Widget identity. It passes on the prior engine and candidate.

Linux llvmpipe, actual Mac Metal/M2 Pro and Windows test-only D3D11 WARP each
produce 32 byte-exact prior/candidate gallery frame pairs, covering both themes
at 1×/2× with unchanged retained/full verification and equal draw/primitive/upload
counts. Native state guards remain unchanged; owned processes/tasks are cleaned
up. The materialized maintained test also passes in actual Go/WASM execution
through Go 1.26.5's standard Node runner. That check covers pure layout semantics.

The materialized hosted binary is byte-identical to measured candidate
`40ee172f…`. Frozen engine copies stay in cache, outside maintained source.
The [bounded manifest](../artifacts/resize-style-97/manifest.json) records exact
source, binary, profile, test and receipt hashes.

A separate font-measurement locality diagnostic counted 437,609 calls and
437,462 existing-map hits; 251,518 calls fell outside the eight most recent keys.
No extra front cache was adopted. These counters are diagnostic evidence, not
a timing comparison or a replacement for the accepted source-local change.
