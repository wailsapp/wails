# Matched FluidUI update workloads

`bench/updates` compares two original implementations of the same FluidUI workload:
explicit imperative widget updates and optional scoped reactive bindings. No
external toolkit implementation or code is used, and these measurements do not
support a speed comparison with another toolkit.

Both modes create 256 text cells in a 16 × 16 grid, at a fixed 1024 × 640 logical
viewport. Each sparse update increments sixteen distinct cells at indices
`(tick*17 + j*13) % 256`. Text has four digits, wrapping at 10,000; layout,
typography, theme, and values are identical. Equal-write cases repeat existing
values. Both implementations suppress equal values before formatting or
invalidating. The imperative path already knows exactly which cells changed;
this measures reactive bookkeeping against an efficient explicit baseline.

One benchmark operation is one batch of sixteen writes. Update-only benchmarks
include value formatting, widget mutation, and invalidation; reactive mode also
includes graph settlement. Construction and final checksum validation are outside
the timer. `BenchmarkUpdatesWithLayout` adds one full layout call to every batch,
including equal-write batches, to isolate the layout contribution. The headless
layout uses fixed cell sizes and no native text-measurement callback.

```sh
go test -buildvcs=false ./bench/updates -run='^$' -bench=. -benchmem -count=5
```

The parity test checks displayed values and checksum after every one of 300 ticks,
checks sixteen invalidations per changed batch, and checks zero invalidations for
equal writes. Both modes retain the same widget objects throughout the run.

## Live rendering

Each live process requests and verifies the platform's hardware renderer, uses
the same embedded Manrope font at scale 1, enables vsync, and updates at 60 ticks
per second. It applies one batch per repainted frame. The first 60 repaints warm
the font and renderer caches; the following 180 are measured. Initialization,
compilation, window startup, warmup, and final checksum validation are excluded
from the reported CPU timings. New processes give each mode independent caches.

```sh
go run -buildvcs=false ./bench/live -mode imperative
go run -buildvcs=false ./bench/live -mode reactive
```

The unified `fluidui bench -live -count 5` runs CPU benchmarks and repeats live
processes in alternating mode order. JSON contains actual device evidence,
warmup/measured counts, a state checksum, CPU update p50/p95 in nanoseconds,
frame-submission timing, backend submissions, and retained whole/partial counts.
`frame_stats.RepaintedPixels` is the total damage area the renderer repainted,
not a hardware bandwidth measurement. `backend_submissions.DrawCalls` counts
FluidUI submissions; the driver may batch these further.

CPU update timing covers the sixteen model writes and reactive settlement.
`frame_stats.DrawP50` and `DrawP95` cover CPU drawing submission, including layout
and retained recording/replay. They exclude GPU completion, window-system
presentation, and compositor work. These are not input latency, GPU execution,
power, or throughput-at-saturation measurements.

Run pixel correctness separately, because whole-frame verification adds GPU
readback and substantially changes timing:

```sh
go run -buildvcs=false ./bench/live -mode imperative -warmup 30 -frames 60 -verify
go run -buildvcs=false ./bench/live -mode reactive -warmup 30 -frames 60 -verify
```

The verifier fails the command if a retained frame differs from a full redraw.
Use the default commands without `-verify` for timing, and compare checksums and
damage counts before interpreting timing differences. Run serially on the same
machine with the same display settings and background workload. Results from
different hosts, DPI settings, frame counts, or verification modes are not matched.

## Recorded run: 2026-10-28

The implementation checkout based on `dfa4e55f03` was measured after the final
reactive settlement guard fix, with Go 1.26.5, Linux amd64, kernel
`7.2.9-ogc3.1.fc44.x86_64`, and an AMD Ryzen 9 3950X (32 logical CPUs;
benchmark suffix `-32`). Live device evidence identified OpenGL on an NVIDIA
GeForce RTX 4070 SUPER, with `software=false` and `verified=true`. These are
development-machine observations, not a controlled laboratory performance claim.

The command was `go run -buildvcs=false ./cmd/fluidui bench -live -count 5`.
CPU benchmarks used Go's default one-second target and five repetitions. Values
below are medians across repetitions; each operation still means sixteen writes.

| CPU workload | Imperative time/op | Reactive time/op | Imperative bytes / allocations | Reactive bytes / allocations |
| --- | ---: | ---: | ---: | ---: |
| Sparse updates only | 3.413 µs | 14.732 µs | 249 / 31 | 3,574 / 68 |
| Equal writes only | 26.75 ns | 71.19 ns | 0 / 0 | 0 / 0 |
| Sparse updates + full layout | 2.099 ms | 2.168 ms | 543,536 / 1,990 | 547,034 / 2,028 |
| Equal writes + full layout | 2.085 ms | 2.115 ms | 542,346 / 1,974 | 542,344 / 1,974 |

The five sparse update-only samples ranged from 3.258–3.493 µs for imperative
updates and 14.620–15.045 µs for reactive updates. Both emitted exactly sixteen
invalidations per changed batch and zero for equal writes. The reactive API adds
bookkeeping and allocations to this already selective imperative implementation;
these results give no basis to describe it as an update-speed improvement.

Live processes alternated order between repetitions, with 60 warmup and 180
measured repaints per process. The table reports the median of the five
per-process percentiles, rather than pooling frames from different processes.

| Live CPU measurement | Imperative | Reactive |
| --- | ---: | ---: |
| Update p50 | 7.003 µs | 24.537 µs |
| Update p95 | 11.031 µs | 40.808 µs |
| Draw submission p50 | 1.411 ms | 1.389 ms |
| Draw submission p95 | 1.642 ms | 1.659 ms |

Per-process draw p50 ranged from 1.343–1.416 ms for imperative and
1.381–1.433 ms for reactive. Those overlapping observations do not establish a
rendering-speed difference. Every live run reported the same final checksum
`9730955203333635429`, 180 partial repaints, no whole repaints in the measured
window, 9,776,372 repainted pixels, 4,265 FluidUI backend submissions, and eleven
new texture uploads. The matching widget-state checksum and damage/submission
counts show the same retained state and recorded renderer work in this workload;
the checksum does not compare rendered pixels between modes.

Separate verification runs used 30 warmup and 60 measured repaints per mode.
Both checked all 60 measured retained frames against whole redraws with zero
differences and matching final checksum `3456330771493577701`. Their timing was
excluded from the table because verification includes readback. The counter
interaction selftest also passed on this device and produced a 640 × 420 PNG;
this establishes synthetic interaction and rendering, not OS input or screen-reader
acceptance.

## Rectangle vertex packing (Go assembly)

Measured 2026-11-01 on Linux/amd64, AMD Ryzen 9 3950X, using the cached
`CGO_ENABLED=0` build. The existing `BenchmarkRecordFill` submits 1,000
rectangles per operation, with submission, dry recording and clipped dry
recording variants. It excludes GPU execution and display presentation.
A CPU profile attributed 26.2% of sampled time directly to `Backend.quad`
(32.9% including callees), which includes packing the four vertices.

The amd64 path now uses baseline SSE2 to convert coordinate pairs and store
four 48-byte Ebitengine vertices. Buffer growth, clipping, colors, indices and
ownership remain in Go. Other architectures and `-tags=purego` use a Go kernel.
No approximate arithmetic, AVX requirement or GPU readback is introduced.

Five-run medians of the same existing fill workloads, before/after:

| CPU workload (1,000 rectangles) | Before | SSE2 | Reduction |
| --- | ---: | ---: | ---: |
| Submission | 104.0 µs | 90.9 µs | 12.6% |
| Dry recording | 140.5 µs | 124.4 µs | 11.4% |
| Clipped dry recording | 388.4 µs | 358.9 µs | 7.6% |

The isolated SSE2 kernel takes about 5.2 ns versus 10.6 ns for the final,
improved Go fallback (roughly 2× faster). The fallback also avoids repeated
conversions and temporary vertex copies. Its three-run fill medians are
96.4 / 131.1 / 384.6 µs respectively, so the final assembly path improves these
workloads by a further 5–7% beyond the Go changes.

These are local CPU microbenchmarks, not a whole-application FPS claim. The
reference revision is `07fed413d0`.

Reproduce from `fluidui/`:

```sh
CGO_ENABLED=0 go test ./gpudraw -run='^$' \
  -bench='^(BenchmarkRecordFill|BenchmarkQuadVertices)$' -benchmem -count=5
CGO_ENABLED=0 go test -tags=purego ./gpudraw -run='^$' \
  -bench='^(BenchmarkRecordFill|BenchmarkQuadVertices)$' -benchmem -count=5
CGO_ENABLED=0 go test ./gpudraw -run='^TestQuad' -count=1
```

Correctness checks compare every output bit against Go over 10,000 randomized
and special-value cases; check shifted, unaligned buffers and write canaries;
and verify the external vertex layout. Native retained-frame tests cover the
Borealis transition scene in light and dark modes (530 frames passed). The
default and pure-Go test suites, kernel race/checkptr tests and ARM64 cross-build
also pass. ARM64 execution was not measured. A bounded hardware run passed
retained verification on the RTX 4070 SUPER.

`BenchmarkTransitionStudioFrame` separately profiles CPU updates and layout
with navigation, pane toggles and reordering, without font rasterization or GPU
submission. Its initial runs were approximately 0.53 ms/frame, dominated by
flex layout, string-key lookups and allocation. This workload and a separate
12,000-particle ordering profile did not justify translating widget management
or sorting wholesale into assembly. Go's runtime string hashing already uses
assembly, and the syntax scanner already has amd64/arm64 SIMD paths.
